package client

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// testProxy is a forward proxy. Plain HTTP requests are answered by the proxy
// itself; CONNECT requests are tunneled to the target, as for HTTPS.
type testProxy struct {
	*httptest.Server
	requests atomic.Int32
	connects atomic.Int32
	target   atomic.Value
}

func newTestProxy(t *testing.T) *testProxy {
	t.Helper()
	proxy := &testProxy{}
	proxy.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxy.target.Store(r.Host)
		if r.Method != http.MethodConnect {
			proxy.requests.Add(1)
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, "answered by proxy")
			return
		}
		proxy.connects.Add(1)
		destination, err := net.Dial("tcp", r.Host)
		if err != nil {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		connection, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			_ = destination.Close()
			return
		}
		_, _ = io.WriteString(connection, "HTTP/1.1 200 Connection established\r\n\r\n")
		go func() {
			_, _ = io.Copy(destination, connection)
			_ = destination.Close()
		}()
		_, _ = io.Copy(connection, destination)
		_ = connection.Close()
	}))
	t.Cleanup(proxy.Close)
	return proxy
}

// newTLSTestServer starts an HTTPS server and returns a pool that trusts it.
func newTLSTestServer(t *testing.T, handler http.HandlerFunc) (*httptest.Server, *x509.CertPool) {
	t.Helper()
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)
	roots := x509.NewCertPool()
	roots.AddCert(server.Certificate())
	return server, roots
}

func okHandler(hits *atomic.Int32) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusOK)
	}
}

// customClient builds an http.Client the way the README describes: a clone of
// the default transport with caller-chosen settings.
func customClient(configure func(*http.Transport)) (*http.Client, *countingRoundTripper) {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	configure(transport)
	counter := &countingRoundTripper{next: transport}
	return &http.Client{Transport: counter}, counter
}

type countingRoundTripper struct {
	trips atomic.Int32
	next  http.RoundTripper
}

func (c *countingRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	c.trips.Add(1)
	return c.next.RoundTrip(request)
}

func apiClientWith(httpClient *http.Client, retry *RetryConfig) *APIClient {
	cfg := NewConfiguration()
	cfg.HTTPClient = httpClient
	cfg.Retry = retry
	return NewAPIClient(cfg)
}

func TestCustomClientSendsPlainHTTPRequestsThroughTheProxy(t *testing.T) {
	proxy := newTestProxy(t)
	proxyURL, _ := url.Parse(proxy.URL)
	httpClient, _ := customClient(func(transport *http.Transport) { transport.Proxy = http.ProxyURL(proxyURL) })

	response, err := call(t, apiClientWith(httpClient, nil), context.Background(),
		http.MethodGet, "http://api.example.test/v7/agents", "")

	if err != nil || response.StatusCode != http.StatusOK {
		t.Fatalf("CallAPI() = %v, %v, want 200 from the proxy", response, err)
	}
	if proxy.requests.Load() != 1 || proxy.target.Load() != "api.example.test" {
		t.Fatalf("proxy requests = %d for %v, want 1 for api.example.test", proxy.requests.Load(), proxy.target.Load())
	}
}

func TestCustomClientTunnelsHTTPSRequestsThroughTheProxy(t *testing.T) {
	var hits atomic.Int32
	server, roots := newTLSTestServer(t, okHandler(&hits))
	proxy := newTestProxy(t)
	proxyURL, _ := url.Parse(proxy.URL)
	httpClient, _ := customClient(func(transport *http.Transport) {
		transport.Proxy = http.ProxyURL(proxyURL)
		transport.TLSClientConfig = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
	})

	response, err := call(t, apiClientWith(httpClient, nil), context.Background(), http.MethodGet, server.URL, "")

	if err != nil || response.StatusCode != http.StatusOK {
		t.Fatalf("CallAPI() = %v, %v, want 200 from the HTTPS server", response, err)
	}
	if proxy.connects.Load() != 1 || hits.Load() != 1 {
		t.Fatalf("proxy CONNECTs = %d, server hits = %d, want 1 and 1", proxy.connects.Load(), hits.Load())
	}
}

func TestCustomCATrustsTheServer(t *testing.T) {
	var hits atomic.Int32
	server, roots := newTLSTestServer(t, okHandler(&hits))
	httpClient, _ := customClient(func(transport *http.Transport) {
		transport.TLSClientConfig = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
	})

	response, err := call(t, apiClientWith(httpClient, nil), context.Background(), http.MethodGet, server.URL, "")

	if err != nil || response.StatusCode != http.StatusOK || hits.Load() != 1 {
		t.Fatalf("CallAPI() = %v, %v, want 200 from a server signed by the custom CA", response, err)
	}
}

func TestUntrustedServerCertificateIsRejectedWithoutRetry(t *testing.T) {
	var hits atomic.Int32
	server, _ := newTLSTestServer(t, okHandler(&hits))
	httpClient, counter := customClient(func(*http.Transport) {})

	_, err := call(t, apiClientWith(httpClient, nil), context.Background(), http.MethodGet, server.URL, "")

	var unknownAuthority x509.UnknownAuthorityError
	if !errors.As(err, &unknownAuthority) {
		t.Fatalf("CallAPI() error = %v, want an unknown certificate authority error", err)
	}
	if counter.trips.Load() != 1 || hits.Load() != 0 {
		t.Fatalf("attempts = %d, server hits = %d, want 1 attempt and no request reaching the server",
			counter.trips.Load(), hits.Load())
	}
}

