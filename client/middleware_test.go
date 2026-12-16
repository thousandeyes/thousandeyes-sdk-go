package client

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type orderHook struct {
	name  string
	order *[]string
	mu    *sync.Mutex
}

func (h orderHook) Request(*http.Request) error {
	h.mu.Lock()
	*h.order = append(*h.order, h.name+" request")
	h.mu.Unlock()
	return nil
}

func (h orderHook) Response(_ *http.Request, resp *http.Response, err error) (*http.Response, error) {
	h.mu.Lock()
	*h.order = append(*h.order, h.name+" response")
	h.mu.Unlock()
	return resp, err
}

func TestMiddlewareOrderAndSingleAttempt(t *testing.T) {
	var mu sync.Mutex
	var order []string
	var hits int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)

	cfg := NewConfiguration().WithServerUrl(server.URL)
	cfg.HTTPClient = server.Client()
	for _, name := range []string{"A", "B", "C"} {
		cfg.WithMiddleware(orderHook{name: name, order: &order, mu: &mu})
	}
	api := NewAPIClient(cfg)
	req, err := api.PrepareRequest(server.URL+"/once", http.MethodGet, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if hits != 1 {
		t.Fatalf("server hits = %d, want 1", hits)
	}
	want := []string{"A request", "B request", "C request", "C response", "B response", "A response"}
	if strings.Join(order, ",") != strings.Join(want, ",") {
		t.Fatalf("order = %v, want %v", order, want)
	}
}

func TestRedirectInvokesMiddlewareOnceAndStripsAuthorization(t *testing.T) {
	var middlewareCalls atomic.Int32
	var targetAuth string
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		targetAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(target.Close)
	targetURL, err := url.Parse(target.URL)
	if err != nil {
		t.Fatal(err)
	}
	// 127.0.0.1 and localhost are different hosts, so Go strips Authorization.
	// Different ports of the same host are treated as the same site.
	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://localhost:"+targetURL.Port()+"/landed", http.StatusFound)
	}))
	t.Cleanup(source.Close)

	cfg := NewConfiguration().WithAuthToken("redirect-secret")
	cfg.HTTPClient = &http.Client{}
	cfg.WithMiddleware(MiddlewareFuncs{
		RequestFunc: func(*http.Request) error {
			middlewareCalls.Add(1)
			return nil
		},
	})
	api := NewAPIClient(cfg)
	req, err := api.PrepareRequest(source.URL+"/start", http.MethodGet, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if got := middlewareCalls.Load(); got != 1 {
		t.Fatalf("middleware calls = %d, want 1", got)
	}
	if targetAuth != "" {
		t.Fatalf("untrusted redirect received Authorization %q", targetAuth)
	}
	if strings.Contains(targetAuth, "redirect-secret") {
		t.Fatal("bearer token leaked to redirect target")
	}
}

