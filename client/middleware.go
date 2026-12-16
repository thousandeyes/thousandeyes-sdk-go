package client

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"sync"
	"unsafe"
)

const (
	// DefaultPeekLimit is the maximum response body PeekResponseBody will buffer.
	DefaultPeekLimit = int64(1 << 20)
)

// middlewareHalt stops the SDK retry layer. The wrapped error is the hook
// error returned to the caller. Its text is the wrapped error's text.
type middlewareHalt struct {
	err error
}

func (e *middlewareHalt) Error() string {
	if e == nil || e.err == nil {
		return "client: middleware stopped the call"
	}
	return e.err.Error()
}

func (e *middlewareHalt) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.err
}

// Middleware observes one SDK HTTP attempt.
//
// Request hooks run in registration order before the attempt. Response hooks
// run in reverse order after the attempt, including transport failures.
// A redirect inside one attempt does not call middleware again. The next SDK
// retry calls the hooks again on a fresh request clone.
//
// When Request returns an error, later request hooks are skipped, the transport
// is not called, and the SDK does not retry. Response is then called in reverse
// order only for hooks whose Request completed. The original Request error is
// preserved: errors.Is reports it even if an unwind hook also fails. A fallback
// response returned during that unwind is discarded and its body is closed.
//
// Response may replace the response and the error. Every response hook runs,
// in reverse registration order, including when a hook returns a new error.
// Each hook receives the response and error returned by the hook closer to
// the transport. Return the error argument unchanged to keep the SDK retry
// decision. Unchanged is identity of that error value, so a concrete type
// that holds a slice, map, or function does not panic. If any hook
// introduces an error, the SDK makes only one attempt, even when a later
// hook returns nil. That introduced error is preserved. If a later hook
// returns a different error, both are joined and errors.Is reports the
// first introduced error.
//
// A hook that drops a response (returns a nil *http.Response) leaves a body
// the caller will not read; the SDK closes it. A hook that returns a new
// *http.Response whose body does not unwrap to the previous body also
// discards that previous body, and the SDK closes it. Wrapping resp.Body
// on the same *http.Response in an io.ReadCloser does not close the
// network body. Unwrap() io.ReadCloser is not required for that wrapper
// to stay readable. A hook that replaces Body on the same response should
// close the previous body itself. The body returned to the caller stays
// open.
//
// Through the SDK HTTP client, CallAPI returns a nil response for that new
// error. net/http discards a response paired with a RoundTrip error, so the
// SDK closes the body before returning. With retries enabled the error text
// includes "giving up after 1 attempt(s)" and is wrapped by *url.Error. With
// retries disabled the error is a *url.Error whose text is the hook error.
// A replaced non-SDK client does not use that HTTP client: CallAPI returns
// the response the hook returned and an error that unwraps to the hook error.
//
// A hook that reads resp.Body must restore it before returning.
// PeekResponseBody does that within DefaultPeekLimit. The SDK closes an
// unsent request body after a request-hook failure. A request hook that
// replaces Body with a reader that does not unwrap to the previous body
// leaves that previous body for the SDK to close. Hooks must not close
// the body the SDK still owns.
type Middleware interface {
	Request(req *http.Request) error
	Response(req *http.Request, resp *http.Response, err error) (*http.Response, error)
}

// MiddlewareFuncs adapts functions to Middleware. A nil function is a no-op.
type MiddlewareFuncs struct {
	RequestFunc  func(*http.Request) error
	ResponseFunc func(*http.Request, *http.Response, error) (*http.Response, error)
}

// Request implements Middleware.
func (m MiddlewareFuncs) Request(req *http.Request) error {
	if m.RequestFunc == nil {
		return nil
	}
	return m.RequestFunc(req)
}

// Response implements Middleware.
func (m MiddlewareFuncs) Response(req *http.Request, resp *http.Response, err error) (*http.Response, error) {
	if m.ResponseFunc == nil {
		return resp, err
	}
	return m.ResponseFunc(req, resp, err)
}

// Use appends middleware to this client. It does not change the shared
// Configuration or any other client. Concurrent calls and in-flight requests
// are safe: each attempt copies the hook list before running it, and the lock
// is not held while hooks run.
func (c *APIClient) Use(middleware ...Middleware) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.middleware = append(c.middleware, middleware...)
}

func (c *APIClient) middlewareSnapshot() []Middleware {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]Middleware, 0, len(c.middleware))
	for _, hook := range c.middleware {
		if hook != nil {
			out = append(out, hook)
		}
	}
	return out
}

// PeekResponseBody reads and restores a response body so generated decoding
// still works. Bodies larger than limit are rejected and not restored.
func PeekResponseBody(resp *http.Response, limit int64) ([]byte, error) {
	if resp == nil || resp.Body == nil {
		return nil, nil
	}
	if limit <= 0 {
		limit = DefaultPeekLimit
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("client: response body exceeds %d bytes", limit)
	}
	resp.Body = io.NopCloser(bytes.NewReader(data))
	resp.ContentLength = int64(len(data))
	return data, nil
}

