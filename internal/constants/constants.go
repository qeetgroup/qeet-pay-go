// Package constants holds default configuration values and wire-protocol
// constants shared across internal/transport and the root package. Kept
// dependency-free (stdlib only) so it can sit at the bottom of the internal
// import graph without risk of a cycle.
package constants

import "time"

const (
	// DefaultBaseURL is used when no base URL is configured (production).
	DefaultBaseURL = "https://pay.api.qeet.in"
	// DefaultTimeout is the per-request timeout when no HTTPClient is supplied.
	DefaultTimeout = 10 * time.Second
	// DefaultMaxRetries is the retry budget for 429/5xx on idempotent requests.
	DefaultMaxRetries = 2
	// MaxResponseBytes caps how much of a response body is read into memory.
	MaxResponseBytes = 1 << 20 // 1 MiB
)

// HTTP header names used on every request/response. Qeet Pay authenticates with
// the X-Api-Key header (a qp_live_/qp_test_ secret), not an Authorization
// bearer/scheme. (The backend also accepts `Authorization: Bearer qp_…`, but
// the SDK uses the dedicated header.)
const (
	HeaderAPIKey         = "X-Api-Key"
	HeaderAccept         = "Accept"
	HeaderContentType    = "Content-Type"
	HeaderUserAgent      = "User-Agent"
	HeaderRequestID      = "X-Request-Id"
	HeaderRetryAfter     = "Retry-After"
	HeaderIdempotencyKey = "Idempotency-Key"
)
