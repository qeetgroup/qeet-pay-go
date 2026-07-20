package qeetpay

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// ONDCService settles ONDC (Open Network for Digital Commerce) orders: it holds
// the buyer's payment, attributes commission + GST + statutory TCS per party,
// and releases net proceeds on fulfilment (PRD Module 12). All *Minor amounts
// are in minor units.
type ONDCService struct{ t *transport.Transport }

// ONDCOrderLineInput is one party line of an ONDC order. GrossMinor is in minor
// units; the *Bps rates drive commission/GST/TCS attribution.
type ONDCOrderLineInput struct {
	PartyRef          string `json:"partyRef"`
	Role              string `json:"role,omitempty"`
	GrossMinor        int64  `json:"grossMinor"`
	CommissionBps     int    `json:"commissionBps,omitempty"`
	CommissionGSTRate int    `json:"commissionGstRate,omitempty"`
	TCSBps            int    `json:"tcsBps,omitempty"`
}

// CreateONDCOrderInput is the body of ONDC.Create.
type CreateONDCOrderInput struct {
	NetworkOrderID string               `json:"networkOrderId"`
	BuyerApp       string               `json:"buyerApp"`
	SellerApp      string               `json:"sellerApp"`
	Currency       string               `json:"currency"`
	Lines          []ONDCOrderLineInput `json:"lines"`
}

// ONDCOrderLine is one computed party line of an ONDC order. All *Minor amounts
// are in minor units.
type ONDCOrderLine struct {
	PartyRef           string `json:"partyRef"`
	Role               string `json:"role"`
	GrossMinor         int64  `json:"grossMinor"`
	CommissionMinor    int64  `json:"commissionMinor"`
	CommissionGSTMinor int64  `json:"commissionGstMinor"`
	TCSMinor           int64  `json:"tcsMinor"`
	NetMinor           int64  `json:"netMinor"`
}

// ONDCOrderSummary is an ONDC order header. All *Minor amounts are in minor
// units.
type ONDCOrderSummary struct {
	ID                 string     `json:"id"`
	NetworkOrderID     string     `json:"networkOrderId"`
	BuyerApp           string     `json:"buyerApp"`
	SellerApp          string     `json:"sellerApp"`
	Currency           string     `json:"currency"`
	GrossMinor         int64      `json:"grossMinor"`
	CommissionMinor    int64      `json:"commissionMinor"`
	CommissionGSTMinor int64      `json:"commissionGstMinor"`
	TCSMinor           int64      `json:"tcsMinor"`
	PartyNetMinor      int64      `json:"partyNetMinor"`
	PartyCount         int        `json:"partyCount"`
	Status             string     `json:"status"`
	HoldEntryID        string     `json:"holdEntryId"`
	SettleEntryID      string     `json:"settleEntryId"`
	CreatedAt          *time.Time `json:"createdAt"`
}

// ONDCOrder is an ONDC order with its per-party lines.
type ONDCOrder struct {
	Order ONDCOrderSummary `json:"order"`
	Lines []ONDCOrderLine  `json:"lines"`
}

// List returns the merchant's ONDC orders.
func (s *ONDCService) List(ctx context.Context) ([]ONDCOrderSummary, error) {
	var out []ONDCOrderSummary
	err := s.t.Get(ctx, "/v1/ondc/orders", transport.RequestOptions{}, &out)
	return out, err
}

// Create records an ONDC order and holds the buyer's payment.
func (s *ONDCService) Create(ctx context.Context, in CreateONDCOrderInput) (*ONDCOrder, error) {
	if err := validation.Required("networkOrderId", in.NetworkOrderID); err != nil {
		return nil, err
	}
	if err := validation.Required("buyerApp", in.BuyerApp); err != nil {
		return nil, err
	}
	if err := validation.Required("sellerApp", in.SellerApp); err != nil {
		return nil, err
	}
	if err := validation.Required("currency", in.Currency); err != nil {
		return nil, err
	}
	var out ONDCOrder
	err := s.t.Post(ctx, "/v1/ondc/orders", in, &out)
	return &out, err
}

// Get returns an ONDC order with its lines.
func (s *ONDCService) Get(ctx context.Context, orderID string) (*ONDCOrder, error) {
	if err := validation.Required("orderId", orderID); err != nil {
		return nil, err
	}
	var out ONDCOrder
	err := s.t.Get(ctx, "/v1/ondc/orders/"+url.PathEscape(orderID), transport.RequestOptions{}, &out)
	return &out, err
}

// Fulfill marks an order fulfilled.
func (s *ONDCService) Fulfill(ctx context.Context, orderID string) (*ONDCOrder, error) {
	if err := validation.Required("orderId", orderID); err != nil {
		return nil, err
	}
	var out ONDCOrder
	err := s.t.Post(ctx, "/v1/ondc/orders/"+url.PathEscape(orderID)+"/fulfill", nil, &out)
	return &out, err
}

// Settle releases net proceeds to the parties and posts the settlement entry.
func (s *ONDCService) Settle(ctx context.Context, orderID string) (*ONDCOrder, error) {
	if err := validation.Required("orderId", orderID); err != nil {
		return nil, err
	}
	var out ONDCOrder
	err := s.t.Post(ctx, "/v1/ondc/orders/"+url.PathEscape(orderID)+"/settle", nil, &out)
	return &out, err
}

// Cancel cancels an order, releasing the hold back to the buyer.
func (s *ONDCService) Cancel(ctx context.Context, orderID string) (*ONDCOrder, error) {
	if err := validation.Required("orderId", orderID); err != nil {
		return nil, err
	}
	var out ONDCOrder
	err := s.t.Post(ctx, "/v1/ondc/orders/"+url.PathEscape(orderID)+"/cancel", nil, &out)
	return &out, err
}
