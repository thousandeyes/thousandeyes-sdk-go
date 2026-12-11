package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"strings"
	"sync"
)

const sensitiveFieldPattern = `(?:password|secret(?:[_-]?key)?|api[_-]?key|` +
	`(?:access|refresh|bearer|auth|account|api)?[_-]?token|` +
	`(?:oauth[_-]?)?client[_-]?secret|authorization)`

var (
	JsonCheck       = regexp.MustCompile(`(?i:application/((hal|problem)\+)?json)`)
	queryParamSplit = regexp.MustCompile(`(^|&)([^&]+)`)
	queryDescape    = strings.NewReplacer("%5B", "[", "%5D", "]")

	sensitiveJSONFieldRe  = regexp.MustCompile(`(?i)("` + sensitiveFieldPattern + `"\s*:\s*")((?:\\.|[^"\\])*)(")`)
	sensitiveParameterRe  = regexp.MustCompile(`(?im)((?:^|[?&])` + sensitiveFieldPattern + `=)[^&\s\r\n]*`)
	sensitiveHeaderLineRe = regexp.MustCompile(`(?im)^((?:Authorization|Proxy-Authorization|Cookie|Set-Cookie|X-Api-Key|Api-Key|X-Auth-Token)\s*:\s*)[^\r\n]*`)
)

// APIClient In most cases there should be only one, shared, APIClient.
type APIClient struct {
	cfg *Configuration
	// httpClient is the SDK HTTP client in cfg when this API client was
	// created. It is used if cfg.HTTPClient is set to nil later.
	httpClient *http.Client
	// retry holds the retry settings this API client was created with.
	retry *RetryConfig
	// retryLayer is this API client's retry layer for the SDK HTTP client it
	// last sent through, so only the current one is kept.
	retryLayerMu        sync.Mutex
	retryLayerTransport *sdkTransport
	retryLayer          http.RoundTripper
	Common              Service // Reuse a single struct instead of allocating one for each service on the heap.
}

type Service struct {
	Client *APIClient
}

// NewRetryAPIClient returns an HTTP client that wraps httpClient with the SDK
// default retry behavior. httpClient is not modified.
func NewRetryAPIClient(httpClient *http.Client) *http.Client {
	return newSDKHTTPClient(httpClient, nil)
}

// NewAPIClient creates a new API client.
// cfg.HTTPClient can be a custom http.Client for advanced features such as a
// proxy, custom TLS settings or caching. cfg.Retry configures SDK retries.
// Unless cfg.HTTPClient is already an HTTP client created by the SDK,
// NewAPIClient sets it to one that adds the SDK layer around the supplied
// client. The supplied client and its transport are never modified. Every API
// client created from cfg sends through cfg.HTTPClient, so changes to it, such
// as its Timeout, apply to all of them, while each API client keeps the retry
// settings it was created with. Retry layers never nest.
func NewAPIClient(cfg *Configuration) *APIClient {
	c := new(APIClient)
	c.cfg = cfg
	if cfg.Retry != nil {
		retry := *cfg.Retry
		c.retry = &retry
	}
	if !isSDKClient(cfg.HTTPClient) {
		cfg.HTTPClient = newSDKHTTPClient(cfg.HTTPClient, c.retry)
	}
	c.httpClient = cfg.HTTPClient
	c.Common.Client = c

	return c
}

// GetConfig Allow modification of underlying config for alternate implementations and testing
// Caution: modifying the configuration while live can cause data races and potentially unwanted behavior.
// Retry is read only when the client is created. HTTPClient is the HTTP client every API client created
// from this configuration uses. Replacing it afterwards with an http.Client that was not created by the
// SDK makes the client send requests through it as-is, without SDK retries. Replacing it with the
// HTTPClient of another configuration sends requests through that client with this API client's own
// retry settings.
func (c *APIClient) GetConfig() *Configuration {
	return c.cfg
}

// currentHTTPClient returns the HTTP client for the next call: the one in the
// configuration, or the one this API client was created with if it is nil.
func (c *APIClient) currentHTTPClient() *http.Client {
	if c.cfg.HTTPClient == nil {
		return c.httpClient
	}
	return c.cfg.HTTPClient
}

