package qeetpay

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// GSTService issues GST invoices, credit/debit notes, manages the merchant's
// GSTINs, and registers e-invoices (IRN) at the IRP (TAD Modules 05 / 08 / §7.3).
type GSTService struct{ t *transport.Transport }

// GSTLineInput is one line item of a GST invoice. UnitPriceMinor is in minor
// units; GSTRate is a whole-number percentage (e.g. 18).
type GSTLineInput struct {
	Description    string `json:"description"`
	HSNSAC         string `json:"hsnSac"`
	Quantity       int64  `json:"quantity"`
	UnitPriceMinor int64  `json:"unitPriceMinor"`
	GSTRate        int    `json:"gstRate"`
}

// CreateGSTInvoiceInput is the body of GST.CreateInvoice. BuyerGSTIN is optional
// (B2C).
type CreateGSTInvoiceInput struct {
	SupplierGSTIN string         `json:"supplierGstin"`
	BuyerGSTIN    string         `json:"buyerGstin,omitempty"`
	PlaceOfSupply string         `json:"placeOfSupply"`
	Currency      string         `json:"currency"`
	Lines         []GSTLineInput `json:"lines"`
}

// GSTInvoiceLine is a computed line of a GST invoice. All *Minor amounts are in
// minor units.
type GSTInvoiceLine struct {
	Description    string `json:"description"`
	HSNSAC         string `json:"hsnSac"`
	TaxableMinor   int64  `json:"taxableMinor"`
	CGSTMinor      int64  `json:"cgstMinor"`
	SGSTMinor      int64  `json:"sgstMinor"`
	IGSTMinor      int64  `json:"igstMinor"`
	LineTotalMinor int64  `json:"lineTotalMinor"`
}

// GSTInvoice is a GST invoice with its computed tax breakup. All *Minor amounts
// are in minor units. Lines is populated on create/get, empty on pay.
type GSTInvoice struct {
	ID            string           `json:"id"`
	InvoiceNumber string           `json:"invoiceNumber"`
	SupplyType    string           `json:"supplyType"`
	Status        string           `json:"status"`
	TaxableMinor  int64            `json:"taxableMinor"`
	CGSTMinor     int64            `json:"cgstMinor"`
	SGSTMinor     int64            `json:"sgstMinor"`
	IGSTMinor     int64            `json:"igstMinor"`
	TotalGSTMinor int64            `json:"totalGstMinor"`
	TotalMinor    int64            `json:"totalMinor"`
	LedgerEntryID string           `json:"ledgerEntryId"`
	Lines         []GSTInvoiceLine `json:"lines"`
}

// GSTNoteInput is the body of GST.CreateCreditNote / GST.CreateDebitNote. All
// *Minor amounts are in minor units.
type GSTNoteInput struct {
	Reason       string `json:"reason"`
	TaxableMinor int64  `json:"taxableMinor"`
	CGSTMinor    int64  `json:"cgstMinor"`
	SGSTMinor    int64  `json:"sgstMinor"`
	IGSTMinor    int64  `json:"igstMinor"`
}

// GSTNote is a credit/debit note against an invoice.
type GSTNote struct {
	ID                string     `json:"id"`
	Type              string     `json:"type"`
	OriginalInvoiceID string     `json:"originalInvoiceId"`
	Reason            string     `json:"reason"`
	TaxableMinor      int64      `json:"taxableMinor"`
	TotalMinor        int64      `json:"totalMinor"`
	Status            string     `json:"status"`
	LedgerEntryID     string     `json:"ledgerEntryId"`
	IssuedAt          *time.Time `json:"issuedAt"`
}

// RegisterGSTINInput is the body of GST.RegisterGSTIN.
type RegisterGSTINInput struct {
	GSTIN     string `json:"gstin"`
	LegalName string `json:"legalName"`
	StateCode string `json:"stateCode"`
	IsDefault bool   `json:"isDefault,omitempty"`
}

// MerchantGSTIN is one registered GSTIN of the merchant.
type MerchantGSTIN struct {
	ID        string `json:"id"`
	GSTIN     string `json:"gstin"`
	LegalName string `json:"legalName"`
	StateCode string `json:"stateCode"`
	IsDefault bool   `json:"isDefault"`
}

