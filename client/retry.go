package client

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/hashicorp/go-retryablehttp"
)

// Default SDK retry settings, used when RetryConfig leaves a setting unset.
const (
	DefaultMaxRetries   = 4
	DefaultRetryWaitMin = 1 * time.Second
	DefaultRetryWaitMax = 30 * time.Second
)

// RetryPolicy decides whether the SDK retries a request after an attempt.
// It has the same signature as retryablehttp.CheckRetry.
type RetryPolicy func(ctx context.Context, resp *http.Response, err error) (bool, error)

// Backoff returns how long the SDK waits before the next attempt.
// It has the same signature as retryablehttp.Backoff.
type Backoff func(min, max time.Duration, attemptNum int, resp *http.Response) time.Duration

// RetryConfig configures SDK retries. A nil RetryConfig, or any unset field,
// keeps the SDK default behavior.
type RetryConfig struct {
	// Disabled sends each request once through the configured HTTP client,
	// without the SDK retry layer. Responses such as 429 and 503 are returned
	// to the caller unchanged.
	Disabled bool
	// MaxRetries is the maximum number of retries after the first attempt.
	// Zero or a negative value uses DefaultMaxRetries. Use Disabled to turn
	// retries off.
	MaxRetries int
	// WaitMin and WaitMax bound the exponential backoff used when the server
	// does not direct the wait. Zero or a negative value uses
	// DefaultRetryWaitMin and DefaultRetryWaitMax. If WaitMin is greater than
	// WaitMax, WaitMin is lowered to WaitMax. Server-directed waits are not
	// capped by WaitMax.
	WaitMin time.Duration
	WaitMax time.Duration
	// CheckRetry replaces the decision of whether to retry. The default
	// header-aware backoff still applies unless Backoff is also set. The SDK
	// never starts another attempt after the request context is done.
	CheckRetry RetryPolicy
	// Backoff fully replaces the default backoff, including its handling of
	// Retry-After and rate-limit reset headers. Use ThousandEyesBackoff to
	// reuse the default behavior.
	Backoff Backoff
}

// DefaultRetryPolicy is the SDK's default retry decision. It retries
// connection errors, 429 responses and 5xx responses other than 501, for every
// HTTP method, and stops when the request context is done.
func DefaultRetryPolicy(ctx context.Context, resp *http.Response, err error) (bool, error) {
	return retryablehttp.DefaultRetryPolicy(ctx, resp, err)
}

// ThousandEyesBackoff is the SDK's default header-aware backoff. On 429 and
// 503 a valid Retry-After wins; otherwise the first valid
// x-organization-rate-limit-reset or x-instant-test-rate-limit-reset header is
// used; otherwise it falls back to exponential backoff between min and max.
func ThousandEyesBackoff(min, max time.Duration, attemptNum int, resp *http.Response) time.Duration {
	return thousandEyesBackoff(min, max, attemptNum, resp)
}

// newSDKHTTPClient returns a new HTTP client created by the SDK around
// httpClient, with retries configured by retry for callers that are not an
// API client from the same configuration. It never modifies httpClient or its
// transport. If httpClient is itself an HTTP client created by the SDK, its
// retry layer is replaced instead of nested, and settings changed on it, such
// as Timeout or Jar, are kept.
func newSDKHTTPClient(httpClient *http.Client, retry *RetryConfig) *http.Client {
	sdkClient := &http.Client{}
	if isSDKClient(httpClient) {
		copied := *httpClient
		sdkClient = &copied
	}
	base := unwrapSDKClient(httpClient)
	if base == nil {
		// One pooled client, so every API client sending through this SDK
		// client shares its connections.
		base = retryablehttp.NewClient().HTTPClient
	}
	sdkClient.Transport = &sdkTransport{base: base, defaultLayer: newRetryLayer(base, retry)}
	// The supplied client already applied its redirect policy, including
	// http.ErrUseLastResponse. Do not follow that 3xx again: a second hop
	// would rerun request hooks and can put Authorization back after Go
	// stripped it. This matters with retries disabled, when this client is
	// the one CallAPI uses.
	sdkClient.CheckRedirect = useLastResponse
	return sdkClient
}

// newRetryLayer sends requests through base, with SDK retries unless retry
// disables them. A nil base uses the SDK's own pooled client.
func newRetryLayer(base *http.Client, retry *RetryConfig) http.RoundTripper {
	if retry != nil && retry.Disabled {
		if base == nil {
			// Same pooled client the retry layer uses by default.
			base = retryablehttp.NewClient().HTTPClient
		}
		return clientRoundTripper{client: base, unwrapURLError: true}
	}
	return &retryablehttp.RoundTripper{Client: newRetryableClient(base, retry)}
}

// apiClientKey marks a request with the API client that sends it, so the
// SDK's HTTP client can apply that API client's retry settings.
type apiClientKey struct{}

// sdkTransport is the transport of an HTTP client created by the SDK. It
// remembers the caller's client, so the SDK layer can be replaced instead of
// nested. Every API client created from the same configuration sends through
// it with its own retry settings; other callers get defaultLayer.
type sdkTransport struct {
	base         *http.Client
	defaultLayer http.RoundTripper
}

func (t *sdkTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if apiClient, ok := request.Context().Value(apiClientKey{}).(*APIClient); ok {
		return apiClient.retryLayerFor(t).RoundTrip(request)
	}
	return t.defaultLayer.RoundTrip(request)
}

