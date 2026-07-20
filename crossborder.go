package qeetpay

import (
	"context"
	"encoding/json"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// CrossBorderService raises foreign-currency export invoices and records inward
// remittances FX-converted to INR (PRD Module 14).
type CrossBorderService struct{ t *transport.Transport }

// CreateExportInvoiceInput is the body of CrossBorder.CreateExportInvoice.
// ForeignAmountMinor is in the foreign currency's minor units. LUT defaults to
// true when omitted.
type CreateExportInvoiceInput struct {
	InvoiceNumber      string `json:"invoiceNumber"`
	BuyerCountry       string `json:"buyerCountry"`
	Currency           string `json:"currency"`
	ForeignAmountMinor int64  `json:"foreignAmountMinor"`
	PurposeCode        string `json:"purposeCode"`
	LUT                *bool  `json:"lut,omitempty"`
}

// InwardRemittance is a recorded foreign inward remittance. *Minor amounts are
// in minor units; FxRate is the applied conversion rate.
type InwardRemittance struct {
	ID                 string      `json:"id"`
	ForeignAmountMinor int64       `json:"foreignAmountMinor"`
	ForeignCurrency    string      `json:"foreignCurrency"`
	FxRate             json.Number `json:"fxRate"`
	INRAmountMinor     int64       `json:"inrAmountMinor"`
	FIRAReference      string      `json:"firaReference"`
	PurposeCode        string      `json:"purposeCode"`
	LedgerEntryID      string      `json:"ledgerEntryId"`
	RemittedAt         *time.Time  `json:"remittedAt"`
}

// ExportInvoiceSummary is an export-invoice header. ForeignAmountMinor is in the
// foreign currency's minor units.
type ExportInvoiceSummary struct {
	ID                 string     `json:"id"`
	InvoiceNumber      string     `json:"invoiceNumber"`
	BuyerCountry       string     `json:"buyerCountry"`
	Currency           string     `json:"currency"`
	ForeignAmountMinor int64      `json:"foreignAmountMinor"`
	PurposeCode        string     `json:"purposeCode"`
	LUT                bool       `json:"lut"`
	Status             string     `json:"status"`
	CreatedAt          *time.Time `json:"createdAt"`
}

// ExportInvoice is an export invoice with its inward remittances.
type ExportInvoice struct {
	Invoice     ExportInvoiceSummary `json:"invoice"`
	Remittances []InwardRemittance   `json:"remittances"`
}

// RemittanceInput is the body of CrossBorder.RecordRemittance. ForeignAmountMinor
// is in the foreign currency's minor units.
type RemittanceInput struct {
	ForeignAmountMinor int64  `json:"foreignAmountMinor"`
	FIRAReference      string `json:"firaReference"`
}

// CreateExportInvoice raises a foreign-currency export invoice (HTTP 201).
func (s *CrossBorderService) CreateExportInvoice(ctx context.Context, in CreateExportInvoiceInput) (*ExportInvoice, error) {
	if err := validation.Required("invoiceNumber", in.InvoiceNumber); err != nil {
		return nil, err
	}
	if err := validation.Required("currency", in.Currency); err != nil {
		return nil, err
	}
	if err := validation.Required("purposeCode", in.PurposeCode); err != nil {
		return nil, err
	}
	var out ExportInvoice
	err := s.t.Post(ctx, "/v1/crossborder/export-invoices", in, &out)
	return &out, err
}

// ListExportInvoices returns the merchant's export invoices.
func (s *CrossBorderService) ListExportInvoices(ctx context.Context) ([]ExportInvoiceSummary, error) {
	var out []ExportInvoiceSummary
	err := s.t.Get(ctx, "/v1/crossborder/export-invoices", transport.RequestOptions{}, &out)
	return out, err
}

// GetExportInvoice returns an export invoice with its remittances.
func (s *CrossBorderService) GetExportInvoice(ctx context.Context, exportInvoiceID string) (*ExportInvoice, error) {
	if err := validation.Required("exportInvoiceId", exportInvoiceID); err != nil {
		return nil, err
	}
	var out ExportInvoice
	err := s.t.Get(ctx, "/v1/crossborder/export-invoices/"+url.PathEscape(exportInvoiceID), transport.RequestOptions{}, &out)
	return &out, err
}

// RecordRemittance records a foreign inward remittance against an export invoice
// (FX-converted to INR, HTTP 201).
func (s *CrossBorderService) RecordRemittance(ctx context.Context, exportInvoiceID string, in RemittanceInput) (*InwardRemittance, error) {
	if err := validation.Required("exportInvoiceId", exportInvoiceID); err != nil {
		return nil, err
	}
	if err := validation.Required("firaReference", in.FIRAReference); err != nil {
		return nil, err
	}
	var out InwardRemittance
	err := s.t.Post(ctx, "/v1/crossborder/export-invoices/"+url.PathEscape(exportInvoiceID)+"/remittances", in, &out)
	return &out, err
}

// ── Outbound remittances (LRS / TCS) ────────────────────────────────────────

// CreateOutboundRemittanceInput is the body of CrossBorder.CreateOutbound. All
// beneficiary fields plus Currency, ForeignAmountMinor and PurposeCode are
// required. ForeignAmountMinor is in the foreign currency's minor units.
type CreateOutboundRemittanceInput struct {
	BeneficiaryName    string `json:"beneficiaryName"`
	BeneficiarySwift   string `json:"beneficiarySwift"`
	BeneficiaryAccount string `json:"beneficiaryAccount"`
	BeneficiaryCountry string `json:"beneficiaryCountry"`
	Currency           string `json:"currency"`
	ForeignAmountMinor int64  `json:"foreignAmountMinor"`
	PurposeCode        string `json:"purposeCode"`
}

// OutboundRemittance is a foreign outward remittance under LRS. *Minor amounts
// are in minor units (INR fields in paise, foreign in the currency's minor unit);
// FxRate is the applied conversion rate.
type OutboundRemittance struct {
	ID                      string      `json:"id"`
	BeneficiaryName         string      `json:"beneficiaryName"`
	BeneficiarySwift        string      `json:"beneficiarySwift"`
	BeneficiaryCountry      string      `json:"beneficiaryCountry"`
	PurposeCode             string      `json:"purposeCode"`
	Currency                string      `json:"currency"`
	ForeignAmountMinor      int64       `json:"foreignAmountMinor"`
	FxRate                  json.Number `json:"fxRate"`
	PrincipalINRMinor       int64       `json:"principalInrMinor"`
	TCSMinor                int64       `json:"tcsMinor"`
	INRDebitedMinor         int64       `json:"inrDebitedMinor"`
	FinancialYear           string      `json:"financialYear"`
	LRSCumulativeAfterMinor int64       `json:"lrsCumulativeAfterMinor"`
	Status                  string      `json:"status"`
	LedgerEntryID           string      `json:"ledgerEntryId"`
	RemittanceReference     string      `json:"remittanceReference"`
	CreatedAt               *time.Time  `json:"createdAt"`
}

// OutboundRemittanceEvent is one event in an outbound remittance's lifecycle.
// AmountMinor is in minor units.
type OutboundRemittanceEvent struct {
	Type          string     `json:"type"`
	AmountMinor   int64      `json:"amountMinor"`
	LedgerEntryID string     `json:"ledgerEntryId"`
	Note          string     `json:"note"`
	CreatedAt     *time.Time `json:"createdAt"`
}

// OutboundRemittanceDetail is an outbound remittance with its event history.
type OutboundRemittanceDetail struct {
	Remittance OutboundRemittance        `json:"remittance"`
	Events     []OutboundRemittanceEvent `json:"events"`
}

// OutboundQuoteInput is the body of CrossBorder.QuoteOutbound. ForeignAmountMinor
// is in the foreign currency's minor units.
type OutboundQuoteInput struct {
	Currency           string `json:"currency"`
	ForeignAmountMinor int64  `json:"foreignAmountMinor"`
}

// OutboundRemittanceQuote is a priced outbound-remittance quote (FX + LRS/TCS
// projection). All *Minor amounts are in minor units; FxRate is the quoted rate.
type OutboundRemittanceQuote struct {
	Currency                 string      `json:"currency"`
	ForeignAmountMinor       int64       `json:"foreignAmountMinor"`
	FxRate                   json.Number `json:"fxRate"`
	PrincipalINRMinor        int64       `json:"principalInrMinor"`
	FinancialYear            string      `json:"financialYear"`
	LRSCumulativeBeforeMinor int64       `json:"lrsCumulativeBeforeMinor"`
	LRSThresholdMinor        int64       `json:"lrsThresholdMinor"`
	TCSMinor                 int64       `json:"tcsMinor"`
	TCSBps                   int         `json:"tcsBps"`
	INRDebitedMinor          int64       `json:"inrDebitedMinor"`
}

// ListOutbound returns the merchant's outbound remittances.
func (s *CrossBorderService) ListOutbound(ctx context.Context) ([]OutboundRemittance, error) {
	var out []OutboundRemittance
	err := s.t.Get(ctx, "/v1/crossborder/outbound", transport.RequestOptions{}, &out)
	return out, err
}

// CreateOutbound raises an outbound remittance (LRS + TCS applied, HTTP 201).
func (s *CrossBorderService) CreateOutbound(ctx context.Context, in CreateOutboundRemittanceInput) (*OutboundRemittance, error) {
	if err := validation.Required("beneficiaryName", in.BeneficiaryName); err != nil {
		return nil, err
	}
	if err := validation.Required("currency", in.Currency); err != nil {
		return nil, err
	}
	if err := validation.Required("purposeCode", in.PurposeCode); err != nil {
		return nil, err
	}
	var out OutboundRemittance
	err := s.t.Post(ctx, "/v1/crossborder/outbound", in, &out)
	return &out, err
}

// GetOutbound returns an outbound remittance with its event history.
func (s *CrossBorderService) GetOutbound(ctx context.Context, remittanceID string) (*OutboundRemittanceDetail, error) {
	if err := validation.Required("remittanceId", remittanceID); err != nil {
		return nil, err
	}
	var out OutboundRemittanceDetail
	err := s.t.Get(ctx, "/v1/crossborder/outbound/"+url.PathEscape(remittanceID), transport.RequestOptions{}, &out)
	return &out, err
}

// QuoteOutbound prices an outbound remittance without creating it.
func (s *CrossBorderService) QuoteOutbound(ctx context.Context, in OutboundQuoteInput) (*OutboundRemittanceQuote, error) {
	if err := validation.Required("currency", in.Currency); err != nil {
		return nil, err
	}
	var out OutboundRemittanceQuote
	err := s.t.Post(ctx, "/v1/crossborder/outbound/quote", in, &out)
	return &out, err
}

// MarkOutboundRemitted marks an outbound remittance remitted with its bank/SWIFT
// reference.
func (s *CrossBorderService) MarkOutboundRemitted(ctx context.Context, remittanceID, remittanceReference string) (*OutboundRemittance, error) {
	if err := validation.Required("remittanceId", remittanceID); err != nil {
		return nil, err
	}
	if err := validation.Required("remittanceReference", remittanceReference); err != nil {
		return nil, err
	}
	var out OutboundRemittance
	err := s.t.Post(ctx, "/v1/crossborder/outbound/"+url.PathEscape(remittanceID)+"/mark-remitted", map[string]string{"remittanceReference": remittanceReference}, &out)
	return &out, err
}

// MarkOutboundFailed marks an outbound remittance failed, reversing the INR debit.
func (s *CrossBorderService) MarkOutboundFailed(ctx context.Context, remittanceID, reason string) (*OutboundRemittance, error) {
	if err := validation.Required("remittanceId", remittanceID); err != nil {
		return nil, err
	}
	if err := validation.Required("reason", reason); err != nil {
		return nil, err
	}
	var out OutboundRemittance
	err := s.t.Post(ctx, "/v1/crossborder/outbound/"+url.PathEscape(remittanceID)+"/mark-failed", map[string]string{"reason": reason}, &out)
	return &out, err
}