// EInvoice is the IRP e-invoice (IRN + signed QR) view of a GST invoice.
type EInvoice struct {
	InvoiceID     string     `json:"invoiceId"`
	InvoiceNumber string     `json:"invoiceNumber"`
	IRNStatus     string     `json:"irnStatus"`
	IRN           string     `json:"irn"`
	AckNo         string     `json:"ackNo"`
	AckDate       *time.Time `json:"ackDate"`
	SignedQRCode  string     `json:"signedQrCode"`
	GeneratedAt   *time.Time `json:"generatedAt"`
	CancelledAt   *time.Time `json:"cancelledAt"`
	CancelReason  string     `json:"cancelReason"`
}

// CreateInvoice computes the GST breakup and assigns an invoice number (HTTP
// 201).
func (s *GSTService) CreateInvoice(ctx context.Context, in CreateGSTInvoiceInput) (*GSTInvoice, error) {
	if err := validation.Required("supplierGstin", in.SupplierGSTIN); err != nil {
		return nil, err
	}
	if err := validation.Required("placeOfSupply", in.PlaceOfSupply); err != nil {
		return nil, err
	}
	var out GSTInvoice
	err := s.t.Post(ctx, "/v1/gst/invoices", in, &out)
	return &out, err
}

// GetInvoice returns a GST invoice with its lines.
func (s *GSTService) GetInvoice(ctx context.Context, id string) (*GSTInvoice, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out GSTInvoice
	err := s.t.Get(ctx, "/v1/gst/invoices/"+url.PathEscape(id), transport.RequestOptions{}, &out)
	return &out, err
}

// PayInvoice marks a GST invoice paid and posts the ledger entry. Idempotent via
// an Idempotency-Key (auto-set; override with WithIdempotencyKey).
func (s *GSTService) PayInvoice(ctx context.Context, id string, opts ...RequestOption) (*GSTInvoice, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out GSTInvoice
	err := s.t.Do(ctx, "POST", "/v1/gst/invoices/"+url.PathEscape(id)+"/pay", idempotentOptions(nil, opts), &out)
	return &out, err
}

// CreateCreditNote issues a credit note against an invoice (HTTP 201).
func (s *GSTService) CreateCreditNote(ctx context.Context, invoiceID string, in GSTNoteInput) (*GSTNote, error) {
	if err := validation.Required("invoiceId", invoiceID); err != nil {
		return nil, err
	}
	var out GSTNote
	err := s.t.Post(ctx, "/v1/gst/invoices/"+url.PathEscape(invoiceID)+"/credit-note", in, &out)
	return &out, err
}

// CreateDebitNote issues a debit note against an invoice (HTTP 201).
func (s *GSTService) CreateDebitNote(ctx context.Context, invoiceID string, in GSTNoteInput) (*GSTNote, error) {
	if err := validation.Required("invoiceId", invoiceID); err != nil {
		return nil, err
	}
	var out GSTNote
	err := s.t.Post(ctx, "/v1/gst/invoices/"+url.PathEscape(invoiceID)+"/debit-note", in, &out)
	return &out, err
}

// ApplyNote applies (posts) a note.
func (s *GSTService) ApplyNote(ctx context.Context, noteID string) (*GSTNote, error) {
	if err := validation.Required("noteId", noteID); err != nil {
		return nil, err
	}
	var out GSTNote
	err := s.t.Post(ctx, "/v1/gst/notes/"+url.PathEscape(noteID)+"/apply", nil, &out)
	return &out, err
}

// CancelNote cancels a note.
func (s *GSTService) CancelNote(ctx context.Context, noteID string) (*GSTNote, error) {
	if err := validation.Required("noteId", noteID); err != nil {
		return nil, err
	}
	var out GSTNote
	err := s.t.Post(ctx, "/v1/gst/notes/"+url.PathEscape(noteID)+"/cancel", nil, &out)
	return &out, err
}

// ListNotes returns the merchant's credit/debit notes.
func (s *GSTService) ListNotes(ctx context.Context) ([]GSTNote, error) {
	var out []GSTNote
	err := s.t.Get(ctx, "/v1/gst/notes", transport.RequestOptions{}, &out)
	return out, err
}

