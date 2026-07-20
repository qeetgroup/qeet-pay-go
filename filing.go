package qeetpay

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// FilingService prepares and files GSTR-1 / GSTR-3B returns (TAD §7.4).
type FilingService struct{ t *transport.Transport }

// GSTReturnType is the return kind.
type GSTReturnType string

const (
	GSTReturnTypeGSTR1  GSTReturnType = "GSTR1"
	GSTReturnTypeGSTR3B GSTReturnType = "GSTR3B"
)

// PrepareReturnInput is the body of Filing.PrepareReturn. Period is a tax
// period (e.g. "2026-07"). Type defaults to GSTR1.
type PrepareReturnInput struct {
	Type   GSTReturnType `json:"type,omitempty"`
	Period string        `json:"period"`
}

// GSTReturnLine is one invoice line of a prepared return. All *Minor amounts are
// in minor units.
type GSTReturnLine struct {
	InvoiceNumber string `json:"invoiceNumber"`
	BuyerGSTIN    string `json:"buyerGstin"`
	PlaceOfSupply string `json:"placeOfSupply"`
	SupplyType    string `json:"supplyType"`
	TaxableMinor  int64  `json:"taxableMinor"`
	CGSTMinor     int64  `json:"cgstMinor"`
	SGSTMinor     int64  `json:"sgstMinor"`
	IGSTMinor     int64  `json:"igstMinor"`
}

// GSTReturnSummary is the header of a prepared/filed return. All *Minor amounts
// are in minor units.
type GSTReturnSummary struct {
	ID                string     `json:"id"`
	Type              string     `json:"type"`
	Period            string     `json:"period"`
	Status            string     `json:"status"`
	InvoiceCount      int        `json:"invoiceCount"`
	TotalTaxableMinor int64      `json:"totalTaxableMinor"`
	TotalCGSTMinor    int64      `json:"totalCgstMinor"`
	TotalSGSTMinor    int64      `json:"totalSgstMinor"`
	TotalIGSTMinor    int64      `json:"totalIgstMinor"`
	TotalTaxMinor     int64      `json:"totalTaxMinor"`
	ARN               string     `json:"arn"`
	PreparedAt        *time.Time `json:"preparedAt"`
	FiledAt           *time.Time `json:"filedAt"`
}

// GSTReturn is a prepared return with its per-invoice lines.
type GSTReturn struct {
	Return GSTReturnSummary `json:"ret"`
	Lines  []GSTReturnLine  `json:"lines"`
}

// PrepareReturn builds a return for a tax period from the merchant's invoices.
func (s *FilingService) PrepareReturn(ctx context.Context, in PrepareReturnInput) (*GSTReturn, error) {
	if err := validation.Required("period", in.Period); err != nil {
		return nil, err
	}
	var out GSTReturn
	err := s.t.Post(ctx, "/v1/gst/returns/prepare", in, &out)
	return &out, err
}

// List returns the merchant's prepared/filed returns.
func (s *FilingService) List(ctx context.Context) ([]GSTReturnSummary, error) {
	var out []GSTReturnSummary
	err := s.t.Get(ctx, "/v1/gst/returns", transport.RequestOptions{}, &out)
	return out, err
}

// Get returns a prepared return with its lines.
func (s *FilingService) Get(ctx context.Context, returnID string) (*GSTReturn, error) {
	if err := validation.Required("returnId", returnID); err != nil {
		return nil, err
	}
	var out GSTReturn
	err := s.t.Get(ctx, "/v1/gst/returns/"+url.PathEscape(returnID), transport.RequestOptions{}, &out)
	return &out, err
}

// File files a prepared return to GSTN and records the ARN.
func (s *FilingService) File(ctx context.Context, returnID string) (*GSTReturnSummary, error) {
	if err := validation.Required("returnId", returnID); err != nil {
		return nil, err
	}
	var out GSTReturnSummary
	err := s.t.Post(ctx, "/v1/gst/returns/"+url.PathEscape(returnID)+"/file", nil, &out)
	return &out, err
}
