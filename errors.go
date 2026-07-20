package qeetpay

import "github.com/qeetgroup/qeet-pay-go/internal/transport"

// APIError is returned by every failed API call. Inspect Status/Title/Detail or
// use the Is* helpers; errors.As(err, &qeetpay.APIError{}) unwraps it. This is a
// type alias for internal/transport.APIError, not a new type — every resource's
// call into the transport already returns this concrete value, so no wrapping is
// needed at the boundary. It is decoded from Qeet Pay's RFC-7807
// `application/problem+json` error body.
type APIError = transport.APIError
