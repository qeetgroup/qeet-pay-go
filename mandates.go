package qeetpay

import (
	"context"
	"net/http"
	"net/url"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// MandatesService manages e-mandates and their recurring debits (TAD Module
// 02).
type MandatesService struct{ t *transport.Transport }

// MandateType is the mandate rail.
type MandateType string

const (
	MandateTypeNACH       MandateType = "NACH"
	MandateTypeUPIAutopay MandateType = "UPI_AUTOPAY"
)

// MandateFrequency is how often a mandate may be debited.
type MandateFrequency string

const (
	MandateFrequencyDaily       MandateFrequency = "DAILY"
	MandateFrequencyWeekly      MandateFrequency = "WEEKLY"
	MandateFrequencyMonthly     MandateFrequency = "MONTHLY"
	MandateFrequencyYearly      MandateFrequency = "YEARLY"
	MandateFrequencyAsPresented MandateFrequency = "AS_PRESENTED"
)

// CreateMandateInput is the body of Mandates.Create. LimitMinor (per-debit
// ceiling) is in minor units. StartDate/EndDate are ISO dates ("2026-07-16");
// EndDate is optional. Currency defaults to INR.
type CreateMandateInput struct {
	CustomerRef string           `json:"customerRef"`
	Type        MandateType      `json:"type"`
	LimitMinor  int64            `json:"limitMinor"`
	Currency    string           `json:"currency,omitempty"`
	Frequency   MandateFrequency `json:"frequency"`
	StartDate   string           `json:"startDate"`
	EndDate     string           `json:"endDate,omitempty"`
}

// Mandate is an e-mandate. LimitMinor is in minor units; dates are ISO strings.
type Mandate struct {
	ID                string `json:"id"`
	CustomerID        string `json:"customerId"`
	Type              string `json:"type"`
	LimitMinor        int64  `json:"limitMinor"`
	Currency          string `json:"currency"`
	Frequency         string `json:"frequency"`
	StartDate         string `json:"startDate"`
	EndDate           string `json:"endDate"`
	Status            string `json:"status"`
	ProviderMandateID string `json:"providerMandateId"`
}

// MandateDebit is a single debit against a mandate. AmountMinor is in minor
// units.
type MandateDebit struct {
	ID            string `json:"id"`
	MandateID     string `json:"mandateId"`
	AmountMinor   int64  `json:"amountMinor"`
	Currency      string `json:"currency"`
	Status        string `json:"status"`
	LedgerEntryID string `json:"ledgerEntryId"`
}

// DebitInput is the body of Mandates.Debit. AmountMinor is in minor units.
type DebitInput struct {
	AmountMinor int64  `json:"amountMinor"`
	Description string `json:"description,omitempty"`
}

// Create registers a mandate (HTTP 201), pending activation.
func (s *MandatesService) Create(ctx context.Context, in CreateMandateInput) (*Mandate, error) {
	if err := validation.Required("customerRef", in.CustomerRef); err != nil {
		return nil, err
	}
	if err := validation.Required("type", string(in.Type)); err != nil {
		return nil, err
	}
	if err := validation.Required("startDate", in.StartDate); err != nil {
		return nil, err
	}
	var out Mandate
	err := s.t.Post(ctx, "/v1/mandates", in, &out)
	return &out, err
}

// Activate activates a mandate, optionally recording the provider mandate ID.
func (s *MandatesService) Activate(ctx context.Context, id, providerMandateID string) (*Mandate, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var body any
	if providerMandateID != "" {
		body = map[string]string{"providerMandateId": providerMandateID}
	}
	var out Mandate
	err := s.t.Post(ctx, "/v1/mandates/"+url.PathEscape(id)+"/activate", body, &out)
	return &out, err
}

// Pause pauses an active mandate.
func (s *MandatesService) Pause(ctx context.Context, id string) (*Mandate, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out Mandate
	err := s.t.Post(ctx, "/v1/mandates/"+url.PathEscape(id)+"/pause", nil, &out)
	return &out, err
}

// Revoke revokes a mandate (terminal).
func (s *MandatesService) Revoke(ctx context.Context, id string) (*Mandate, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out Mandate
	err := s.t.Post(ctx, "/v1/mandates/"+url.PathEscape(id)+"/revoke", nil, &out)
	return &out, err
}

// Debit charges a mandate (HTTP 201). Idempotent via an Idempotency-Key
// (auto-set; override with WithIdempotencyKey).
func (s *MandatesService) Debit(ctx context.Context, id string, in DebitInput, opts ...RequestOption) (*MandateDebit, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out MandateDebit
	err := s.t.Do(ctx, http.MethodPost, "/v1/mandates/"+url.PathEscape(id)+"/debit", idempotentOptions(in, opts), &out)
	return &out, err
}

// List returns all mandates for the merchant.
func (s *MandatesService) List(ctx context.Context) ([]Mandate, error) {
	var out []Mandate
	err := s.t.Get(ctx, "/v1/mandates", transport.RequestOptions{}, &out)
	return out, err
}

// Get returns a mandate by ID.
func (s *MandatesService) Get(ctx context.Context, id string) (*Mandate, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out Mandate
	err := s.t.Get(ctx, "/v1/mandates/"+url.PathEscape(id), transport.RequestOptions{}, &out)
	return &out, err
}

// ListDebits returns the debits against a mandate.
func (s *MandatesService) ListDebits(ctx context.Context, id string) ([]MandateDebit, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out []MandateDebit
	err := s.t.Get(ctx, "/v1/mandates/"+url.PathEscape(id)+"/debits", transport.RequestOptions{}, &out)
	return out, err
}
