package qeetpay

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// TDSService records tax-at-source (TDS/TCS) deductions and issues deductee
// certificates (PRD Module 06).
type TDSService struct{ t *transport.Transport }

// TaxKind distinguishes TDS from TCS.
type TaxKind string

const (
	TaxKindTDS TaxKind = "TDS"
	TaxKindTCS TaxKind = "TCS"
)

// RecordDeductionInput is the body of TDS.RecordDeduction. GrossMinor is in
// minor units; RateBps is basis points; DeductedOn is an ISO date.
type RecordDeductionInput struct {
	Kind           TaxKind `json:"kind"`
	Section        string  `json:"section"`
	DeducteeName   string  `json:"deducteeName"`
	DeducteePAN    string  `json:"deducteePan,omitempty"`
	GrossMinor     int64   `json:"grossMinor"`
	RateBps        int     `json:"rateBps"`
	TransactionRef string  `json:"transactionRef,omitempty"`
	DeductedOn     string  `json:"deductedOn"`
}

// TDSDeduction is a recorded deduction. GrossMinor/TaxMinor are in minor units.
type TDSDeduction struct {
	ID             string     `json:"id"`
	Kind           string     `json:"kind"`
	Section        string     `json:"section"`
	DeducteeName   string     `json:"deducteeName"`
	DeducteePAN    string     `json:"deducteePan"`
	GrossMinor     int64      `json:"grossMinor"`
	RateBps        int        `json:"rateBps"`
	TaxMinor       int64      `json:"taxMinor"`
	TransactionRef string     `json:"transactionRef"`
	DeductedOn     string     `json:"deductedOn"`
	Quarter        string     `json:"quarter"`
	CertificateNo  string     `json:"certificateNo"`
	CreatedAt      *time.Time `json:"createdAt"`
}

// TDSQuarterlySummary is the per-section quarterly rollup for return filing. All
// *Minor amounts are in minor units.
type TDSQuarterlySummary struct {
	Quarter         string           `json:"quarter"`
	Count           int              `json:"count"`
	TotalGrossMinor int64            `json:"totalGrossMinor"`
	TotalTaxMinor   int64            `json:"totalTaxMinor"`
	TaxBySection    map[string]int64 `json:"taxBySection"`
}

// RecordDeduction records a tax-at-source deduction.
func (s *TDSService) RecordDeduction(ctx context.Context, in RecordDeductionInput) (*TDSDeduction, error) {
	if err := validation.Required("kind", string(in.Kind)); err != nil {
		return nil, err
	}
	if err := validation.Required("section", in.Section); err != nil {
		return nil, err
	}
	if err := validation.Required("deducteeName", in.DeducteeName); err != nil {
		return nil, err
	}
	var out TDSDeduction
	err := s.t.Post(ctx, "/v1/tds/deductions", in, &out)
	return &out, err
}

// ListDeductions returns the merchant's deductions.
func (s *TDSService) ListDeductions(ctx context.Context) ([]TDSDeduction, error) {
	var out []TDSDeduction
	err := s.t.Get(ctx, "/v1/tds/deductions", transport.RequestOptions{}, &out)
	return out, err
}

// GetDeduction returns a deduction by ID.
func (s *TDSService) GetDeduction(ctx context.Context, deductionID string) (*TDSDeduction, error) {
	if err := validation.Required("deductionId", deductionID); err != nil {
		return nil, err
	}
	var out TDSDeduction
	err := s.t.Get(ctx, "/v1/tds/deductions/"+url.PathEscape(deductionID), transport.RequestOptions{}, &out)
	return &out, err
}

// IssueCertificate issues a deductee certificate for a deduction.
func (s *TDSService) IssueCertificate(ctx context.Context, deductionID string) (*TDSDeduction, error) {
	if err := validation.Required("deductionId", deductionID); err != nil {
		return nil, err
	}
	var out TDSDeduction
	err := s.t.Post(ctx, "/v1/tds/deductions/"+url.PathEscape(deductionID)+"/certificate", nil, &out)
	return &out, err
}

// Summary returns the per-section quarterly rollup (quarter e.g. "2026-Q2").
func (s *TDSService) Summary(ctx context.Context, quarter string) (*TDSQuarterlySummary, error) {
	if err := validation.Required("quarter", quarter); err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Set("quarter", quarter)
	var out TDSQuarterlySummary
	err := s.t.Get(ctx, "/v1/tds/summary", transport.RequestOptions{Query: q}, &out)
	return &out, err
}

