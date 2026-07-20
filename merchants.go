package qeetpay

import (
	"context"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// MerchantsService onboards merchants (tenants). Onboarding mints an API key and
// seeds the chart of accounts (TAD §19).
type MerchantsService struct{ t *transport.Transport }

// CreateMerchantInput is the body of Merchants.Create.
type CreateMerchantInput struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// Merchant is a newly-onboarded merchant. APIKey is the raw secret — returned
// only here, never retrievable again.
type Merchant struct {
	ID     string `json:"id"`
	Slug   string `json:"slug"`
	Name   string `json:"name"`
	APIKey string `json:"apiKey"`
}

// Create onboards a merchant and returns it with its one-time API key (HTTP
// 201).
func (s *MerchantsService) Create(ctx context.Context, in CreateMerchantInput) (*Merchant, error) {
	if err := validation.Required("slug", in.Slug); err != nil {
		return nil, err
	}
	if err := validation.Required("name", in.Name); err != nil {
		return nil, err
	}
	var out Merchant
	err := s.t.Post(ctx, "/v1/merchants", in, &out)
	return &out, err
}
