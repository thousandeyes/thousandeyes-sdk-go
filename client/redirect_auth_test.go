package client

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func TestRedirectAuthorizationForwarding(t *testing.T) {
	const token = "redirect-secret"

	t.Run("parent to subdomain", func(t *testing.T) {
		hits, auth := map[string]int{}, map[string]string{}
		server := redirectServer(t, hits, auth, "/to-sub", "api.example.test", "/landed")
		middlewareCalls := callRedirect(t, server, "example.test", "/to-sub", token, nil)
		if middlewareCalls != 1 {
			t.Fatalf("middleware calls = %d, want 1", middlewareCalls)
		}
		if hits["/landed"] != 1 {
			t.Fatalf("landed hits = %d, want 1", hits["/landed"])
		}
		if auth["/landed"] != "Bearer "+token {
			t.Fatalf("subdomain Authorization = %q, want the parent token", auth["/landed"])
		}
	})

	t.Run("subdomain to parent", func(t *testing.T) {
		hits, auth := map[string]int{}, map[string]string{}
		server := redirectServer(t, hits, auth, "/to-parent", "example.test", "/landed")
		callRedirect(t, server, "api.example.test", "/to-parent", token, nil)
		if hits["/landed"] != 1 {
			t.Fatalf("landed hits = %d, want 1", hits["/landed"])
		}
		if auth["/landed"] != "" {
			t.Fatalf("parent Authorization = %q, want it omitted", auth["/landed"])
		}
		if strings.Contains(auth["/landed"], token) {
			t.Fatal("SDK reattached Authorization on the parent")
		}
	})

	t.Run("ErrUseLastResponse does not rerun hooks", func(t *testing.T) {
		hits, auth := map[string]int{}, map[string]string{}
		server := redirectServer(t, hits, auth, "/to-sub", "api.example.test", "/landed")
		var middlewareCalls atomic.Int32
		cfg := NewConfiguration().WithAuthToken(token)
		cfg.Retry = &RetryConfig{Disabled: true}
		cfg.HTTPClient = &http.Client{
			Transport: fixedDialTransport(server),
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
		cfg.WithMiddleware(MiddlewareFuncs{
			RequestFunc: func(req *http.Request) error {
				middlewareCalls.Add(1)
				req.Header.Set("Authorization", "Bearer "+token)
				return nil
			},
		})
		api := NewAPIClient(cfg)
		req := redirectRequest(t, api, server, "example.test", "/to-sub")
		resp, err := api.CallAPI(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusFound {
			t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusFound)
		}
		resp.Body.Close()
		if middlewareCalls.Load() != 1 {
			t.Fatalf("middleware calls = %d, want 1", middlewareCalls.Load())
		}
		if hits["/landed"] != 0 {
			t.Fatalf("landed hits = %d, want 0", hits["/landed"])
		}
		if auth["/landed"] != "" {
			t.Fatalf("landed Authorization = %q, want empty", auth["/landed"])
		}
	})

	t.Run("CheckRedirect stops the redirect", func(t *testing.T) {
		hits, auth := map[string]int{}, map[string]string{}
		server := redirectServer(t, hits, auth, "/to-sub", "api.example.test", "/landed")
		stop := errors.New("stop redirect")
		api := redirectClient(t, server, token, func(*http.Request, []*http.Request) error {
			return stop
		})
		req := redirectRequest(t, api, server, "example.test", "/to-sub")
		resp, err := api.CallAPI(req)
		if resp != nil {
			t.Fatal("stopped redirect returned a response")
		}
		if !errors.Is(err, stop) {
			t.Fatalf("error = %v, want the CheckRedirect error", err)
		}
		if hits["/landed"] != 0 {
			t.Fatalf("landed hits = %d, want 0", hits["/landed"])
		}
	})

	t.Run("CheckRedirect removes Authorization", func(t *testing.T) {
		hits, auth := map[string]int{}, map[string]string{}
		server := redirectServer(t, hits, auth, "/to-sub", "api.example.test", "/landed")
		var sawRedirect atomic.Int32
		api := redirectClient(t, server, token, func(req *http.Request, via []*http.Request) error {
			sawRedirect.Add(1)
			if len(via) > 0 && !strings.EqualFold(req.URL.Hostname(), via[0].URL.Hostname()) {
				req.Header.Del("Authorization")
			}
			return nil
		})
		req := redirectRequest(t, api, server, "example.test", "/to-sub")
		resp, err := api.CallAPI(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if sawRedirect.Load() != 1 {
			t.Fatalf("CheckRedirect calls = %d, want 1", sawRedirect.Load())
		}
		if auth["/landed"] != "" {
			t.Fatalf("subdomain Authorization = %q, want it removed", auth["/landed"])
		}
	})

	t.Run("custom client is preserved", func(t *testing.T) {
		hits, auth := map[string]int{}, map[string]string{}
		server := redirectServer(t, hits, auth, "/to-sub", "api.example.test", "/landed")
		transport := fixedDialTransport(server)
		caller := &http.Client{Transport: transport}
		cfg := NewConfiguration().WithAuthToken(token)
		cfg.Retry = &RetryConfig{Disabled: true}
		cfg.HTTPClient = caller
		api := NewAPIClient(cfg)
		if caller.Transport != transport {
			t.Fatal("NewAPIClient replaced the caller transport")
		}
		req := redirectRequest(t, api, server, "example.test", "/to-sub")
		resp, err := api.CallAPI(req)
		if err != nil {
			t.Fatal(err)
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if caller.Transport != transport {
			t.Fatal("the call replaced the caller transport")
		}
	})
}

func TestCheckRedirectKeepsTheTenRedirectCap(t *testing.T) {
	var hits atomic.Int32
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		http.Redirect(w, r, server.URL+"/again", http.StatusFound)
	}))
	t.Cleanup(server.Close)

	cfg := NewConfiguration()
	cfg.Retry = &RetryConfig{Disabled: true}
	cfg.HTTPClient = &http.Client{
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("stopped after 10 redirects")
			}
			if len(via) > 0 && !strings.EqualFold(req.URL.Hostname(), via[0].URL.Hostname()) {
				req.Header.Del("Authorization")
			}
			return nil
		},
	}
	api := NewAPIClient(cfg)
	req, err := api.PrepareRequest(server.URL+"/start", http.MethodGet, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := api.CallAPI(req)
	if resp != nil {
		t.Fatal("the eleventh redirect was followed")
	}
	if err == nil || !strings.Contains(err.Error(), "stopped after 10 redirects") {
		t.Fatalf("error = %v", err)
	}
	if got := hits.Load(); got != 10 {
		t.Fatalf("requests = %d, want 10", got)
	}
}

