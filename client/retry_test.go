package client

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hashicorp/go-retryablehttp"
)

// attemptServer records every attempt the SDK sends and replies with the
// response chosen by reply for that attempt number (starting at 1).
type attemptServer struct {
	*httptest.Server
	attempts atomic.Int32
	mu       sync.Mutex
	bodies   []string
	headers  []http.Header
}

func newAttemptServer(t *testing.T, reply func(attempt int, w http.ResponseWriter)) *attemptServer {
	t.Helper()
	server := &attemptServer{}
	server.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempt := int(server.attempts.Add(1))
		body, _ := io.ReadAll(r.Body)
		server.mu.Lock()
		server.bodies = append(server.bodies, string(body))
		server.headers = append(server.headers, r.Header.Clone())
		server.mu.Unlock()
		reply(attempt, w)
	}))
	t.Cleanup(server.Close)
	return server
}

func alwaysStatus(status int, headers map[string]string) func(int, http.ResponseWriter) {
	return func(_ int, w http.ResponseWriter) {
		for name, value := range headers {
			w.Header().Set(name, value)
		}
		w.WriteHeader(status)
	}
}

// countingTransport counts round trips and forwards them to the default transport.
type countingTransport struct {
	trips atomic.Int32
}

func (c *countingTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	c.trips.Add(1)
	return http.DefaultTransport.RoundTrip(request)
}

func fastRetry(maxRetries int) *RetryConfig {
	return &RetryConfig{MaxRetries: maxRetries, WaitMin: time.Millisecond, WaitMax: 2 * time.Millisecond}
}

func call(t *testing.T, apiClient *APIClient, ctx context.Context, method, url, body string) (*http.Response, error) {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	request, err := http.NewRequestWithContext(ctx, method, url, reader)
	if err != nil {
		t.Fatalf("http.NewRequest() error = %v", err)
	}
	response, err := apiClient.CallAPI(request)
	if response != nil {
		t.Cleanup(func() { _ = response.Body.Close() })
	}
	return response, err
}

func TestDefaultRetriesGiveUpAfterFiveAttempts(t *testing.T) {
	server := newAttemptServer(t, alwaysStatus(http.StatusServiceUnavailable, map[string]string{"Retry-After": "0"}))
	apiClient := NewAPIClient(NewConfiguration())

	response, err := call(t, apiClient, context.Background(), http.MethodGet, server.URL, "")

	if err == nil || !strings.Contains(err.Error(), "giving up after 5 attempt(s)") {
		t.Fatalf("CallAPI() error = %v, want retries exhausted after 5 attempts", err)
	}
	if response != nil {
		t.Fatalf("CallAPI() response = %v, want nil after retries are exhausted", response.Status)
	}
	if got := server.attempts.Load(); got != 5 {
		t.Fatalf("attempts = %d, want 5", got)
	}
}

func TestDefaultRetriesSucceedAfterTransientFailure(t *testing.T) {
	server := newAttemptServer(t, func(attempt int, w http.ResponseWriter) {
		if attempt < 3 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	apiClient := NewAPIClient(NewConfiguration())

	response, err := call(t, apiClient, context.Background(), http.MethodGet, server.URL, "")

	if err != nil || response.StatusCode != http.StatusOK {
		t.Fatalf("CallAPI() = %v, %v, want 200", response, err)
	}
	if got := server.attempts.Load(); got != 3 {
		t.Fatalf("attempts = %d, want 3", got)
	}
}

func TestEmptyRetryConfigKeepsDefaults(t *testing.T) {
	retryClient := newRetryableClient(nil, &RetryConfig{})

	if retryClient.RetryMax != DefaultMaxRetries || retryClient.RetryWaitMin != DefaultRetryWaitMin ||
		retryClient.RetryWaitMax != DefaultRetryWaitMax {
		t.Fatalf("retry settings = %d, %v, %v, want %d, %v, %v",
			retryClient.RetryMax, retryClient.RetryWaitMin, retryClient.RetryWaitMax,
			DefaultMaxRetries, DefaultRetryWaitMin, DefaultRetryWaitMax)
	}
	if DefaultMaxRetries != 4 || DefaultRetryWaitMin != time.Second || DefaultRetryWaitMax != 30*time.Second {
		t.Fatalf("defaults changed: %d, %v, %v", DefaultMaxRetries, DefaultRetryWaitMin, DefaultRetryWaitMax)
	}
}

func TestDisabledRetriesReturnTheResponseAfterOneAttempt(t *testing.T) {
	server := newAttemptServer(t, alwaysStatus(http.StatusServiceUnavailable, map[string]string{"Retry-After": "0"}))
	cfg := NewConfiguration()
	cfg.Retry = &RetryConfig{Disabled: true}
	apiClient := NewAPIClient(cfg)

	response, err := call(t, apiClient, context.Background(), http.MethodGet, server.URL, "")

	if err != nil || response == nil || response.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("CallAPI() = %v, %v, want the 503 response without an error", response, err)
	}
	if got := server.attempts.Load(); got != 1 {
		t.Fatalf("attempts = %d, want 1", got)
	}
}

func TestDisabledRetriesUseTheSuppliedClientAsIs(t *testing.T) {
	server := newAttemptServer(t, alwaysStatus(http.StatusTooManyRequests, nil))
	transport := &countingTransport{}
	custom := &http.Client{Transport: transport}
	cfg := NewConfiguration()
	cfg.HTTPClient = custom
	cfg.Retry = &RetryConfig{Disabled: true}
	apiClient := NewAPIClient(cfg)

	response, err := call(t, apiClient, context.Background(), http.MethodGet, server.URL, "")

	if err != nil || response.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("CallAPI() = %v, %v, want the 429 response", response, err)
	}
	if got := transport.trips.Load(); got != 1 {
		t.Fatalf("custom transport round trips = %d, want 1", got)
	}
	if custom.Transport != transport || custom.Timeout != 0 {
		t.Fatalf("supplied client or its transport was modified")
	}
}

