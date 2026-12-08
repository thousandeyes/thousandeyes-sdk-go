package client

import (
	"context"
	"net/http"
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
	// DefaultRetryWaitMin and DefaultRetryWaitMax. Server-directed waits are
	// not capped by WaitMax.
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

// newSDKHTTPClient returns the HTTP client the SDK uses for its calls. It never
// modifies httpClient or its transport. If httpClient is a retry client created
// by the SDK, for example when a Configuration is reused, it is unwrapped first
// so retry layers never nest.
func newSDKHTTPClient(httpClient *http.Client, retry *RetryConfig) *http.Client {
	base := unwrapSDKRetryClient(httpClient)
	if retry != nil && retry.Disabled {
		if base != nil {
			return base
		}
		// Same pooled client the retry layer uses by default.
		return retryablehttp.NewClient().HTTPClient
	}
	retryClient := newRetryableClient(base, retry)
	return &http.Client{Transport: &sdkRetryTransport{
		retry: &retryablehttp.RoundTripper{Client: retryClient},
		base:  base,
	}}
}

// sdkRetryTransport is the retry layer the SDK adds around the caller's client.
// It remembers that client so the layer can be removed instead of nested.
type sdkRetryTransport struct {
	retry *retryablehttp.RoundTripper
	base  *http.Client
}

func (t *sdkRetryTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return t.retry.RoundTrip(request)
}

func unwrapSDKRetryClient(httpClient *http.Client) *http.Client {
	if httpClient != nil {
		if transport, ok := httpClient.Transport.(*sdkRetryTransport); ok {
			return transport.base
		}
	}
	return httpClient
}

func newRetryableClient(httpClient *http.Client, retry *RetryConfig) *retryablehttp.Client {
	retryClient := retryablehttp.NewClient()
	retryClient.RetryMax = DefaultMaxRetries
	retryClient.RetryWaitMin = DefaultRetryWaitMin
	retryClient.RetryWaitMax = DefaultRetryWaitMax
	retryClient.CheckRetry = retryablehttp.DefaultRetryPolicy
	retryClient.Backoff = thousandEyesBackoff
	if httpClient != nil {
		retryClient.HTTPClient = httpClient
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
	if retry.CheckRetry != nil {
		retryClient.CheckRetry = stopWhenContextDone(retry.CheckRetry)
	}
	if retry.Backoff != nil {
		retryClient.Backoff = retryablehttp.Backoff(retry.Backoff)
	}
	return retryClient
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

// WithRetry sets the SDK retry configuration.
func (c *Configuration) WithRetry(retry RetryConfig) *Configuration {
	c.Retry = &retry
	return c
}
