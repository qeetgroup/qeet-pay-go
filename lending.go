package qeetpay

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// LendingService offers and disburses working-capital advances repaid from
// settlement sweeps (PRD Module 10).
type LendingService struct{ t *transport.Transport }

// OfferInput is the body of Lending.RequestOffer. AvgMonthlyVolumeMinor is in
// minor units.
type OfferInput struct {
	Currency              string `json:"currency"`
	AvgMonthlyVolumeMinor int64  `json:"avgMonthlyVolumeMinor"`
}

// LoanOffer is a working-capital offer. *Minor amounts are in minor units; bps
// fields are basis points.
type LoanOffer struct {
	ID                  string     `json:"id"`
	Currency            string     `json:"currency"`
	PrincipalMinor      int64      `json:"principalMinor"`
	FeeBps              int        `json:"feeBps"`
	FeeMinor            int64      `json:"feeMinor"`
	TotalRepayableMinor int64      `json:"totalRepayableMinor"`
	RepaymentPercentBps int        `json:"repaymentPercentBps"`
	Status              string     `json:"status"`
	ExpiresAt           *time.Time `json:"expiresAt"`
	CreatedAt           *time.Time `json:"createdAt"`
}

// LoanRepayment is one settlement-sweep repayment. *Minor amounts are in minor
// units.
type LoanRepayment struct {
	SettlementAmountMinor int64      `json:"settlementAmountMinor"`
	SweptMinor            int64      `json:"sweptMinor"`
	LedgerEntryID         string     `json:"ledgerEntryId"`
	CreatedAt             *time.Time `json:"createdAt"`
}

// LoanSummary is a loan header. *Minor amounts are in minor units.
type LoanSummary struct {
	ID                  string     `json:"id"`
	OfferID             string     `json:"offerId"`
	Currency            string     `json:"currency"`
	PrincipalMinor      int64      `json:"principalMinor"`
	FeeMinor            int64      `json:"feeMinor"`
	TotalRepayableMinor int64      `json:"totalRepayableMinor"`
	OutstandingMinor    int64      `json:"outstandingMinor"`
	RepaymentPercentBps int        `json:"repaymentPercentBps"`
	Status              string     `json:"status"`
	DisbursedEntryID    string     `json:"disbursedEntryId"`
	DisbursedAt         *time.Time `json:"disbursedAt"`
	RepaidAt            *time.Time `json:"repaidAt"`
}

// Loan is a loan with its repayment history.
type Loan struct {
	Loan       LoanSummary     `json:"loan"`
	Repayments []LoanRepayment `json:"repayments"`
}

// RepaymentInput is the body of Lending.ApplyRepayment. SettlementAmountMinor is
// in minor units.
type RepaymentInput struct {
	SettlementAmountMinor int64  `json:"settlementAmountMinor"`
	SourceRef             string `json:"sourceRef,omitempty"`
}

// RequestOffer underwrites and returns a working-capital advance offer.
func (s *LendingService) RequestOffer(ctx context.Context, in OfferInput) (*LoanOffer, error) {
	if err := validation.Required("currency", in.Currency); err != nil {
		return nil, err
	}
	var out LoanOffer
	err := s.t.Post(ctx, "/v1/lending/offers", in, &out)
	return &out, err
}

// ListOffers returns the merchant's offers.
func (s *LendingService) ListOffers(ctx context.Context) ([]LoanOffer, error) {
	var out []LoanOffer
	err := s.t.Get(ctx, "/v1/lending/offers", transport.RequestOptions{}, &out)
	return out, err
}

// AcceptOffer accepts an offer, disbursing the funds and creating a loan.
func (s *LendingService) AcceptOffer(ctx context.Context, offerID string) (*Loan, error) {
	if err := validation.Required("offerId", offerID); err != nil {
		return nil, err
	}
	var out Loan
	err := s.t.Post(ctx, "/v1/lending/offers/"+url.PathEscape(offerID)+"/accept", nil, &out)
	return &out, err
}

// ListLoans returns the merchant's loans.
func (s *LendingService) ListLoans(ctx context.Context) ([]LoanSummary, error) {
	var out []LoanSummary
	err := s.t.Get(ctx, "/v1/lending/loans", transport.RequestOptions{}, &out)
	return out, err
}

// GetLoan returns a loan with its repayments.
func (s *LendingService) GetLoan(ctx context.Context, loanID string) (*Loan, error) {
	if err := validation.Required("loanId", loanID); err != nil {
		return nil, err
	}
	var out Loan
	err := s.t.Get(ctx, "/v1/lending/loans/"+url.PathEscape(loanID), transport.RequestOptions{}, &out)
	return &out, err
}

// ApplyRepayment sweeps part of a settlement toward a loan and returns the
// updated loan.
func (s *LendingService) ApplyRepayment(ctx context.Context, loanID string, in RepaymentInput) (*Loan, error) {
	if err := validation.Required("loanId", loanID); err != nil {
		return nil, err
	}
	var out Loan
	err := s.t.Post(ctx, "/v1/lending/loans/"+url.PathEscape(loanID)+"/repayments", in, &out)
	return &out, err
}