// newRedirectServer redirects "/" to "/next" and counts the requests to each path.
func newRedirectServer(t *testing.T) (server *httptest.Server, start, next *atomic.Int32) {
	t.Helper()
	start, next = &atomic.Int32{}, &atomic.Int32{}
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/next" {
			next.Add(1)
			w.WriteHeader(http.StatusOK)
			return
		}
		start.Add(1)
		http.Redirect(w, r, "/next", http.StatusFound)
	}))
	t.Cleanup(server.Close)
	return server, start, next
}

func TestRedirectsMatchMainWhenTheSuppliedClientStopsAtThem(t *testing.T) {
	stopAtRedirects := func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	type result struct {
		status      int
		start, next int32
	}
	run := func(t *testing.T, send func(url string) (*http.Response, error)) result {
		server, start, next := newRedirectServer(t)
		response, err := send(server.URL)
		if err != nil {
			t.Fatalf("request error = %v", err)
		}
		_ = response.Body.Close()
		return result{response.StatusCode, start.Load(), next.Load()}
	}
	// The HTTP client NewRetryAPIClient returned on main: retryablehttp's
	// standard client around the supplied client.
	mainRetry := retryablehttp.NewClient()
	mainRetry.HTTPClient = &http.Client{CheckRedirect: stopAtRedirects}
	mainRetry.CheckRetry = retryablehttp.DefaultRetryPolicy
	mainRetry.Backoff = thousandEyesBackoff
	want := run(t, func(url string) (*http.Response, error) { return mainRetry.StandardClient().Get(url) })

	for _, retry := range []*RetryConfig{nil, {Disabled: true}} {
		name := "retries on"
		if retry != nil {
			name = "retries disabled"
		}
		t.Run(name, func(t *testing.T) {
			cfg := NewConfiguration()
			cfg.HTTPClient = &http.Client{CheckRedirect: stopAtRedirects}
			cfg.Retry = retry
			apiClient := NewAPIClient(cfg)

			got := run(t, func(url string) (*http.Response, error) {
				return call(t, apiClient, context.Background(), http.MethodGet, url, "")
			})

			if got != want {
				t.Fatalf("SDK result = %+v, want the same as main: %+v", got, want)
			}
		})
	}
}

func TestDefaultClientFollowsRedirectsOnce(t *testing.T) {
	for _, retry := range []*RetryConfig{nil, {Disabled: true}} {
		name := "retries on"
		if retry != nil {
			name = "retries disabled"
		}
		t.Run(name, func(t *testing.T) {
			server, start, next := newRedirectServer(t)
			cfg := NewConfiguration()
			cfg.Retry = retry
			apiClient := NewAPIClient(cfg)

			response, err := call(t, apiClient, context.Background(), http.MethodGet, server.URL, "")

			if err != nil || response.StatusCode != http.StatusOK {
				t.Fatalf("CallAPI() = %v, %v, want the 200 response after the redirect", response, err)
			}
			if start.Load() != 1 || next.Load() != 1 {
				t.Fatalf("requests to / and /next = %d, %d, want 1, 1", start.Load(), next.Load())
			}
		})
	}
}

func TestRedirectErrorFromTheSuppliedClientIsReturnedQuietly(t *testing.T) {
	server, _, next := newRedirectServer(t)
	stopRedirect := errors.New("redirect refused")
	cfg := NewConfiguration()
	cfg.HTTPClient = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return stopRedirect }}
	cfg.Retry = &RetryConfig{Disabled: true}
	apiClient := NewAPIClient(cfg)
	var logged bytes.Buffer
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	response, err := call(t, apiClient, context.Background(), http.MethodGet, server.URL, "")

	if !errors.Is(err, stopRedirect) || response != nil {
		t.Fatalf("CallAPI() = %v, %v, want no response and the redirect error", response, err)
	}
	if next.Load() != 0 {
		t.Fatalf("requests to /next = %d, want 0", next.Load())
	}
	if logged.Len() != 0 {
		t.Fatalf("unexpected log output: %q", logged.String())
	}
}

func TestMaxRetriesLimitsAttempts(t *testing.T) {
	for _, maxRetries := range []int{1, 2, 6} {
		server := newAttemptServer(t, alwaysStatus(http.StatusServiceUnavailable, nil))
		cfg := NewConfiguration()
		cfg.Retry = fastRetry(maxRetries)
		apiClient := NewAPIClient(cfg)

		_, err := call(t, apiClient, context.Background(), http.MethodGet, server.URL, "")

		if err == nil {
			t.Fatalf("MaxRetries=%d: CallAPI() error = nil, want retries exhausted", maxRetries)
		}
		if got, want := server.attempts.Load(), int32(maxRetries+1); got != want {
			t.Fatalf("MaxRetries=%d: attempts = %d, want %d", maxRetries, got, want)
		}
	}
}

