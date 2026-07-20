package qeetpay_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	qp "github.com/qeetgroup/qeet-pay-go"
)

func TestGSTCreateInvoiceBodyAndDecode(t *testing.T) {
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/gst/invoices" {
			t.Errorf("path = %q, want /v1/gst/invoices", r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"inv_1","invoiceNumber":"INV-1","supplyType":"INTRA_STATE","status":"ISSUED","taxableMinor":100000,"cgstMinor":9000,"sgstMinor":9000,"igstMinor":0,"totalGstMinor":18000,"totalMinor":118000,"lines":[{"description":"Widget","hsnSac":"1234","taxableMinor":100000,"cgstMinor":9000,"sgstMinor":9000,"igstMinor":0,"lineTotalMinor":118000}]}`))
	}))
	defer srv.Close()

	client := qp.New(qp.WithAPIKey("qp_test_x"), qp.WithBaseURL(srv.URL))
	inv, err := client.GST.CreateInvoice(context.Background(), qp.CreateGSTInvoiceInput{
		SupplierGSTIN: "29ABCDE1234F1Z5",
		PlaceOfSupply: "29",
		Currency:      "INR",
		Lines: []qp.GSTLineInput{
			{Description: "Widget", HSNSAC: "1234", Quantity: 1, UnitPriceMinor: 100000, GSTRate: 18},
		},
	})
	if err != nil {
		t.Fatalf("CreateInvoice: %v", err)
	}
	if inv.TotalMinor != 118000 || inv.TotalGSTMinor != 18000 || len(inv.Lines) != 1 {
		t.Errorf("decoded invoice = %+v", inv)
	}
	lines, ok := body["lines"].([]any)
	if !ok || len(lines) != 1 {
		t.Fatalf("request body lines = %v", body["lines"])
	}
	line := lines[0].(map[string]any)
	if line["hsnSac"] != "1234" || line["gstRate"].(float64) != 18 {
		t.Errorf("line body = %v, want camelCase hsnSac/gstRate", line)
	}
}

func TestLedgerPostEntryReturnsEntryID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Idempotency-Key") == "" {
			t.Error("expected an auto Idempotency-Key on the ledger post")
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"entryId":"ent_1"}`))
	}))
	defer srv.Close()

	client := qp.New(qp.WithAPIKey("qp_test_x"), qp.WithBaseURL(srv.URL))
	id, err := client.Ledger.PostEntry(context.Background(), qp.PostEntryInput{
		Description: "manual", Currency: "INR",
		Lines: []qp.LedgerLine{
			{AccountID: "acc_a", Direction: qp.DirectionDebit, AmountMinor: 500},
			{AccountID: "acc_b", Direction: qp.DirectionCredit, AmountMinor: 500},
		},
	})
	if err != nil {
		t.Fatalf("PostEntry: %v", err)
	}
	if id != "ent_1" {
		t.Errorf("entryId = %q, want ent_1", id)
	}
}

func TestListReturnsJSONArray(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"id":"lnk_1","code":"abc","title":"Tip","currency":"INR","status":"ACTIVE"},{"id":"lnk_2","code":"def","title":"Fee","currency":"INR","status":"PAID"}]`))
	}))
	defer srv.Close()

	client := qp.New(qp.WithAPIKey("qp_test_x"), qp.WithBaseURL(srv.URL))
	links, err := client.PaymentLinks.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(links) != 2 || links[0].Code != "abc" || links[1].Status != "PAID" {
		t.Errorf("decoded links = %+v", links)
	}
}

func TestPayoutBatchCSVUpload(t *testing.T) {
	var contentType, gotBody, gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contentType = r.Header.Get("Content-Type")
		gotQuery = r.URL.RawQuery
		buf := make([]byte, r.ContentLength)
		_, _ = r.Body.Read(buf)
		gotBody = string(buf)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"bat_1","currency":"INR","status":"PENDING_APPROVAL","totalCount":1,"totalAmountMinor":500}`))
	}))
	defer srv.Close()

	client := qp.New(qp.WithAPIKey("qp_test_x"), qp.WithBaseURL(srv.URL))
	csv := "amountMinor,rail,destination\n500,UPI,alice@upi\n"
	batch, err := client.PayoutBatches.CreateFromCSV(context.Background(), csv, "INR", "salaries")
	if err != nil {
		t.Fatalf("CreateFromCSV: %v", err)
	}
	if batch.ID != "bat_1" {
		t.Errorf("batch id = %q, want bat_1", batch.ID)
	}
	if contentType != "text/csv" {
		t.Errorf("Content-Type = %q, want text/csv", contentType)
	}
	if gotBody != csv {
		t.Errorf("body = %q, want the raw CSV", gotBody)
	}
	if gotQuery == "" || !contains(gotQuery, "currency=INR") {
		t.Errorf("query = %q, want currency=INR", gotQuery)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
