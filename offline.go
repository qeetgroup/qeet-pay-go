package qeetpay

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// OfflineService covers offline / feature-phone acceptance rails: UPI Lite
// prepaid wallets, POS devices + card-present captures, Bharat QR generation, and
// UPI 123Pay intents (PRD Module 13). All *Minor amounts are in minor units.
type OfflineService struct{ t *transport.Transport }

// CreateWalletInput is the body of Offline.CreateWallet.
type CreateWalletInput struct {
	CustomerRef string `json:"customerRef"`
	Currency    string `json:"currency,omitempty"`
}

// UPILiteWallet is a UPI Lite prepaid wallet. BalanceMinor is in minor units.
type UPILiteWallet struct {
	ID           string     `json:"id"`
	CustomerRef  string     `json:"customerRef"`
	BalanceMinor int64      `json:"balanceMinor"`
	Currency     string     `json:"currency"`
	Status       string     `json:"status"`
	CreatedAt    *time.Time `json:"createdAt"`
	ClosedAt     *time.Time `json:"closedAt"`
}

// WalletTransaction is one top-up or spend against a UPI Lite wallet.
// AmountMinor is in minor units.
type WalletTransaction struct {
	ID            string     `json:"id"`
	WalletID      string     `json:"walletId"`
	Type          string     `json:"type"`
	AmountMinor   int64      `json:"amountMinor"`
	Currency      string     `json:"currency"`
	LedgerEntryID string     `json:"ledgerEntryId"`
	CreatedAt     *time.Time `json:"createdAt"`
}

// WalletWithTransactions is a wallet with its transaction history.
type WalletWithTransactions struct {
	Wallet UPILiteWallet       `json:"wallet"`
	Txns   []WalletTransaction `json:"txns"`
}

// POSDevice is a registered card-present POS device.
type POSDevice struct {
	ID        string     `json:"id"`
	Label     string     `json:"label"`
	SerialNo  string     `json:"serialNo"`
	Status    string     `json:"status"`
	CreatedAt *time.Time `json:"createdAt"`
}

// RegisterDeviceInput is the body of Offline.RegisterDevice.
type RegisterDeviceInput struct {
	Label    string `json:"label"`
	SerialNo string `json:"serialNo"`
}

// POSCaptureInput is the body of Offline.CapturePOS. AmountMinor is in minor
// units; DeviceID is the capturing device.
type POSCaptureInput struct {
	DeviceID    string `json:"deviceId"`
	AmountMinor int64  `json:"amountMinor"`
	Currency    string `json:"currency,omitempty"`
	Method      string `json:"method,omitempty"`
}

// POSTransaction is a card-present POS capture. AmountMinor is in minor units.
type POSTransaction struct {
	ID            string     `json:"id"`
	DeviceID      string     `json:"deviceId"`
	AmountMinor   int64      `json:"amountMinor"`
	Currency      string     `json:"currency"`
	Method        string     `json:"method"`
	RRN           string     `json:"rrn"`
	LedgerEntryID string     `json:"ledgerEntryId"`
	CreatedAt     *time.Time `json:"createdAt"`
}

// BharatQRInput is the body of Offline.GenerateBharatQR. AmountMinor is in minor
// units; a zero amount generates a static (payer-entered) QR.
type BharatQRInput struct {
	AmountMinor  int64  `json:"amountMinor,omitempty"`
	Currency     string `json:"currency,omitempty"`
	MerchantName string `json:"merchantName,omitempty"`
	Reference    string `json:"reference,omitempty"`
}

// BharatQR is a generated Bharat QR. AmountMinor is in minor units; Dynamic is
// false for a static, payer-entered-amount QR.
type BharatQR struct {
	ID           string     `json:"id"`
	AmountMinor  int64      `json:"amountMinor"`
	Dynamic      bool       `json:"dynamic"`
	Currency     string     `json:"currency"`
	MerchantName string     `json:"merchantName"`
	Reference    string     `json:"reference"`
	Payload      string     `json:"payload"`
	CreatedAt    *time.Time `json:"createdAt"`
}

// Intent123PayInput is the body of Offline.CreateIntent. AmountMinor is in minor
// units.
type Intent123PayInput struct {
	PayerMobile string `json:"payerMobile"`
	AmountMinor int64  `json:"amountMinor"`
	Currency    string `json:"currency,omitempty"`
}

// Intent123Pay is a UPI 123Pay (feature-phone) collection intent. AmountMinor is
// in minor units.
type Intent123Pay struct {
	ID            string     `json:"id"`
	PayerMobile   string     `json:"payerMobile"`
	AmountMinor   int64      `json:"amountMinor"`
	Currency      string     `json:"currency"`
	Status        string     `json:"status"`
	LedgerEntryID string     `json:"ledgerEntryId"`
	CreatedAt     *time.Time `json:"createdAt"`
	ConfirmedAt   *time.Time `json:"confirmedAt"`
}

// ── UPI Lite wallets ────────────────────────────────────────────────────────

// ListWallets returns the merchant's UPI Lite wallets.
func (s *OfflineService) ListWallets(ctx context.Context) ([]UPILiteWallet, error) {
	var out []UPILiteWallet
	err := s.t.Get(ctx, "/v1/offline/upi-lite/wallets", transport.RequestOptions{}, &out)
	return out, err
}