func TestConfiguredWaitBoundsReachTheBackoff(t *testing.T) {
	var gotMin, gotMax time.Duration
	retryClient := newRetryableClient(nil, &RetryConfig{
		WaitMin: 3 * time.Millisecond,
		WaitMax: 7 * time.Millisecond,
		Backoff: func(min, max time.Duration, attemptNum int, resp *http.Response) time.Duration {
			gotMin, gotMax = min, max
			return ThousandEyesBackoff(min, max, attemptNum, resp)
		},
	})

	fallback := retryClient.Backoff(retryClient.RetryWaitMin, retryClient.RetryWaitMax, 10,
		&http.Response{StatusCode: http.StatusServiceUnavailable, Header: http.Header{}})

	if gotMin != 3*time.Millisecond || gotMax != 7*time.Millisecond {
		t.Fatalf("backoff bounds = %v, %v, want 3ms, 7ms", gotMin, gotMax)
	}
	if fallback != 7*time.Millisecond {
		t.Fatalf("fallback wait = %v, want it capped at WaitMax 7ms", fallback)
	}
}

func TestServerDirectedWaitIsNotCappedByWaitMax(t *testing.T) {
	retryClient := newRetryableClient(nil, &RetryConfig{WaitMin: time.Millisecond, WaitMax: 30 * time.Second})
	response := &http.Response{StatusCode: http.StatusTooManyRequests, Header: http.Header{"Retry-After": {"90"}}}

	if got := retryClient.Backoff(retryClient.RetryWaitMin, retryClient.RetryWaitMax, 0, response); got != 90*time.Second {
		t.Fatalf("wait = %v, want the server-directed 90s above WaitMax", got)
	}
}

func TestCustomCheckRetryKeepsTheDefaultHeaderAwareBackoff(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	useFixedTime(t, now)
	server := newAttemptServer(t, func(attempt int, w http.ResponseWriter) {
		if attempt == 1 {
			w.WriteHeader(http.StatusTeapot)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	cfg := NewConfiguration()
	cfg.Retry = &RetryConfig{
		WaitMin: time.Millisecond,
		WaitMax: 2 * time.Millisecond,
		CheckRetry: func(ctx context.Context, resp *http.Response, err error) (bool, error) {
			return resp != nil && resp.StatusCode == http.StatusTeapot, nil
		},
	}
	apiClient := NewAPIClient(cfg)

	response, err := call(t, apiClient, context.Background(), http.MethodGet, server.URL, "")
	if err != nil || response.StatusCode != http.StatusOK || server.attempts.Load() != 2 {
		t.Fatalf("CallAPI() = %v, %v after %d attempts, want 200 after a custom retry", response, err, server.attempts.Load())
	}

	retryClient := newRetryableClient(nil, cfg.Retry)
	rateLimited := &http.Response{StatusCode: http.StatusTooManyRequests, Header: http.Header{}}
	rateLimited.Header.Set("x-organization-rate-limit-reset", "1800000045")
	if got := retryClient.Backoff(retryClient.RetryWaitMin, retryClient.RetryWaitMax, 0, rateLimited); got != 45*time.Second {
		t.Fatalf("wait = %v, want the default header-aware 45s", got)
	}
}

func TestCustomBackoffReplacesHeaderHandling(t *testing.T) {
	retryClient := newRetryableClient(nil, &RetryConfig{
		Backoff: func(time.Duration, time.Duration, int, *http.Response) time.Duration { return 5 * time.Millisecond },
	})
	response := &http.Response{StatusCode: http.StatusTooManyRequests, Header: http.Header{"Retry-After": {"120"}}}

	if got := retryClient.Backoff(retryClient.RetryWaitMin, retryClient.RetryWaitMax, 0, response); got != 5*time.Millisecond {
		t.Fatalf("wait = %v, want the custom 5ms that ignores Retry-After", got)
	}
}

func TestThousandEyesBackoffHelperMatchesDefault(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	useFixedTime(t, now)
	responses := []*http.Response{
		nil,
		{StatusCode: http.StatusTooManyRequests, Header: http.Header{"Retry-After": {"10"}}},
		{StatusCode: http.StatusServiceUnavailable, Header: http.Header{"X-Instant-Test-Rate-Limit-Reset": {"1800000060"}}},
		{StatusCode: http.StatusInternalServerError, Header: http.Header{}},
	}
	for _, response := range responses {
		if got, want := ThousandEyesBackoff(time.Second, 30*time.Second, 1, response),
			thousandEyesBackoff(time.Second, 30*time.Second, 1, response); got != want {
			t.Fatalf("ThousandEyesBackoff() = %v, want %v", got, want)
		}
	}
}

func TestCancellationDuringRetryWaitStopsTheCall(t *testing.T) {
	server := newAttemptServer(t, alwaysStatus(http.StatusTooManyRequests, map[string]string{"Retry-After": "30"}))
	apiClient := NewAPIClient(NewConfiguration())
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	started := time.Now()
	_, err := call(t, apiClient, ctx, http.MethodGet, server.URL, "")

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("CallAPI() error = %v, want context.DeadlineExceeded", err)
	}
	if elapsed := time.Since(started); elapsed > 5*time.Second {
		t.Fatalf("CallAPI() took %v, want it to stop during the 30s wait", elapsed)
	}
	if got := server.attempts.Load(); got != 1 {
		t.Fatalf("attempts = %d, want 1", got)
	}
}

func TestCustomCheckRetryDoesNotStartAnAttemptAfterCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	server := newAttemptServer(t, func(_ int, w http.ResponseWriter) {
		w.WriteHeader(http.StatusServiceUnavailable)
	})
	// Cancel after the first response arrives; count every attempt at the
	// transport, because an attempt with a canceled context never reaches the server.
	transport := &cancelAfterFirstTrip{cancel: cancel}
	cfg := NewConfiguration()
	cfg.HTTPClient = &http.Client{Transport: transport}
	cfg.Retry = &RetryConfig{
		CheckRetry: func(context.Context, *http.Response, error) (bool, error) { return true, nil },
		Backoff:    func(time.Duration, time.Duration, int, *http.Response) time.Duration { return 0 },
	}
	apiClient := NewAPIClient(cfg)

	_, err := call(t, apiClient, ctx, http.MethodGet, server.URL, "")

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("CallAPI() error = %v, want context.Canceled", err)
	}
	if got := transport.trips.Load(); got != 1 {
		t.Fatalf("attempts = %d, want 1 (no attempt after cancellation)", got)
	}
}