func TestTLSServerNameIsVerified(t *testing.T) {
	var hits atomic.Int32
	// The test server certificate is valid for example.com and 127.0.0.1.
	server, roots := newTLSTestServer(t, okHandler(&hits))

	for _, test := range []struct {
		serverName string
		wantOK     bool
	}{
		{serverName: "example.com", wantOK: true},
		{serverName: "api.other.test", wantOK: false},
	} {
		httpClient, counter := customClient(func(transport *http.Transport) {
			transport.TLSClientConfig = &tls.Config{RootCAs: roots, ServerName: test.serverName, MinVersion: tls.VersionTLS12}
		})

		response, err := call(t, apiClientWith(httpClient, nil), context.Background(), http.MethodGet, server.URL, "")

		if test.wantOK && (err != nil || response.StatusCode != http.StatusOK) {
			t.Fatalf("ServerName %q: CallAPI() = %v, %v, want 200", test.serverName, response, err)
		}
		var hostnameError x509.HostnameError
		if !test.wantOK && (!errors.As(err, &hostnameError) || counter.trips.Load() != 1) {
			t.Fatalf("ServerName %q: CallAPI() error = %v after %d attempts, want one hostname verification error",
				test.serverName, err, counter.trips.Load())
		}
	}
}

func TestClientCertificateIsPresentedToTheServer(t *testing.T) {
	certificate, certificateRoots := newClientCertificate(t)
	var hits atomic.Int32
	server := httptest.NewUnstartedServer(okHandler(&hits))
	server.TLS = &tls.Config{ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: certificateRoots, MinVersion: tls.VersionTLS12}
	server.StartTLS()
	t.Cleanup(server.Close)
	roots := x509.NewCertPool()
	roots.AddCert(server.Certificate())

	withCertificate, _ := customClient(func(transport *http.Transport) {
		transport.TLSClientConfig = &tls.Config{RootCAs: roots, Certificates: []tls.Certificate{certificate}, MinVersion: tls.VersionTLS12}
	})
	response, err := call(t, apiClientWith(withCertificate, nil), context.Background(), http.MethodGet, server.URL, "")
	if err != nil || response.StatusCode != http.StatusOK || hits.Load() != 1 {
		t.Fatalf("with client certificate: CallAPI() = %v, %v, want 200", response, err)
	}

	withoutCertificate, _ := customClient(func(transport *http.Transport) {
		transport.TLSClientConfig = &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
	})
	_, err = call(t, apiClientWith(withoutCertificate, &RetryConfig{Disabled: true}), context.Background(),
		http.MethodGet, server.URL, "")
	if err == nil || hits.Load() != 1 {
		t.Fatalf("without client certificate: CallAPI() error = %v, want the server to reject the connection", err)
	}
}

func TestResponseHeaderTimeoutAppliesToEachAttempt(t *testing.T) {
	var hits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		select {
		case <-time.After(2 * time.Second):
		case <-r.Context().Done():
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)
	httpClient, counter := customClient(func(transport *http.Transport) {
		transport.ResponseHeaderTimeout = 50 * time.Millisecond
	})

	started := time.Now()
	_, err := call(t, apiClientWith(httpClient, fastRetry(1)), context.Background(), http.MethodGet, server.URL, "")

	if err == nil || !strings.Contains(err.Error(), "timeout awaiting response headers") {
		t.Fatalf("CallAPI() error = %v, want a response header timeout", err)
	}
	if counter.trips.Load() != 2 {
		t.Fatalf("attempts = %d, want 2 (the timeout applies to each attempt, then one retry)", counter.trips.Load())
	}
	if elapsed := time.Since(started); elapsed > time.Second {
		t.Fatalf("CallAPI() took %v, want both attempts to time out after about 50ms each", elapsed)
	}
}

func TestSuppliedTransportSettingsAreKept(t *testing.T) {
	var hits atomic.Int32
	server, roots := newTLSTestServer(t, okHandler(&hits))
	tlsConfig := &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSClientConfig = tlsConfig
	transport.ResponseHeaderTimeout = 5 * time.Second
	transport.IdleConnTimeout = 45 * time.Second
	transport.MaxIdleConnsPerHost = 3
	httpClient := &http.Client{Transport: transport, Timeout: 20 * time.Second}
	apiClient := apiClientWith(httpClient, nil)

	response, err := call(t, apiClient, context.Background(), http.MethodGet, server.URL, "")

	if err != nil || response.StatusCode != http.StatusOK {
		t.Fatalf("CallAPI() = %v, %v, want 200", response, err)
	}
	if httpClient.Transport != transport || httpClient.Timeout != 20*time.Second || transport.TLSClientConfig != tlsConfig ||
		transport.ResponseHeaderTimeout != 5*time.Second || transport.IdleConnTimeout != 45*time.Second ||
		transport.MaxIdleConnsPerHost != 3 || tlsConfig.InsecureSkipVerify {
		t.Fatalf("the supplied client or transport settings were changed")
	}
}

// newClientCertificate returns a self-signed client certificate and a pool
// that trusts it.
func newClientCertificate(t *testing.T) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	template := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "sdk-test-client"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create certificate: %v", err)
	}
	parsed, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatalf("parse certificate: %v", err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(parsed)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: parsed}, pool
}