// CreateWallet mints a UPI Lite wallet for a customer.
func (s *OfflineService) CreateWallet(ctx context.Context, in CreateWalletInput) (*UPILiteWallet, error) {
	if err := validation.Required("customerRef", in.CustomerRef); err != nil {
		return nil, err
	}
	var out UPILiteWallet
	err := s.t.Post(ctx, "/v1/offline/upi-lite/wallets", in, &out)
	return &out, err
}

// GetWallet returns a wallet with its transaction history.
func (s *OfflineService) GetWallet(ctx context.Context, walletID string) (*WalletWithTransactions, error) {
	if err := validation.Required("walletId", walletID); err != nil {
		return nil, err
	}
	var out WalletWithTransactions
	err := s.t.Get(ctx, "/v1/offline/upi-lite/wallets/"+url.PathEscape(walletID), transport.RequestOptions{}, &out)
	return &out, err
}

// TopUp loads a wallet (amountMinor in minor units).
func (s *OfflineService) TopUp(ctx context.Context, walletID string, amountMinor int64) (*WalletTransaction, error) {
	if err := validation.Required("walletId", walletID); err != nil {
		return nil, err
	}
	var out WalletTransaction
	err := s.t.Post(ctx, "/v1/offline/upi-lite/wallets/"+url.PathEscape(walletID)+"/topup", map[string]int64{"amountMinor": amountMinor}, &out)
	return &out, err
}

// Spend debits a wallet (amountMinor in minor units).
func (s *OfflineService) Spend(ctx context.Context, walletID string, amountMinor int64) (*WalletTransaction, error) {
	if err := validation.Required("walletId", walletID); err != nil {
		return nil, err
	}
	var out WalletTransaction
	err := s.t.Post(ctx, "/v1/offline/upi-lite/wallets/"+url.PathEscape(walletID)+"/spend", map[string]int64{"amountMinor": amountMinor}, &out)
	return &out, err
}

// ── POS ─────────────────────────────────────────────────────────────────────

// ListDevices returns the merchant's POS devices.
func (s *OfflineService) ListDevices(ctx context.Context) ([]POSDevice, error) {
	var out []POSDevice
	err := s.t.Get(ctx, "/v1/offline/pos/devices", transport.RequestOptions{}, &out)
	return out, err
}

// RegisterDevice registers a POS device.
func (s *OfflineService) RegisterDevice(ctx context.Context, in RegisterDeviceInput) (*POSDevice, error) {
	if err := validation.Required("label", in.Label); err != nil {
		return nil, err
	}
	if err := validation.Required("serialNo", in.SerialNo); err != nil {
		return nil, err
	}
	var out POSDevice
	err := s.t.Post(ctx, "/v1/offline/pos/devices", in, &out)
	return &out, err
}

// ListPOSTransactions returns the merchant's POS captures.
func (s *OfflineService) ListPOSTransactions(ctx context.Context) ([]POSTransaction, error) {
	var out []POSTransaction
	err := s.t.Get(ctx, "/v1/offline/pos/transactions", transport.RequestOptions{}, &out)
	return out, err
}

// CapturePOS records a card-present POS capture.
func (s *OfflineService) CapturePOS(ctx context.Context, in POSCaptureInput) (*POSTransaction, error) {
	if err := validation.Required("deviceId", in.DeviceID); err != nil {
		return nil, err
	}
	var out POSTransaction
	err := s.t.Post(ctx, "/v1/offline/pos/transactions", in, &out)
	return &out, err
}

// ── Bharat QR ───────────────────────────────────────────────────────────────

// ListBharatQR returns the merchant's generated Bharat QRs.
func (s *OfflineService) ListBharatQR(ctx context.Context) ([]BharatQR, error) {
	var out []BharatQR
	err := s.t.Get(ctx, "/v1/offline/bharat-qr", transport.RequestOptions{}, &out)
	return out, err
}

// GenerateBharatQR generates a Bharat QR (dynamic when AmountMinor > 0).
func (s *OfflineService) GenerateBharatQR(ctx context.Context, in BharatQRInput) (*BharatQR, error) {
	var out BharatQR
	err := s.t.Post(ctx, "/v1/offline/bharat-qr", in, &out)
	return &out, err
}

// ── UPI 123Pay ──────────────────────────────────────────────────────────────

// ListIntents returns the merchant's UPI 123Pay intents.
func (s *OfflineService) ListIntents(ctx context.Context) ([]Intent123Pay, error) {
	var out []Intent123Pay
	err := s.t.Get(ctx, "/v1/offline/123pay/intents", transport.RequestOptions{}, &out)
	return out, err
}

// CreateIntent creates a UPI 123Pay collection intent.
func (s *OfflineService) CreateIntent(ctx context.Context, in Intent123PayInput) (*Intent123Pay, error) {
	if err := validation.Required("payerMobile", in.PayerMobile); err != nil {
		return nil, err
	}
	var out Intent123Pay
	err := s.t.Post(ctx, "/v1/offline/123pay/intents", in, &out)
	return &out, err
}

// ConfirmIntent confirms a UPI 123Pay intent (a provider callback), posting the
// collection.
func (s *OfflineService) ConfirmIntent(ctx context.Context, intentID string) (*Intent123Pay, error) {
	if err := validation.Required("intentId", intentID); err != nil {
		return nil, err
	}
	var out Intent123Pay
	err := s.t.Post(ctx, "/v1/offline/123pay/intents/"+url.PathEscape(intentID)+"/confirm", nil, &out)
	return &out, err
}