func runRequestHooks(chain []Middleware, req *http.Request) error {
	for i, hook := range chain {
		previous := req.Body
		if err := hook.Request(req); err != nil {
			closeReplacedRequestBody(previous, req.Body)
			unwound := unwindRequestHooks(chain[:i], req, err)
			closeUnsentBody(req)
			return unwound
		}
		closeReplacedRequestBody(previous, req.Body)
	}
	return nil
}

func closeReplacedRequestBody(previous, next io.ReadCloser) {
	if skipBody(previous) {
		return
	}
	if sameReadCloser(previous, next) {
		return
	}
	if skipBody(next) {
		closeReader(previous)
		return
	}
	if bodyDependsOn(next, previous) {
		return
	}
	closeReader(previous)
}

func unwindRequestHooks(chain []Middleware, req *http.Request, reqErr error) error {
	var secondary error
	for i := len(chain) - 1; i >= 0; i-- {
		resp, hookErr := chain[i].Response(req, nil, reqErr)
		if resp != nil {
			closeReader(resp.Body)
		}
		if hookErr != nil && !sameError(hookErr, reqErr) && !errors.Is(hookErr, reqErr) {
			secondary = errors.Join(secondary, hookErr)
		}
	}
	if secondary == nil {
		return reqErr
	}
	return errors.Join(reqErr, secondary)
}

func runResponseHooks(chain []Middleware, req *http.Request, resp *http.Response, err error) (*http.Response, error, bool) {
	// Unlike a request-hook failure, a new response error does not skip the
	// remaining hooks. Registration order A, B, C still finishes C, B, A.
	// An error introduced by any hook stays sticky. A later nil does not clear
	// it and does not allow another attempt.
	var introduced error
	for i := len(chain) - 1; i >= 0; i-- {
		previousResp := resp
		previousBody := ensureOnceBody(resp)
		inErr := err
		nextResp, nextErr := chain[i].Response(req, resp, err)
		if nextErr != nil && !sameError(nextErr, inErr) && introduced == nil {
			introduced = nextErr
		}
		var nextBody io.ReadCloser
		if nextResp != nil {
			nextBody = nextResp.Body
		}
		// Close a body the caller will not read. A wrapper on the same
		// *http.Response, with or without Unwrap(), still needs the
		// network body. A new *http.Response that unwraps back to this
		// body still needs it too. Hooks that replace Body on the same
		// response close the previous body themselves.
		if abandonedBody(previousResp, previousBody, nextResp, nextBody) {
			closeReader(previousBody)
		}
		resp, err = nextResp, nextErr
	}
	if introduced != nil {
		if err == nil {
			err = introduced
		} else if !sameError(err, introduced) && !errors.Is(err, introduced) {
			err = errors.Join(introduced, err)
		}
		return resp, err, true
	}
	return resp, err, false
}

func ensureOnceBody(resp *http.Response) io.ReadCloser {
	if resp == nil || skipBody(resp.Body) {
		if resp == nil {
			return nil
		}
		return resp.Body
	}
	if _, ok := resp.Body.(*onceReadCloser); ok {
		return resp.Body
	}
	wrapped := &onceReadCloser{body: resp.Body}
	resp.Body = wrapped
	return wrapped
}

func abandonedBody(previousResp *http.Response, previous io.ReadCloser, nextResp *http.Response, next io.ReadCloser) bool {
	if skipBody(previous) {
		return false
	}
	if sameReadCloser(previous, next) {
		return false
	}
	if skipBody(next) {
		return true
	}
	if bodyDependsOn(next, previous) {
		return false
	}
	// Same response, different body, no Unwrap: treat it as a wrapper so
	// later reads do not fail with "http: read on closed response body".
	if previousResp != nil && previousResp == nextResp {
		return false
	}
	return true
}

func bodyDependsOn(body, original io.ReadCloser) bool {
	if body == nil || original == nil {
		return false
	}
	originals := map[[2]uintptr]struct{}{}
	for current := original; current != nil; current = unwrapReadCloser(current) {
		id := ifaceWords(unsafe.Pointer(&current))
		if _, seen := originals[id]; seen {
			break
		}
		originals[id] = struct{}{}
	}
	seen := map[[2]uintptr]struct{}{}
	for current := body; current != nil; current = unwrapReadCloser(current) {
		id := ifaceWords(unsafe.Pointer(&current))
		if _, already := seen[id]; already {
			return false
		}
		seen[id] = struct{}{}
		if _, depends := originals[id]; depends {
			return true
		}
	}
	return false
}

// ifaceWords identifies an interface value without using it as a map key or
// comparing it with ==. Concrete types that hold a slice, map, or function
// are not comparable and would panic.
func ifaceWords(p unsafe.Pointer) [2]uintptr {
	type eface struct {
		typ, ptr unsafe.Pointer
	}
	e := *(*eface)(p)
	return [2]uintptr{uintptr(e.typ), uintptr(e.ptr)}
}

func sameError(a, b error) bool {
	return ifaceWords(unsafe.Pointer(&a)) == ifaceWords(unsafe.Pointer(&b))
}

