package client

import (
	"context"
	"fmt"
	"net/http"
	"sync"
)

// This sdkVersion will be updated by release.yaml
// Do not modify this line manually
var sdkVersion = "v4.1.2"

func SDKVersion() string {
	return sdkVersion
}

// Configuration stores the configuration of the API client
// Do not copy a Configuration value; share the pointer. The mutex guards
// middleware registration only.
type Configuration struct {
	UserAgent  string `json:"userAgent,omitempty"`
	Debug      bool   `json:"debug,omitempty"`
	ServerURL  string
	AuthToken  string
	HTTPClient *http.Client
	Context    context.Context
	Retry      *RetryConfig

	mu         sync.Mutex
	middleware []Middleware
}

// NewConfiguration returns a new Configuration object
func NewConfiguration() *Configuration {
	cfg := &Configuration{
		Debug:     false,
		ServerURL: "https://api.thousandeyes.com/v7",
	}
	return cfg
}

func (c *Configuration) BuildUserAgent() string {
	var sdkUserAgent = fmt.Sprintf("ThousandEyesSDK-Go/%s", SDKVersion())
	if c.UserAgent == "" {
		return sdkUserAgent
	}
	return sdkUserAgent + " " + c.UserAgent
}

func (c *Configuration) WithAuthToken(authToken string) *Configuration {
	c.AuthToken = authToken
	return c
}

func (c *Configuration) WithServerUrl(serverUrl string) *Configuration {
	c.ServerURL = serverUrl
	return c
}

// WithMiddleware registers middleware for SDK clients created from this configuration later.
// Clients that already exist keep the snapshot they copied at construction.
// Registration is safe for concurrent use. Hooks themselves are not called under the lock.
func (c *Configuration) WithMiddleware(middleware ...Middleware) *Configuration {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.middleware = append(c.middleware, middleware...)
	return c
}

func (c *Configuration) middlewareSnapshot() []Middleware {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]Middleware, len(c.middleware))
	copy(out, c.middleware)
	return out
}
