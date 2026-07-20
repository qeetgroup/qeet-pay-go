package qeetpay

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// PaymentsService accepts payments and refunds, and inspects the smart
// provider-routing scorecards (PRD Module 01 / 07.3).
type PaymentsService struct{ t *transport.Transport }

// PaymentMethod is the instrument a payment is taken on.
type PaymentMethod string

const (
	PaymentMethodUPI        PaymentMethod = "UPI"
	PaymentMethodCard       PaymentMethod = "CARD"
	PaymentMethodNetBanking PaymentMethod = "NET_BANKING"
	PaymentMethodWallet     PaymentMethod = "WALLET"
)

// CreatePaymentInput is the body of Payments.Create. AmountMinor is in minor
// units (paise for INR). Method is required.
type CreatePaymentInput struct {
	AmountMinor     int64         `json:"amountMinor"`
	Currency        string        `json:"currency"`
	Method          PaymentMethod `json:"method"`
	Description     string        `json:"description,omitempty"`
	SimulateFailure bool          `json:"simulateFailure,omitempty"`
}

// Payment is a payment record. AmountMinor is in minor units.
type Payment struct {
	ID                string `json:"id"`
	AmountMinor       int64  `json:"amountMinor"`
	Currency          string `json:"currency"`
	Method            string `json:"method"`
	Status            string `json:"status"`
	ProviderPaymentID string `json:"providerPaymentId"`
	LedgerEntryID     string `json:"ledgerEntryId"`
}

// Refund is a refund against a payment. AmountMinor is in minor units.
type Refund struct {
	ID            string `json:"id"`
	PaymentID     string `json:"paymentId"`
	AmountMinor   int64  `json:"amountMinor"`
	Status        string `json:"status"`
	LedgerEntryID string `json:"ledgerEntryId"`
}

// RefundInput is the body of Payments.Refund. AmountMinor is in minor units.
type RefundInput struct {
	AmountMinor int64  `json:"amountMinor"`
	Reason      string `json:"reason,omitempty"`
}

// Create authorizes a new payment (HTTP 201).
func (s *PaymentsService) Create(ctx context.Context, in CreatePaymentInput) (*Payment, error) {
	if err := validation.Required("currency", in.Currency); err != nil {
		return nil, err
	}
	if err := validation.Required("method", string(in.Method)); err != nil {
		return nil, err
	}
	var out Payment
	err := s.t.Post(ctx, "/v1/payments", in, &out)
	return &out, err
}

// Get returns a single payment by ID.
func (s *PaymentsService) Get(ctx context.Context, id string) (*Payment, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out Payment
	err := s.t.Get(ctx, "/v1/payments/"+url.PathEscape(id), transport.RequestOptions{}, &out)
	return &out, err
}

// Capture captures an authorized payment and posts the ledger entry. Idempotent
// — the SDK sets an Idempotency-Key so a retry never double-captures; override
// with WithIdempotencyKey.
func (s *PaymentsService) Capture(ctx context.Context, id string, opts ...RequestOption) (*Payment, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out Payment
	err := s.t.Do(ctx, http.MethodPost, "/v1/payments/"+url.PathEscape(id)+"/capture", idempotentOptions(nil, opts), &out)
	return &out, err
}

// Refund refunds (part of) a captured payment (HTTP 201). Idempotent via an
// Idempotency-Key (auto-set; override with WithIdempotencyKey).
func (s *PaymentsService) Refund(ctx context.Context, id string, in RefundInput, opts ...RequestOption) (*Refund, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out Refund
	err := s.t.Do(ctx, http.MethodPost, "/v1/payments/"+url.PathEscape(id)+"/refund", idempotentOptions(in, opts), &out)
	return &out, err
}

// ListRefunds returns the refunds against a payment.
func (s *PaymentsService) ListRefunds(ctx context.Context, id string) ([]Refund, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out []Refund
	err := s.t.Get(ctx, "/v1/payments/"+url.PathEscape(id)+"/refunds", transport.RequestOptions{}, &out)
	return out, err
}