type cancelAfterFirstTrip struct {
	trips  atomic.Int32
	cancel context.CancelFunc
}

func (c *cancelAfterFirstTrip) RoundTrip(request *http.Request) (*http.Response, error) {
	c.trips.Add(1)
	response, err := http.DefaultTransport.RoundTrip(request)
	c.cancel()
	return response, err
}

func TestCustomClientIsUsedForRetriesWithoutBeingModified(t *testing.T) {
	server := newAttemptServer(t, func(attempt int, w http.ResponseWriter) {
		if attempt == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	transport := &countingTransport{}
	custom := &http.Client{Transport: transport, Timeout: 7 * time.Second}
	cfg := NewConfiguration()
	cfg.HTTPClient = custom
	apiClient := NewAPIClient(cfg)

	response, err := call(t, apiClient, context.Background(), http.MethodGet, server.URL, "")

	if err != nil || response.StatusCode != http.StatusOK {
		t.Fatalf("CallAPI() = %v, %v, want 200 after a retried 429", response, err)
	}
	if got := transport.trips.Load(); got != 2 {
		t.Fatalf("custom transport round trips = %d, want 2", got)
	}
	if custom.Transport != transport || custom.Timeout != 7*time.Second {
		t.Fatalf("supplied client or its transport was modified")
	}
}

func TestReusingAConfigurationDoesNotNestRetryWrappers(t *testing.T) {
	server := newAttemptServer(t, alwaysStatus(http.StatusServiceUnavailable, map[string]string{"Retry-After": "0"}))
	cfg := NewConfiguration()
	_ = NewAPIClient(cfg)
	apiClient := NewAPIClient(cfg)

	_, err := call(t, apiClient, context.Background(), http.MethodGet, server.URL, "")

	if err == nil {
		t.Fatalf("CallAPI() error = nil, want retries exhausted")
	}
	if got := server.attempts.Load(); got != 5 {
		t.Fatalf("attempts = %d, want 5 (one retry layer)", got)
	}
}

func TestRetriedRequestReplaysTheOriginalBodyAndHeaders(t *testing.T) {
	server := newAttemptServer(t, func(attempt int, w http.ResponseWriter) {
		if attempt < 3 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusCreated)
	})
	apiClient := NewAPIClient(NewConfiguration())
	request, err := http.NewRequest(http.MethodPost, server.URL, strings.NewReader(`{"name":"test"}`))
	if err != nil {
		t.Fatalf("http.NewRequest() error = %v", err)
	}
	request.Header.Set("X-Correlation-Id", "abc")

	response, err := apiClient.CallAPI(request)
	if err != nil || response.StatusCode != http.StatusCreated {
		t.Fatalf("CallAPI() = %v, %v, want 201", response, err)
	}
	_ = response.Body.Close()

	server.mu.Lock()
	defer server.mu.Unlock()
	if len(server.bodies) != 3 {
		t.Fatalf("attempts = %d, want 3", len(server.bodies))
	}
	for i := range server.bodies {
		if server.bodies[i] != `{"name":"test"}` {
			t.Fatalf("attempt %d body = %q, want the original body", i+1, server.bodies[i])
		}
		if got := server.headers[i].Values("X-Correlation-Id"); len(got) != 1 || got[0] != "abc" {
			t.Fatalf("attempt %d X-Correlation-Id = %v, want exactly one original value", i+1, got)
		}
	}
}

func TestConcurrentCallsShareOneClientSafely(t *testing.T) {
	server := newAttemptServer(t, func(attempt int, w http.ResponseWriter) {
		if attempt%2 == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	cfg := NewConfiguration()
	cfg.Retry = fastRetry(10)
	apiClient := NewAPIClient(cfg)

	var wg sync.WaitGroup
	errs := make(chan error, 20)
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			request, _ := http.NewRequest(http.MethodGet, server.URL, nil)
			response, err := apiClient.CallAPI(request)
			if err == nil {
				_ = response.Body.Close()
			}
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent CallAPI() error = %v", err)
		}
	}
}

func TestClientSwappedAfterCreationIsUsedAsIs(t *testing.T) {
	server := newAttemptServer(t, alwaysStatus(http.StatusServiceUnavailable, map[string]string{"Retry-After": "0"}))
	cfg := NewConfiguration()
	apiClient := NewAPIClient(cfg)
	transport := &countingTransport{}
	apiClient.GetConfig().HTTPClient = &http.Client{Transport: transport}

	response, err := call(t, apiClient, context.Background(), http.MethodGet, server.URL, "")

	if err != nil || response == nil || response.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("CallAPI() = %v, %v, want the 503 response from the swapped client without SDK retries", response, err)
	}
	if got := transport.trips.Load(); got != 1 {
		t.Fatalf("swapped client round trips = %d, want 1", got)
	}
}

