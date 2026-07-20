package qeetpay

import (
	"context"
	"net/http"
	"net/url"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// PayoutsService disburses single payouts with a maker-checker approval step
// (TAD Module 02).
type PayoutsService struct{ t *transport.Transport }

// PayoutRail is the disbursement rail.
type PayoutRail string

const (
	PayoutRailUPI  PayoutRail = "UPI"
	PayoutRailIMPS PayoutRail = "IMPS"
	PayoutRailNEFT PayoutRail = "NEFT"
	PayoutRailRTGS PayoutRail = "RTGS"
)

// CreatePayoutInput is the body of Payouts.Create. AmountMinor is in minor
// units; Destination is the beneficiary (VPA / account@ifsc). The payout is
// staged PENDING_APPROVAL.
type CreatePayoutInput struct {
	AmountMinor int64      `json:"amountMinor"`
	Currency    string     `json:"currency"`
	Rail        PayoutRail `json:"rail"`
	Destination string     `json:"destination"`
	Description string     `json:"description,omitempty"`
}

// Payout is a single payout. AmountMinor is in minor units.
type Payout struct {
	ID            string `json:"id"`
	AmountMinor   int64  `json:"amountMinor"`
	Currency      string `json:"currency"`
	Rail          string `json:"rail"`
	Status        string `json:"status"`
	LedgerEntryID string `json:"ledgerEntryId"`
}

// Create stages a payout for approval (HTTP 201).
func (s *PayoutsService) Create(ctx context.Context, in CreatePayoutInput) (*Payout, error) {
	if err := validation.Required("currency", in.Currency); err != nil {
		return nil, err
	}
	if err := validation.Required("rail", string(in.Rail)); err != nil {
		return nil, err
	}
	if err := validation.Required("destination", in.Destination); err != nil {
		return nil, err
	}
	var out Payout
	err := s.t.Post(ctx, "/v1/payouts", in, &out)
	return &out, err
}

// Approve is the maker-checker step: it disburses the payout and posts to the
// ledger. Idempotent via an Idempotency-Key (auto-set; override with
// WithIdempotencyKey).
func (s *PayoutsService) Approve(ctx context.Context, id string, opts ...RequestOption) (*Payout, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out Payout
	err := s.t.Do(ctx, http.MethodPost, "/v1/payouts/"+url.PathEscape(id)+"/approve", idempotentOptions(nil, opts), &out)
	return &out, err
}

// Reject closes a pending payout without disbursing.
func (s *PayoutsService) Reject(ctx context.Context, id string) (*Payout, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out Payout
	err := s.t.Post(ctx, "/v1/payouts/"+url.PathEscape(id)+"/reject", nil, &out)
	return &out, err
}

// Get returns a single payout by ID.
func (s *PayoutsService) Get(ctx context.Context, id string) (*Payout, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out Payout
	err := s.t.Get(ctx, "/v1/payouts/"+url.PathEscape(id), transport.RequestOptions{}, &out)
	return &out, err
}
