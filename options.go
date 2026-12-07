package cambill

import (
	"crypto/tls"
	"net/http"
	"time"
)

// HTTPDoer abstracts *http.Client for custom transports and unit testing.
type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

// Config configures a CamBill Client via NewWithConfig.
type Config struct {
	// APIKey authenticates requests using the x-api-key header.
	// Must begin with "khpay_test_" or "khpay_live_". Required.
	APIKey string

	// BaseURL overrides DefaultBaseURL ("https://cambill.cubis.tech").
	BaseURL string

	// Timeout sets the per-attempt HTTP timeout. Defaults to DefaultTimeout (30s).
	Timeout time.Duration

	// MaxRetries sets the maximum number of retries on 429, 5xx, or network errors.
	// Defaults to DefaultMaxRetries (2). Set negative (-1) to disable retries.
	MaxRetries int

	// Headers are extra HTTP headers merged into every request.
	Headers map[string]string

	// UserAgent overrides DefaultUserAgent.
	UserAgent string

	// MaxResponseBytes caps response body reads. Defaults to DefaultMaxResponseBytes (10 MiB).
	MaxResponseBytes int64

	// HTTPClient optionally supplies a custom HTTPDoer.
	HTTPClient HTTPDoer

	// TLSConfig optionally customizes TLS on the default transport (ignored when HTTPClient is set).
	// MinVersion defaults to TLS 1.2.
	TLSConfig *tls.Config
}

// Option customizes a Client initialized with New or NewFromEnv.
type Option func(*Config)

// WithBaseURL sets the CamBill API base URL.
func WithBaseURL(baseURL string) Option {
	return func(c *Config) {
		c.BaseURL = baseURL
	}
}

// WithTimeout sets the per-attempt request timeout.
func WithTimeout(timeout time.Duration) Option {
	return func(c *Config) {
		c.Timeout = timeout
	}
}

// WithMaxRetries sets the retry count for retryable errors. Pass -1 to disable retries.
func WithMaxRetries(n int) Option {
	return func(c *Config) {
		c.MaxRetries = n
	}
}

// WithHeaders merges additional static headers into every outgoing request.
func WithHeaders(headers map[string]string) Option {
	return func(c *Config) {
		if len(headers) == 0 {
			return
		}
		if c.Headers == nil {
			c.Headers = make(map[string]string, len(headers))
		}
		for k, v := range headers {
			c.Headers[k] = v
		}
	}
}

// WithUserAgent sets a custom User-Agent header value.
func WithUserAgent(userAgent string) Option {
	return func(c *Config) {
		c.UserAgent = userAgent
	}
}

// WithMaxResponseBytes sets the maximum allowed HTTP response body size in bytes.
func WithMaxResponseBytes(limit int64) Option {
	return func(c *Config) {
		c.MaxResponseBytes = limit
	}
}

// WithHTTPClient supplies a custom HTTPDoer.
func WithHTTPClient(doer HTTPDoer) Option {
	return func(c *Config) {
		c.HTTPClient = doer
	}
}

// WithTLSConfig supplies a custom *tls.Config for the default HTTP transport.
func WithTLSConfig(tlsCfg *tls.Config) Option {
	return func(c *Config) {
		c.TLSConfig = tlsCfg
	}
}

// RequestOption customizes an individual API call (for example, setting an explicit Idempotency-Key).
type RequestOption func(*requestConfig)

type requestConfig struct {
	idempotencyKey string
}

// WithIdempotencyKey sets an explicit Idempotency-Key header for a request.
// For POST requests without an explicit key, the SDK generates a UUID v4 once before retries.
func WithIdempotencyKey(key string) RequestOption {
	return func(rc *requestConfig) {
		rc.idempotencyKey = key
	}
}
