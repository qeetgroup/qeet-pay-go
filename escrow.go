package qeetpay

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// EscrowService holds buyer funds and releases/refunds them on confirmation (PRD
// Module 10).
type EscrowService struct{ t *transport.Transport }

// HoldInput is the body of Escrow.Hold. AmountMinor is in minor units.
type HoldInput struct {
	BuyerRef    string `json:"buyerRef"`
	SellerRef   string `json:"sellerRef"`
	AmountMinor int64  `json:"amountMinor"`
	Currency    string `json:"currency"`
	Description string `json:"description,omitempty"`
}

// EscrowEvent is one hold/release/refund event. AmountMinor is in minor units.
type EscrowEvent struct {
	Type          string     `json:"type"`
	AmountMinor   int64      `json:"amountMinor"`
	LedgerEntryID string     `json:"ledgerEntryId"`
	Note          string     `json:"note"`
	CreatedAt     *time.Time `json:"createdAt"`
}

// EscrowAgreementSummary is an escrow header. *Minor amounts are in minor units.
type EscrowAgreementSummary struct {
	ID             string     `json:"id"`
	BuyerRef       string     `json:"buyerRef"`
	SellerRef      string     `json:"sellerRef"`
	Currency       string     `json:"currency"`
	AmountMinor    int64      `json:"amountMinor"`
	ReleasedMinor  int64      `json:"releasedMinor"`
	RefundedMinor  int64      `json:"refundedMinor"`
	RemainingMinor int64      `json:"remainingMinor"`
	Status         string     `json:"status"`
	CreatedAt      *time.Time `json:"createdAt"`
	ClosedAt       *time.Time `json:"closedAt"`
}

// EscrowAgreement is an escrow agreement with its event history.
type EscrowAgreement struct {
	Escrow EscrowAgreementSummary `json:"escrow"`
	Events []EscrowEvent          `json:"events"`
}

// MovementInput is the body of Escrow.Release / Escrow.Refund. AmountMinor is in
// minor units.
type MovementInput struct {
	AmountMinor int64  `json:"amountMinor"`
	Note        string `json:"note,omitempty"`
}

// Hold holds a buyer's funds in escrow (HTTP 201).
func (s *EscrowService) Hold(ctx context.Context, in HoldInput) (*EscrowAgreement, error) {
	if err := validation.Required("buyerRef", in.BuyerRef); err != nil {
		return nil, err
	}
	if err := validation.Required("sellerRef", in.SellerRef); err != nil {
		return nil, err
	}
	if err := validation.Required("currency", in.Currency); err != nil {
		return nil, err
	}
	var out EscrowAgreement
	err := s.t.Post(ctx, "/v1/escrow", in, &out)
	return &out, err
}

// List returns the merchant's escrow agreements.
func (s *EscrowService) List(ctx context.Context) ([]EscrowAgreementSummary, error) {
	var out []EscrowAgreementSummary
	err := s.t.Get(ctx, "/v1/escrow", transport.RequestOptions{}, &out)
	return out, err
}

// Get returns an escrow agreement with its events.
func (s *EscrowService) Get(ctx context.Context, escrowID string) (*EscrowAgreement, error) {
	if err := validation.Required("escrowId", escrowID); err != nil {
		return nil, err
	}
	var out EscrowAgreement
	err := s.t.Get(ctx, "/v1/escrow/"+url.PathEscape(escrowID), transport.RequestOptions{}, &out)
	return &out, err
}

// Release releases (part of) the held funds to the seller and returns the
// updated agreement.
func (s *EscrowService) Release(ctx context.Context, escrowID string, in MovementInput) (*EscrowAgreement, error) {
	if err := validation.Required("escrowId", escrowID); err != nil {
		return nil, err
	}
	var out EscrowAgreement
	err := s.t.Post(ctx, "/v1/escrow/"+url.PathEscape(escrowID)+"/release", in, &out)
	return &out, err
}

// Refund refunds (part of) the held funds to the buyer and returns the updated
// agreement.
func (s *EscrowService) Refund(ctx context.Context, escrowID string, in MovementInput) (*EscrowAgreement, error) {
	if err := validation.Required("escrowId", escrowID); err != nil {
		return nil, err
	}
	var out EscrowAgreement
	err := s.t.Post(ctx, "/v1/escrow/"+url.PathEscape(escrowID)+"/refund", in, &out)
	return &out, err
}
