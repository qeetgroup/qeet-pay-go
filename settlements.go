package qeetpay

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// SettlementsService ingests provider settlement reports and reads their
// reconciliation outcome (TAD §6.2).
type SettlementsService struct{ t *transport.Transport }

// SettlementLineInput is one line of a provider settlement report. All *Minor
// amounts are in minor units.
type SettlementLineInput struct {
	PaymentID         string `json:"paymentId,omitempty"`
	ProviderPaymentID string `json:"providerPaymentId,omitempty"`
	GrossMinor        int64  `json:"grossMinor"`
	FeeMinor          int64  `json:"feeMinor"`
	TaxMinor          int64  `json:"taxMinor"`
}

// IngestSettlementInput is the body of Settlements.Ingest. ReportedNetMinor is
// the provider's stated net (in minor units); SettledAt/ReportedNetMinor are
// optional.
type IngestSettlementInput struct {
	Provider             string                `json:"provider"`
	ProviderSettlementID string                `json:"providerSettlementId"`
	Currency             string                `json:"currency"`
	SettledAt            *time.Time            `json:"settledAt,omitempty"`
	ReportedNetMinor     *int64                `json:"reportedNetMinor,omitempty"`
	Items                []SettlementLineInput `json:"items"`
}

// Discrepancy is one flagged reconciliation mismatch. *Minor amounts are in
// minor units.
type Discrepancy struct {
	Type              string `json:"type"`
	PaymentID         string `json:"paymentId"`
	ProviderPaymentID string `json:"providerPaymentId"`
	ExpectedMinor     *int64 `json:"expectedMinor"`
	ReportedMinor     *int64 `json:"reportedMinor"`
	Detail            string `json:"detail"`
}

// Reconciliation is the reconciliation outcome attached to a settlement.
type Reconciliation struct {
	ID               string        `json:"id"`
	Status           string        `json:"status"`
	MatchedCount     int           `json:"matchedCount"`
	DiscrepancyCount int           `json:"discrepancyCount"`
	Discrepancies    []Discrepancy `json:"discrepancies"`
}

// Settlement is an ingested provider settlement with its reconciliation. All
// *Minor amounts are in minor units.
type Settlement struct {
	ID                   string          `json:"id"`
	Provider             string          `json:"provider"`
	ProviderSettlementID string          `json:"providerSettlementId"`
	Currency             string          `json:"currency"`
	GrossAmountMinor     int64           `json:"grossAmountMinor"`
	FeeAmountMinor       int64           `json:"feeAmountMinor"`
	TaxAmountMinor       int64           `json:"taxAmountMinor"`
	NetAmountMinor       int64           `json:"netAmountMinor"`
	ItemCount            int             `json:"itemCount"`
	Status               string          `json:"status"`
	LedgerEntryID        string          `json:"ledgerEntryId"`
	Reconciliation       *Reconciliation `json:"reconciliation"`
}

// Ingest records a provider settlement report, posts the money movement, and
// reconciles it against captured payments (HTTP 201). Idempotent by the provider
// settlement id, and additionally via an Idempotency-Key (auto-set; override
// with WithIdempotencyKey).
func (s *SettlementsService) Ingest(ctx context.Context, in IngestSettlementInput, opts ...RequestOption) (*Settlement, error) {
	if err := validation.Required("provider", in.Provider); err != nil {
		return nil, err
	}
	if err := validation.Required("providerSettlementId", in.ProviderSettlementID); err != nil {
		return nil, err
	}
	var out Settlement
	err := s.t.Do(ctx, http.MethodPost, "/v1/settlements", idempotentOptions(in, opts), &out)
	return &out, err
}

// List returns the merchant's settlements with their reconciliation outcomes.
func (s *SettlementsService) List(ctx context.Context) ([]Settlement, error) {
	var out []Settlement
	err := s.t.Get(ctx, "/v1/settlements", transport.RequestOptions{}, &out)
	return out, err
}

// Get returns a settlement by ID.
func (s *SettlementsService) Get(ctx context.Context, id string) (*Settlement, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out Settlement
	err := s.t.Get(ctx, "/v1/settlements/"+url.PathEscape(id), transport.RequestOptions{}, &out)
	return &out, err
}
