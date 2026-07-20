package qeetpay_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	qp "github.com/qeetgroup/qeet-pay-go"
)

func TestPaymentsCreateSendsCamelCaseBody(t *testing.T) {
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"pay_1","amountMinor":150000,"currency":"INR","method":"UPI","status":"AUTHORIZED"}`))
	}))
	defer srv.Close()

	client := qp.New(qp.WithAPIKey("qp_test_x"), qp.WithBaseURL(srv.URL))
	p, err := client.Payments.Create(context.Background(), qp.CreatePaymentInput{
		AmountMinor: 150000, Currency: "INR", Method: qp.PaymentMethodUPI, Description: "order #9",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if p.ID != "pay_1" || p.AmountMinor != 150000 || p.Method != "UPI" {
		t.Errorf("decoded payment = %+v", p)
	}
	if body["amountMinor"].(float64) != 150000 || body["currency"] != "INR" || body["method"] != "UPI" {
		t.Errorf("request body = %v, want camelCase amountMinor/currency/method", body)
	}
}

func TestPaymentsCaptureAutoIdempotencyAndRetryReusesKey(t *testing.T) {
	var mu sync.Mutex
	var keys []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		n := len(keys)
		keys = append(keys, r.Header.Get("Idempotency-Key"))
		mu.Unlock()
		if n == 0 {
			// First attempt fails with a retryable 5xx; the idempotency key
			// makes the POST retry-safe, so the transport retries it.
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"title":"Service Unavailable","detail":"try again"}`))
			return
		}
		_, _ = w.Write([]byte(`{"id":"pay_1","status":"CAPTURED","amountMinor":150000,"currency":"INR","method":"UPI"}`))
	}))
	defer srv.Close()

	client := qp.New(qp.WithAPIKey("qp_test_x"), qp.WithBaseURL(srv.URL))
	p, err := client.Payments.Capture(context.Background(), "pay_1")
	if err != nil {
		t.Fatalf("Capture: %v", err)
	}
	if p.Status != "CAPTURED" {
		t.Errorf("status = %q, want CAPTURED", p.Status)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(keys) != 2 {
		t.Fatalf("got %d attempts, want 2 (one retry): %v", len(keys), keys)
	}
	if keys[0] == "" || keys[0] != keys[1] {
		t.Errorf("keys = %v, want a non-empty key reused across the retry", keys)
	}
}

func TestPaymentsCapturePinnedIdempotencyKey(t *testing.T) {
	var gotKey string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("Idempotency-Key")
		_, _ = w.Write([]byte(`{"id":"pay_1","status":"CAPTURED"}`))
	}))
	defer srv.Close()

	client := qp.New(qp.WithAPIKey("qp_test_x"), qp.WithBaseURL(srv.URL))
	if _, err := client.Payments.Capture(context.Background(), "pay_1", qp.WithIdempotencyKey("fixed-key")); err != nil {
		t.Fatalf("Capture: %v", err)
	}
	if gotKey != "fixed-key" {
		t.Errorf("Idempotency-Key = %q, want fixed-key", gotKey)
	}
}
