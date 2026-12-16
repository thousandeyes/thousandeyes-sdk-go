package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"strings"
)

// ErrAuthConflict is returned when one call sets both a bearer-token override
// and a raw Authorization header. The request is not sent. The error text does
// not include credential material.
var ErrAuthConflict = errors.New("client: per-call bearer token conflicts with per-call Authorization header")

// ErrMultipleAuthorization is returned when a per-call Authorization header has
// more than one value. The request is not sent.
var ErrMultipleAuthorization = errors.New("client: per-call Authorization header must contain exactly one value")

// OperationMedia lists the media types a generated operation declares.
// ContentTypes come from the operation request body. Accepts come from the
// operation response body. Empty ContentTypes means the operation does not
// declare a request body media type.
type OperationMedia struct {
	ContentTypes []string
	Accepts      []string
}

// CallOptions holds per-call overrides. The zero value changes nothing.
// Methods return a new value and do not mutate the receiver or any shared
// Configuration. Header maps are cloned on write so copies stay independent.
type CallOptions struct {
	ctx     context.Context
	headers http.Header
	bearer  *string
}

// WithContext sets the context for this call. A nil context clears the
// per-call context and leaves the configured context in place.
// The context covers the HTTP attempt, SDK retries, and retry waits.
func (o CallOptions) WithContext(ctx context.Context) CallOptions {
	o.ctx = ctx
	return o
}

// Context returns the per-call context, or nil when the caller did not set one.
func (o CallOptions) Context() context.Context {
	return o.ctx
}

// Header returns a copy of per-call headers. Generated operations copy
// Content-Type from this map into PrepareRequest before the body is encoded.
func (o CallOptions) Header() http.Header {
	if o.headers == nil {
		return http.Header{}
	}
	return o.headers.Clone()
}

// WithHeader sets one header, replacing any per-call or generated values for
// that name. Header names are compared case-insensitively. The value is not
// appended to an existing value.
func (o CallOptions) WithHeader(name, value string) CallOptions {
	return o.WithHeaderValues(name, value)
}

// WithHeaderValues replaces all values for name. Names are case-insensitive.
func (o CallOptions) WithHeaderValues(name string, values ...string) CallOptions {
	o.headers = cloneHeader(o.headers)
	o.headers.Del(name)
	for _, value := range values {
		o.headers.Add(name, value)
	}
	return o
}

// WithBearerToken sets the bearer token used for this call only.
// It takes precedence over the configured token. Combining it with a per-call
// Authorization header returns ErrAuthConflict and does not send the request.
func (o CallOptions) WithBearerToken(token string) CallOptions {
	copied := token
	o.bearer = &copied
	return o
}

// WithContentType sets the Content-Type override for this call.
// The override must be one media type this client can encode and one the
// operation declares. This client encodes JSON. The only charset it accepts
// on that type is utf-8. application/xml is rejected even when the operation
// lists it.
func (o CallOptions) WithContentType(contentType string) CallOptions {
	return o.WithHeader("Content-Type", contentType)
}

// WithAccept sets the Accept override for this call.
// Every value must be a media type this client can decode and one the
// operation declares. This client decodes JSON. Parameters such as q and
// charset are allowed. A list is accepted when every entry is compatible.
func (o CallOptions) WithAccept(accept string) CallOptions {
	return o.WithHeader("Accept", accept)
}

