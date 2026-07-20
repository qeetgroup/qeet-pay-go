package transport

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/qeetgroup/qeet-pay-go/internal/constants"
)

// APIError is returned by every failed API call. Inspect Status/Title/Detail or
// use the Is* helpers; errors.As(err, &qeetpay.APIError{}) unwraps it
// (qeetpay.APIError is a type alias for this struct — see the root package's
// errors.go). It is decoded from Qeet Pay's RFC-7807 `application/problem+json`
// error body.
type APIError struct {
	// Status is the HTTP status code.
	Status int
	// Title is the RFC-7807 short, human-readable summary of the problem type.
	Title string
	// Detail is the RFC-7807 human-readable explanation specific to this
	// occurrence.
	Detail string
	// Type is the RFC-7807 problem-type URI (often "about:blank").
	Type string
	// Instance is the RFC-7807 URI reference identifying the specific
	// occurrence (usually the request path).
	Instance string
	// Code is a stable machine-readable code when the backend supplies one,
	// else a synthesised "http_<status>".
	Code string
	// Fields carries per-field validation messages from a 400 validation
	// problem (the RFC-7807 "errors" extension property). Nil when absent.
	Fields map[string]string
	// RequestID echoes the X-Request-Id response header — quote it in support
	// tickets.
	RequestID string
	// RetryAfterSeconds is set on a 429 when the server provided Retry-After.
	RetryAfterSeconds int
}

func (e *APIError) Error() string {
	msg := e.Detail
	if msg == "" {
		msg = e.Title
	}
	if e.RequestID != "" {
		return fmt.Sprintf("qeetpay: %s (status %d, title %q, request %s)", msg, e.Status, e.Title, e.RequestID)
	}
	return fmt.Sprintf("qeetpay: %s (status %d, title %q)", msg, e.Status, e.Title)
}

func (e *APIError) IsBadRequest() bool   { return e.Status == 400 }
func (e *APIError) IsUnauthorized() bool { return e.Status == 401 }
func (e *APIError) IsForbidden() bool    { return e.Status == 403 }
func (e *APIError) IsNotFound() bool     { return e.Status == 404 }
func (e *APIError) IsConflict() bool     { return e.Status == 409 }
func (e *APIError) IsRateLimited() bool  { return e.Status == 429 }

// parseErrorBody maps a non-2xx response body to an *APIError. Qeet Pay emits
// RFC-7807 `application/problem+json` — {"type","title","status","detail",
// "instance", …}. A body that isn't JSON at all (a proxy's HTML/text error
// page) still produces a usable error from the trimmed raw bytes.
func parseErrorBody(status int, body []byte, requestID string, retryAfterSec int) *APIError {
	var pd struct {
		Type     string            `json:"type"`
		Title    string            `json:"title"`
		Status   int               `json:"status"`
		Detail   string            `json:"detail"`
		Instance string            `json:"instance"`
		Code     string            `json:"code"`
		Errors   map[string]string `json:"errors"`
	}
	_ = json.Unmarshal(body, &pd)

	detail := pd.Detail
	if detail == "" {
		detail = strings.TrimSpace(string(body))
	}
	if detail == "" {
		detail = "request failed with status " + strconv.Itoa(status)
	}
	title := pd.Title
	if title == "" {
		title = http.StatusText(status)
	}
	code := pd.Code
	if code == "" {
		code = "http_" + strconv.Itoa(status)
	}
	return &APIError{
		Status:            status,
		Title:             title,
		Detail:            detail,
		Type:              pd.Type,
		Instance:          pd.Instance,
		Code:              code,
		Fields:            pd.Errors,
		RequestID:         requestID,
		RetryAfterSeconds: retryAfterSec,
	}
}

// readResponse reads (capped) the body, and on success unmarshals into out (if
// non-nil and the body is non-empty); on failure it returns a mapped *APIError.
// 204 short-circuits to a nil error with out left untouched.
func readResponse(res *http.Response, out any) error {
	requestID := res.Header.Get(constants.HeaderRequestID)
	if res.StatusCode == http.StatusNoContent {
		return nil
	}
	data, _ := io.ReadAll(io.LimitReader(res.Body, constants.MaxResponseBytes))
	if res.StatusCode >= 300 {
		return parseErrorBody(res.StatusCode, data, requestID, int(retryAfterDuration(res).Seconds()))
	}
	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("qeetpay: decode response: %w", err)
		}
	}
	return nil
}
