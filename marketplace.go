package qeetpay

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// MarketplaceService registers sellers and splits collected payments with
// commission + statutory TCS/TDS (TAD §5 "Marketplace").
type MarketplaceService struct{ t *transport.Transport }

// RegisterSellerInput is the body of Marketplace.RegisterSeller. CommissionBps
// is basis points (defaults to 0).
type RegisterSellerInput struct {
	SellerRef     string `json:"sellerRef"`
	Name          string `json:"name"`
	GSTIN         string `json:"gstin,omitempty"`
	PAN           string `json:"pan,omitempty"`
	CommissionBps int    `json:"commissionBps,omitempty"`
}

// MarketplaceSeller is a registered seller.
type MarketplaceSeller struct {
	ID            string     `json:"id"`
	SellerRef     string     `json:"sellerRef"`
	Name          string     `json:"name"`
	GSTIN         string     `json:"gstin"`
	PAN           string     `json:"pan"`
	CommissionBps int        `json:"commissionBps"`
	Status        string     `json:"status"`
	CreatedAt     *time.Time `json:"createdAt"`
}

// SplitLineInput is one seller line of a split. GrossMinor is in minor units;
// the *Bps fields are basis points and CommissionGstRate is a whole-number
// percentage. Leave the optional bps/rate fields nil to use the seller default
// (commission) or zero.
type SplitLineInput struct {
	SellerRef         string `json:"sellerRef"`
	GrossMinor        int64  `json:"grossMinor"`
	CommissionBps     *int   `json:"commissionBps,omitempty"`
	CommissionGstRate *int   `json:"commissionGstRate,omitempty"`
	TcsBps            *int   `json:"tcsBps,omitempty"`
	TdsBps            *int   `json:"tdsBps,omitempty"`
}

// CreateSplitInput is the body of Marketplace.CreateSplit. Either PaymentID or
// SourceRef identifies the collected payment being split.
type CreateSplitInput struct {
	PaymentID string           `json:"paymentId,omitempty"`
	SourceRef string           `json:"sourceRef,omitempty"`
	Currency  string           `json:"currency"`
	Lines     []SplitLineInput `json:"lines"`
}

// SplitItem is one seller's computed split share. All *Minor amounts are in
// minor units.
type SplitItem struct {
	SellerRef          string `json:"sellerRef"`
	GrossMinor         int64  `json:"grossMinor"`
	CommissionMinor    int64  `json:"commissionMinor"`
	CommissionGstMinor int64  `json:"commissionGstMinor"`
	TcsMinor           int64  `json:"tcsMinor"`
	TdsMinor           int64  `json:"tdsMinor"`
	NetMinor           int64  `json:"netMinor"`
}

// SplitSummary is a split header. All *Minor amounts are in minor units.
type SplitSummary struct {
	ID                 string     `json:"id"`
	Currency           string     `json:"currency"`
	GrossMinor         int64      `json:"grossMinor"`
	CommissionMinor    int64      `json:"commissionMinor"`
	CommissionGstMinor int64      `json:"commissionGstMinor"`
	TcsMinor           int64      `json:"tcsMinor"`
	TdsMinor           int64      `json:"tdsMinor"`
	SellerNetMinor     int64      `json:"sellerNetMinor"`
	ItemCount          int        `json:"itemCount"`
	Status             string     `json:"status"`
	LedgerEntryID      string     `json:"ledgerEntryId"`
	CreatedAt          *time.Time `json:"createdAt"`
}

// Split is a split payment with its per-seller items.
type Split struct {
	Split SplitSummary `json:"split"`
	Items []SplitItem  `json:"items"`
}

// RegisterSeller registers a marketplace seller.
func (s *MarketplaceService) RegisterSeller(ctx context.Context, in RegisterSellerInput) (*MarketplaceSeller, error) {
	if err := validation.Required("sellerRef", in.SellerRef); err != nil {
		return nil, err
	}
	if err := validation.Required("name", in.Name); err != nil {
		return nil, err
	}
	var out MarketplaceSeller
	err := s.t.Post(ctx, "/v1/marketplace/sellers", in, &out)
	return &out, err
}

// ListSellers returns the merchant's sellers.
func (s *MarketplaceService) ListSellers(ctx context.Context) ([]MarketplaceSeller, error) {
	var out []MarketplaceSeller
	err := s.t.Get(ctx, "/v1/marketplace/sellers", transport.RequestOptions{}, &out)
	return out, err
}

// SuspendSeller suspends a seller.
func (s *MarketplaceService) SuspendSeller(ctx context.Context, sellerID string) (*MarketplaceSeller, error) {
	return s.sellerStatus(ctx, sellerID, "suspend")
}

// ActivateSeller reactivates a seller.
func (s *MarketplaceService) ActivateSeller(ctx context.Context, sellerID string) (*MarketplaceSeller, error) {
	return s.sellerStatus(ctx, sellerID, "activate")
}

func (s *MarketplaceService) sellerStatus(ctx context.Context, sellerID, verb string) (*MarketplaceSeller, error) {
	if err := validation.Required("sellerId", sellerID); err != nil {
		return nil, err
	}
	var out MarketplaceSeller
	err := s.t.Post(ctx, "/v1/marketplace/sellers/"+url.PathEscape(sellerID)+"/"+verb, nil, &out)
	return &out, err
}

// CreateSplit splits a collected payment across sellers with commission + TCS/TDS.
func (s *MarketplaceService) CreateSplit(ctx context.Context, in CreateSplitInput) (*Split, error) {
	if err := validation.Required("currency", in.Currency); err != nil {
		return nil, err
	}
	var out Split
	err := s.t.Post(ctx, "/v1/marketplace/splits", in, &out)
	return &out, err
}

// ListSplits returns the merchant's splits.
func (s *MarketplaceService) ListSplits(ctx context.Context) ([]SplitSummary, error) {
	var out []SplitSummary
	err := s.t.Get(ctx, "/v1/marketplace/splits", transport.RequestOptions{}, &out)
	return out, err
}

// GetSplit returns a split with its items.
func (s *MarketplaceService) GetSplit(ctx context.Context, splitID string) (*Split, error) {
	if err := validation.Required("splitId", splitID); err != nil {
		return nil, err
	}
	var out Split
	err := s.t.Get(ctx, "/v1/marketplace/splits/"+url.PathEscape(splitID), transport.RequestOptions{}, &out)
	return &out, err
}

// CancelSplit cancels a split (via an offsetting entry) and returns the updated
// split.
func (s *MarketplaceService) CancelSplit(ctx context.Context, splitID string) (*Split, error) {
	if err := validation.Required("splitId", splitID); err != nil {
		return nil, err
	}
	var out Split
	err := s.t.Post(ctx, "/v1/marketplace/splits/"+url.PathEscape(splitID)+"/cancel", nil, &out)
	return &out, err
}