// ApplyCallOptions merges per-call options into a prepared request.
// It does not mutate cfg or the stored options. On validation or authentication
// conflict it closes the unsent body and returns an error. The HTTP transport
// is not used by this function.
//
// Precedence for Authorization is: per-call bearer token, then a per-call
// Authorization header, then the token PrepareRequest already applied from
// Configuration. The first two together are ErrAuthConflict.
func ApplyCallOptions(req *http.Request, opts CallOptions, media OperationMedia) (*http.Request, error) {
	if req == nil {
		return nil, errors.New("client: request is nil")
	}
	if req.Header == nil {
		req.Header = make(http.Header)
	}
	// Collapse mixed-case names before authentication so Authorization cannot
	// be stored twice and Del removes the header the caller set.
	canonicalizeHeader(req.Header)
	canonicalizeHeader(opts.headers)

	perCallAuth := opts.headers.Values("Authorization")
	if opts.bearer != nil && len(perCallAuth) > 0 {
		closeUnsentBody(req)
		return nil, ErrAuthConflict
	}
	if len(perCallAuth) > 1 {
		closeUnsentBody(req)
		return nil, ErrMultipleAuthorization
	}

	// Choose the media type before the header is written onto the encoded body.
	if err := validateOverride(req, opts, "Content-Type", media.ContentTypes); err != nil {
		closeUnsentBody(req)
		return nil, err
	}
	if err := validateAcceptOverride(opts, media.Accepts); err != nil {
		closeUnsentBody(req)
		return nil, err
	}

	if opts.headers != nil {
		for name, values := range opts.headers {
			deleteHeader(req.Header, name)
			if len(values) == 0 {
				continue
			}
			req.Header.Set(name, values[0])
			for _, value := range values[1:] {
				req.Header.Add(name, value)
			}
		}
	}
	if opts.bearer != nil {
		req.Header.Set("Authorization", "Bearer "+*opts.bearer)
	}

	if opts.ctx != nil {
		req = req.WithContext(opts.ctx)
	}
	return req, nil
}

func validateOverride(req *http.Request, opts CallOptions, name string, declared []string) error {
	values := opts.headers.Values(name)
	if len(values) == 0 {
		return nil
	}
	if strings.EqualFold(name, "Content-Type") && len(values) != 1 {
		return errors.New("client: Content-Type must contain exactly one value")
	}
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("client: invalid %s %q: empty media type", name, value)
		}
		if err := mediaTypeAllowed(value, declared, strings.EqualFold(name, "Accept")); err != nil {
			return fmt.Errorf("client: %s %q is not compatible with this operation: %w", name, value, err)
		}
		if strings.EqualFold(name, "Content-Type") {
			if err := jsonCharsetSupported(value); err != nil {
				return fmt.Errorf("client: Content-Type %q is not compatible with this operation: %w", value, err)
			}
		}
	}
	if strings.EqualFold(name, "Content-Type") && requestHasBody(req) {
		current := req.Header.Get("Content-Type")
		for _, value := range values {
			if current != "" && !sameEncodedMediaType(current, value) {
				return fmt.Errorf("client: Content-Type %q cannot replace encoded body %q", value, current)
			}
		}
	}
	return nil
}

func validateAcceptOverride(opts CallOptions, declared []string) error {
	values := opts.headers.Values("Accept")
	if len(values) == 0 {
		return nil
	}
	for _, value := range values {
		parts, err := splitMediaTypeList(value)
		if err != nil {
			return fmt.Errorf("client: invalid Accept %q: %w", value, err)
		}
		if len(parts) == 0 {
			return fmt.Errorf("client: invalid Accept %q: empty media type", value)
		}
		for _, part := range parts {
			if err := mediaTypeAllowed(part, declared, true); err != nil {
				return fmt.Errorf("client: Accept %q is not compatible with this operation: %w", part, err)
			}
		}
	}
	return nil
}

func mediaTypeAllowed(value string, declared []string, decode bool) error {
	parsed, _, err := mime.ParseMediaType(value)
	if err != nil {
		return err
	}
	if !sdkMediaType(parsed, decode) {
		action := "encode"
		if decode {
			action = "decode"
		}
		return fmt.Errorf("the SDK cannot %s %s", action, parsed)
	}
	for _, candidate := range declared {
		declaredType, _, err := mime.ParseMediaType(candidate)
		if err != nil {
			continue
		}
		if strings.EqualFold(parsed, declaredType) {
			return nil
		}
	}
	return errors.New("media type is not declared for this operation")
}

// sdkMediaType reports whether setBody or Decode can handle a media type.
// Parameters such as charset and q are removed by mime.ParseMediaType.
// The form type is accepted for a request body the caller already encoded.
func sdkMediaType(parsed string, decode bool) bool {
	if JsonCheck.MatchString(parsed) {
		return true
	}
	return !decode && strings.EqualFold(parsed, "application/x-www-form-urlencoded")
}