func redirectServer(t *testing.T, hits map[string]int, auth map[string]string, fromPath, toHost, toPath string) *httptest.Server {
	t.Helper()
	var mu sync.Mutex
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		hits[r.URL.Path]++
		auth[r.URL.Path] = r.Header.Get("Authorization")
		mu.Unlock()
		if r.URL.Path == fromPath {
			target := "http://" + toHost + ":" + serverPort(server) + toPath
			http.Redirect(w, r, target, http.StatusFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	return server
}

func redirectClient(t *testing.T, server *httptest.Server, token string, check func(*http.Request, []*http.Request) error) *APIClient {
	t.Helper()
	cfg := NewConfiguration().WithAuthToken(token)
	cfg.Retry = &RetryConfig{Disabled: true}
	cfg.HTTPClient = &http.Client{
		Transport:     fixedDialTransport(server),
		CheckRedirect: check,
	}
	return NewAPIClient(cfg)
}

func callRedirect(t *testing.T, server *httptest.Server, host, path, token string, check func(*http.Request, []*http.Request) error) int32 {
	t.Helper()
	var middlewareCalls atomic.Int32
	cfg := NewConfiguration().WithAuthToken(token)
	cfg.Retry = &RetryConfig{Disabled: true}
	cfg.HTTPClient = &http.Client{
		Transport:     fixedDialTransport(server),
		CheckRedirect: check,
	}
	cfg.WithMiddleware(MiddlewareFuncs{
		RequestFunc: func(*http.Request) error {
			middlewareCalls.Add(1)
			return nil
		},
	})
	api := NewAPIClient(cfg)
	req := redirectRequest(t, api, server, host, path)
	resp, err := api.CallAPI(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return middlewareCalls.Load()
}

func redirectRequest(t *testing.T, api *APIClient, server *httptest.Server, host, path string) *http.Request {
	t.Helper()
	target := "http://" + host + ":" + serverPort(server) + path
	req, err := api.PrepareRequest(target, http.MethodGet, nil, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return req
}

func fixedDialTransport(server *httptest.Server) *http.Transport {
	return &http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
		},
	}
}

func serverPort(server *httptest.Server) string {
	_, port, _ := net.SplitHostPort(server.Listener.Addr().String())
	return port
}
