package qeetpay_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	qp "github.com/qeetgroup/qeet-pay-go"
)

func TestClientInjectsAPIKeyAndUserAgent(t *testing.T) {
	var gotKey, gotUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("X-Api-Key")
		gotUA = r.Header.Get("User-Agent")
		_, _ = w.Write([]byte(`{"mrrMinor":0,"arrMinor":0}`))
	}))
	defer srv.Close()

	client := qp.New(
		qp.WithAPIKey("qp_live_abc"),
		qp.WithBaseURL(srv.URL),
		qp.WithUserAgent("myapp/1.0"),
	)
	if _, err := client.Analytics.ARR(context.Background()); err != nil {
		t.Fatalf("ARR: %v", err)
	}
	if gotKey != "qp_live_abc" {
		t.Errorf("X-Api-Key = %q, want qp_live_abc", gotKey)
	}
	if !strings.HasPrefix(gotUA, "myapp/1.0 qeet-pay-go/") {
		t.Errorf("User-Agent = %q, want prefix 'myapp/1.0 qeet-pay-go/'", gotUA)
	}
}

func TestClientTrimsBaseURLAndDecodesRFC7807(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/payments/pay_1" {
			t.Errorf("path = %q, want /v1/payments/pay_1 (base URL should be trimmed of trailing slash)", r.URL.Path)
		}
		w.Header().Set("X-Request-Id", "req_42")
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"type":"about:blank","title":"Not Found","status":404,"detail":"no such payment","instance":"/v1/payments/pay_1"}`))
	}))
	defer srv.Close()

	// A trailing slash on the base URL must be trimmed so paths don't double up.
	client := qp.New(qp.WithAPIKey("qp_live_abc"), qp.WithBaseURL(srv.URL+"/"))
	_, err := client.Payments.Get(context.Background(), "pay_1")
	if err == nil {
		t.Fatal("expected an error")
	}
	var e *qp.APIError
	if !errors.As(err, &e) {
		t.Fatalf("want *qeetpay.APIError, got %T", err)
	}
	if !e.IsNotFound() {
		t.Errorf("IsNotFound() = false, status = %d", e.Status)
	}
	if e.Title != "Not Found" || e.Detail != "no such payment" {
		t.Errorf("got title=%q detail=%q, want 'Not Found' / 'no such payment'", e.Title, e.Detail)
	}
	if e.RequestID != "req_42" {
		t.Errorf("RequestID = %q, want req_42", e.RequestID)
	}
}

func TestClientDecodesValidationProblemFields(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"title":"Validation failed","status":400,"errors":{"amountMinor":"must be positive"}}`))
	}))
	defer srv.Close()

	client := qp.New(qp.WithAPIKey("qp_live_abc"), qp.WithBaseURL(srv.URL))
	_, err := client.Payments.Create(context.Background(), qp.CreatePaymentInput{
		Currency: "INR", Method: qp.PaymentMethodUPI,
	})
	var e *qp.APIError
	if !errors.As(err, &e) {
		t.Fatalf("want *qeetpay.APIError, got %T: %v", err, err)
	}
	if !e.IsBadRequest() {
		t.Errorf("IsBadRequest() = false, status = %d", e.Status)
	}
	if e.Fields["amountMinor"] != "must be positive" {
		t.Errorf("Fields[amountMinor] = %q, want 'must be positive'", e.Fields["amountMinor"])
	}
}

func TestClientValidatesRequiredInputBeforeRequest(t *testing.T) {
	// No server: these must fail client-side without a round trip.
	client := qp.New(qp.WithAPIKey("qp_live_abc"), qp.WithBaseURL("http://example.invalid"))
	if _, err := client.Payments.Get(context.Background(), ""); err == nil {
		t.Error("want error for empty payment id")
	}
	if _, err := client.Payments.Create(context.Background(), qp.CreatePaymentInput{Method: qp.PaymentMethodUPI}); err == nil {
		t.Error("want error for missing currency")
	}
}
