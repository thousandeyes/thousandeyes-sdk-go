package usage

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/thousandeyes/thousandeyes-sdk-go/v4/client"
)

const (
	configuredToken = "configured-token"
	callToken       = "call-token"
	requestID       = "usage-req"
)

func enterpriseAgentsPage(nextCursor, aid, name string) string {
	next := ""
	if nextCursor != "" {
		next = `,"_links":{"next":{"href":"https://api.thousandeyes.com/v7/usage/units/enterprise-agents?cursor=` + nextCursor + `"}}`
	}
	return `{"breakdowns":[{"aid":"` + aid + `","accountGroupName":"` + name + `"}]` + next + `}`
}

func TestGetEnterpriseAgentsUnitsUsageOptionsExecuteContext(t *testing.T) {
	var requests atomic.Int32
	var requestHooks atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/usage/units/enterprise-agents" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer "+callToken {
			t.Errorf("Authorization = %q", got)
		}
		if got := r.Header.Get("X-Request-ID"); got != requestID {
			t.Errorf("X-Request-ID = %q", got)
		}
		if got := r.Header.Get("Accept"); got != "application/json" {
			t.Errorf("Accept = %q", got)
		}
		n := requests.Add(1)
		if n == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, enterpriseAgentsPage("", "1", "page-1"))
	}))
	t.Cleanup(server.Close)

	cfg := client.NewConfiguration().
		WithServerUrl(server.URL).
		WithAuthToken(configuredToken).
		WithRetry(client.RetryConfig{MaxRetries: 2, WaitMin: time.Millisecond, WaitMax: time.Millisecond}).
		WithMiddleware(client.MiddlewareFuncs{
			RequestFunc: func(r *http.Request) error {
				requestHooks.Add(1)
				if got := r.Header.Get("Authorization"); got != "Bearer "+callToken {
					t.Errorf("middleware Authorization = %q", got)
				}
				if got := r.Header.Get("X-Request-ID"); got != requestID {
					t.Errorf("middleware X-Request-ID = %q", got)
				}
				return nil
			},
			ResponseFunc: func(_ *http.Request, resp *http.Response, err error) (*http.Response, error) {
				return resp, err
			},
		})
	cfg.HTTPClient = server.Client()
	api := (*UsageAPIService)(&client.NewAPIClient(cfg).Common)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	page, resp, err := api.GetEnterpriseAgentsUnitsUsage().
		Options(client.CallOptions{}.
			WithHeader("X-Request-ID", requestID).
			WithBearerToken(callToken).
			WithAccept("application/json")).
		ExecuteContext(ctx)
	if err != nil {
		t.Fatalf("ExecuteContext() error = %v", err)
	}
	if resp == nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %v", resp)
	}
	if got := page.GetBreakdowns()[0].GetAccountGroupName(); got != "page-1" {
		t.Errorf("account group = %q", got)
	}
	if requests.Load() != 2 {
		t.Errorf("HTTP attempts = %d, want 2", requests.Load())
	}
	if requestHooks.Load() != 2 {
		t.Errorf("request hooks = %d, want 2 (once per SDK attempt)", requestHooks.Load())
	}
}

func TestGetEnterpriseAgentsUnitsUsageOptionsPaginated(t *testing.T) {
	var cursors []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer "+callToken {
			t.Errorf("Authorization = %q", got)
		}
		if got := r.Header.Get("X-Request-ID"); got != requestID {
			t.Errorf("X-Request-ID = %q", got)
		}
		cursor := r.URL.Query().Get("cursor")
		cursors = append(cursors, cursor)
		w.Header().Set("Content-Type", "application/json")
		if cursor == "" {
			_, _ = io.WriteString(w, enterpriseAgentsPage("page-2", "1", "page-1"))
			return
		}
		if cursor != "page-2" {
			t.Errorf("cursor = %q, want page-2", cursor)
		}
		_, _ = io.WriteString(w, enterpriseAgentsPage("", "2", "page-2"))
	}))
	t.Cleanup(server.Close)

	cfg := client.NewConfiguration().
		WithServerUrl(server.URL).
		WithAuthToken(configuredToken)
	cfg.HTTPClient = server.Client()
	api := (*UsageAPIService)(&client.NewAPIClient(cfg).Common)

	pager := api.GetEnterpriseAgentsUnitsUsage().
		Options(client.CallOptions{}.
			WithHeader("X-Request-ID", requestID).
			WithBearerToken(callToken)).
		Paginated()

	page1, resp, err := pager.NextPage(context.Background())
	if err != nil {
		t.Fatalf("NextPage() page 1 error = %v", err)
	}
	if resp == nil || page1.GetBreakdowns()[0].GetAccountGroupName() != "page-1" {
		t.Fatalf("page 1 = %#v", page1)
	}
	page2, resp, err := pager.NextPage(context.Background())
	if err != nil {
		t.Fatalf("NextPage() page 2 error = %v", err)
	}
	if resp == nil || page2.GetBreakdowns()[0].GetAccountGroupName() != "page-2" {
		t.Fatalf("page 2 = %#v", page2)
	}
	if _, _, err := pager.NextPage(context.Background()); !errors.Is(err, io.EOF) {
		t.Fatalf("NextPage() after last page error = %v, want EOF", err)
	}
	if len(cursors) != 2 || cursors[0] != "" || cursors[1] != "page-2" {
		t.Fatalf("cursors = %#v, want [\"\", \"page-2\"]", cursors)
	}
}