// RegisterGSTIN registers a GSTIN for the merchant (HTTP 201).
func (s *GSTService) RegisterGSTIN(ctx context.Context, in RegisterGSTINInput) (*MerchantGSTIN, error) {
	if err := validation.Required("gstin", in.GSTIN); err != nil {
		return nil, err
	}
	var out MerchantGSTIN
	err := s.t.Post(ctx, "/v1/gst/gstins", in, &out)
	return &out, err
}

// ListGSTINs returns the merchant's registered GSTINs.
func (s *GSTService) ListGSTINs(ctx context.Context) ([]MerchantGSTIN, error) {
	var out []MerchantGSTIN
	err := s.t.Get(ctx, "/v1/gst/gstins", transport.RequestOptions{}, &out)
	return out, err
}

// GenerateIRN registers an issued GST invoice at the IRP, obtaining its IRN +
// signed QR.
func (s *GSTService) GenerateIRN(ctx context.Context, invoiceID string) (*EInvoice, error) {
	if err := validation.Required("invoiceId", invoiceID); err != nil {
		return nil, err
	}
	var out EInvoice
	err := s.t.Post(ctx, "/v1/gst/invoices/"+url.PathEscape(invoiceID)+"/irn", nil, &out)
	return &out, err
}

// GetIRN reads an invoice's e-invoice (IRN) details.
func (s *GSTService) GetIRN(ctx context.Context, invoiceID string) (*EInvoice, error) {
	if err := validation.Required("invoiceId", invoiceID); err != nil {
		return nil, err
	}
	var out EInvoice
	err := s.t.Get(ctx, "/v1/gst/invoices/"+url.PathEscape(invoiceID)+"/irn", transport.RequestOptions{}, &out)
	return &out, err
}

// CancelIRN cancels an invoice's IRN within the regulatory window.
func (s *GSTService) CancelIRN(ctx context.Context, invoiceID, reason string) (*EInvoice, error) {
	if err := validation.Required("invoiceId", invoiceID); err != nil {
		return nil, err
	}
	if err := validation.Required("reason", reason); err != nil {
		return nil, err
	}
	var out EInvoice
	err := s.t.Post(ctx, "/v1/gst/invoices/"+url.PathEscape(invoiceID)+"/irn/cancel", map[string]string{"reason": reason}, &out)
	return &out, err
}

// ── GST AI (HSN/SAC classification + rate-change impact) ────────────────────

// HSNSuggestion is one suggested HSN/SAC code for a product description.
// GSTRate is a whole-number percentage; Confidence is 0–1.
type HSNSuggestion struct {
	HSNSAC     string  `json:"hsnSac"`
	Kind       string  `json:"kind"`
	GSTRate    int     `json:"gstRate"`
	Confidence float64 `json:"confidence"`
	Label      string  `json:"label"`
}

// GSTClassification is the explainable output of GST.Classify. Confidence is
// 0–1; FellBack/RequiresReview are the AI-safety flags.
type GSTClassification struct {
	DecisionID     string          `json:"decisionId"`
	Model          string          `json:"model"`
	Source         string          `json:"source"`
	FellBack       bool            `json:"fellBack"`
	RequiresReview bool            `json:"requiresReview"`
	Confidence     float64         `json:"confidence"`
	Explanation    string          `json:"explanation"`
	Suggestions    []HSNSuggestion `json:"suggestions"`
}

// CreateGSTRegChangeInput is the body of GST.CreateRegChange. NewRatePct and
// EffectiveDate are required; EffectiveDate is an ISO date. ChangeType defaults
// to RATE_CHANGE.
type CreateGSTRegChangeInput struct {
	HSNSAC        string `json:"hsnSac"`
	ChangeType    string `json:"changeType,omitempty"`
	OldRatePct    int    `json:"oldRatePct,omitempty"`
	NewRatePct    int    `json:"newRatePct"`
	EffectiveDate string `json:"effectiveDate"`
	Title         string `json:"title"`
	Source        string `json:"source,omitempty"`
}