// retryLayerFor returns this API client's retry layer for an SDK HTTP client,
// so the API client keeps its own retry settings whichever SDK HTTP client
// its configuration holds.
func (c *APIClient) retryLayerFor(transport *sdkTransport) http.RoundTripper {
	c.retryLayerMu.Lock()
	defer c.retryLayerMu.Unlock()
	if c.retryLayerTransport != transport {
		c.retryLayer = newRetryLayer(transport.base, c.retry)
		c.retryLayerTransport = transport
	}
	return c.retryLayer
}

// CallAPI do the request.
func (c *APIClient) CallAPI(request *http.Request) (*http.Response, error) {
	if c.cfg.Debug {
		dump, err := dumpRedactedRequest(request)
		if err != nil {
			log.Printf("failed to dump request for debug logging: %v", err)
		} else {
			log.Printf("\n%s\n", string(dump))
		}
	}

	resp, err := c.currentHTTPClient().Do(request.WithContext(context.WithValue(request.Context(), apiClientKey{}, c)))

	if c.cfg.Debug && resp != nil {
		dump, err := httputil.DumpResponse(resp, true)
		if err != nil {
			return resp, err
		}
		log.Printf("\n%s\n", string(redactSensitiveData(dump)))
	}

	return resp, err
}

func redactSensitiveData(dump []byte) []byte {
	dump = sensitiveHeaderLineRe.ReplaceAll(dump, []byte(`${1}[REDACTED]`))
	dump = sensitiveParameterRe.ReplaceAll(dump, []byte(`${1}[REDACTED]`))
	return sensitiveJSONFieldRe.ReplaceAll(dump, []byte(`${1}[REDACTED]${3}`))
}

func dumpRedactedRequest(request *http.Request) ([]byte, error) {
	requestForLogging := request.Clone(request.Context())
	if requestForLogging.Header.Get("Authorization") != "" {
		requestForLogging.Header.Set("Authorization", "[REDACTED]")
	}

	if request.Body != nil {
		if request.GetBody != nil {
			body, err := request.GetBody()
			if err != nil {
				return nil, err
			}
			requestForLogging.Body = body
		} else {
			body, err := io.ReadAll(request.Body)
			if err != nil {
				return nil, err
			}
			_ = request.Body.Close()
			request.Body = io.NopCloser(bytes.NewReader(body))
			requestForLogging.Body = io.NopCloser(bytes.NewReader(body))
		}
	}

	dump, err := httputil.DumpRequestOut(requestForLogging, true)
	if err != nil {
		return nil, err
	}
	return redactSensitiveData(dump), nil
}

// PrepareRequest build the request
func (c *APIClient) PrepareRequest(
	path string, method string,
	postBody interface{},
	headerParams map[string]string,
	queryParams url.Values,
	formParams url.Values) (localVarRequest *http.Request, err error) {

	var body *bytes.Buffer

	// Detect postBody type and post.
	if postBody != nil {
		contentType := headerParams["Content-Type"]
		if contentType == "" {
			contentType = detectContentType(postBody)
			headerParams["Content-Type"] = contentType
		}

		body, err = setBody(postBody, contentType)
		if err != nil {
			return nil, err
		}
	}

	if strings.HasPrefix(headerParams["Content-Type"], "application/x-www-form-urlencoded") && len(formParams) > 0 {
		if body != nil {
			return nil, errors.New("cannot specify postBody and x-www-form-urlencoded form at the same time")
		}
		body = &bytes.Buffer{}
		body.WriteString(formParams.Encode())
		// Set Content-Length
		headerParams["Content-Length"] = fmt.Sprintf("%d", body.Len())
	}

	// Setup path and query parameters
	uri, err := url.Parse(path)
	if err != nil {
		return nil, err
	}

	// Adding Query Param
	query := uri.Query()
	for k, v := range queryParams {
		for _, iv := range v {
			query.Add(k, iv)
		}
	}

	// Encode the parameters.
	uri.RawQuery = queryParamSplit.ReplaceAllStringFunc(query.Encode(), func(s string) string {
		pieces := strings.Split(s, "=")
		pieces[0] = queryDescape.Replace(pieces[0])
		return strings.Join(pieces, "=")
	})

	// Generate a new request
	if body != nil {
		localVarRequest, err = http.NewRequest(method, uri.String(), body)
	} else {
		localVarRequest, err = http.NewRequest(method, uri.String(), nil)
	}
	if err != nil {
		return nil, err
	}

	// add header parameters, if any
	if len(headerParams) > 0 {
		headers := http.Header{}
		for h, v := range headerParams {
			headers[h] = []string{v}
		}
		localVarRequest.Header = headers
	}

	// Add the user agent to the request.
	localVarRequest.Header.Add("User-Agent", c.cfg.BuildUserAgent())

	// Bearer Authentication
	if c.cfg.AuthToken != "" {
		localVarRequest.Header.Add("Authorization", "Bearer "+c.cfg.AuthToken)
	}

	if c.cfg.Context != nil {
		// add context to the request
		localVarRequest = localVarRequest.WithContext(c.cfg.Context)
	}

	return localVarRequest, nil
}