func TestSameClientSwappedAfterCreationIsUsedAsIs(t *testing.T) {
	// The pattern used by the generated API tests: server.Client() returns the
	// same *http.Client before and after the API client is created.
	server := newAttemptServer(t, alwaysStatus(http.StatusServiceUnavailable, map[string]string{"Retry-After": "0"}))
	transport := &countingTransport{}
	custom := &http.Client{Transport: transport}
	cfg := NewConfiguration()
	cfg.HTTPClient = custom
	apiClient := NewAPIClient(cfg)
	apiClient.GetConfig().HTTPClient = custom

	response, err := call(t, apiClient, context.Background(), http.MethodGet, server.URL, "")

	if err != nil || response == nil || response.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("CallAPI() = %v, %v, want the 503 response without SDK retries", response, err)
	}
	if got := transport.trips.Load(); got != 1 {
		t.Fatalf("round trips = %d, want 1", got)
	}
}

func TestSDKClientFromAnotherConfigurationSwappedAfterCreationIsUsed(t *testing.T) {
	server := newAttemptServer(t, alwaysStatus(http.StatusOK, nil))
	otherTransport := &countingTransport{}
	otherCfg := NewConfiguration()
	otherCfg.HTTPClient = &http.Client{Transport: otherTransport}
	otherClient := NewAPIClient(otherCfg)
	ownTransport := &countingTransport{}
	cfg := NewConfiguration()
	cfg.HTTPClient = &http.Client{Transport: ownTransport}
	apiClient := NewAPIClient(cfg)

	apiClient.GetConfig().HTTPClient = otherClient.GetConfig().HTTPClient
	response, err := call(t, apiClient, context.Background(), http.MethodGet, server.URL, "")

	if err != nil || response.StatusCode != http.StatusOK {
		t.Fatalf("CallAPI() = %v, %v, want 200", response, err)
	}
	if own, other := ownTransport.trips.Load(), otherTransport.trips.Load(); own != 0 || other != 1 {
		t.Fatalf("round trips through the original client = %d and the swapped-in client = %d, want 0 and 1", own, other)
	}
}

func TestSDKClientFromAnotherConfigurationUsesTheCallingClientsRetrySettings(t *testing.T) {
	for _, test := range []struct {
		name                   string
		calling, other         *RetryConfig
		wantCalling, wantOther int32
	}{
		{name: "calling client retries off, other client retries on",
			calling: &RetryConfig{Disabled: true}, other: fastRetry(3), wantCalling: 1, wantOther: 4},
		{name: "calling client retries on, other client retries off",
			calling: fastRetry(2), other: &RetryConfig{Disabled: true}, wantCalling: 3, wantOther: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := newAttemptServer(t, alwaysStatus(http.StatusServiceUnavailable, map[string]string{"Retry-After": "0"}))
			otherTransport := &countingTransport{}
			otherCfg := NewConfiguration()
			otherCfg.HTTPClient = &http.Client{Transport: otherTransport}
			otherCfg.Retry = test.other
			otherClient := NewAPIClient(otherCfg)
			ownTransport := &countingTransport{}
			cfg := NewConfiguration()
			cfg.HTTPClient = &http.Client{Transport: ownTransport}
			cfg.Retry = test.calling
			apiClient := NewAPIClient(cfg)

			apiClient.GetConfig().HTTPClient = otherClient.GetConfig().HTTPClient
			_, _ = call(t, apiClient, context.Background(), http.MethodGet, server.URL, "")

			if own, other := ownTransport.trips.Load(), otherTransport.trips.Load(); own != 0 || other != test.wantCalling {
				t.Fatalf("calling client: round trips through its original client = %d and the swapped-in client = %d, want 0 and %d (its own retry settings)",
					own, other, test.wantCalling)
			}

			before := otherTransport.trips.Load()
			_, _ = call(t, otherClient, context.Background(), http.MethodGet, server.URL, "")

			if got := otherTransport.trips.Load() - before; got != test.wantOther {
				t.Fatalf("other client: attempts = %d, want %d (it keeps its own retry settings)", got, test.wantOther)
			}
		})
	}
}
func TestReusingAConfigurationAppliesTheCurrentRetrySettings(t *testing.T) {
	server := newAttemptServer(t, alwaysStatus(http.StatusServiceUnavailable, nil))
	transport := &countingTransport{}
	custom := &http.Client{Transport: transport}
	cfg := NewConfiguration()
	cfg.HTTPClient = custom
	cfg.Retry = fastRetry(1)
	_ = NewAPIClient(cfg)
	cfg.Retry = fastRetry(3)
	apiClient := NewAPIClient(cfg)

	_, err := call(t, apiClient, context.Background(), http.MethodGet, server.URL, "")

	if err == nil {
		t.Fatalf("CallAPI() error = nil, want retries exhausted")
	}
	if got := transport.trips.Load(); got != 4 {
		t.Fatalf("round trips through the supplied client = %d, want 4", got)
	}
	if custom.Transport != transport {
		t.Fatalf("supplied client's transport was replaced")
	}
}

