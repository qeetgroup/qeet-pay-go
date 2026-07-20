package qeetpay

import (
	"context"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// ESGService records per-transaction carbon footprints and purchases offsets
// (PRD Module 16).
type ESGService struct{ t *transport.Transport }

// CarbonMethod is the payment method whose footprint is being estimated.
type CarbonMethod string

const (
	CarbonMethodUPI        CarbonMethod = "UPI"
	CarbonMethodCard       CarbonMethod = "CARD"
	CarbonMethodNetBanking CarbonMethod = "NET_BANKING"
)

// FootprintInput is the body of ESG.RecordFootprint. AmountMinor is in minor
// units.
type FootprintInput struct {
	TransactionRef string       `json:"transactionRef"`
	Method         CarbonMethod `json:"method"`
	AmountMinor    int64        `json:"amountMinor"`
}

// CarbonRecord is a recorded footprint. AmountMinor is in minor units; GramsCo2
// is grams of CO2.
type CarbonRecord struct {
	ID             string `json:"id"`
	TransactionRef string `json:"transactionRef"`
	Method         string `json:"method"`
	AmountMinor    int64  `json:"amountMinor"`
	GramsCo2       int64  `json:"gramsCo2"`
	CreatedAt      string `json:"createdAt"`
}

// FootprintSummary aggregates the merchant's carbon footprint and offsets (all
// in grams of CO2).
type FootprintSummary struct {
	RecordCount      int64 `json:"recordCount"`
	TotalGramsCo2    int64 `json:"totalGramsCo2"`
	TotalGramsOffset int64 `json:"totalGramsOffset"`
	NetGramsCo2      int64 `json:"netGramsCo2"`
}

// OffsetInput is the body of ESG.PurchaseOffset. PricePerTonneMinor is in minor
// units per tonne of CO2.
type OffsetInput struct {
	GramsToOffset      int64  `json:"gramsToOffset"`
	Currency           string `json:"currency"`
	PricePerTonneMinor int64  `json:"pricePerTonneMinor"`
}

// CarbonOffset is a purchased offset. CostMinor is in minor units.
type CarbonOffset struct {
	ID             string `json:"id"`
	GramsCo2Offset int64  `json:"gramsCo2Offset"`
	CostMinor      int64  `json:"costMinor"`
	Currency       string `json:"currency"`
	LedgerEntryID  string `json:"ledgerEntryId"`
	Note           string `json:"note"`
	CreatedAt      string `json:"createdAt"`
}

// RecordFootprint estimates and records a payment's carbon footprint (HTTP 201).
func (s *ESGService) RecordFootprint(ctx context.Context, in FootprintInput) (*CarbonRecord, error) {
	if err := validation.Required("transactionRef", in.TransactionRef); err != nil {
		return nil, err
	}
	if err := validation.Required("method", string(in.Method)); err != nil {
		return nil, err
	}
	var out CarbonRecord
	err := s.t.Post(ctx, "/v1/esg/footprints", in, &out)
	return &out, err
}

// ListFootprints returns the merchant's footprint records.
func (s *ESGService) ListFootprints(ctx context.Context) ([]CarbonRecord, error) {
	var out []CarbonRecord
	err := s.t.Get(ctx, "/v1/esg/footprints", transport.RequestOptions{}, &out)
	return out, err
}

// Summary returns the aggregate footprint summary.
func (s *ESGService) Summary(ctx context.Context) (*FootprintSummary, error) {
	var out FootprintSummary
	err := s.t.Get(ctx, "/v1/esg/summary", transport.RequestOptions{}, &out)
	return &out, err
}

// PurchaseOffset buys carbon offsets (HTTP 201).
func (s *ESGService) PurchaseOffset(ctx context.Context, in OffsetInput) (*CarbonOffset, error) {
	if err := validation.Required("currency", in.Currency); err != nil {
		return nil, err
	}
	var out CarbonOffset
	err := s.t.Post(ctx, "/v1/esg/offsets", in, &out)
	return &out, err
}