// ── TDS/TCS returns (Form 24Q / 26Q / 27EQ) ────────────────────────────────

// TDSReturnForm is the quarterly return form.
type TDSReturnForm string

const (
	TDSReturnForm24Q  TDSReturnForm = "FORM_24Q"
	TDSReturnForm26Q  TDSReturnForm = "FORM_26Q"
	TDSReturnForm27EQ TDSReturnForm = "FORM_27EQ"
)

// PrepareTDSReturnInput is the body of TDS.PrepareReturn. Quarter is a tax
// quarter (e.g. "2026-Q2"); Form defaults to FORM_26Q on the backend.
type PrepareTDSReturnInput struct {
	Form    TDSReturnForm `json:"form,omitempty"`
	Quarter string        `json:"quarter"`
}

// TDSReturnLine is one deductee line of a prepared return. GrossMinor/TaxMinor
// are in minor units; DeductedOn is an ISO date.
type TDSReturnLine struct {
	DeducteeName   string `json:"deducteeName"`
	DeducteePAN    string `json:"deducteePan"`
	Section        string `json:"section"`
	GrossMinor     int64  `json:"grossMinor"`
	RateBps        int    `json:"rateBps"`
	TaxMinor       int64  `json:"taxMinor"`
	DeductedOn     string `json:"deductedOn"`
	TransactionRef string `json:"transactionRef"`
}

// TDSReturnSummary is the header of a prepared/filed return. All *Minor amounts
// are in minor units; ChallanDate is an ISO date.
type TDSReturnSummary struct {
	ID              string     `json:"id"`
	Form            string     `json:"form"`
	FY              string     `json:"fy"`
	Quarter         string     `json:"quarter"`
	Status          string     `json:"status"`
	DeducteeCount   int        `json:"deducteeCount"`
	DeductionCount  int        `json:"deductionCount"`
	TotalGrossMinor int64      `json:"totalGrossMinor"`
	TotalTaxMinor   int64      `json:"totalTaxMinor"`
	BSRCode         string     `json:"bsrCode"`
	ChallanNo       string     `json:"challanNo"`
	ChallanDate     string     `json:"challanDate"`
	AckToken        string     `json:"ackToken"`
	PreparedAt      *time.Time `json:"preparedAt"`
	FiledAt         *time.Time `json:"filedAt"`
	CreatedAt       *time.Time `json:"createdAt"`
}

// TDSReturn is a prepared return with its per-deductee lines.
type TDSReturn struct {
	Return TDSReturnSummary `json:"ret"`
	Lines  []TDSReturnLine  `json:"lines"`
}

// PrepareReturn builds a quarterly TDS/TCS return from recorded deductions.
func (s *TDSService) PrepareReturn(ctx context.Context, in PrepareTDSReturnInput) (*TDSReturn, error) {
	if err := validation.Required("quarter", in.Quarter); err != nil {
		return nil, err
	}
	var out TDSReturn
	err := s.t.Post(ctx, "/v1/tds/returns/prepare", in, &out)
	return &out, err
}

// ListReturns returns the merchant's prepared/filed TDS returns.
func (s *TDSService) ListReturns(ctx context.Context) ([]TDSReturnSummary, error) {
	var out []TDSReturnSummary
	err := s.t.Get(ctx, "/v1/tds/returns", transport.RequestOptions{}, &out)
	return out, err
}

// GetReturn returns a prepared return with its lines.
func (s *TDSService) GetReturn(ctx context.Context, returnID string) (*TDSReturn, error) {
	if err := validation.Required("returnId", returnID); err != nil {
		return nil, err
	}
	var out TDSReturn
	err := s.t.Get(ctx, "/v1/tds/returns/"+url.PathEscape(returnID), transport.RequestOptions{}, &out)
	return &out, err
}

// FileReturn files a prepared return and records the acknowledgement token.
func (s *TDSService) FileReturn(ctx context.Context, returnID string) (*TDSReturnSummary, error) {
	if err := validation.Required("returnId", returnID); err != nil {
		return nil, err
	}
	var out TDSReturnSummary
	err := s.t.Post(ctx, "/v1/tds/returns/"+url.PathEscape(returnID)+"/file", nil, &out)
	return &out, err
}