// clientRoundTripper sends each request once through an http.Client. Used as
// the transport of another http.Client, it keeps that client from closing the
// supplied client's idle connections and from wrapping its errors twice.
// unwrapURLError is set only in that case. CallAPI leaves it false when it
// calls a replaced non-SDK client directly, so that client's *url.Error
// reaches the caller unchanged.
type clientRoundTripper struct {
	client         *http.Client
	unwrapURLError bool
}

func (c clientRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	// Clone headers before hooks. retryablehttp reuses one *http.Request across
	// attempts, so a hook that adds a header must not mutate that shared map.
	// Redirects stay inside client.Do and do not call this method again.
	attempt, err := cloneAttempt(request)
	if err != nil {
		return nil, &middlewareHalt{err: err}
	}

	var chain []Middleware
	if api, ok := request.Context().Value(apiClientKey{}).(*APIClient); ok && api != nil {
		chain = api.middlewareSnapshot()
	}
	if hookErr := runRequestHooks(chain, attempt); hookErr != nil {
		return nil, &middlewareHalt{err: hookErr}
	}

	response, err := c.client.Do(attempt)
	if c.unwrapURLError && err != nil {
		// Do returns a response with an error only when CheckRedirect fails,
		// and that response body is already closed. The calling http.Client
		// wraps the error again, so return the inner error. The caller must
		// not follow a 3xx this Do already finished.
		if urlErr, ok := err.(*url.Error); ok {
			response, err = nil, urlErr.Err
		}
	}
	response, err, stop := runResponseHooks(chain, attempt, response, err)
	if stop {
		err = &middlewareHalt{err: err}
	}
	if c.unwrapURLError && err != nil {
		// The wrapping http.Client drops a response returned with an error
		// and logs that it did. Close the body here and return none. A hook
		// that keeps the original transport error leaves stop false, so this
		// is not only the introduced-error path.
		if response != nil {
			closeReader(response.Body)
		}
		return nil, err
	}
	return response, err
}

// useLastResponse returns redirect responses to the retry layer unchanged.
// The supplied client has already applied its own redirect policy.
func useLastResponse(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

func isSDKClient(httpClient *http.Client) bool {
	if httpClient == nil {
		return false
	}
	_, ok := httpClient.Transport.(*sdkTransport)
	return ok
}

func unwrapSDKClient(httpClient *http.Client) *http.Client {
	if isSDKClient(httpClient) {
		return httpClient.Transport.(*sdkTransport).base
	}
	return httpClient
}

func newRetryableClient(httpClient *http.Client, retry *RetryConfig) *retryablehttp.Client {
	retryClient := retryablehttp.NewClient()
	retryClient.RetryMax = DefaultMaxRetries
	retryClient.RetryWaitMin = DefaultRetryWaitMin
	retryClient.RetryWaitMax = DefaultRetryWaitMax
	retryClient.CheckRetry = stopForMiddleware(retryablehttp.DefaultRetryPolicy)
	retryClient.Backoff = thousandEyesBackoff
	retryClient.PrepareRetry = stopIfContextDone
	if httpClient != nil {
		// Wrap the supplied client so the retry layer's calls to
		// CloseIdleConnections never close its connection pool.
		retryClient.HTTPClient = &http.Client{
			Transport:     clientRoundTripper{client: httpClient, unwrapURLError: true},
			CheckRedirect: useLastResponse,
		}
	}
	if retry == nil {
		return retryClient
	}

	if retry.MaxRetries > 0 {
		retryClient.RetryMax = retry.MaxRetries
	}
	if retry.WaitMin > 0 {
		retryClient.RetryWaitMin = retry.WaitMin
	}
	if retry.WaitMax > 0 {
		retryClient.RetryWaitMax = retry.WaitMax
	}
	if retryClient.RetryWaitMin > retryClient.RetryWaitMax {
		retryClient.RetryWaitMin = retryClient.RetryWaitMax
	}
	if retry.CheckRetry != nil {
		retryClient.CheckRetry = stopForMiddleware(stopWhenContextDone(retry.CheckRetry))
	}
	if retry.Backoff != nil {
		retryClient.Backoff = retryablehttp.Backoff(retry.Backoff)
	}
	return retryClient
}

// stopForMiddleware keeps a request-hook failure, or a response hook that
// returns a new error, from being retried as a transport error.
func stopForMiddleware(policy retryablehttp.CheckRetry) retryablehttp.CheckRetry {
	return func(ctx context.Context, resp *http.Response, err error) (bool, error) {
		var halt *middlewareHalt
		if errors.As(err, &halt) {
			return false, halt.err
		}
		return policy(ctx, resp, err)
	}
}

// stopWhenContextDone makes sure a custom policy never starts another attempt
// after the request context is canceled or past its deadline.
func stopWhenContextDone(policy RetryPolicy) retryablehttp.CheckRetry {
	return func(ctx context.Context, resp *http.Response, err error) (bool, error) {
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		return policy(ctx, resp, err)
	}
}

// stopIfContextDone runs after each backoff wait, before the next attempt is
// sent. The retry layer can finish a wait even when the context was canceled at
// the same moment, so the context is checked again here.
func stopIfContextDone(request *http.Request) error {
	return request.Context().Err()
}

// WithRetry sets the SDK retry configuration.
func (c *Configuration) WithRetry(retry RetryConfig) *Configuration {
	c.Retry = &retry
	return c
}