func TestGetEnterpriseAgentsUnitsUsageOptionsAll(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-Request-ID"); got != requestID {
			t.Errorf("X-Request-ID = %q", got)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer "+callToken {
			t.Errorf("Authorization = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("cursor") == "" {
			_, _ = io.WriteString(w, enterpriseAgentsPage("page-2", "1", "page-1"))
			return
		}
		_, _ = io.WriteString(w, enterpriseAgentsPage("", "2", "page-2"))
	}))
	t.Cleanup(server.Close)

	cfg := client.NewConfiguration().
		WithServerUrl(server.URL).
		WithAuthToken(configuredToken)
	cfg.HTTPClient = server.Client()
	api := (*UsageAPIService)(&client.NewAPIClient(cfg).Common)

	var names []string
	for item, err := range api.GetEnterpriseAgentsUnitsUsage().
		Options(client.CallOptions{}.
			WithHeader("X-Request-ID", requestID).
			WithBearerToken(callToken)).
		All(context.Background()) {
		if err != nil {
			t.Fatalf("All() error = %v", err)
		}
		names = append(names, item.GetAccountGroupName())
	}
	if len(names) != 2 || names[0] != "page-1" || names[1] != "page-2" {
		t.Fatalf("All() names = %#v", names)
	}
}

func TestGetEnterpriseAgentsUnitsUsageOptionsCancel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("cancelled call must not reach the server")
	}))
	t.Cleanup(server.Close)

	cfg := client.NewConfiguration().
		WithServerUrl(server.URL).
		WithAuthToken(configuredToken)
	cfg.HTTPClient = server.Client()
	api := (*UsageAPIService)(&client.NewAPIClient(cfg).Common)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, resp, err := api.GetEnterpriseAgentsUnitsUsage().
		Options(client.CallOptions{}.WithBearerToken(callToken)).
		ExecuteContext(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("ExecuteContext() error = %v, want context.Canceled", err)
	}
	if resp != nil {
		t.Fatalf("response = %#v, want nil", resp)
	}
}

func TestGetEnterpriseAgentsUnitsUsageOptionsConcurrentIsolation(t *testing.T) {
	const tokenA = "token-a"
	const tokenB = "token-b"
	const idA = "req-a"
	const idB = "req-b"

	var mu sync.Mutex
	seen := make(map[string]string)
	var inFlight atomic.Int32
	release := make(chan struct{})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		auth := r.Header.Get("Authorization")
		mu.Lock()
		seen[id] = auth
		mu.Unlock()
		if auth == "Bearer "+configuredToken {
			t.Errorf("call %q used the configured token", id)
		}
		if id == idA && auth == "Bearer "+tokenB {
			t.Errorf("call %q saw the other token", id)
		}
		if id == idB && auth == "Bearer "+tokenA {
			t.Errorf("call %q saw the other token", id)
		}
		if inFlight.Add(1) == 1 {
			timer := time.NewTimer(2 * time.Second)
			select {
			case <-release:
				if !timer.Stop() {
					<-timer.C
				}
			case <-timer.C:
				t.Error("second concurrent request did not arrive")
				return
			}
		} else {
			close(release)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, enterpriseAgentsPage("", "1", id))
	}))
	t.Cleanup(server.Close)

	cfg := client.NewConfiguration().
		WithServerUrl(server.URL).
		WithAuthToken(configuredToken)
	cfg.HTTPClient = server.Client()
	api := (*UsageAPIService)(&client.NewAPIClient(cfg).Common)

	var wg sync.WaitGroup
	wg.Add(2)
	run := func(id, token string) {
		defer wg.Done()
		page, resp, err := api.GetEnterpriseAgentsUnitsUsage().
			Options(client.CallOptions{}.
				WithHeader("X-Request-ID", id).
				WithBearerToken(token)).
			ExecuteContext(context.Background())
		if err != nil {
			t.Errorf("%s ExecuteContext() error = %v", id, err)
			return
		}
		if resp == nil || resp.StatusCode != http.StatusOK {
			t.Errorf("%s status = %v", id, resp)
		}
		if page == nil || page.GetBreakdowns()[0].GetAccountGroupName() != id {
			t.Errorf("%s page = %#v", id, page)
		}
	}
	go run(idA, tokenA)
	go run(idB, tokenB)
	wg.Wait()

	if cfg.AuthToken != configuredToken {
		t.Errorf("AuthToken = %q, want %q", cfg.AuthToken, configuredToken)
	}
	mu.Lock()
	defer mu.Unlock()
	if got := seen[idA]; got != "Bearer "+tokenA {
		t.Errorf("call %q Authorization = %q, want Bearer %s", idA, got, tokenA)
	}
	if got := seen[idB]; got != "Bearer "+tokenB {
		t.Errorf("call %q Authorization = %q, want Bearer %s", idB, got, tokenB)
	}
	if len(seen) != 2 {
		t.Errorf("seen = %#v, want two concurrent calls", seen)
	}
}