// ── Provider routing (smart orchestration) ─────────────────────────────────

// ProviderScorecard is one provider's routing scorecard: auth rate, health, and
// cost basis (CostBps in basis points).
type ProviderScorecard struct {
	Provider            string    `json:"provider"`
	Attempts            int64     `json:"attempts"`
	Successes           int64     `json:"successes"`
	Failures            int64     `json:"failures"`
	AuthRate            float64   `json:"authRate"`
	ConsecutiveFailures int       `json:"consecutiveFailures"`
	CostBps             int       `json:"costBps"`
	Health              string    `json:"health"`
	LastOutcomeAt       time.Time `json:"lastOutcomeAt"`
}

// Scorecards lists the per-provider routing scorecards.
func (s *PaymentsService) Scorecards(ctx context.Context) ([]ProviderScorecard, error) {
	var out []ProviderScorecard
	err := s.t.Get(ctx, "/v1/payments/providers/scorecards", transport.RequestOptions{}, &out)
	return out, err
}

// SetProviderCost sets a provider's cost basis (basis points, 0–10000) used
// when routing.
func (s *PaymentsService) SetProviderCost(ctx context.Context, provider string, costBps int) (*ProviderScorecard, error) {
	if err := validation.Required("provider", provider); err != nil {
		return nil, err
	}
	var out ProviderScorecard
	err := s.t.Put(ctx, "/v1/payments/providers/"+url.PathEscape(provider)+"/cost", map[string]int{"costBps": costBps}, &out)
	return &out, err
}

// RankedProvider is one provider in a routing explanation, with its predicted
// auth rate, cost basis (CostBps, basis points), health, and blended score.
type RankedProvider struct {
	Provider          string  `json:"provider"`
	PredictedAuthRate float64 `json:"predictedAuthRate"`
	CostBps           int     `json:"costBps"`
	Health            string  `json:"health"`
	Score             float64 `json:"score"`
	Why               string  `json:"why"`
}

// RoutingCompliance is the GST place-of-supply compliance check folded into a
// routing explanation.
type RoutingCompliance struct {
	GSTINPresent           bool     `json:"gstinPresent"`
	GSTINValid             bool     `json:"gstinValid"`
	SupplierStateCode      string   `json:"supplierStateCode"`
	PlaceOfSupplyStateCode string   `json:"placeOfSupplyStateCode"`
	SupplyType             string   `json:"supplyType"`
	IGSTApplicable         bool     `json:"igstApplicable"`
	Compliant              bool     `json:"compliant"`
	Notes                  []string `json:"notes"`
}

// RoutingExplanation is the explainable smart-routing decision: the ranked
// providers, the recommended one, and how it was chosen.
type RoutingExplanation struct {
	Ranking             []RankedProvider   `json:"ranking"`
	RecommendedProvider string             `json:"recommendedProvider"`
	Method              string             `json:"method"`
	AIAssisted          bool               `json:"aiAssisted"`
	DecisionID          string             `json:"decisionId"`
	Compliance          *RoutingCompliance `json:"compliance"`
	Explanation         string             `json:"explanation"`
}

// RoutingExplain returns an explainable smart-routing ranking. candidates
// restricts the providers considered (nil = all); gstin/placeOfSupply feed the
// GST compliance check (both optional). No state change.
func (s *PaymentsService) RoutingExplain(ctx context.Context, candidates []string, gstin, placeOfSupply string) (*RoutingExplanation, error) {
	q := url.Values{}
	for _, c := range candidates {
		q.Add("candidates", c)
	}
	if gstin != "" {
		q.Set("gstin", gstin)
	}
	if placeOfSupply != "" {
		q.Set("placeOfSupply", placeOfSupply)
	}
	var out RoutingExplanation
	err := s.t.Get(ctx, "/v1/payments/providers/routing-explain", transport.RequestOptions{Query: q}, &out)
	return &out, err
}