func sameReadCloser(a, b io.ReadCloser) bool {
	return ifaceWords(unsafe.Pointer(&a)) == ifaceWords(unsafe.Pointer(&b))
}

func skipBody(r io.ReadCloser) bool {
	return r == nil || sameReadCloser(r, http.NoBody)
}

func unwrapReadCloser(body io.ReadCloser) io.ReadCloser {
	unwrapper, ok := body.(interface{ Unwrap() io.ReadCloser })
	if !ok || unwrapper == nil {
		return nil
	}
	return unwrapper.Unwrap()
}

// onceReadCloser closes the underlying body on the first Close.
// PeekResponseBody and a later hook can both close a replaced body.
type onceReadCloser struct {
	body io.ReadCloser
	once sync.Once
	err  error
}

func (c *onceReadCloser) Read(p []byte) (int, error) {
	if c == nil || c.body == nil {
		return 0, io.EOF
	}
	return c.body.Read(p)
}

func (c *onceReadCloser) Close() error {
	if c == nil {
		return nil
	}
	c.once.Do(func() {
		c.err = closeReaderResult(c.body)
	})
	return c.err
}

func (c *onceReadCloser) Unwrap() io.ReadCloser {
	if c == nil {
		return nil
	}
	return c.body
}

func closeReaderResult(body io.ReadCloser) error {
	if skipBody(body) {
		return nil
	}
	return body.Close()
}

func (c *APIClient) logRequest(req *http.Request) {
	if c.cfg == nil || !c.cfg.Debug {
		return
	}
	dump, err := dumpRedactedRequest(req)
	if err != nil {
		log.Printf("failed to dump request for debug logging: %v", err)
		return
	}
	log.Printf("\n%s\n", string(dump))
}

func (c *APIClient) logResponse(resp *http.Response) error {
	if c.cfg == nil || !c.cfg.Debug || resp == nil || resp.Body == nil {
		return nil
	}
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	resp.Body = io.NopCloser(bytes.NewReader(body))
	if err != nil {
		log.Printf("failed to dump response for debug logging: %v", err)
		return err
	}
	dumpResp := *resp
	dumpResp.Header = resp.Header.Clone()
	dumpResp.Body = io.NopCloser(bytes.NewReader(body))
	dump, err := httputil.DumpResponse(&dumpResp, true)
	if err != nil {
		log.Printf("failed to dump response for debug logging: %v", err)
		return err
	}
	log.Printf("\n%s\n", string(redactSensitiveData(dump)))
	return nil
}

func ensureReplayable(req *http.Request, ctx context.Context) error {
	if skipBody(req.Body) {
		return nil
	}
	if req.GetBody != nil {
		return nil
	}
	if ctx == nil {
		ctx = req.Context()
	}
	data, err := readAllWithContext(ctx, req.Body)
	if err != nil {
		return err
	}
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(data)), nil
	}
	req.ContentLength = int64(len(data))
	req.Body = io.NopCloser(bytes.NewReader(data))
	return nil
}

func readAllWithContext(ctx context.Context, body io.ReadCloser) ([]byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		_ = closeReaderResult(body)
		return nil, err
	}
	type result struct {
		data []byte
		err  error
	}
	done := make(chan result, 1)
	go func() {
		data, err := io.ReadAll(body)
		done <- result{data, err}
	}()
	select {
	case <-ctx.Done():
		closeErr := closeReaderResult(body)
		<-done
		if closeErr != nil {
			return nil, errors.Join(ctx.Err(), closeErr)
		}
		return nil, ctx.Err()
	case res := <-done:
		closeErr := closeReaderResult(body)
		if res.err != nil {
			return res.data, res.err
		}
		return res.data, closeErr
	}
}

func cloneAttempt(req *http.Request) (*http.Request, error) {
	// Clone copies the header map. Hooks must not mutate the request the
	// retry layer reuses across attempts.
	clone := req.Clone(req.Context())
	if req.GetBody != nil {
		body, err := req.GetBody()
		if err != nil {
			if !skipBody(req.Body) {
				closeReader(req.Body)
				req.Body = http.NoBody
			}
			return nil, err
		}
		// CallAPI nils Body and closes the logical body. Direct HTTPClient.Do
		// does not, so close the body this attempt replaced, including when
		// GetBody fails. Identity, not ==, so a value-type wrapper that holds
		// a slice, map, or function does not panic.
		if !skipBody(req.Body) && !sameReadCloser(req.Body, body) {
			closeReader(req.Body)
			req.Body = http.NoBody
		}
		clone.Body = body
		clone.GetBody = req.GetBody
		return clone, nil
	}
	// No GetBody. The body on this request is the one for this attempt.
	// retryablehttp rewinds a one-shot body before calling the transport.
	// Clone copied Trailer. Chunked trailers are filled while that shared
	// body is read, so the transport must see the live map, not the empty copy.
	clone.Body = req.Body
	clone.Trailer = req.Trailer
	return clone, nil
}

func closeUnsentBody(req *http.Request) {
	if req == nil {
		return
	}
	closeReader(req.Body)
	req.Body = http.NoBody
}

func closeReader(body io.ReadCloser) {
	_ = closeReaderResult(body)
}