func TestReusedConfigurationKeepsEachClientsRetryPolicy(t *testing.T) {
	server := newAttemptServer(t, alwaysStatus(http.StatusServiceUnavailable, map[string]string{"Retry-After": "0"}))
	retriesOn := &RetryConfig{MaxRetries: 4, WaitMin: time.Millisecond, WaitMax: 2 * time.Millisecond}
	retriesOff := &RetryConfig{Disabled: true}

	for _, test := range []struct {
		name          string
		first, second *RetryConfig
	}{
		{name: "retries off first, then on", first: retriesOff, second: retriesOn},
		{name: "retries on first, then off", first: retriesOn, second: retriesOff},
	} {
		t.Run(test.name, func(t *testing.T) {
			transport := &countingTransport{}
			custom := &http.Client{Transport: transport}
			cfg := NewConfiguration()
			cfg.HTTPClient = custom
			cfg.Retry = test.first
			firstClient := NewAPIClient(cfg)
			cfg.Retry = test.second
			secondClient := NewAPIClient(cfg)

			for _, client := range []struct {
				name   string
				client *APIClient
				retry  *RetryConfig
			}{
				{name: "first client", client: firstClient, retry: test.first},
				{name: "second client", client: secondClient, retry: test.second},
			} {
				before := transport.trips.Load()
				response, err := call(t, client.client, context.Background(), http.MethodGet, server.URL, "")
				attempts := transport.trips.Load() - before

				if client.retry.Disabled {
					if err != nil || response == nil || response.StatusCode != http.StatusServiceUnavailable || attempts != 1 {
						t.Fatalf("%s (retries off): CallAPI() = %v, %v after %d attempts, want the 503 after 1 attempt",
							client.name, response, err, attempts)
					}
					continue
				}
				if err == nil || attempts != 5 {
					t.Fatalf("%s (retries on): CallAPI() error = %v after %d attempts, want retries exhausted after 5",
						client.name, err, attempts)
				}
			}
			if custom.Transport != transport {
				t.Fatalf("the caller's client or transport was modified")
			}
		})
	}
}

func TestCancellationDuringAZeroWaitDoesNotSendAnotherAttempt(t *testing.T) {
	server := newAttemptServer(t, alwaysStatus(http.StatusServiceUnavailable, nil))

	// The retry layer waits with a timer and watches the context at the same
	// time. With a zero wait both are ready, so repeat the call to make sure the
	// request is never sent again after a cancellation.
	for i := 0; i < 50; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		transport := &countingTransport{}
		cfg := NewConfiguration()
		cfg.HTTPClient = &http.Client{Transport: transport}
		cfg.Retry = &RetryConfig{
			Backoff: func(time.Duration, time.Duration, int, *http.Response) time.Duration {
				cancel()
				return 0
			},
		}
		apiClient := NewAPIClient(cfg)

		_, err := call(t, apiClient, ctx, http.MethodGet, server.URL, "")
		cancel()

		if !errors.Is(err, context.Canceled) {
			t.Fatalf("run %d: CallAPI() error = %v, want context.Canceled", i+1, err)
		}
		if got := transport.trips.Load(); got != 1 {
			t.Fatalf("run %d: transport calls = %d, want 1 (no attempt after cancellation during the wait)", i+1, got)
		}
	}
}

func TestFailureWithoutAResponseRetriesImmediately(t *testing.T) {
	// Kept from the previous SDK behavior: without an HTTP response there is no
	// server wait, and the default backoff returns zero instead of using
	// WaitMin and WaitMax.
	transport := &failingTransport{}
	cfg := NewConfiguration()
	cfg.HTTPClient = &http.Client{Transport: transport}
	cfg.Retry = &RetryConfig{MaxRetries: 2, WaitMin: 300 * time.Millisecond, WaitMax: time.Second}
	apiClient := NewAPIClient(cfg)

	started := time.Now()
	_, err := call(t, apiClient, context.Background(), http.MethodGet, "http://api.example.test/v7/agents", "")
	elapsed := time.Since(started)

	if err == nil || !strings.Contains(err.Error(), "connection reset") {
		t.Fatalf("CallAPI() error = %v, want the connection error", err)
	}
	if got := transport.trips.Load(); got != 3 {
		t.Fatalf("attempts = %d, want 3 (first attempt and 2 retries)", got)
	}
	if elapsed >= 300*time.Millisecond {
		t.Fatalf("CallAPI() took %v, want retries without waiting WaitMin", elapsed)
	}
	if got := ThousandEyesBackoff(300*time.Millisecond, time.Second, 1, nil); got != 0 {
		t.Fatalf("ThousandEyesBackoff(no response) = %v, want 0", got)
	}
}

type failingTransport struct {
	trips atomic.Int32
}

func (f *failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	f.trips.Add(1)
	return nil, errors.New("connection reset by peer")
}

func TestChangesToTheConfigurationAfterCreationStillApply(t *testing.T) {
	// For example a refreshed token: on main the client kept the caller's
	// configuration, so later changes such as AuthToken were used.
	var gotAuthorization atomic.Value
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuthorization.Store(r.Header.Get("Authorization"))
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)
	cfg := NewConfiguration().WithAuthToken("first-token")
	apiClient := NewAPIClient(cfg)

	cfg.AuthToken = "refreshed-token"
	request, err := apiClient.PrepareRequest(server.URL, http.MethodGet, nil, map[string]string{}, nil, nil)
	if err != nil {
		t.Fatalf("PrepareRequest() error = %v", err)
	}
	response, err := apiClient.CallAPI(request)
	if err != nil {
		t.Fatalf("CallAPI() error = %v", err)
	}
	_ = response.Body.Close()

	if got := gotAuthorization.Load(); got != "Bearer refreshed-token" {
		t.Fatalf("Authorization = %v, want the refreshed token", got)
	}
}

