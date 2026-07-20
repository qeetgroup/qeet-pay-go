package qeetpay

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// PaymentLinksService creates and manages shareable payment links (PRD Module
// 01).
type PaymentLinksService struct{ t *transport.Transport }

// CreatePaymentLinkInput is the body of PaymentLinks.Create. AmountMinor is in
// minor units; leave it nil for an open-amount link (the payer enters the
// amount).
type CreatePaymentLinkInput struct {
	Title       string     `json:"title"`
	AmountMinor *int64     `json:"amountMinor,omitempty"`
	Currency    string     `json:"currency"`
	Reference   string     `json:"reference,omitempty"`
	ExpiresAt   *time.Time `json:"expiresAt,omitempty"`
}

// PayPaymentLinkInput is the body of PaymentLinks.Pay. AmountMinor is required
// only for open-amount links.
type PayPaymentLinkInput struct {
	Method          PaymentMethod `json:"method"`
	AmountMinor     *int64        `json:"amountMinor,omitempty"`
	SimulateFailure bool          `json:"simulateFailure,omitempty"`
}

// PaymentLink is a shareable link. AmountMinor is nil for open-amount links.
type PaymentLink struct {
	ID          string     `json:"id"`
	Code        string     `json:"code"`
	Title       string     `json:"title"`
	AmountMinor *int64     `json:"amountMinor"`
	Currency    string     `json:"currency"`
	Reference   string     `json:"reference"`
	Status      string     `json:"status"`
	PaymentID   string     `json:"paymentId"`
	ExpiresAt   *time.Time `json:"expiresAt"`
	CreatedAt   time.Time  `json:"createdAt"`
	PaidAt      *time.Time `json:"paidAt"`
}

// Create makes a new payment link (HTTP 201).
func (s *PaymentLinksService) Create(ctx context.Context, in CreatePaymentLinkInput) (*PaymentLink, error) {
	if err := validation.Required("title", in.Title); err != nil {
		return nil, err
	}
	if err := validation.Required("currency", in.Currency); err != nil {
		return nil, err
	}
	var out PaymentLink
	err := s.t.Post(ctx, "/v1/payment-links", in, &out)
	return &out, err
}

// List returns all payment links for the merchant.
func (s *PaymentLinksService) List(ctx context.Context) ([]PaymentLink, error) {
	var out []PaymentLink
	err := s.t.Get(ctx, "/v1/payment-links", transport.RequestOptions{}, &out)
	return out, err
}

// Get returns a single payment link by ID.
func (s *PaymentLinksService) Get(ctx context.Context, linkID string) (*PaymentLink, error) {
	if err := validation.Required("linkID", linkID); err != nil {
		return nil, err
	}
	var out PaymentLink
	err := s.t.Get(ctx, "/v1/payment-links/"+url.PathEscape(linkID), transport.RequestOptions{}, &out)
	return &out, err
}

// Pay captures a real payment for a link, addressed by its short code.
func (s *PaymentLinksService) Pay(ctx context.Context, code string, in PayPaymentLinkInput) (*PaymentLink, error) {
	if err := validation.Required("code", code); err != nil {
		return nil, err
	}
	var out PaymentLink
	err := s.t.Post(ctx, "/v1/payment-links/"+url.PathEscape(code)+"/pay", in, &out)
	return &out, err
}

// Cancel cancels a payment link by ID.
func (s *PaymentLinksService) Cancel(ctx context.Context, linkID string) (*PaymentLink, error) {
	if err := validation.Required("linkID", linkID); err != nil {
		return nil, err
	}
	var out PaymentLink
	err := s.t.Post(ctx, "/v1/payment-links/"+url.PathEscape(linkID)+"/cancel", nil, &out)
	return &out, err
}
