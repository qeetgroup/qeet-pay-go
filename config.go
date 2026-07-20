package qeetpay

import (
	"net/http"
	"time"
)

// config is the resolved client configuration built up by the Option
// functions passed to New. It is unexported; callers construct it only through
// New(WithAPIKey(...), WithBaseURL(...), ...).
type config struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
	timeout    time.Duration
	maxRetries int
	headers    http.Header
	userAgent  string
	logger     Logger
}

// Option configures a Client. Pass any number of them to New; later options
// override earlier ones for the same field.
type Option func(*config)

// WithAPIKey sets the server-side secret key (a `qp_live_…` / `qp_test_…`
// value) sent in the X-Api-Key header. Required.
func WithAPIKey(key string) Option {
	return func(c *config) { c.apiKey = key }
}

// WithBaseURL overrides the default https://pay.api.qeet.in — set it to point
// at staging or a local dev server (http://localhost:4201). A trailing slash is
// trimmed.
func WithBaseURL(url string) Option {
	return func(c *config) { c.baseURL = url }
}

// WithHTTPClient overrides the transport entirely (custom proxying, TLS config,
// etc.). If set, WithTimeout is ignored — configure the timeout on the client
// you provide.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *config) { c.httpClient = hc }
}

// WithTimeout sets the per-request timeout when no HTTPClient is supplied
// (default 10s). Ignored if WithHTTPClient is used.
func WithTimeout(d time.Duration) Option {
	return func(c *config) { c.timeout = d }
}

// WithMaxRetries sets the retry budget for 429/5xx on idempotent requests
// (default 2). A mutation carrying an Idempotency-Key counts as idempotent.
func WithMaxRetries(n int) Option {
	return func(c *config) { c.maxRetries = n }
}

// WithHeaders adds headers sent on every request — an escape hatch for tracing
// headers or forward-compatible options. They cannot override the reserved
// X-Api-Key, Accept, Content-Type, or User-Agent headers.
func WithHeaders(h http.Header) Option {
	return func(c *config) { c.headers = h }
}

// WithUserAgent prepends a token to the SDK's own User-Agent string (e.g.
// "myapp/1.2.0") rather than replacing it — API-side observability can still
// attribute traffic to this SDK version.
func WithUserAgent(ua string) Option {
	return func(c *config) { c.userAgent = ua }
}

// WithLogger installs an optional per-request observability hook. Nil is a
// no-op (the default).
func WithLogger(l Logger) Option {
	return func(c *config) { c.logger = l }
}