func TestRetryInvokesMiddlewareOnFreshRequest(t *testing.T) {
	var hits int
	var headerCounts []int
	var bodies []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		headerCounts = append(headerCounts, len(r.Header.Values("X-Attempt")))
		body, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(body))
		if hits == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)

	cfg := NewConfiguration()
	cfg.HTTPClient = server.Client()
	cfg.WithMiddleware(MiddlewareFuncs{
		RequestFunc: func(r *http.Request) error {
			r.Header.Add("X-Attempt", "once")
			return nil
		},
	})
	api := NewAPIClient(cfg)
	req, err := api.PrepareRequest(server.URL+"/retry", http.MethodPost, "same-body", map[string]string{"Content-Type": "text/plain"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if hits != 2 {
		t.Fatalf("attempts = %d, want 2", hits)
	}
	if headerCounts[0] != 1 || headerCounts[1] != 1 {
		t.Fatalf("X-Attempt counts = %v, want [1 1]", headerCounts)
	}
	if bodies[0] != "same-body" || bodies[1] != "same-body" {
		t.Fatalf("bodies = %q, want same-body twice", bodies)
	}
}

// tripCounter records RoundTrip calls without replacing the caller's transport.
type tripCounter struct {
	base  http.RoundTripper
	trips atomic.Int32
}

func (c *tripCounter) RoundTrip(r *http.Request) (*http.Response, error) {
	c.trips.Add(1)
	return c.base.RoundTrip(r)
}

func TestCallOptionsRetryTransportAndMiddlewareStayIsolated(t *testing.T) {
	const callToken = "combined-call-token"
	var hits atomic.Int32
	var mu sync.Mutex
	var attemptHeaders []int
	var auths []string
	var requestIDs []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		mu.Lock()
		attemptHeaders = append(attemptHeaders, len(r.Header.Values("X-Attempt")))
		auths = append(auths, r.Header.Get("Authorization"))
		requestIDs = append(requestIDs, r.Header.Get("X-Request-ID"))
		mu.Unlock()
		if n == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = io.WriteString(w, `{"title":"slow down"}`)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	t.Cleanup(server.Close)

	base := server.Client()
	baseTransport := base.Transport
	if baseTransport == nil {
		baseTransport = http.DefaultTransport
	}
	counter := &tripCounter{base: baseTransport}
	base.Transport = counter
	cfg := NewConfiguration().WithAuthToken("configured-token").WithRetry(*fastRetry(1))
	cfg.HTTPClient = base
	var middlewareCalls atomic.Int32
	cfg.WithMiddleware(MiddlewareFuncs{
		RequestFunc: func(r *http.Request) error {
			middlewareCalls.Add(1)
			if _, ok := r.Context().Deadline(); !ok {
				t.Error("middleware ran without the per-call deadline")
			}
			if !strings.Contains(r.Header.Get("User-Agent"), "ThousandEyes") {
				t.Errorf("User-Agent = %q", r.Header.Get("User-Agent"))
			}
			r.Header.Add("X-Attempt", "once")
			return nil
		},
		ResponseFunc: func(_ *http.Request, resp *http.Response, err error) (*http.Response, error) {
			if resp != nil {
				if _, peekErr := PeekResponseBody(resp, DefaultPeekLimit); peekErr != nil {
					return resp, peekErr
				}
			}
			return resp, err
		},
	})
	api := NewAPIClient(cfg)
	if _, ok := base.Transport.(*tripCounter); !ok {
		t.Fatal("caller transport was replaced")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := api.PrepareRequest(server.URL+"/roles", http.MethodGet, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	req, err = ApplyCallOptions(req, CallOptions{}.
		WithContext(ctx).
		WithHeader("X-Request-ID", "combined-req").
		WithHeader("x-request-id", "combined-req").
		WithBearerToken(callToken),
		OperationMedia{Accepts: []string{"application/json"}},
	)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if err != nil {
		t.Fatal(err)
	}
	body, readErr := io.ReadAll(resp.Body)
	resp.Body.Close()
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(body) != `{"ok":true}` {
		t.Fatalf("body = %s", body)
	}
	if hits.Load() != 2 || counter.trips.Load() != 2 || middlewareCalls.Load() != 2 {
		t.Fatalf("hits %d, trips %d, middleware %d; want 2 each", hits.Load(), counter.trips.Load(), middlewareCalls.Load())
	}
	if cfg.AuthToken != "configured-token" {
		t.Fatal("configuration token changed")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(attemptHeaders) != 2 || attemptHeaders[0] != 1 || attemptHeaders[1] != 1 {
		t.Fatalf("X-Attempt counts = %v, want [1 1]", attemptHeaders)
	}
	for i := range auths {
		if auths[i] != "Bearer "+callToken {
			t.Fatalf("attempt %d Authorization = %q", i, auths[i])
		}
		if requestIDs[i] != "combined-req" {
			t.Fatalf("attempt %d X-Request-ID = %q", i, requestIDs[i])
		}
	}
}

func TestReplacingHTTPClientSkipsSDKRetry(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"title":"slow down"}`))
	}))
	t.Cleanup(server.Close)

	cfg := NewConfiguration()
	cfg.HTTPClient = server.Client()
	api := NewAPIClient(cfg)
	api.GetConfig().HTTPClient = server.Client()

	req, err := api.PrepareRequest(server.URL+"/limited", http.MethodGet, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	resp, err := api.CallAPI(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if hits.Load() != 1 {
		t.Fatalf("attempts = %d, want 1", hits.Load())
	}
	if time.Since(start) > time.Second {
		t.Fatalf("call took %s, want no retry wait", time.Since(start))
	}
}

func TestReplacedClientPreservesURLError(t *testing.T) {
	dialErr := errors.New("connection reset by peer")
	var trips atomic.Int32
	var hookSaw *url.Error
	var hookCalls atomic.Int32
	api := NewAPIClient(NewConfiguration())
	api.Use(MiddlewareFuncs{
		RequestFunc: func(*http.Request) error {
			hookCalls.Add(1)
			return nil
		},
		ResponseFunc: func(_ *http.Request, resp *http.Response, err error) (*http.Response, error) {
			errors.As(err, &hookSaw)
			return resp, err
		},
	})
	api.GetConfig().HTTPClient = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		trips.Add(1)
		return nil, dialErr
	})}
	req, err := http.NewRequest(http.MethodGet, "http://example.invalid/down", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if resp != nil {
		t.Fatal("transport failure returns no response")
	}
	var urlErr *url.Error
	if !errors.As(err, &urlErr) {
		t.Fatalf("error = %T %v, want *url.Error", err, err)
	}
	if !errors.Is(err, dialErr) || urlErr.Op != "Get" {
		t.Fatalf("error = %#v, want the client's Do error", urlErr)
	}
	if hookSaw == nil || !errors.Is(hookSaw, dialErr) {
		t.Fatalf("response hook error = %v, want the same *url.Error", hookSaw)
	}
	if trips.Load() != 1 || hookCalls.Load() != 1 {
		t.Fatalf("trips = %d, request hooks = %d, want 1 and 1", trips.Load(), hookCalls.Load())
	}
}

func TestReplacedClientPreservesCheckRedirectError(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path != "/start" {
			t.Errorf("path = %s, want only /start", r.URL.Path)
		}
		http.Redirect(w, r, "/landed", http.StatusFound)
	}))
	t.Cleanup(server.Close)
	stopRedirect := errors.New("redirect refused")
	api := NewAPIClient(NewConfiguration())
	api.GetConfig().HTTPClient = &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return stopRedirect },
	}
	req, err := http.NewRequest(http.MethodGet, server.URL+"/start", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if resp == nil {
		t.Fatal("CheckRedirect failure returns the redirect response")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("status = %d, want 302", resp.StatusCode)
	}
	var urlErr *url.Error
	if !errors.As(err, &urlErr) || !errors.Is(err, stopRedirect) {
		t.Fatalf("error = %T %v, want *url.Error wrapping the redirect error", err, err)
	}
	if hits.Load() != 1 {
		t.Fatalf("requests = %d, want 1", hits.Load())
	}
}

func TestReplacedClientPreservesClientTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	t.Cleanup(server.Close)
	api := NewAPIClient(NewConfiguration())
	api.GetConfig().HTTPClient = &http.Client{Timeout: 50 * time.Millisecond}
	req, err := http.NewRequest(http.MethodGet, server.URL+"/slow", nil)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	resp, err := api.CallAPI(req)
	if time.Since(start) > time.Second {
		t.Fatalf("call took %s, want the replaced client's timeout", time.Since(start))
	}
	if resp != nil {
		resp.Body.Close()
		t.Fatal("timeout returns no response")
	}
	var urlErr *url.Error
	if !errors.As(err, &urlErr) || !urlErr.Timeout() {
		t.Fatalf("error = %v, want a timeout *url.Error", err)
	}
}

type failAfterRead struct {
	data []byte
	err  error
}

func (f *failAfterRead) Read(p []byte) (int, error) {
	if len(f.data) == 0 {
		return 0, f.err
	}
	n := copy(p, f.data)
	f.data = f.data[n:]
	if len(f.data) == 0 {
		return n, f.err
	}
	return n, nil
}

func (f *failAfterRead) Close() error {
	return nil
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestClientsDoNotStackMiddlewareOrRetries(t *testing.T) {
	var mu sync.Mutex
	var hits int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits++
		attempt := hits
		mu.Unlock()
		if attempt%2 == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)

	httpClient := server.Client()
	baseTransport := httpClient.Transport
	cfg := NewConfiguration()
	cfg.HTTPClient = httpClient
	var calls atomic.Int32
	cfg.WithMiddleware(MiddlewareFuncs{RequestFunc: func(*http.Request) error {
		calls.Add(1)
		return nil
	}})
	first := NewAPIClient(cfg)
	second := NewAPIClient(cfg)
	if httpClient.Transport != baseTransport {
		t.Fatal("NewAPIClient changed the caller transport")
	}
	for _, api := range []*APIClient{first, second} {
		mu.Lock()
		before := hits
		mu.Unlock()
		req, err := api.PrepareRequest(server.URL+"/stack", http.MethodGet, nil, nil, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := api.CallAPI(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		mu.Lock()
		got := hits - before
		mu.Unlock()
		if got != 2 {
			t.Fatalf("attempts for one client = %d, want 2", got)
		}
	}
	if got := calls.Load(); got != 4 {
		t.Fatalf("middleware calls = %d, want 4", got)
	}
}

type closeCounter struct {
	closed atomic.Int32
	body   string
}

func (c *closeCounter) Read(p []byte) (int, error) {
	if c.body == "" {
		return 0, io.EOF
	}
	n := copy(p, c.body)
	c.body = c.body[n:]
	return n, nil
}

func (c *closeCounter) Close() error {
	c.closed.Add(1)
	return nil
}

type countingCloser struct {
	io.ReadCloser
	closed atomic.Int32
}

func (c *countingCloser) Close() error {
	c.closed.Add(1)
	if c.ReadCloser == nil {
		return nil
	}
	return c.ReadCloser.Close()
}

func TestRequestHookErrorSkipsTransportAndPreservesError(t *testing.T) {
	requestErr := errors.New("stop before send")
	unwindErr := errors.New("unwind failed")
	var transportHits atomic.Int32
	var third atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		transportHits.Add(1)
	}))
	t.Cleanup(server.Close)

	logicalBody := &closeCounter{body: "unsent"}
	attemptBody := &closeCounter{body: "unsent"}
	cfg := NewConfiguration()
	cfg.HTTPClient = server.Client()
	cfg.WithMiddleware(MiddlewareFuncs{
		ResponseFunc: func(_ *http.Request, resp *http.Response, err error) (*http.Response, error) {
			return resp, unwindErr
		},
	})
	cfg.WithMiddleware(MiddlewareFuncs{
		RequestFunc: func(*http.Request) error { return requestErr },
	})
	cfg.WithMiddleware(MiddlewareFuncs{
		RequestFunc: func(*http.Request) error {
			third.Store(true)
			return nil
		},
	})
	api := NewAPIClient(cfg)
	req, err := http.NewRequest(http.MethodPost, server.URL+"/nope", logicalBody)
	if err != nil {
		t.Fatal(err)
	}
	req.GetBody = func() (io.ReadCloser, error) {
		return attemptBody, nil
	}
	resp, err := api.CallAPI(req)
	if resp != nil {
		t.Fatal("expected no response")
	}
	if !errors.Is(err, requestErr) {
		t.Fatalf("error = %v, want request hook error", err)
	}
	if !strings.Contains(err.Error(), unwindErr.Error()) {
		t.Fatalf("error = %v, want unwind error preserved", err)
	}
	if transportHits.Load() != 0 {
		t.Fatal("transport ran after request hook failure")
	}
	if third.Load() {
		t.Fatal("later request hook ran")
	}
	if got := attemptBody.closed.Load(); got != 1 {
		t.Fatalf("attempt body close count = %d, want 1", got)
	}
	if got := logicalBody.closed.Load(); got != 1 {
		t.Fatalf("logical body close count = %d, want 1", got)
	}
}

func TestResponseHookErrorStillRunsRemainingHooks(t *testing.T) {
	hookErr := errors.New("from C")
	var mu sync.Mutex
	var order []string
	var seenByB, seenByA error
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)
	cfg := NewConfiguration()
	cfg.HTTPClient = server.Client()
	record := func(name string, got *error, fail bool) MiddlewareFuncs {
		return MiddlewareFuncs{
			RequestFunc: func(*http.Request) error {
				mu.Lock()
				order = append(order, name+" request")
				mu.Unlock()
				return nil
			},
			ResponseFunc: func(_ *http.Request, resp *http.Response, err error) (*http.Response, error) {
				mu.Lock()
				order = append(order, name+" response")
				mu.Unlock()
				if got != nil {
					*got = err
				}
				if fail {
					return resp, hookErr
				}
				return resp, err
			},
		}
	}
	cfg.WithMiddleware(record("A", &seenByA, false))
	cfg.WithMiddleware(record("B", &seenByB, false))
	cfg.WithMiddleware(record("C", nil, true))
	api := NewAPIClient(cfg)
	req, err := api.PrepareRequest(server.URL+"/hook", http.MethodGet, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if resp != nil {
		t.Fatal("SDK client returns no response when the hook chain leaves a new error")
	}
	if !errors.Is(err, hookErr) {
		t.Fatalf("error = %v, want C's error", err)
	}
	if seenByB != hookErr || seenByA != hookErr {
		t.Fatalf("B saw %v, A saw %v, want both to see C's error", seenByB, seenByA)
	}
	want := []string{"A request", "B request", "C request", "C response", "B response", "A response"}
	mu.Lock()
	got := append([]string(nil), order...)
	mu.Unlock()
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("order = %v, want %v", got, want)
	}
	if hits.Load() != 1 {
		t.Fatalf("attempts = %d, want 1", hits.Load())
	}
}

func TestResponseHookFailureStopsRetryWhenLaterHookReturnsNil(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits.Add(1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	hookErr := errors.New("from C")
	cfg := NewConfiguration()
	cfg.HTTPClient = server.Client()
	cfg.Retry = fastRetry(1)
	cfg.WithMiddleware(MiddlewareFuncs{
		ResponseFunc: func(_ *http.Request, resp *http.Response, err error) (*http.Response, error) {
			if hits.Load() >= 1 && err != hookErr {
				t.Errorf("first-registered hook saw %v, want C's error", err)
			}
			return resp, nil
		},
	})
	cfg.WithMiddleware(MiddlewareFuncs{
		ResponseFunc: func(_ *http.Request, resp *http.Response, err error) (*http.Response, error) {
			return resp, hookErr
		},
	})
	api := NewAPIClient(cfg)
	req, err := api.PrepareRequest(server.URL+"/replace", http.MethodGet, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if resp != nil {
		t.Fatal("SDK client returns no response when a hook introduced an error")
	}
	if !errors.Is(err, hookErr) {
		t.Fatalf("error = %v, want the earlier hook error", err)
	}
	if hits.Load() != 1 {
		t.Fatalf("attempts = %d, want 1", hits.Load())
	}
}

func TestFirstResponseHookErrorIsPreservedWhenLaterHookReturnsAnother(t *testing.T) {
	errA := errors.New("from nearer hook")
	errB := errors.New("from outer hook")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	cfg := NewConfiguration()
	cfg.HTTPClient = server.Client()
	cfg.Retry = fastRetry(1)
	cfg.WithMiddleware(MiddlewareFuncs{
		ResponseFunc: func(_ *http.Request, resp *http.Response, err error) (*http.Response, error) {
			return resp, errB
		},
	})
	cfg.WithMiddleware(MiddlewareFuncs{
		ResponseFunc: func(_ *http.Request, resp *http.Response, err error) (*http.Response, error) {
			return resp, errA
		},
	})
	api := NewAPIClient(cfg)
	req, err := api.PrepareRequest(server.URL+"/sticky", http.MethodGet, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if resp != nil {
		t.Fatal("SDK client returns no response when a hook introduced an error")
	}
	if !errors.Is(err, errA) {
		t.Fatalf("error = %v, want the first introduced error", err)
	}
	if !errors.Is(err, errB) {
		t.Fatalf("error = %v, want the later hook error joined", err)
	}
}

func TestRequestHookReplacementClosesPreviousBody(t *testing.T) {
	var attemptBody *closeCounter
	replacement := &closeCounter{body: "replacement"}
	cfg := NewConfiguration()
	cfg.Retry = &RetryConfig{Disabled: true}
	cfg.HTTPClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		_, _ = io.ReadAll(r.Body)
		return &http.Response{StatusCode: http.StatusNoContent, Body: http.NoBody, Header: make(http.Header)}, nil
	})}
	api := NewAPIClient(cfg)
	api.Use(MiddlewareFuncs{
		RequestFunc: func(r *http.Request) error {
			r.Body = replacement
			return nil
		},
	})
	req, err := http.NewRequest(http.MethodPost, "https://example.test/replace-body", strings.NewReader("unused"))
	if err != nil {
		t.Fatal(err)
	}
	req.GetBody = func() (io.ReadCloser, error) {
		attemptBody = &closeCounter{body: "attempt"}
		return attemptBody, nil
	}
	resp, err := api.CallAPI(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if attemptBody == nil {
		t.Fatal("GetBody was not used")
	}
	if got := attemptBody.closed.Load(); got != 1 {
		t.Fatalf("replaced attempt body close count = %d, want 1", got)
	}
}

func TestResponseHooksRunInReverseOnAPIAndTransportErrors(t *testing.T) {
	t.Run("api error", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		t.Cleanup(server.Close)
		order := runOrderedHooks(t, server.Client(), server.URL+"/api-error", func(resp *http.Response, err error) {
			if err != nil || resp == nil || resp.StatusCode != http.StatusInternalServerError {
				t.Fatalf("hook saw %v, %v, want 500 and no error", resp, err)
			}
		})
		assertHookOrder(t, order)
	})
	t.Run("transport error", func(t *testing.T) {
		dialErr := errors.New("connection reset by peer")
		client := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return nil, dialErr
		})}
		order := runOrderedHooks(t, client, "http://example.invalid/down", func(resp *http.Response, err error) {
			if resp != nil || !errors.Is(err, dialErr) {
				t.Fatalf("hook saw %v, %v, want the transport error", resp, err)
			}
		})
		assertHookOrder(t, order)
	})
}

func runOrderedHooks(t *testing.T, httpClient *http.Client, rawURL string, check func(*http.Response, error)) []string {
	t.Helper()
	var mu sync.Mutex
	var order []string
	cfg := NewConfiguration()
	cfg.Retry = &RetryConfig{Disabled: true}
	cfg.HTTPClient = httpClient
	for _, name := range []string{"A", "B", "C"} {
		hookName := name
		cfg.WithMiddleware(MiddlewareFuncs{
			RequestFunc: func(*http.Request) error {
				mu.Lock()
				order = append(order, hookName+" request")
				mu.Unlock()
				return nil
			},
			ResponseFunc: func(_ *http.Request, resp *http.Response, err error) (*http.Response, error) {
				mu.Lock()
				order = append(order, hookName+" response")
				mu.Unlock()
				check(resp, err)
				return resp, err
			},
		})
	}
	api := NewAPIClient(cfg)
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if resp != nil {
		resp.Body.Close()
	}
	if !strings.Contains(rawURL, "example.invalid") && err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	return append([]string(nil), order...)
}

func assertHookOrder(t *testing.T, order []string) {
	t.Helper()
	want := []string{"A request", "B request", "C request", "C response", "B response", "A response"}
	if strings.Join(order, ",") != strings.Join(want, ",") {
		t.Fatalf("order = %v, want %v", order, want)
	}
}

func TestResponseHookErrorDoesNotRetry(t *testing.T) {
	hookErr := errors.New("response hook failed")
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)
	cfg := NewConfiguration()
	cfg.HTTPClient = server.Client()
	cfg.WithMiddleware(MiddlewareFuncs{
		ResponseFunc: func(_ *http.Request, resp *http.Response, err error) (*http.Response, error) {
			return resp, hookErr
		},
	})
	api := NewAPIClient(cfg)
	req, err := api.PrepareRequest(server.URL+"/hook", http.MethodGet, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	var logged bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(previous) })

	resp, err := api.CallAPI(req)
	if resp != nil {
		t.Fatal("SDK client returns no response when a response hook returns a new error")
	}
	if !errors.Is(err, hookErr) {
		t.Fatalf("error = %v, want hook error", err)
	}
	var urlErr *url.Error
	if !errors.As(err, &urlErr) {
		t.Fatalf("error = %T, want *url.Error wrapping the retry result", err)
	}
	if !strings.Contains(err.Error(), "giving up after 1 attempt") {
		t.Fatalf("error = %v, want the retry layer to stop after one attempt", err)
	}
	if strings.Contains(logged.String(), "ignoring response") {
		t.Fatalf("dropped hook response was logged: %s", logged.String())
	}
	if got := hits.Load(); got != 1 {
		t.Fatalf("attempts = %d, want 1", got)
	}
}

func TestUnchangedTransportErrorClosesDroppedResponseBody(t *testing.T) {
	transportErr := errors.New("connection reset")
	dropped := &closeCounter{body: "hook-response"}
	cfg := NewConfiguration()
	cfg.Retry = &RetryConfig{Disabled: true}
	cfg.HTTPClient = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, transportErr
	})}
	cfg.WithMiddleware(MiddlewareFuncs{
		ResponseFunc: func(_ *http.Request, _ *http.Response, err error) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       dropped,
			}, err
		},
	})
	api := NewAPIClient(cfg)
	req, err := http.NewRequest(http.MethodGet, "https://example.test/drop", nil)
	if err != nil {
		t.Fatal(err)
	}
	var logged bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(previous) })
	resp, err := api.CallAPI(req)
	if resp != nil {
		t.Fatal("SDK client returns no response when RoundTrip also returns an error")
	}
	if !errors.Is(err, transportErr) {
		t.Fatalf("error = %v, want the original transport error", err)
	}
	var halt *middlewareHalt
	if errors.As(err, &halt) {
		t.Fatal("unchanged transport error must not become middlewareHalt")
	}
	if strings.Contains(logged.String(), "ignoring response") {
		t.Fatalf("dropped hook response was logged: %s", logged.String())
	}
	if got := dropped.closed.Load(); got != 1 {
		t.Fatalf("dropped body close count = %d, want 1", got)
	}
}

func TestResponseHookErrorWithRetriesDisabled(t *testing.T) {
	hookErr := errors.New("response hook failed")
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)
	cfg := NewConfiguration()
	cfg.Retry = &RetryConfig{Disabled: true}
	cfg.HTTPClient = server.Client()
	cfg.WithMiddleware(MiddlewareFuncs{
		ResponseFunc: func(_ *http.Request, resp *http.Response, err error) (*http.Response, error) {
			return resp, hookErr
		},
	})
	api := NewAPIClient(cfg)
	req, err := api.PrepareRequest(server.URL+"/hook", http.MethodGet, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	var logged bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(previous) })

	resp, err := api.CallAPI(req)
	if resp != nil {
		t.Fatal("disabled SDK client returns no response when a response hook returns a new error")
	}
	if !errors.Is(err, hookErr) {
		t.Fatalf("error = %v, want hook error", err)
	}
	var urlErr *url.Error
	var halt *middlewareHalt
	if !errors.As(err, &urlErr) || !errors.As(err, &halt) {
		t.Fatalf("error = %T %v, want *url.Error wrapping the hook error", err, err)
	}
	if strings.Contains(err.Error(), "giving up") {
		t.Fatalf("error = %v, want no retry wrapper when retries are disabled", err)
	}
	if strings.Contains(logged.String(), "ignoring response") {
		t.Fatalf("dropped hook response was logged: %s", logged.String())
	}
	if got := hits.Load(); got != 1 {
		t.Fatalf("attempts = %d, want 1", got)
	}
}

func TestResponseHookErrorOnReplacedClientReturnsResponse(t *testing.T) {
	hookErr := errors.New("response hook failed")
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = io.WriteString(w, "kept")
	}))
	t.Cleanup(server.Close)
	api := NewAPIClient(NewConfiguration())
	api.Use(MiddlewareFuncs{
		ResponseFunc: func(_ *http.Request, resp *http.Response, err error) (*http.Response, error) {
			return resp, hookErr
		},
	})
	api.GetConfig().HTTPClient = server.Client()
	req, err := http.NewRequest(http.MethodGet, server.URL+"/hook", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if resp == nil {
		t.Fatal("replaced client returns the response the hook returned")
	}
	defer resp.Body.Close()
	body, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if resp.StatusCode != http.StatusServiceUnavailable || string(body) != "kept" {
		t.Fatalf("response = %d %q", resp.StatusCode, body)
	}
	if !errors.Is(err, hookErr) {
		t.Fatalf("error = %v, want hook error", err)
	}
	var urlErr *url.Error
	var halt *middlewareHalt
	if errors.As(err, &urlErr) || !errors.As(err, &halt) {
		t.Fatalf("error = %T %v, want the hook error without *url.Error", err, err)
	}
	if strings.Contains(err.Error(), "giving up") {
		t.Fatalf("error = %v, want no retry wrapper", err)
	}
	if got := hits.Load(); got != 1 {
		t.Fatalf("attempts = %d, want 1", got)
	}
}

func TestResponseHookCanReplaceResponse(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)
	cfg := NewConfiguration()
	cfg.HTTPClient = server.Client()
	cfg.WithMiddleware(MiddlewareFuncs{
		ResponseFunc: func(req *http.Request, resp *http.Response, err error) (*http.Response, error) {
			if resp != nil && resp.Body != nil {
				resp.Body.Close()
			}
			return &http.Response{
				StatusCode:    http.StatusCreated,
				Status:        "201 Created",
				Header:        make(http.Header),
				Body:          io.NopCloser(strings.NewReader("replaced")),
				ContentLength: int64(len("replaced")),
				Request:       req,
			}, nil
		},
	})
	api := NewAPIClient(cfg)
	req, err := api.PrepareRequest(server.URL+"/replace", http.MethodGet, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if resp.StatusCode != http.StatusCreated || string(body) != "replaced" {
		t.Fatalf("response = %d %q, want the hook's response", resp.StatusCode, body)
	}
	if got := hits.Load(); got != 1 {
		t.Fatalf("attempts = %d, want 1", got)
	}
}

func TestCancellationBeforeAndDuringRetryWait(t *testing.T) {
	var hits atomic.Int32
	started := make(chan struct{})
	var startOnce sync.Once
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		startOnce.Do(func() { close(started) })
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	t.Cleanup(server.Close)
	cfg := NewConfiguration()
	cfg.HTTPClient = server.Client()
	api := NewAPIClient(cfg)

	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	req, err := api.PrepareRequest(server.URL+"/early", http.MethodGet, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	req = req.WithContext(canceled)
	if _, err := api.CallAPI(req); !errors.Is(err, context.Canceled) {
		t.Fatalf("early error = %v, want canceled", err)
	}
	if hits.Load() != 0 {
		t.Fatal("canceled context reached the server")
	}

	ctx, stop := context.WithCancel(context.Background())
	req, err = api.PrepareRequest(server.URL+"/wait", http.MethodGet, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	req = req.WithContext(ctx)
	done := make(chan error, 1)
	go func() {
		_, callErr := api.CallAPI(req)
		done <- callErr
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("retry wait did not start")
	}
	stop()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("wait error = %v, want canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("cancellation during retry wait did not return")
	}
	if hits.Load() != 1 {
		t.Fatalf("attempts = %d, want 1", hits.Load())
	}
}

func TestDeadlineDuringExecution(t *testing.T) {
	started := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
	}))
	t.Cleanup(server.Close)
	cfg := NewConfiguration()
	cfg.HTTPClient = server.Client()
	api := NewAPIClient(cfg)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	req, err := api.PrepareRequest(server.URL+"/deadline", http.MethodGet, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	req = req.WithContext(ctx)
	_, err = api.CallAPI(req)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want deadline", err)
	}
	select {
	case <-started:
	default:
		t.Fatal("request never reached the server")
	}
}

func TestDebugLogRedactsBearerToken(t *testing.T) {
	const token = "debug-bearer-secret"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	t.Cleanup(server.Close)
	var buf bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(previous) })

	cfg := NewConfiguration().WithAuthToken(token)
	cfg.Debug = true
	cfg.HTTPClient = server.Client()
	api := NewAPIClient(cfg)
	req, err := api.PrepareRequest(server.URL+"/debug", http.MethodGet, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	logged := buf.String()
	if strings.Contains(logged, token) {
		t.Fatalf("debug log contains bearer token:\n%s", logged)
	}
	if !strings.Contains(logged, "Authorization: [REDACTED]") {
		t.Fatalf("debug log missing redacted authorization:\n%s", logged)
	}
}

func TestDebugLogReturnsBodyReadError(t *testing.T) {
	readErr := errors.New("debug body read failed")
	var buf bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(previous) })

	cfg := NewConfiguration()
	cfg.Debug = true
	cfg.Retry = &RetryConfig{Disabled: true}
	cfg.HTTPClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       &failAfterRead{data: []byte(`{"ok":true}`), err: readErr},
			Request:    r,
		}, nil
	})}
	api := NewAPIClient(cfg)
	req, err := http.NewRequest(http.MethodGet, "https://example.test/debug", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if !errors.Is(err, readErr) {
		t.Fatalf("error = %v, want the body read error", err)
	}
	if resp == nil {
		t.Fatal("response = nil")
	}
	resp.Body.Close()
	if !strings.Contains(buf.String(), "failed to dump response for debug logging") {
		t.Fatalf("debug log missing read failure:\n%s", buf.String())
	}
}

func TestNewRetryAPIClientReplaysOneShotBody(t *testing.T) {
	var bodies []string
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(body))
		n := hits.Add(1)
		if n == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	httpClient := NewRetryAPIClient(server.Client())
	req, err := http.NewRequest(http.MethodPost, server.URL+"/once", io.NopCloser(strings.NewReader("once-body")))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if hits.Load() != 2 {
		t.Fatalf("attempts = %d, want 2", hits.Load())
	}
	if len(bodies) != 2 || bodies[0] != "once-body" || bodies[1] != "once-body" {
		t.Fatalf("bodies = %#v", bodies)
	}
}

type unhashableError struct {
	extra []byte
	msg   string
}

func (e unhashableError) Error() string {
	return e.msg
}

func TestUnhashableWrapperDoesNotPanic(t *testing.T) {
	original := &closeCounter{body: "unhashable"}
	resp := callWithResponseBody(t, original, func(req *http.Request, resp *http.Response, _ error) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       unhashableWrap{extra: []byte("meta"), inner: resp.Body},
			Request:    req,
		}, nil
	})
	body := readAndClose(t, resp)
	if body != "unhashable" {
		t.Fatalf("body = %q", body)
	}
}

func TestUnhashableResponseHookErrorDoesNotPanic(t *testing.T) {
	hookErr := unhashableError{extra: []byte("meta"), msg: "from inner"}
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)
	cfg := NewConfiguration()
	cfg.Retry = &RetryConfig{Disabled: true}
	cfg.HTTPClient = server.Client()
	cfg.WithMiddleware(MiddlewareFuncs{
		ResponseFunc: func(_ *http.Request, resp *http.Response, err error) (*http.Response, error) {
			return resp, err
		},
	})
	cfg.WithMiddleware(MiddlewareFuncs{
		ResponseFunc: func(_ *http.Request, resp *http.Response, _ error) (*http.Response, error) {
			return resp, hookErr
		},
	})
	api := NewAPIClient(cfg)
	req, err := api.PrepareRequest(server.URL+"/hook", http.MethodGet, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = api.CallAPI(req)
	if err == nil || !strings.Contains(err.Error(), hookErr.Error()) {
		t.Fatalf("error = %v, want %q", err, hookErr)
	}
	if hits.Load() != 1 {
		t.Fatalf("attempts = %d, want 1", hits.Load())
	}
}

func TestUnhashableRequestHookErrorDoesNotPanicOnUnwind(t *testing.T) {
	reqErr := unhashableError{extra: []byte("meta"), msg: "stop before send"}
	var transportHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		transportHits.Add(1)
	}))
	t.Cleanup(server.Close)
	cfg := NewConfiguration()
	cfg.HTTPClient = server.Client()
	cfg.WithMiddleware(MiddlewareFuncs{
		ResponseFunc: func(_ *http.Request, resp *http.Response, err error) (*http.Response, error) {
			return resp, err
		},
	})
	cfg.WithMiddleware(MiddlewareFuncs{
		RequestFunc: func(*http.Request) error { return reqErr },
	})
	api := NewAPIClient(cfg)
	req, err := api.PrepareRequest(server.URL+"/nope", http.MethodGet, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if resp != nil {
		t.Fatal("expected no response")
	}
	if err == nil || !strings.Contains(err.Error(), reqErr.Error()) {
		t.Fatalf("error = %v, want %q", err, reqErr)
	}
	if transportHits.Load() != 0 {
		t.Fatal("transport ran after request hook failure")
	}
}

func TestUnwindRequestHooksClosesDiscardedResponse(t *testing.T) {
	fallback := &closeCounter{body: "fallback"}
	requestErr := errors.New("stop before send")
	cfg := NewConfiguration()
	cfg.HTTPClient = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		t.Fatal("transport ran after request hook failure")
		return nil, nil
	})}
	cfg.WithMiddleware(MiddlewareFuncs{
		RequestFunc: func(*http.Request) error { return nil },
		ResponseFunc: func(_ *http.Request, _ *http.Response, err error) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       fallback,
			}, err
		},
	})
	cfg.WithMiddleware(MiddlewareFuncs{
		RequestFunc: func(*http.Request) error { return requestErr },
	})
	api := NewAPIClient(cfg)
	req, err := http.NewRequest(http.MethodGet, "https://example.test/nope", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if resp != nil {
		t.Fatal("expected no response")
	}
	if !errors.Is(err, requestErr) {
		t.Fatalf("error = %v, want request hook error", err)
	}
	if got := fallback.closed.Load(); got != 1 {
		t.Fatalf("discarded unwind body close count = %d, want 1", got)
	}
}

func TestCallAPISkipsBufferingWhenHTTPClientReplaced(t *testing.T) {
	started := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	pr, pw := io.Pipe()
	t.Cleanup(func() { _ = pr.Close(); _ = pw.Close() })
	go func() {
		select {
		case <-started:
			_, _ = pw.Write([]byte("streamed"))
			_ = pw.Close()
		case <-time.After(2 * time.Second):
			_ = pw.CloseWithError(errors.New("handler never started"))
		}
	}()
	api := NewAPIClient(NewConfiguration())
	api.GetConfig().HTTPClient = server.Client()
	req, err := http.NewRequest(http.MethodPost, server.URL+"/pipe", pr)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if err != nil {
		t.Fatalf("CallAPI() = %v, want streamed body through replaced client", err)
	}
	resp.Body.Close()
}

func TestOneShotChunkedRequestForwardsTrailers(t *testing.T) {
	var got http.Header
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		got = r.Trailer.Clone()
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	pr, pw := io.Pipe()
	t.Cleanup(func() { _ = pr.Close(); _ = pw.Close() })
	req, err := http.NewRequest(http.MethodPost, server.URL+"/trailers", pr)
	if err != nil {
		t.Fatal(err)
	}
	req.Trailer = http.Header{"X-Checksum": nil}
	go func() {
		_, _ = pw.Write([]byte("payload"))
		req.Trailer.Set("X-Checksum", "deadbeef")
		_ = pw.Close()
	}()
	cfg := NewConfiguration()
	cfg.Retry = &RetryConfig{Disabled: true}
	cfg.HTTPClient = server.Client()
	api := NewAPIClient(cfg)
	resp, err := api.CallAPI(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if got.Get("X-Checksum") != "deadbeef" {
		t.Fatalf("trailer X-Checksum = %q, want deadbeef (got %v)", got.Get("X-Checksum"), got)
	}
}

func TestCallAPISkipsBufferingWhenRetriesDisabled(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	pr, pw := io.Pipe()
	t.Cleanup(func() { _ = pr.Close(); _ = pw.Close() })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, server.URL+"/pipe", pr)
	if err != nil {
		t.Fatal(err)
	}
	cfg := NewConfiguration()
	cfg.Retry = &RetryConfig{Disabled: true}
	api := NewAPIClient(cfg)
	start := time.Now()
	_, err = api.CallAPI(req)
	if time.Since(start) > 2*time.Second {
		t.Fatal("canceled pipe read blocked")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}

func TestCallAPIStopsBufferWhenContextCanceled(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	pr, pw := io.Pipe()
	t.Cleanup(func() { _ = pw.Close() })
	ctx, cancel := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, server.URL+"/pipe", pr)
	if err != nil {
		t.Fatal(err)
	}
	api := NewAPIClient(NewConfiguration())
	done := make(chan error, 1)
	go func() {
		_, callErr := api.CallAPI(req)
		done <- callErr
	}()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case err = <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("buffering ignored context cancel")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}

func TestCanceledBufferClosesBodyOnce(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	pr, pw := io.Pipe()
	t.Cleanup(func() { _ = pw.Close() })
	body := &countingCloser{ReadCloser: pr}
	ctx, cancel := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, server.URL+"/pipe", body)
	if err != nil {
		t.Fatal(err)
	}
	api := NewAPIClient(NewConfiguration())
	done := make(chan error, 1)
	go func() {
		_, callErr := api.CallAPI(req)
		done <- callErr
	}()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case err = <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("buffering ignored context cancel")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if got := body.closed.Load(); got != 1 {
		t.Fatalf("buffer body close count = %d, want 1", got)
	}
}

func TestCallAPIBufferHonorsSDKClientTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)

	t.Run("slow body times out", func(t *testing.T) {
		pr, pw := io.Pipe()
		t.Cleanup(func() { _ = pr.Close(); _ = pw.Close() })
		api := NewAPIClient(NewConfiguration())
		api.GetConfig().HTTPClient.Timeout = 50 * time.Millisecond
		req, err := http.NewRequest(http.MethodPost, server.URL+"/slow", pr)
		if err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() {
			_, callErr := api.CallAPI(req)
			done <- callErr
		}()
		select {
		case err = <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("replay buffer ignored SDK client Timeout")
		}
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("error = %v, want context.DeadlineExceeded", err)
		}
	})

	t.Run("fast body succeeds", func(t *testing.T) {
		api := NewAPIClient(NewConfiguration())
		api.GetConfig().HTTPClient.Timeout = 2 * time.Second
		req, err := http.NewRequest(http.MethodPost, server.URL+"/fast", strings.NewReader("ok"))
		if err != nil {
			t.Fatal(err)
		}
		resp, err := api.CallAPI(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
	})
}

func TestCallAPITimeoutCoversBufferAndDo(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		time.Sleep(40 * time.Millisecond)
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)

	pr, pw := io.Pipe()
	t.Cleanup(func() { _ = pr.Close(); _ = pw.Close() })
	go func() {
		time.Sleep(30 * time.Millisecond)
		_, _ = pw.Write([]byte("body"))
		_ = pw.Close()
	}()

	api := NewAPIClient(NewConfiguration())
	api.GetConfig().HTTPClient.Timeout = 50 * time.Millisecond
	req, err := http.NewRequest(http.MethodPost, server.URL+"/buffer-and-do", pr)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		resp, callErr := api.CallAPI(req)
		if resp != nil {
			_ = resp.Body.Close()
		}
		done <- callErr
	}()
	select {
	case err = <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("CallAPI hung; SDK Timeout did not cover buffer and Do together")
	}
	if err == nil {
		t.Fatal("CallAPI succeeded, want timeout covering buffer and Do")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want context.DeadlineExceeded", err)
	}
}

func TestCallAPITimeoutStaysUntilBodyCloses(t *testing.T) {
	headersSent := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		close(headersSent)
		time.Sleep(100 * time.Millisecond)
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	t.Cleanup(server.Close)

	api := NewAPIClient(NewConfiguration())
	api.GetConfig().HTTPClient.Timeout = 2 * time.Second
	req, err := http.NewRequest(http.MethodGet, server.URL+"/slow-body", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if err != nil {
		t.Fatalf("CallAPI() error = %v", err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	select {
	case <-headersSent:
	case <-time.After(2 * time.Second):
		t.Fatal("handler did not flush headers")
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("reading body after CallAPI returned: %v", err)
	}
	if string(body) != `{"ok":true}` {
		t.Fatalf("body = %s, want {\"ok\":true}", body)
	}
}

func TestCallAPIBufferHonorsSuppliedClientTimeout(t *testing.T) {
	pr, pw := io.Pipe()
	t.Cleanup(func() { _ = pr.Close(); _ = pw.Close() })
	cfg := NewConfiguration()
	cfg.HTTPClient = &http.Client{
		Timeout:   50 * time.Millisecond,
		Transport: http.DefaultTransport,
	}
	api := NewAPIClient(cfg)
	if got := api.GetConfig().HTTPClient.Timeout; got != 0 {
		t.Fatalf("SDK wrapper Timeout = %v, want 0 so the supplied Timeout stays per-attempt", got)
	}
	req, err := http.NewRequest(http.MethodPost, "https://example.test/slow", pr)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, callErr := api.CallAPI(req)
		done <- callErr
	}()
	select {
	case err = <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("replay buffer ignored supplied client Timeout")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want context.DeadlineExceeded", err)
	}
}

func TestDirectDoClosesBodyWhenGetBodyFails(t *testing.T) {
	factoryErr := errors.New("getbody failed")
	logical := &closeCounter{body: "original"}
	cfg := NewConfiguration()
	cfg.Retry = &RetryConfig{Disabled: true}
	cfg.HTTPClient = &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		t.Fatal("transport ran after GetBody failure")
		return nil, nil
	})}
	api := NewAPIClient(cfg)
	req, err := http.NewRequest(http.MethodPost, "https://example.test/body", logical)
	if err != nil {
		t.Fatal(err)
	}
	req.GetBody = func() (io.ReadCloser, error) {
		return nil, factoryErr
	}
	_, err = api.GetConfig().HTTPClient.Do(req)
	if !errors.Is(err, factoryErr) {
		t.Fatalf("error = %v, want GetBody factory error", err)
	}
	if got := logical.closed.Load(); got != 1 {
		t.Fatalf("GetBody failure close count = %d, want 1", got)
	}
}

func TestDirectDoUnhashableBodyDoesNotPanic(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, _ := io.ReadAll(r.Body)
		if string(got) != "sent" {
			t.Errorf("body = %q", got)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	original := &closeCounter{body: "original"}
	logical := unhashableWrap{extra: []byte("meta"), inner: original}
	cfg := NewConfiguration()
	cfg.Retry = &RetryConfig{Disabled: true}
	cfg.HTTPClient = server.Client()
	api := NewAPIClient(cfg)
	req, err := http.NewRequest(http.MethodPost, server.URL+"/body", logical)
	if err != nil {
		t.Fatal(err)
	}
	req.GetBody = func() (io.ReadCloser, error) {
		return unhashableWrap{extra: []byte("sent"), inner: io.NopCloser(strings.NewReader("sent"))}, nil
	}
	resp, err := api.GetConfig().HTTPClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if got := original.closed.Load(); got != 1 {
		t.Fatalf("replaced unhashable body close count = %d, want 1", got)
	}
}

func TestDirectDoClosesReplacedBodyWhenRetriesDisabled(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if string(body) != "sent" {
			t.Errorf("body = %q", body)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	logical := &closeCounter{body: "original"}
	cfg := NewConfiguration()
	cfg.Retry = &RetryConfig{Disabled: true}
	cfg.HTTPClient = server.Client()
	api := NewAPIClient(cfg)
	req, err := http.NewRequest(http.MethodPost, server.URL+"/body", logical)
	if err != nil {
		t.Fatal(err)
	}
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader("sent")), nil
	}
	resp, err := api.GetConfig().HTTPClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if got := logical.closed.Load(); got != 1 {
		t.Fatalf("replaced body close count = %d, want 1", got)
	}
}

func TestCallAPIClosesCallerBodyWhenGetBodyIsSet(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if string(body) != "sent" {
			t.Errorf("body = %q", body)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	logical := &closeCounter{body: "original"}
	api := NewAPIClient(NewConfiguration())
	api.GetConfig().HTTPClient = server.Client()
	req, err := http.NewRequest(http.MethodPost, server.URL+"/body", logical)
	if err != nil {
		t.Fatal(err)
	}
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader("sent")), nil
	}
	resp, err := api.CallAPI(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if req.Body != nil {
		t.Fatal("CallAPI left the caller body set")
	}
	if got := logical.closed.Load(); got != 1 {
		t.Fatalf("caller body close count = %d, want 1", got)
	}
}

func TestCustomCheckRetryDoesNotSeeHookFailure(t *testing.T) {
	hookErr := errors.New("stop from response hook")
	var checks atomic.Int32
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)
	retry := fastRetry(3)
	retry.CheckRetry = func(context.Context, *http.Response, error) (bool, error) {
		checks.Add(1)
		return true, nil
	}
	cfg := NewConfiguration()
	cfg.Retry = retry
	cfg.HTTPClient = server.Client()
	cfg.WithMiddleware(MiddlewareFuncs{
		ResponseFunc: func(_ *http.Request, resp *http.Response, err error) (*http.Response, error) {
			return resp, hookErr
		},
	})
	api := NewAPIClient(cfg)
	req, err := api.PrepareRequest(server.URL+"/hook", http.MethodGet, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = api.CallAPI(req)
	if !errors.Is(err, hookErr) {
		t.Fatalf("error = %v", err)
	}
	if hits.Load() != 1 || checks.Load() != 0 {
		t.Fatalf("attempts = %d, custom policy calls = %d, want 1 and 0", hits.Load(), checks.Load())
	}
}

func TestCustomCheckRetryStillDecidesTransportErrors(t *testing.T) {
	var checks atomic.Int32
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		if n == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	retry := fastRetry(2)
	retry.CheckRetry = func(_ context.Context, resp *http.Response, err error) (bool, error) {
		checks.Add(1)
		if err != nil || resp == nil {
			return false, err
		}
		return resp.StatusCode >= 500, nil
	}
	cfg := NewConfiguration()
	cfg.Retry = retry
	cfg.HTTPClient = server.Client()
	cfg.WithMiddleware(MiddlewareFuncs{
		ResponseFunc: func(_ *http.Request, resp *http.Response, err error) (*http.Response, error) {
			return resp, err
		},
	})
	api := NewAPIClient(cfg)
	req, err := api.PrepareRequest(server.URL+"/retry", http.MethodGet, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if hits.Load() != 2 || checks.Load() != 2 {
		t.Fatalf("attempts = %d, policy calls = %d, want 2 and 2", hits.Load(), checks.Load())
	}
}

func TestUseDuringCallsDoesNotRace(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	cfg := NewConfiguration()
	cfg.HTTPClient = server.Client()
	api := NewAPIClient(cfg)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 20; i++ {
			api.Use(MiddlewareFuncs{
				RequestFunc:  func(*http.Request) error { return nil },
				ResponseFunc: func(_ *http.Request, resp *http.Response, err error) (*http.Response, error) { return resp, err },
			})
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 20; i++ {
			req, err := api.PrepareRequest(server.URL+"/race", http.MethodGet, nil, nil, nil, nil)
			if err != nil {
				t.Error(err)
				return
			}
			resp, err := api.CallAPI(req)
			if err != nil {
				t.Error(err)
				return
			}
			resp.Body.Close()
		}
	}()
	wg.Wait()
}

func TestCanceledContextIsObservedAfterTheRequestHook(t *testing.T) {
	var hits atomic.Int32
	release := make(chan struct{})
	started := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		hits.Add(1)
	}))
	t.Cleanup(server.Close)
	cfg := NewConfiguration()
	cfg.HTTPClient = server.Client()
	cfg.WithMiddleware(MiddlewareFuncs{
		RequestFunc: func(r *http.Request) error {
			close(started)
			<-release
			return r.Context().Err()
		},
	})
	api := NewAPIClient(cfg)
	ctx, cancel := context.WithCancel(context.Background())
	req, err := api.PrepareRequest(server.URL+"/hook", http.MethodGet, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	req = req.WithContext(ctx)
	done := make(chan error, 1)
	go func() {
		_, callErr := api.CallAPI(req)
		done <- callErr
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("request hook did not start")
	}
	cancel()
	close(release)
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("error = %v, want canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("call did not return after the hook")
	}
	if hits.Load() != 0 {
		t.Fatal("transport ran after the hook returned a canceled context")
	}
}

func TestConcurrentCallsAreIsolated(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" || r.Header.Get("X-Request-ID") == "" {
			http.Error(w, "missing", http.StatusBadRequest)
			return
		}
		w.Header().Set("X-Echo-ID", r.Header.Get("X-Request-ID"))
		w.Header().Set("X-Echo-Auth", r.Header.Get("Authorization"))
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	cfg := NewConfiguration()
	cfg.HTTPClient = server.Client()
	api := NewAPIClient(cfg)

	var wg sync.WaitGroup
	errCh := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			id := strings.Repeat("id", i+1)
			token := strings.Repeat("tok", i+1)
			req, err := api.PrepareRequest(server.URL+"/concurrent", http.MethodGet, nil, map[string]string{
				"X-Request-ID":  id,
				"Authorization": "Bearer " + token,
			}, nil, nil)
			if err != nil {
				errCh <- err
				return
			}
			resp, err := api.CallAPI(req)
			if err != nil {
				errCh <- err
				return
			}
			defer resp.Body.Close()
			if resp.Header.Get("X-Echo-ID") != id || resp.Header.Get("X-Echo-Auth") != "Bearer "+token {
				errCh <- errors.New("response echoed another call")
			}
		}(i)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Error(err)
	}
}

func TestHookReplacingResponseClosesDiscardedBody(t *testing.T) {
	original := &closeCounter{body: "original"}
	cfg := NewConfiguration()
	cfg.HTTPClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       original,
			Request:    r,
		}, nil
	})}
	cfg.WithMiddleware(MiddlewareFuncs{
		ResponseFunc: func(req *http.Request, resp *http.Response, err error) (*http.Response, error) {
			return &http.Response{
				StatusCode:    http.StatusCreated,
				Header:        make(http.Header),
				Body:          io.NopCloser(strings.NewReader("next")),
				ContentLength: int64(len("next")),
				Request:       req,
			}, nil
		},
	})
	api := NewAPIClient(cfg)
	req, err := http.NewRequest(http.MethodGet, "https://example.test/replace", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(body) != "next" {
		t.Fatalf("body = %q", body)
	}
	if got := original.closed.Load(); got != 1 {
		t.Fatalf("discarded body close count = %d, want 1", got)
	}
}

func TestHookErrorClosesDiscardedBody(t *testing.T) {
	original := &closeCounter{body: "original"}
	hookErr := errors.New("from hook")
	cfg := NewConfiguration()
	cfg.HTTPClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       original,
			Request:    r,
		}, nil
	})}
	cfg.WithMiddleware(MiddlewareFuncs{
		ResponseFunc: func(*http.Request, *http.Response, error) (*http.Response, error) {
			return nil, hookErr
		},
	})
	api := NewAPIClient(cfg)
	req, err := http.NewRequest(http.MethodGet, "https://example.test/hook", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if resp != nil {
		t.Fatal("caller received a response the hook dropped")
	}
	if !errors.Is(err, hookErr) {
		t.Fatalf("error = %v", err)
	}
	if got := original.closed.Load(); got != 1 {
		t.Fatalf("dropped body close count = %d, want 1", got)
	}
}

func TestSDKClosesBodyWhenResponseCannotBeReturnedWithError(t *testing.T) {
	original := &closeCounter{body: "dropped"}
	hookErr := errors.New("from hook")
	cfg := NewConfiguration()
	cfg.HTTPClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       original,
			Request:    r,
		}, nil
	})}
	cfg.WithMiddleware(MiddlewareFuncs{
		ResponseFunc: func(_ *http.Request, resp *http.Response, _ error) (*http.Response, error) {
			return resp, hookErr
		},
	})
	api := NewAPIClient(cfg)
	req, err := http.NewRequest(http.MethodGet, "https://example.test/hook", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if resp != nil {
		t.Fatal("SDK client returned a response with a hook error")
	}
	if !errors.Is(err, hookErr) {
		t.Fatalf("error = %v", err)
	}
	if got := original.closed.Load(); got != 1 {
		t.Fatalf("body close count = %d, want 1", got)
	}
}

func TestReplacedClientLeavesReturnedBodyOpen(t *testing.T) {
	original := &closeCounter{body: "kept"}
	hookErr := errors.New("from hook")
	cfg := NewConfiguration()
	cfg.WithMiddleware(MiddlewareFuncs{
		ResponseFunc: func(_ *http.Request, resp *http.Response, _ error) (*http.Response, error) {
			return resp, hookErr
		},
	})
	api := NewAPIClient(cfg)
	api.GetConfig().HTTPClient = &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       original,
			Request:    r,
		}, nil
	})}
	req, err := http.NewRequest(http.MethodGet, "https://example.test/hook", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if resp == nil {
		t.Fatal("replaced client returned no response")
	}
	if !errors.Is(err, hookErr) {
		t.Fatalf("error = %v", err)
	}
	if got := original.closed.Load(); got != 0 {
		t.Fatalf("returned body close count = %d, want 0", got)
	}
	body, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(body) != "kept" {
		t.Fatalf("body = %q", body)
	}
	resp.Body.Close()
	if got := original.closed.Load(); got != 1 {
		t.Fatalf("body close count = %d, want 1", got)
	}
}

func TestSameResponseBodyReplacementClosesOldBody(t *testing.T) {
	original := &closeCounter{body: "old"}
	replacement := &closeCounter{body: "new"}
	resp := callWithResponseBody(t, original, func(_ *http.Request, resp *http.Response, err error) (*http.Response, error) {
		old := resp.Body
		resp.Body = replacement
		_ = old.Close()
		return resp, err
	})
	if got := original.closed.Load(); got != 1 {
		t.Fatalf("abandoned body close count = %d, want 1", got)
	}
	body := readAndClose(t, resp)
	if body != "new" {
		t.Fatalf("body = %q", body)
	}
	if got := replacement.closed.Load(); got != 1 {
		t.Fatalf("returned body close count = %d, want 1", got)
	}
}

func TestUnrecognizedWrapperStaysReadable(t *testing.T) {
	original := &closeCounter{body: "plain-wrap"}
	resp := callWithResponseBody(t, original, func(_ *http.Request, resp *http.Response, err error) (*http.Response, error) {
		resp.Body = &plainWrapper{ReadCloser: resp.Body}
		return resp, err
	})
	if got := original.closed.Load(); got != 0 {
		t.Fatalf("wrapped body close count = %d, want 0 before the caller closes it", got)
	}
	body := readAndClose(t, resp)
	if body != "plain-wrap" {
		t.Fatalf("body = %q", body)
	}
	if got := original.closed.Load(); got != 1 {
		t.Fatalf("wrapped body close count = %d, want 1", got)
	}
}

func TestWrappedResponseBodyStaysReadable(t *testing.T) {
	original := &closeCounter{body: "wrapped"}
	resp := callWithResponseBody(t, original, func(req *http.Request, resp *http.Response, _ error) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       &unwrapBody{inner: resp.Body},
			Request:    req,
		}, nil
	})
	if got := original.closed.Load(); got != 0 {
		t.Fatalf("wrapped body close count = %d, want 0 before the caller closes it", got)
	}
	body := readAndClose(t, resp)
	if body != "wrapped" {
		t.Fatalf("body = %q", body)
	}
	if got := original.closed.Load(); got != 1 {
		t.Fatalf("wrapped body close count = %d, want 1", got)
	}
}

func TestPeekResponseBodyDoesNotDoubleClose(t *testing.T) {
	original := &closeCounter{body: "peek-me"}
	resp := callWithResponseBody(t, original, func(_ *http.Request, resp *http.Response, err error) (*http.Response, error) {
		data, peekErr := PeekResponseBody(resp, 32)
		if peekErr != nil {
			return resp, peekErr
		}
		if string(data) != "peek-me" {
			t.Errorf("peek = %q", data)
		}
		return resp, err
	})
	body := readAndClose(t, resp)
	if body != "peek-me" {
		t.Fatalf("body = %q", body)
	}
	if got := original.closed.Load(); got != 1 {
		t.Fatalf("peeked body close count = %d, want 1", got)
	}
}

func TestMultipleHooksCloseAbandonedBodyOnce(t *testing.T) {
	original := &closeCounter{body: "old"}
	replacement := &closeCounter{body: "new"}
	cfg := NewConfiguration()
	cfg.Retry = &RetryConfig{Disabled: true}
	cfg.HTTPClient = bodyTransport(original)
	cfg.WithMiddleware(MiddlewareFuncs{
		ResponseFunc: func(_ *http.Request, resp *http.Response, err error) (*http.Response, error) {
			return resp, err
		},
	})
	cfg.WithMiddleware(MiddlewareFuncs{
		ResponseFunc: func(_ *http.Request, resp *http.Response, err error) (*http.Response, error) {
			old := resp.Body
			resp.Body = replacement
			_ = old.Close()
			return resp, err
		},
	})
	resp := callConfigured(t, cfg)
	if got := original.closed.Load(); got != 1 {
		t.Fatalf("abandoned body close count = %d, want 1", got)
	}
	if body := readAndClose(t, resp); body != "new" {
		t.Fatalf("body = %q", body)
	}
}

func TestHookErrorAfterBodyReplacementClosesAbandonedBody(t *testing.T) {
	original := &closeCounter{body: "old"}
	replacement := &closeCounter{body: "new"}
	hookErr := errors.New("after replace")
	cfg := NewConfiguration()
	cfg.Retry = &RetryConfig{Disabled: true}
	cfg.HTTPClient = bodyTransport(original)
	cfg.WithMiddleware(MiddlewareFuncs{
		ResponseFunc: func(_ *http.Request, resp *http.Response, _ error) (*http.Response, error) {
			old := resp.Body
			resp.Body = replacement
			_ = old.Close()
			return resp, hookErr
		},
	})
	api := NewAPIClient(cfg)
	req, err := http.NewRequest(http.MethodGet, "https://example.test/body", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if resp != nil {
		t.Fatal("SDK client returned a response with a hook error")
	}
	if !errors.Is(err, hookErr) {
		t.Fatalf("error = %v", err)
	}
	if got := original.closed.Load(); got != 1 {
		t.Fatalf("abandoned body close count = %d, want 1", got)
	}
	if got := replacement.closed.Load(); got != 1 {
		t.Fatalf("unreturned body close count = %d, want 1", got)
	}
}

func TestNilResponseAndNilBodyDoNotPanic(t *testing.T) {
	chain := []Middleware{MiddlewareFuncs{
		ResponseFunc: func(_ *http.Request, resp *http.Response, err error) (*http.Response, error) {
			return resp, err
		},
	}}
	resp, err, stop := runResponseHooks(chain, nil, nil, nil)
	if resp != nil || err != nil || stop {
		t.Fatalf("nil response = %v, %v, stop %v", resp, err, stop)
	}
	empty := &http.Response{Header: make(http.Header)}
	resp, err, stop = runResponseHooks(chain, nil, empty, nil)
	if err != nil || stop || resp == nil || resp.Body != nil {
		t.Fatalf("empty body = %v, %v, stop %v", resp, err, stop)
	}
}

type plainWrapper struct {
	io.ReadCloser
}

type unhashableWrap struct {
	extra []byte
	inner io.ReadCloser
}

func (w unhashableWrap) Read(p []byte) (int, error) {
	return w.inner.Read(p)
}

func (w unhashableWrap) Close() error {
	return w.inner.Close()
}

func (w unhashableWrap) Unwrap() io.ReadCloser {
	return w.inner
}

type unwrapBody struct {
	inner io.ReadCloser
}

func (b *unwrapBody) Read(p []byte) (int, error) {
	return b.inner.Read(p)
}

func (b *unwrapBody) Close() error {
	return b.inner.Close()
}

func (b *unwrapBody) Unwrap() io.ReadCloser {
	return b.inner
}

func bodyTransport(body io.ReadCloser) *http.Client {
	return &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body:       body,
			Request:    r,
		}, nil
	})}
}

func callWithResponseBody(t *testing.T, body io.ReadCloser, hook func(*http.Request, *http.Response, error) (*http.Response, error)) *http.Response {
	t.Helper()
	cfg := NewConfiguration()
	cfg.Retry = &RetryConfig{Disabled: true}
	cfg.HTTPClient = bodyTransport(body)
	cfg.WithMiddleware(MiddlewareFuncs{ResponseFunc: hook})
	return callConfigured(t, cfg)
}

func callConfigured(t *testing.T, cfg *Configuration) *http.Response {
	t.Helper()
	api := NewAPIClient(cfg)
	req, err := http.NewRequest(http.MethodGet, "https://example.test/body", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func readAndClose(t *testing.T, resp *http.Response) string {
	t.Helper()
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}