func TestReusingAnSDKClientDoesNotNestRetries(t *testing.T) {
	server := newAttemptServer(t, alwaysStatus(http.StatusServiceUnavailable, map[string]string{"Retry-After": "0"}))

	for _, test := range []struct {
		name  string
		build func(base *http.Client) *http.Client
	}{
		{name: "client from NewRetryAPIClient", build: NewRetryAPIClient},
		{name: "client from another API client's configuration", build: func(base *http.Client) *http.Client {
			other := NewConfiguration()
			other.HTTPClient = base
			return NewAPIClient(other).GetConfig().HTTPClient
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			transport := &countingTransport{}
			cfg := NewConfiguration()
			cfg.HTTPClient = test.build(&http.Client{Transport: transport})
			apiClient := NewAPIClient(cfg)

			_, err := call(t, apiClient, context.Background(), http.MethodGet, server.URL, "")

			if err == nil {
				t.Fatalf("CallAPI() error = nil, want retries exhausted")
			}
			if got := transport.trips.Load(); got != 5 {
				t.Fatalf("attempts = %d, want 5 (one retry layer, not nested)", got)
			}
		})
	}
}

func TestReusingAConfigurationKeepsSettingsChangedOnTheSDKClient(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(func() {
		close(release)
		server.Close()
	})
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookiejar.New() error = %v", err)
	}
	cfg := NewConfiguration()
	NewAPIClient(cfg)
	sdkClient := cfg.HTTPClient
	cfg.HTTPClient.Timeout = 50 * time.Millisecond
	cfg.HTTPClient.Jar = jar
	secondClient := NewAPIClient(cfg)

	if cfg.HTTPClient != sdkClient {
		t.Fatalf("NewAPIClient replaced the SDK HTTP client already in the configuration")
	}
	if cfg.HTTPClient.Timeout != 50*time.Millisecond || cfg.HTTPClient.Jar != jar {
		t.Fatalf("HTTPClient Timeout = %v, Jar kept = %t, want the settings changed on the SDK client to be kept",
			cfg.HTTPClient.Timeout, cfg.HTTPClient.Jar == jar)
	}
	// The 3s context deadline only stops the test from hanging if the timeout is
	// lost; the 50ms client timeout must end the call well before it.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	started := time.Now()
	_, err = call(t, secondClient, ctx, http.MethodGet, server.URL, "")

	if err == nil || time.Since(started) > time.Second {
		t.Fatalf("CallAPI() error = %v after %v, want the 50ms client timeout to stop the stalled call",
			err, time.Since(started))
	}
}

func TestWithRetrySetsTheRetryConfiguration(t *testing.T) {
	retry := RetryConfig{MaxRetries: 2}
	cfg := NewConfiguration().WithRetry(retry)

	if cfg.Retry == nil || cfg.Retry.MaxRetries != 2 {
		t.Fatalf("Retry = %+v, want MaxRetries 2", cfg.Retry)
	}
}

// newStalledServer never answers until the client gives up on the request.
func newStalledServer(t *testing.T) *httptest.Server {
	t.Helper()
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(func() {
		close(release)
		server.Close()
	})
	return server
}

// callWithGuard calls the API client with a 3s context deadline, which only
// stops the test from hanging if an expected client timeout does not apply.
func callWithGuard(t *testing.T, apiClient *APIClient, url string) (time.Duration, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	started := time.Now()
	_, err := call(t, apiClient, ctx, http.MethodGet, url, "")
	return time.Since(started), err
}

func TestTimeoutSetThroughGetConfigAppliesToEveryClientSharingTheConfiguration(t *testing.T) {
	for _, test := range []struct {
		name          string
		first, second *RetryConfig
	}{
		{name: "retries on first, then off", first: nil, second: &RetryConfig{Disabled: true}},
		{name: "retries off first, then on", first: &RetryConfig{Disabled: true}, second: nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := newStalledServer(t)
			cfg := NewConfiguration()
			cfg.Retry = test.first
			first := NewAPIClient(cfg)
			cfg.Retry = test.second
			second := NewAPIClient(cfg)

			first.GetConfig().HTTPClient.Timeout = 50 * time.Millisecond

			for name, apiClient := range map[string]*APIClient{"first": first, "second": second} {
				elapsed, err := callWithGuard(t, apiClient, server.URL)
				if err == nil || elapsed > time.Second {
					t.Fatalf("%s client: CallAPI() error = %v after %v, want the 50ms timeout set through GetConfig() to apply",
						name, err, elapsed)
				}
			}
		})
	}
}

// poolTransport stands for a caller-owned transport whose connection pool is
// shared with other code.
type poolTransport struct {
	closes atomic.Int32
}

func (p *poolTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return http.DefaultTransport.RoundTrip(request)
}

func (p *poolTransport) CloseIdleConnections() {
	p.closes.Add(1)
}

