package qeetpay

import (
	"context"
	"net/http"
	"net/url"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// PayoutBatchesService creates and approves bulk payout batches from a JSON
// array or a CSV upload (TAD §17).
type PayoutBatchesService struct{ t *transport.Transport }

// PayoutInstruction is one line of a bulk payout batch. AmountMinor is in minor
// units.
type PayoutInstruction struct {
	AmountMinor int64      `json:"amountMinor"`
	Rail        PayoutRail `json:"rail"`
	Destination string     `json:"destination"`
	Description string     `json:"description,omitempty"`
}

// CreatePayoutBatchInput is the body of PayoutBatches.Create.
type CreatePayoutBatchInput struct {
	Currency    string              `json:"currency"`
	Description string              `json:"description,omitempty"`
	Payouts     []PayoutInstruction `json:"payouts"`
}

// PayoutBatchLine is one member payout in a batch. AmountMinor is in minor
// units.
type PayoutBatchLine struct {
	ID            string `json:"id"`
	AmountMinor   int64  `json:"amountMinor"`
	Rail          string `json:"rail"`
	Destination   string `json:"destination"`
	Status        string `json:"status"`
	LedgerEntryID string `json:"ledgerEntryId"`
}

// PayoutBatch is a bulk payout batch with its member lines. Amounts are in minor
// units.
type PayoutBatch struct {
	ID               string            `json:"id"`
	Currency         string            `json:"currency"`
	Status           string            `json:"status"`
	TotalCount       int               `json:"totalCount"`
	TotalAmountMinor int64             `json:"totalAmountMinor"`
	PaidCount        int               `json:"paidCount"`
	FailedCount      int               `json:"failedCount"`
	Description      string            `json:"description"`
	Payouts          []PayoutBatchLine `json:"payouts"`
}

// PayoutBatchSummary is the list shape of a batch (without member lines).
type PayoutBatchSummary struct {
	ID               string `json:"id"`
	Currency         string `json:"currency"`
	Status           string `json:"status"`
	TotalCount       int    `json:"totalCount"`
	TotalAmountMinor int64  `json:"totalAmountMinor"`
	PaidCount        int    `json:"paidCount"`
	FailedCount      int    `json:"failedCount"`
	Description      string `json:"description"`
}

// Create stages a batch from a JSON array of instructions (HTTP 201).
func (s *PayoutBatchesService) Create(ctx context.Context, in CreatePayoutBatchInput) (*PayoutBatch, error) {
	if err := validation.Required("currency", in.Currency); err != nil {
		return nil, err
	}
	var out PayoutBatch
	err := s.t.Post(ctx, "/v1/payout-batches", in, &out)
	return &out, err
}

// CreateFromCSV stages a batch from a raw CSV upload (text/csv). currency
// defaults to INR when empty; description is optional.
func (s *PayoutBatchesService) CreateFromCSV(ctx context.Context, csv string, currency, description string) (*PayoutBatch, error) {
	q := url.Values{}
	if currency != "" {
		q.Set("currency", currency)
	}
	if description != "" {
		q.Set("description", description)
	}
	var out PayoutBatch
	err := s.t.Do(ctx, http.MethodPost, "/v1/payout-batches/csv", transport.RequestOptions{
		Query:          q,
		RawBody:        []byte(csv),
		RawContentType: "text/csv",
	}, &out)
	return &out, err
}

// Approve is the maker-checker step: it disburses the whole batch. Idempotent
// via an Idempotency-Key (auto-set; override with WithIdempotencyKey).
func (s *PayoutBatchesService) Approve(ctx context.Context, id string, opts ...RequestOption) (*PayoutBatch, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out PayoutBatch
	err := s.t.Do(ctx, http.MethodPost, "/v1/payout-batches/"+url.PathEscape(id)+"/approve", idempotentOptions(nil, opts), &out)
	return &out, err
}

// Reject closes a pending batch without disbursing.
func (s *PayoutBatchesService) Reject(ctx context.Context, id string) (*PayoutBatch, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out PayoutBatch
	err := s.t.Post(ctx, "/v1/payout-batches/"+url.PathEscape(id)+"/reject", nil, &out)
	return &out, err
}

// Get returns a batch with its member lines.
func (s *PayoutBatchesService) Get(ctx context.Context, id string) (*PayoutBatch, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out PayoutBatch
	err := s.t.Get(ctx, "/v1/payout-batches/"+url.PathEscape(id), transport.RequestOptions{}, &out)
	return &out, err
}

// List returns batch summaries for the merchant.
func (s *PayoutBatchesService) List(ctx context.Context) ([]PayoutBatchSummary, error) {
	var out []PayoutBatchSummary
	err := s.t.Get(ctx, "/v1/payout-batches", transport.RequestOptions{}, &out)
	return out, err
}
