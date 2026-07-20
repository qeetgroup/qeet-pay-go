package qeetpay

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// ITCService records inward-supply purchase invoices and reconciles them against
// supplier-filed GSTR-2B data (PRD Module 05/06). No money movement.
type ITCService struct{ t *transport.Transport }

// RecordPurchaseInput is the body of ITC.RecordPurchase. All *Minor amounts are
// in minor units; InvoiceDate is an ISO date ("2026-07-16").
type RecordPurchaseInput struct {
	SupplierGSTIN string `json:"supplierGstin"`
	SupplierName  string `json:"supplierName"`
	InvoiceNumber string `json:"invoiceNumber"`
	InvoiceDate   string `json:"invoiceDate"`
	TaxableMinor  int64  `json:"taxableMinor"`
	CGSTMinor     int64  `json:"cgstMinor"`
	SGSTMinor     int64  `json:"sgstMinor"`
	IGSTMinor     int64  `json:"igstMinor"`
	ITCEligible   bool   `json:"itcEligible"`
}

// PurchaseInvoice is a recorded inward-supply invoice. All *Minor amounts are in
// minor units.
type PurchaseInvoice struct {
	ID            string     `json:"id"`
	SupplierGSTIN string     `json:"supplierGstin"`
	SupplierName  string     `json:"supplierName"`
	InvoiceNumber string     `json:"invoiceNumber"`
	InvoiceDate   string     `json:"invoiceDate"`
	TaxableMinor  int64      `json:"taxableMinor"`
	CGSTMinor     int64      `json:"cgstMinor"`
	SGSTMinor     int64      `json:"sgstMinor"`
	IGSTMinor     int64      `json:"igstMinor"`
	TotalGSTMinor int64      `json:"totalGstMinor"`
	ITCEligible   bool       `json:"itcEligible"`
	ReconStatus   string     `json:"reconStatus"`
	CreatedAt     *time.Time `json:"createdAt"`
	ReconciledAt  *time.Time `json:"reconciledAt"`
}

// GSTR2BLine is one supplier-filed line to reconcile against. TotalGSTMinor is
// in minor units.
type GSTR2BLine struct {
	SupplierGSTIN string `json:"supplierGstin"`
	InvoiceNumber string `json:"invoiceNumber"`
	TotalGSTMinor int64  `json:"totalGstMinor"`
}

// ReconSummary is the outcome of a GSTR-2B reconciliation run.
type ReconSummary struct {
	Matched     int `json:"matched"`
	Mismatched  int `json:"mismatched"`
	MissingIn2B int `json:"missingIn2b"`
}

// EligibleITCSummary reports the eligible ITC totals. EligibleITCMinor is in
// minor units.
type EligibleITCSummary struct {
	EligibleInvoiceCount int   `json:"eligibleInvoiceCount"`
	EligibleITCMinor     int64 `json:"eligibleItcMinor"`
}

// RecordPurchase records an inward-supply purchase invoice.
func (s *ITCService) RecordPurchase(ctx context.Context, in RecordPurchaseInput) (*PurchaseInvoice, error) {
	if err := validation.Required("supplierGstin", in.SupplierGSTIN); err != nil {
		return nil, err
	}
	if err := validation.Required("invoiceNumber", in.InvoiceNumber); err != nil {
		return nil, err
	}
	var out PurchaseInvoice
	err := s.t.Post(ctx, "/v1/itc/purchases", in, &out)
	return &out, err
}

// ListPurchases returns the merchant's recorded purchase invoices.
func (s *ITCService) ListPurchases(ctx context.Context) ([]PurchaseInvoice, error) {
	var out []PurchaseInvoice
	err := s.t.Get(ctx, "/v1/itc/purchases", transport.RequestOptions{}, &out)
	return out, err
}

// GetPurchase returns a purchase invoice by ID.
func (s *ITCService) GetPurchase(ctx context.Context, id string) (*PurchaseInvoice, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out PurchaseInvoice
	err := s.t.Get(ctx, "/v1/itc/purchases/"+url.PathEscape(id), transport.RequestOptions{}, &out)
	return &out, err
}

// Reconcile matches recorded purchases against the supplied GSTR-2B lines.
func (s *ITCService) Reconcile(ctx context.Context, lines []GSTR2BLine) (*ReconSummary, error) {
	var out ReconSummary
	err := s.t.Post(ctx, "/v1/itc/reconcile", map[string]any{"lines": lines}, &out)
	return &out, err
}

// EligibleSummary reports the eligible ITC totals.
func (s *ITCService) EligibleSummary(ctx context.Context) (*EligibleITCSummary, error) {
	var out EligibleITCSummary
	err := s.t.Get(ctx, "/v1/itc/eligible-summary", transport.RequestOptions{}, &out)
	return &out, err
}