// GSTRegChange is a recorded GST rate/regulation change. EffectiveDate is an ISO
// date.
type GSTRegChange struct {
	ID            string     `json:"id"`
	HSNSAC        string     `json:"hsnSac"`
	ChangeType    string     `json:"changeType"`
	OldRatePct    int        `json:"oldRatePct"`
	NewRatePct    int        `json:"newRatePct"`
	EffectiveDate string     `json:"effectiveDate"`
	Title         string     `json:"title"`
	Source        string     `json:"source"`
	AnnouncedAt   *time.Time `json:"announcedAt"`
}

// GSTInvoiceImpact is one invoice's projected tax delta under a rate change. All
// *Minor amounts are in minor units.
type GSTInvoiceImpact struct {
	InvoiceID        string `json:"invoiceId"`
	InvoiceNumber    string `json:"invoiceNumber"`
	TaxableMinor     int64  `json:"taxableMinor"`
	CurrentGSTMinor  int64  `json:"currentGstMinor"`
	ForecastGSTMinor int64  `json:"forecastGstMinor"`
	DeltaGSTMinor    int64  `json:"deltaGstMinor"`
}

// GSTRegChangeImpact is the projected impact of a rate change across the
// merchant's open invoices. All *Minor amounts are in minor units; Confidence is
// 0–1.
type GSTRegChangeImpact struct {
	ChangeID             string             `json:"changeId"`
	HSNSAC               string             `json:"hsnSac"`
	OldRatePct           int                `json:"oldRatePct"`
	NewRatePct           int                `json:"newRatePct"`
	EffectiveDate        string             `json:"effectiveDate"`
	Forecast             bool               `json:"forecast"`
	Confidence           float64            `json:"confidence"`
	Disclaimer           string             `json:"disclaimer"`
	AffectedInvoiceCount int                `json:"affectedInvoiceCount"`
	AffectedLineCount    int                `json:"affectedLineCount"`
	TotalTaxableMinor    int64              `json:"totalTaxableMinor"`
	CurrentGSTMinor      int64              `json:"currentGstMinor"`
	ForecastGSTMinor     int64              `json:"forecastGstMinor"`
	DeltaGSTMinor        int64              `json:"deltaGstMinor"`
	DecisionID           string             `json:"decisionId"`
	Invoices             []GSTInvoiceImpact `json:"invoices"`
}

// Classify suggests HSN/SAC codes (and GST rates) for a product description. No
// state change.
func (s *GSTService) Classify(ctx context.Context, description string) (*GSTClassification, error) {
	if err := validation.Required("description", description); err != nil {
		return nil, err
	}
	var out GSTClassification
	err := s.t.Post(ctx, "/v1/gst/classify", map[string]string{"description": description}, &out)
	return &out, err
}

// CreateRegChange records a GST rate/regulation change (HTTP 201).
func (s *GSTService) CreateRegChange(ctx context.Context, in CreateGSTRegChangeInput) (*GSTRegChange, error) {
	if err := validation.Required("hsnSac", in.HSNSAC); err != nil {
		return nil, err
	}
	if err := validation.Required("title", in.Title); err != nil {
		return nil, err
	}
	if err := validation.Required("effectiveDate", in.EffectiveDate); err != nil {
		return nil, err
	}
	var out GSTRegChange
	err := s.t.Post(ctx, "/v1/gst/reg-changes", in, &out)
	return &out, err
}

// ListRegChanges returns the merchant's recorded rate/regulation changes.
func (s *GSTService) ListRegChanges(ctx context.Context) ([]GSTRegChange, error) {
	var out []GSTRegChange
	err := s.t.Get(ctx, "/v1/gst/reg-changes", transport.RequestOptions{}, &out)
	return out, err
}

// RegChangeImpact projects a rate change's impact across the merchant's open
// invoices.
func (s *GSTService) RegChangeImpact(ctx context.Context, regChangeID string) (*GSTRegChangeImpact, error) {
	if err := validation.Required("id", regChangeID); err != nil {
		return nil, err
	}
	var out GSTRegChangeImpact
	err := s.t.Get(ctx, "/v1/gst/reg-changes/"+url.PathEscape(regChangeID)+"/impact", transport.RequestOptions{}, &out)
	return &out, err
}
