package qeetpay

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"

	"github.com/qeetgroup/qeet-pay-go/internal/constants"
	"github.com/qeetgroup/qeet-pay-go/internal/transport"
)

// RequestOption customizes a single idempotency-aware mutating call (capture,
// refund, payout/batch approve, mandate debit, invoice pay, ledger entry,
// settlement ingest, usage ingest).
type RequestOption func(*requestConfig)

type requestConfig struct {
	idempotencyKey string
}

// WithIdempotencyKey pins the Idempotency-Key sent with a mutating call. The
// backend de-duplicates by (merchant, key), so reusing a key makes a
// cross-process retry safe. If unset, the SDK generates a random key per call
// (and reuses it across the transport's own automatic retries) so that even the
// built-in retry never double-applies a mutation.
func WithIdempotencyKey(key string) RequestOption {
	return func(c *requestConfig) { c.idempotencyKey = key }
}

// idempotentOptions resolves the caller's RequestOptions into transport
// RequestOptions carrying an Idempotency-Key header and marking the request
// retry-safe. A key is auto-generated when the caller didn't pin one.
func idempotentOptions(body any, opts []RequestOption) transport.RequestOptions {
	cfg := requestConfig{}
	for _, o := range opts {
		o(&cfg)
	}
	if cfg.idempotencyKey == "" {
		cfg.idempotencyKey = newIdempotencyKey()
	}
	ro := transport.RequestOptions{Body: body}
	if cfg.idempotencyKey != "" {
		ro.Idempotent = true
		ro.Headers = http.Header{constants.HeaderIdempotencyKey: {cfg.idempotencyKey}}
	}
	return ro
}

// newIdempotencyKey returns a random 128-bit hex key. Uses crypto/rand; on the
// vanishingly rare read failure it returns "" (the request is then sent without
// an Idempotency-Key rather than panicking).
func newIdempotencyKey() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return ""
	}
	return "idem_" + hex.EncodeToString(buf)
}