func sameEncodedMediaType(current, next string) bool {
	currentType, _, err := mime.ParseMediaType(current)
	if err != nil {
		return false
	}
	nextType, _, nextErr := mime.ParseMediaType(next)
	if nextErr != nil {
		return false
	}
	if strings.EqualFold(currentType, nextType) {
		return true
	}
	return JsonCheck.MatchString(currentType) && JsonCheck.MatchString(nextType)
}

func requestHasBody(req *http.Request) bool {
	return req != nil && !skipBody(req.Body)
}

// rejectUnencodableBody fails before setBody when the body would be written
// with a media type this client cannot produce. Bytes, strings, and readers
// are already encoded by the caller. A JSON Content-Type on those bodies
// still has to be UTF-8, because that is the charset the header claims.
func rejectUnencodableBody(body interface{}, contentType string) error {
	switch body.(type) {
	case io.Reader, *os.File, []byte, string, *string:
		mediaType, _, err := mime.ParseMediaType(contentType)
		if err != nil || !JsonCheck.MatchString(mediaType) {
			return nil
		}
		if err := jsonCharsetSupported(contentType); err != nil {
			return fmt.Errorf("client: Content-Type %q cannot be encoded by the SDK: %w", contentType, err)
		}
		return nil
	}
	parsed, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return fmt.Errorf("client: Content-Type %q is invalid: %w", contentType, err)
	}
	if !JsonCheck.MatchString(parsed) {
		return fmt.Errorf("client: Content-Type %q cannot be encoded by the SDK", contentType)
	}
	if err := jsonCharsetSupported(contentType); err != nil {
		return fmt.Errorf("client: Content-Type %q cannot be encoded by the SDK: %w", contentType, err)
	}
	return nil
}

// jsonCharsetSupported accepts JSON with no charset or with charset=utf-8.
// The SDK's JSON encoder writes UTF-8, so another charset would mislabel the body.
func jsonCharsetSupported(contentType string) error {
	mediaType, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		return err
	}
	if !JsonCheck.MatchString(mediaType) {
		return nil
	}
	charset, ok := params["charset"]
	if !ok || strings.EqualFold(charset, "utf-8") {
		return nil
	}
	return fmt.Errorf("charset %q is not supported for JSON", charset)
}

func canonicalizeHeader(header http.Header) {
	if header == nil {
		return
	}
	type moved struct {
		key    string
		values []string
	}
	var drop []string
	var add []moved
	kept := make(map[string]struct{})
	for key, values := range header {
		canonical := http.CanonicalHeaderKey(key)
		if key == canonical {
			continue
		}
		drop = append(drop, key)
		if _, exists := header[canonical]; exists {
			continue
		}
		if _, exists := kept[canonical]; exists {
			continue
		}
		kept[canonical] = struct{}{}
		add = append(add, moved{key: canonical, values: append([]string(nil), values...)})
	}
	for _, key := range drop {
		delete(header, key)
	}
	for _, item := range add {
		if _, exists := header[item.key]; exists {
			continue
		}
		for _, value := range item.values {
			header.Add(item.key, value)
		}
	}
}

func deleteHeader(header http.Header, name string) {
	if header == nil {
		return
	}
	canonical := http.CanonicalHeaderKey(name)
	for key := range header {
		if http.CanonicalHeaderKey(key) == canonical {
			delete(header, key)
		}
	}
}

func splitMediaTypeList(value string) ([]string, error) {
	var parts []string
	var current strings.Builder
	inQuotes := false
	for _, r := range value {
		switch {
		case r == '"':
			inQuotes = !inQuotes
			current.WriteRune(r)
		case r == ',' && !inQuotes:
			part := strings.TrimSpace(current.String())
			if part == "" {
				return nil, errors.New("empty media type")
			}
			parts = append(parts, part)
			current.Reset()
		default:
			current.WriteRune(r)
		}
	}
	if inQuotes {
		return nil, errors.New("unterminated quoted string")
	}
	if current.Len() == 0 {
		if len(parts) == 0 {
			return nil, errors.New("empty media type")
		}
		return nil, errors.New("empty media type")
	}
	part := strings.TrimSpace(current.String())
	if part == "" {
		return nil, errors.New("empty media type")
	}
	parts = append(parts, part)
	return parts, nil
}

func cloneHeader(header http.Header) http.Header {
	if header == nil {
		return make(http.Header)
	}
	return header.Clone()
}
