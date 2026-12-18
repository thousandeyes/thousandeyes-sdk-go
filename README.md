[![Go Reference](https://pkg.go.dev/badge/github.com/thousandeyes/thousandeyes-sdk-go/v5.svg)](https://pkg.go.dev/github.com/thousandeyes/thousandeyes-sdk-go/v5)
[![Release](https://img.shields.io/github/v/release/thousandeyes/thousandeyes-sdk-go?include_prereleases&sort=semver)](https://github.com/thousandeyes/thousandeyes-sdk-go/releases)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](./LICENSE)

# ThousandEyes Go SDK

## Description

`thousandeyes-sdk-go` provides generated Go clients for the
[ThousandEyes API v7](https://developer.cisco.com/docs/thousandeyes/v7/).
Each API domain is exposed as a separate package and uses the shared `client`
package for authentication, configuration, HTTP execution, and retries.

This project is maintained by the ThousandEyes team at Cisco. The v5 module
uses Go semantic import versioning through the `/v5` module path. Pin an exact
release when you need reproducible builds, and review the
[release notes](https://github.com/thousandeyes/thousandeyes-sdk-go/releases)
before upgrading.

## Installation and usage

### Requirements

The module's `go` directive is 1.23 and its suggested toolchain is Go 1.24.8,
as declared in [`go.mod`](./go.mod).

### Install the module

Add the v5 module to your project:

```sh
go get github.com/thousandeyes/thousandeyes-sdk-go/v5@latest
```

For reproducible builds, replace `latest` with a specific v5 release tag.
Import the shared client and the package for the API domain you need:

```go
import (
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/administrative"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
)
```

### API packages

Use the module installation above. Each published API domain includes generated
endpoint and model documentation:

- [Administrative](./administrative/README.md)
- [Agents](./agents/README.md)
- [Alerts](./alerts/README.md)
- [BGP monitors](./bgpmonitors/README.md)
- [Connectors](./connectors/README.md)
- [Credentials](./credentials/README.md)
- [Dashboards](./dashboards/README.md)
- [Emulation](./emulation/README.md)
- [Endpoint agents](./endpointagents/README.md)
- [Endpoint instant tests](./endpointinstanttests/README.md)
- [Endpoint labels](./endpointlabels/README.md)
- [Endpoint test results](./endpointtestresults/README.md)
- [Endpoint tests](./endpointtests/README.md)
- [Event detection](./eventdetection/README.md)
- [Instant tests](./instanttests/README.md)
- [Internet Insights](./internetinsights/README.md)
- [Snapshots](./snapshots/README.md)
- [Tags](./tags/README.md)
- [Test results](./testresults/README.md)
- [Tests](./tests/README.md)
- [Usage](./usage/README.md)

### Authenticate and call an API

ThousandEyes API v7 uses bearer token authentication. Load tokens from an
environment variable or secret manager and never commit them to source control,
examples, fixtures, or logs.

The following example lists roles from the Administrative API:

```go
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/thousandeyes/thousandeyes-sdk-go/v5/administrative"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
)

func main() {
	token := os.Getenv("TE_TOKEN")
	if token == "" {
		log.Fatal("TE_TOKEN is required")
	}

	configuration := client.NewConfiguration().WithAuthToken(token)
	apiClient := client.NewAPIClient(configuration)
	rolesAPI := (*administrative.RolesAPIService)(&apiClient.Common)

	request := rolesAPI.GetRoles()
	if aid := os.Getenv("TE_AID"); aid != "" {
		request = request.Aid(aid)
	}

	roles, response, err := request.Execute()
	if err != nil {
		if response != nil {
			log.Fatalf("list roles failed with %s: %v", response.Status, err)
		}
		log.Fatalf("list roles failed before receiving a response: %v", err)
	}

	fmt.Printf("received %d roles\n", len(roles.GetRoles()))
}
```

`client.NewConfiguration()` defaults to
`https://api.thousandeyes.com/v7`. Configuration methods can provide a token or
different API v7 endpoint, while fields on the configuration allow a custom
HTTP client, retry settings, context, and user agent. Create and reuse a configured API client;
do not modify its configuration while requests are in flight.

`Debug` is disabled by default and should remain disabled in production. When
enabled, it dumps complete HTTP requests and responses, including payloads.
Common credential fields and authentication or cookie headers are redacted, but
URLs, other headers, and payloads can still contain sensitive API data. Treat
debug logs as sensitive and review them before persisting or sharing them.

Account-group context is optional and is set per request with `.Aid(aid)` on
operations that support it. The example reads it from `TE_AID` when present.

### Migrating from v4

Change imports from `github.com/thousandeyes/thousandeyes-sdk-go/v4` to
`github.com/thousandeyes/thousandeyes-sdk-go/v5`. For FTP server test updates,
replace `.FtpServerTestRequest(...)` with `.UpdateFtpServerTestRequest(...)`
and construct an `UpdateFtpServerTestRequest`. Its agents use
`[]TestAgentWithSourceIpRequest`, and its password is optional: set it explicitly
when it should be sent. See the [FTP server tests documentation](./tests/docs/FTPServerTestsAPI.md).

### Migrating from v2 or v3

Version 4 uses the `/v4` import path and removes the Streaming package.
Endpoint test result and alert rule list models have also changed; update affected
model types and accessors when migrating from v3.

The generated API v7 client is not a drop-in replacement for the
hand-written v2 API v6 client. Expect to update imports and API calls:

| v2 | v4 |
| --- | --- |
| Module path ends in `/v2` | Module path ends in `/v4` |
| One root `thousandeyes` package | Shared `client` plus one package per API domain |
| Default endpoint is `https://api.thousandeyes.com/v6` | Default endpoint is `https://api.thousandeyes.com/v7` |
| `thousandeyes.NewClient(&thousandeyes.ClientOptions{AuthToken: token, AccountID: aid})` | `client.NewAPIClient(client.NewConfiguration().WithAuthToken(token))` |
| `AccountID` applies to all client calls | `.Aid(aid)` sets account context on each supported request |
| `sdk.GetRoles()` returns a model and error | `rolesAPI.GetRoles().Execute()` also returns the HTTP response |

Review the generated README and endpoint documentation for each API package.
API v7 model and method names may not have direct v2 equivalents.

### Pagination

Cursor-paginated request types expose `.Paginated()`. The returned pager fetches
one page at a time with `NextPage(ctx)` and reports whether another page may be
available through `HasMorePages()`. Use `.Cursor(value)` before `.Paginated()`
when you need to start from a known cursor.

When the response's item collection is known, the request also exposes
`.All(ctx)`. It returns a lazy, single-use iterator that follows `_links.next`,
stops fetching when the caller stops iterating, and yields an error if a page
cannot be retrieved:

```go
func listAllUserEvents(
	ctx context.Context,
	api *administrative.UserEventsAPIService,
) error {
	request := api.GetUserEvents().Window("1d")
	for event, err := range request.All(ctx) {
		if err != nil {
			return fmt.Errorf("list user events: %w", err)
		}
		fmt.Printf("event: %+v\n", event)
	}
	return nil
}
```

The pager rejects `_links.next` continuations with missing, empty, duplicate,
or previously seen cursor values instead of silently looping or restarting
pagination.

### Errors and retries

Generated `Execute` methods return a decoded model, an `*http.Response`, and an
`error`. Check the error before using the model. The response can be nil when a
request fails before the server responds or retry attempts are exhausted.

#### Default retry behavior

By default, the shared client retries a request up to 4 times (5 attempts in
total) when:

- The request fails before a response is received, for example because a
  connection is refused or reset. Errors that a retry cannot fix are not
  retried: too many redirects, an unsupported URL scheme, an invalid header,
  and TLS certificate verification failures.
- The server returns `429 Too Many Requests`.
- The server returns a 5xx status other than `501 Not Implemented`.

Retries apply to every HTTP method, including generated mutation operations
(`POST`, `PUT`, `PATCH`, and `DELETE`). The client keeps the request body in
memory and sends the complete original body and headers on each attempt. A
mutation can succeed on the server even when the client sees a connection error
or a 5xx response, so design non-idempotent workflows to tolerate an ambiguous
result and a repeated request.

Before each retry, the client waits as follows:

1. If the attempt failed without an HTTP response, for example because the
   connection was refused or reset, the client retries immediately, without
   waiting. The `WaitMin` and `WaitMax` settings do not apply to this case.
2. On `429` and `503` responses, for the time in a valid `Retry-After` header
   (seconds or an HTTP date).
3. Otherwise, until the time in the first valid rate-limit reset header, in
   this order: `x-organization-rate-limit-reset`, then
   `x-instant-test-rate-limit-reset`. The value is a Unix timestamp in seconds.
   When both headers are valid, the organization header wins.
4. Otherwise, with exponential backoff that starts at 1 second and is capped at
   30 seconds.

Missing or invalid header values, such as text, negative or out-of-range
numbers, or a reset value with surrounding spaces, are ignored and the next rule
applies. A `Retry-After` date or reset time in the past means the client retries
without waiting. Waits directed by the server are not capped at 30 seconds, so
the server can ask the client to wait longer.

Use a context deadline to limit the total time of a call. When the request
context is canceled or its deadline passes, the client stops waiting, does not
start another attempt, and returns the context error, which you can check with
`errors.Is(err, context.DeadlineExceeded)` or `errors.Is(err, context.Canceled)`.
When all attempts fail, the call returns a nil response and an error that
contains `giving up after N attempt(s)`, followed by the last error when the
attempt failed without a response.

#### Configure retries

Set `Configuration.Retry`, or use `WithRetry`, before creating the API client.
Unset fields keep the defaults:

```go
configuration := client.NewConfiguration().
	WithAuthToken(token).
	WithRetry(client.RetryConfig{
		MaxRetries: 2,
		WaitMin:    500 * time.Millisecond,
		WaitMax:    10 * time.Second,
	})
apiClient := client.NewAPIClient(configuration)
```

| Field | Default | Description |
| --- | --- | --- |
| `Disabled` | `false` | Send each request once, without the SDK retry layer. `429` and `503` responses are returned to the caller. |
| `MaxRetries` | `4` | Maximum number of retries after the first attempt. Zero uses the default; use `Disabled` to turn retries off. |
| `WaitMin`, `WaitMax` | `1s`, `30s` | Bounds of the exponential backoff (rule 4 above). If `WaitMin` is greater than `WaitMax`, `WaitMin` is lowered to `WaitMax`. They do not apply to failures without a response, and they do not cap waits directed by the server. |
| `CheckRetry` | `client.DefaultRetryPolicy` | Decides whether to retry. The default backoff still applies. |
| `Backoff` | `client.ThousandEyesBackoff` | Decides how long to wait. Replaces all of the default backoff, including its header handling. |

A custom `CheckRetry` replaces only the decision of whether to retry. For
example, to stop retrying server errors while still retrying connection
failures and `429` responses:

```go
retry := client.RetryConfig{
	CheckRetry: func(ctx context.Context, resp *http.Response, err error) (bool, error) {
		if err == nil && resp.StatusCode >= http.StatusInternalServerError {
			return false, nil
		}
		return client.DefaultRetryPolicy(ctx, resp, err)
	},
}
```

Even with a custom `CheckRetry`, the client never starts another attempt after
the request context is canceled or its deadline passes.

A custom `Backoff` replaces all of the default wait logic. To keep the default
behavior but ignore a header family, remove those headers from a copy of the
response and call `client.ThousandEyesBackoff`. For example, to ignore the
rate-limit reset headers:

```go
func ignoreRateLimitResetHeaders(min, max time.Duration, attempt int, resp *http.Response) time.Duration {
	if resp != nil {
		withoutReset := *resp
		withoutReset.Header = resp.Header.Clone()
		withoutReset.Header.Del("x-organization-rate-limit-reset")
		withoutReset.Header.Del("x-instant-test-rate-limit-reset")
		resp = &withoutReset
	}
	return client.ThousandEyesBackoff(min, max, attempt, resp)
}
```

To ignore `Retry-After` instead, delete that header in the same way.

#### Retries with a custom HTTP client

Retries stay enabled when you set `Configuration.HTTPClient`. The SDK sends each
attempt through your client and does not modify the client or its transport.
The retry layer does not close your client's idle connections either, so you
can share its connection pool with other code.

`NewAPIClient` sets `Configuration.HTTPClient` to an HTTP client created by the
SDK, which adds the SDK layer around yours. Every API client created from the
same configuration sends through that HTTP client, so a change made through
`GetConfig().HTTPClient`, such as a new `Timeout`, applies to all of them. Each
API client keeps the `Retry` settings it was created with, and the retry layer
is never added twice. Other configuration fields, such as `AuthToken`, are also
shared, so a refreshed token applies to all of them. If you replace
`HTTPClient` through `GetConfig()` with an `http.Client` that the SDK did not
create, requests go through that client as-is, without SDK retries. If you
replace it with the `HTTPClient` of another configuration, which the SDK
created, requests go through that client but use the retry settings of the API
client that sends them, not those of the other configuration.

Timeouts apply at two levels:

- The `Timeout` of your own client applies to each attempt. A timed-out attempt
  can be retried.
- A `Timeout` set on the HTTP client the SDK puts in
  `Configuration.HTTPClient` covers the whole call, including retries and the
  waits between them, for every API client that uses the configuration. A
  context deadline does the same for a single call.

With `Disabled: true`, each request is sent once through your client.
Redirects behave as in earlier versions: if your client's `CheckRedirect`
returns `http.ErrUseLastResponse`, the SDK still follows the redirect.

If your client or its transport also retries requests, the attempts multiply.
For example, a transport that tries each request 3 times behind the SDK's 5
attempts can send up to 15 requests. Keep retries in one layer.

#### Logging and observing attempts

`Debug` logs the request once before it is sent and the final response once,
not each retry attempt. Separately, the retry layer writes a line to standard
error for each request and each retry. The SDK does not provide request or
response middleware. To observe every attempt, for example for metrics or
tracing, wrap the transport of a custom HTTP client; it runs once per attempt.

The transport of `Configuration.HTTPClient` is no longer a
`*retryablehttp.RoundTripper`, so code that type-asserts it to set retry hooks
such as `RequestLogHook` or `ResponseLogHook` no longer works. Use a custom
transport as described above. Attempt-level hooks in the SDK are planned
separately (CP-4719).

### Custom HTTP client: proxy, TLS, and timeouts

By default, the SDK uses a pooled HTTP client that:

- Uses the proxy from the `HTTPS_PROXY`, `HTTP_PROXY`, and `NO_PROXY`
  environment variables.
- Verifies server certificates and host names against the system certificate
  pool.
- Uses a 30-second connection timeout, a 10-second TLS handshake timeout, and
  keeps idle connections for 90 seconds.

For other proxy, TLS, or timeout settings, build your own `http.Client` and set
it in `Configuration.HTTPClient`. The SDK has no separate proxy or TLS options.

The following complete program builds such a client and lists agents with it.
It reads each setting from an environment variable; leave a variable unset when
you do not need that setting:

| Variable | Setting |
| --- | --- |
| `TE_TOKEN` | API token (required) |
| `TE_AID` | Account group ID (optional) |
| `TE_PROXY_URL` | Proxy URL: `http://` or `https://`, optionally with `user:password@` |
| `TE_CA_BUNDLE` | PEM file with extra CA certificates to trust |
| `TE_CLIENT_CERT`, `TE_CLIENT_KEY` | PEM client certificate and private key, when the server requires mutual TLS |
| `TE_TLS_SERVER_NAME` | Name to verify in the server certificate, when it differs from the host you connect to |

Go uses the same TLS settings for the connection to an `https://` proxy and to
the API. With an `https://` proxy, the server name and the client certificate
also apply to the proxy connection, so set `TE_TLS_SERVER_NAME`,
`TE_CLIENT_CERT`, and `TE_CLIENT_KEY` only with an `http://` proxy or without a
proxy. A CA bundle can include the CAs for both the proxy and the API.

```go
package main

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/thousandeyes/thousandeyes-sdk-go/v5/agents"
	"github.com/thousandeyes/thousandeyes-sdk-go/v5/client"
)

// httpClientOptions holds the optional settings for the custom HTTP client.
// Leave a field empty when you do not need it.
type httpClientOptions struct {
	ProxyURL       string
	CABundleFile   string
	ClientCertFile string
	ClientKeyFile  string
	TLSServerName  string
}

func newHTTPClient(options httpClientOptions) (*http.Client, error) {
	// Start from Go's default transport. Without a Proxy setting below, it keeps
	// using the proxy environment variables.
	transport := http.DefaultTransport.(*http.Transport).Clone()

	// Proxy: an http:// or https:// URL, optionally with user:password@.
	if options.ProxyURL != "" {
		proxy, err := url.Parse(options.ProxyURL)
		if err != nil {
			return nil, fmt.Errorf("parse proxy URL: %w", err)
		}
		transport.Proxy = http.ProxyURL(proxy)
	}

	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS12,
		// Empty means: verify the host in the request URL.
		ServerName: options.TLSServerName,
	}

	// Custom CA bundle, for example for a TLS-inspecting proxy. These CAs are
	// trusted in addition to the system certificate pool.
	if options.CABundleFile != "" {
		roots, err := x509.SystemCertPool()
		if err != nil {
			roots = x509.NewCertPool()
		}
		bundle, err := os.ReadFile(options.CABundleFile)
		if err != nil {
			return nil, fmt.Errorf("read CA bundle: %w", err)
		}
		if !roots.AppendCertsFromPEM(bundle) {
			return nil, errors.New("CA bundle contains no PEM certificates")
		}
		tlsConfig.RootCAs = roots
	}

	// Client certificate and key, when the server requires mutual TLS.
	if options.ClientCertFile != "" || options.ClientKeyFile != "" {
		certificate, err := tls.LoadX509KeyPair(options.ClientCertFile, options.ClientKeyFile)
		if err != nil {
			return nil, fmt.Errorf("load client certificate: %w", err)
		}
		tlsConfig.Certificates = []tls.Certificate{certificate}
	}
	transport.TLSClientConfig = tlsConfig

	// Timeouts and connection reuse.
	transport.DialContext = (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext
	transport.TLSHandshakeTimeout = 10 * time.Second
	transport.ResponseHeaderTimeout = 30 * time.Second
	transport.IdleConnTimeout = 90 * time.Second
	transport.MaxIdleConns = 100
	transport.MaxIdleConnsPerHost = 10

	return &http.Client{Transport: transport, Timeout: 60 * time.Second}, nil
}

func main() {
	token := os.Getenv("TE_TOKEN")
	if token == "" {
		log.Fatal("TE_TOKEN is required")
	}

	httpClient, err := newHTTPClient(httpClientOptions{
		ProxyURL:       os.Getenv("TE_PROXY_URL"),
		CABundleFile:   os.Getenv("TE_CA_BUNDLE"),
		ClientCertFile: os.Getenv("TE_CLIENT_CERT"),
		ClientKeyFile:  os.Getenv("TE_CLIENT_KEY"),
		TLSServerName:  os.Getenv("TE_TLS_SERVER_NAME"),
	})
	if err != nil {
		log.Fatal(err)
	}

	// Set the custom client before creating the API client.
	configuration := client.NewConfiguration().WithAuthToken(token)
	configuration.HTTPClient = httpClient
	apiClient := client.NewAPIClient(configuration)
	agentsAPI := (*agents.CloudAndEnterpriseAgentsAPIService)(&apiClient.Common)

	request := agentsAPI.GetAgents()
	if aid := os.Getenv("TE_AID"); aid != "" {
		request = request.Aid(aid)
	}
	result, response, err := request.Execute()
	if err != nil {
		if response != nil {
			log.Fatalf("list agents failed with %s: %v", response.Status, err)
		}
		log.Fatalf("list agents failed before receiving a response: %v", err)
	}
	fmt.Printf("received %d agents\n", len(result.GetAgents()))
}
```
The settings work as follows:

| Setting | Effect |
| --- | --- |
| `transport.Proxy` | Sends requests through the proxy. HTTPS requests are tunneled with `CONNECT`, so the server certificate is still verified end to end. |
| `tls.Config.RootCAs` | CAs used to verify the server certificate. |
| `tls.Config.Certificates` | Client certificate presented when the server requests one. |
| `tls.Config.ServerName` | Name checked against the server certificate. Leave it empty to use the host in the request URL. Set it only when you connect through an address that differs from the name in the certificate, such as an IP address. |
| `net.Dialer.Timeout` | Time to open a connection. |
| `TLSHandshakeTimeout` | Time to complete the TLS handshake. |
| `ResponseHeaderTimeout` | Time to wait for response headers after the request is sent. |
| `IdleConnTimeout`, `MaxIdleConns`, `MaxIdleConnsPerHost` | How long and how many idle connections are kept for reuse. |
| `http.Client.Timeout` | Limit for one attempt, including reading the response body. To limit the whole call, including retries and waits, use a context deadline or set `Timeout` on `Configuration.HTTPClient` after creating the API client. |

Certificate and host name verification are enabled by default and in the
example above. Do not set `InsecureSkipVerify`: it turns verification off, so
anyone who can intercept the connection can read your API token and data.
When the server certificate or host name cannot be verified, the request is not
retried. When the server rejects your client certificate, the TLS handshake
fails like a connection failure and is retried under the default policy. If you
disable verification temporarily for local troubleshooting, never use that
client in production:

```go
tlsConfig.InsecureSkipVerify = true // UNSAFE: disables certificate and host name verification.
```

The SDK does not modify your client, its transport, or its TLS settings, and it
adds its retry layer around them, as described in
[Retries with a custom HTTP client](#retries-with-a-custom-http-client). Your
transport runs once for each attempt.

## Support

Use the
[ThousandEyes Community](https://community.cisco.com/t5/thousandeyes/bd-p/disc-thousandeyes)
for general best practices, help, tips, and examples. These resources may also
answer your question:

- [ThousandEyes Documentation](https://docs.thousandeyes.com/)
- [Internet and Cloud Intelligence Blog](https://www.thousandeyes.com/blog/)
- [Cisco ThousandEyes Blog](https://blogs.cisco.com/tag/cisco-thousandeyes?dtid=osscdc000283)
- [API developer support](https://developer.cisco.com/docs/thousandeyes/v7/developer-support/#developer-support)

For bug reports, feature requests, or questions about this SDK, contact
[ThousandEyes Support](https://docs.thousandeyes.com/product-documentation/getting-started/getting-support-from-thousandeyes#contacting-support).

## Roadmap and maintenance

This library is continuously updated alongside the
[ThousandEyes API v7](https://developer.cisco.com/docs/thousandeyes/v7/).

## Contributing

The API domain packages are generated from ThousandEyes OpenAPI definitions.
Generated files contain a `Code generated` notice and should not be edited as a
one-off fix. Changes to generated APIs must be made in the appropriate
specification or generator source and then regenerated. Contributions to shared
runtime code, documentation, tests, and workflows are welcome.

See [CONTRIBUTING.md](./CONTRIBUTING.md) for local development, formatting,
testing, and pull request guidance. Report security vulnerabilities privately
as described in [SECURITY.md](./SECURITY.md). All contributors must follow the
[Code of Conduct](./CODE_OF_CONDUCT.md).

## License

This project is licensed under the [Apache License 2.0](./LICENSE).

The ThousandEyes engineering team maintains this project and thanks William
Fleming, John Dyer, Joshua Blanchard, and all community contributors for their
work on the SDK.