func TestRetriesDoNotCloseTheSuppliedClientsIdleConnections(t *testing.T) {
	t.Run("retries exhausted", func(t *testing.T) {
		server := newAttemptServer(t, alwaysStatus(http.StatusServiceUnavailable, map[string]string{"Retry-After": "0"}))
		pool := &poolTransport{}
		cfg := NewConfiguration()
		cfg.HTTPClient = &http.Client{Transport: pool}
		cfg.Retry = fastRetry(2)
		apiClient := NewAPIClient(cfg)

		_, err := call(t, apiClient, context.Background(), http.MethodGet, server.URL, "")

		if err == nil || !strings.Contains(err.Error(), "giving up after 3 attempt(s)") {
			t.Fatalf("CallAPI() error = %v, want retries exhausted after 3 attempts", err)
		}
		if got := pool.closes.Load(); got != 0 {
			t.Fatalf("CloseIdleConnections calls on the supplied transport = %d, want 0", got)
		}
	})
	t.Run("cancelled during a wait", func(t *testing.T) {
		server := newAttemptServer(t, alwaysStatus(http.StatusServiceUnavailable, map[string]string{"Retry-After": "30"}))
		pool := &poolTransport{}
		cfg := NewConfiguration()
		cfg.HTTPClient = &http.Client{Transport: pool}
		apiClient := NewAPIClient(cfg)
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()

		_, err := call(t, apiClient, ctx, http.MethodGet, server.URL, "")

		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("CallAPI() error = %v, want the context deadline", err)
		}
		if got := pool.closes.Load(); got != 0 {
			t.Fatalf("CloseIdleConnections calls on the supplied transport = %d, want 0", got)
		}
	})
}

func TestSuppliedClientTimeoutAppliesToEachAttempt(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if attempts.Add(1) == 1 {
			<-r.Context().Done()
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)
	cfg := NewConfiguration()
	cfg.HTTPClient = &http.Client{Timeout: 100 * time.Millisecond}
	cfg.Retry = fastRetry(2)
	first := NewAPIClient(cfg)
	second := NewAPIClient(cfg)

	for name, apiClient := range map[string]*APIClient{"first": first, "second": second} {
		attempts.Store(0)
		response, err := call(t, apiClient, context.Background(), http.MethodGet, server.URL, "")

		if err != nil || response.StatusCode != http.StatusOK {
			t.Fatalf("%s client: CallAPI() = %v, %v, want 200 after the first attempt timed out", name, response, err)
		}
		if got := attempts.Load(); got != 2 {
			t.Fatalf("%s client: attempts = %d, want 2 (the timeout ends one attempt, not the call)", name, got)
		}
	}
}

func TestTimeoutOnTheSDKClientCoversTheWholeCallIncludingWaits(t *testing.T) {
	server := newAttemptServer(t, alwaysStatus(http.StatusServiceUnavailable, map[string]string{"Retry-After": "5"}))
	cfg := NewConfiguration()
	first := NewAPIClient(cfg)
	second := NewAPIClient(cfg)
	cfg.HTTPClient.Timeout = 300 * time.Millisecond

	for name, apiClient := range map[string]*APIClient{"first": first, "second": second} {
		before := server.attempts.Load()
		elapsed, err := callWithGuard(t, apiClient, server.URL)

		if err == nil || elapsed > 2*time.Second {
			t.Fatalf("%s client: CallAPI() error = %v after %v, want the 300ms timeout to end the call during the 5s wait",
				name, err, elapsed)
		}
		if got := server.attempts.Load() - before; got != 1 {
			t.Fatalf("%s client: attempts = %d, want 1", name, got)
		}
	}
}

func TestAPIClientsSharingAConfigurationShareTheDefaultConnectionPool(t *testing.T) {
	var connections atomic.Int32
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			connections.Add(1)
		}
	}
	server.Start()
	t.Cleanup(server.Close)
	cfg := NewConfiguration()
	first := NewAPIClient(cfg)
	cfg.Retry = &RetryConfig{Disabled: true}
	second := NewAPIClient(cfg)

	for name, apiClient := range map[string]*APIClient{"first": first, "second": second} {
		request, err := http.NewRequest(http.MethodGet, server.URL, nil)
		if err != nil {
			t.Fatalf("http.NewRequest() error = %v", err)
		}
		response, err := apiClient.CallAPI(request)
		if err != nil {
			t.Fatalf("%s client: CallAPI() error = %v", name, err)
		}
		_, _ = io.Copy(io.Discard, response.Body)
		_ = response.Body.Close()
	}

	if got := connections.Load(); got != 1 {
		t.Fatalf("connections opened = %d, want 1 (both API clients reuse the same pooled connection)", got)
	}
}

func TestWaitMinAboveWaitMaxIsClampedToWaitMax(t *testing.T) {
	for _, test := range []struct {
		name             string
		retry            *RetryConfig
		wantMin, wantMax time.Duration
	}{
		{name: "both set", retry: &RetryConfig{WaitMin: 5 * time.Millisecond, WaitMax: 2 * time.Millisecond},
			wantMin: 2 * time.Millisecond, wantMax: 2 * time.Millisecond},
		{name: "only WaitMin set, above the default WaitMax", retry: &RetryConfig{WaitMin: time.Minute},
			wantMin: DefaultRetryWaitMax, wantMax: DefaultRetryWaitMax},
	} {
		t.Run(test.name, func(t *testing.T) {
			retryClient := newRetryableClient(nil, test.retry)

			if retryClient.RetryWaitMin != test.wantMin || retryClient.RetryWaitMax != test.wantMax {
				t.Fatalf("wait bounds = %v, %v, want %v, %v",
					retryClient.RetryWaitMin, retryClient.RetryWaitMax, test.wantMin, test.wantMax)
			}
		})
	}
}