func (c *APIClient) Decode(v interface{}, b []byte, contentType string) (err error) {
	if len(b) == 0 {
		return nil
	}
	if s, ok := v.(*string); ok {
		*s = string(b)
		return nil
	}
	if destination, ok := v.(**os.File); ok {
		decodedFile, err := os.CreateTemp("", "HttpClientFile")
		if err != nil {
			return err
		}

		cleanup := func() {
			_ = decodedFile.Close()
			_ = os.Remove(decodedFile.Name())
		}

		_, err = decodedFile.Write(b)
		if err != nil {
			cleanup()
			return err
		}
		if _, err = decodedFile.Seek(0, io.SeekStart); err != nil {
			cleanup()
			return err
		}

		*destination = decodedFile
		return nil
	}
	if JsonCheck.MatchString(contentType) {
		if actualObj, ok := v.(interface{ GetActualInstance() interface{} }); ok { // oneOf, anyOf schemas
			if unmarshalObj, ok := actualObj.(interface{ UnmarshalJSON([]byte) error }); ok { // make sure it has UnmarshalJSON defined
				if err = unmarshalObj.UnmarshalJSON(b); err != nil {
					return err
				}
			} else {
				return errors.New("unknown type with GetActualInstance but no unmarshalObj.UnmarshalJSON defined")
			}
		} else if err = json.Unmarshal(b, v); err != nil { // simple model
			return err
		}
		return nil
	}
	return errors.New("undefined response type")
}

// Set request body from an interface{}
func setBody(body interface{}, contentType string) (bodyBuf *bytes.Buffer, err error) {
	if bodyBuf == nil {
		bodyBuf = &bytes.Buffer{}
	}

	if reader, ok := body.(io.Reader); ok {
		_, err = bodyBuf.ReadFrom(reader)
	} else if fp, ok := body.(*os.File); ok {
		_, err = bodyBuf.ReadFrom(fp)
	} else if b, ok := body.([]byte); ok {
		_, err = bodyBuf.Write(b)
	} else if s, ok := body.(string); ok {
		_, err = bodyBuf.WriteString(s)
	} else if s, ok := body.(*string); ok {
		_, err = bodyBuf.WriteString(*s)
	} else if JsonCheck.MatchString(contentType) {
		err = json.NewEncoder(bodyBuf).Encode(body)
	}

	if err != nil {
		return nil, err
	}

	if bodyBuf.Len() == 0 {
		err = fmt.Errorf("invalid body type %s\n", contentType)
		return nil, err
	}
	return bodyBuf, nil
}

// detectContentType method is used to figure out `Request.Body` content type for request header
func detectContentType(body interface{}) string {
	contentType := "text/plain; charset=utf-8"
	kind := reflect.TypeOf(body).Kind()

	switch kind {
	case reflect.Struct, reflect.Map, reflect.Ptr:
		contentType = "application/json; charset=utf-8"
	case reflect.String:
		contentType = "text/plain; charset=utf-8"
	default:
		if b, ok := body.([]byte); ok {
			contentType = http.DetectContentType(b)
		} else if kind == reflect.Slice {
			contentType = "application/json; charset=utf-8"
		}
	}

	return contentType
}
