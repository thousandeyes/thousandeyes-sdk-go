[![Go Reference](https://pkg.go.dev/badge/github.com/thousandeyes/thousandeyes-sdk-go/v3.svg)](https://pkg.go.dev/github.com/thousandeyes/thousandeyes-sdk-go/v3)
[![Release](https://img.shields.io/github/v/release/thousandeyes/thousandeyes-sdk-go?include_prereleases&sort=semver)](https://github.com/thousandeyes/thousandeyes-sdk-go/releases)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](./LICENSE)

# ThousandEyes Go SDK

## Description

`thousandeyes-sdk-go` provides generated Go clients for the
[ThousandEyes API v7](https://developer.cisco.com/docs/thousandeyes/v7/).
Each API domain is exposed as a separate package and uses the shared `client`
package for authentication, configuration, HTTP execution, and retries.

This project is maintained by the ThousandEyes team at Cisco. The v3 module
uses Go semantic import versioning through the `/v3` module path. Pin an exact
release when you need reproducible builds, and review the
[release notes](https://github.com/thousandeyes/thousandeyes-sdk-go/releases)
before upgrading.

## Installation and usage

### Requirements

The module's `go` directive is 1.23 and its suggested toolchain is Go 1.24.8,
as declared in [`go.mod`](./go.mod).

### Install the module

Add the v3 module to your project:

```sh
go get github.com/thousandeyes/thousandeyes-sdk-go/v3@latest
```

For reproducible builds, replace `latest` with a specific v3 release tag.
Import the shared client and the package for the API domain you need:

```go
import (
	"github.com/thousandeyes/thousandeyes-sdk-go/v3/administrative"
	"github.com/thousandeyes/thousandeyes-sdk-go/v3/client"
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

	"github.com/thousandeyes/thousandeyes-sdk-go/v3/administrative"
	"github.com/thousandeyes/thousandeyes-sdk-go/v3/client"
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

### Migrating from v2

Version 3 is a generated API v7 client and is not a drop-in replacement for the
hand-written v2 API v6 client. Expect to update imports and API calls:

| v2 | v3 |
| --- | --- |
| Module path ends in `/v2` | Module path ends in `/v3` |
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

Before each retry, the client waits:

1. On `429` and `503` responses, for the time in a valid `Retry-After` header
   (seconds or an HTTP date).
2. Otherwise, until the time in the first valid rate-limit reset header, in
   this order: `x-organization-rate-limit-reset`, then
   `x-instant-test-rate-limit-reset`. The value is a Unix timestamp in seconds.
   When both headers are valid, the organization header wins.
3. Otherwise, with exponential backoff that starts at 1 second and is capped at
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
When all attempts fail, the call returns a nil response and an error that ends
in `giving up after N attempt(s)`.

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
| `WaitMin`, `WaitMax` | `1s`, `30s` | Bounds of the exponential backoff. They do not cap waits directed by the server. |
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
`NewAPIClient` sets `Configuration.HTTPClient` to the client the SDK uses, which
adds the retry layer around yours. You can reuse the same configuration for
several API clients; the retry layer is not added twice, and each new API client
uses the `Retry` settings at the time it is created. If you replace `HTTPClient`
through `GetConfig()` after creating the API client, requests go through the new
client as-is, without SDK retries. The client's `Timeout` applies to each
attempt, not to the whole call. With `Disabled: true`, the SDK uses your client
directly.

If your client or its transport also retries requests, the attempts multiply.
For example, a transport that tries each request 3 times behind the SDK's 5
attempts can send up to 15 requests. Keep retries in one layer.

#### Logging and observing attempts

`Debug` logs the request once before it is sent and the final response once,
not each retry attempt. Separately, the retry layer writes a line to standard
error for each request and each retry. The SDK does not provide request or
response middleware. To observe every attempt, for example for metrics or
tracing, wrap the transport of a custom HTTP client; it runs once per attempt.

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
