package qeetpay

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// VirtualAccountsService mints per-customer virtual accounts and ingests their
// auto-reconciled inbound credits (PRD Module 01).
type VirtualAccountsService struct{ t *transport.Transport }

// VirtualAccount is a per-customer collection account.
type VirtualAccount struct {
	ID          string     `json:"id"`
	CustomerRef string     `json:"customerRef"`
	VANumber    string     `json:"vaNumber"`
	IFSC        string     `json:"ifsc"`
	Status      string     `json:"status"`
	CreatedAt   *time.Time `json:"createdAt"`
	ClosedAt    *time.Time `json:"closedAt"`
}

// VirtualAccountCredit is one inbound credit into a virtual account. AmountMinor
// is in minor units.
type VirtualAccountCredit struct {
	ID            string     `json:"id"`
	VAID          string     `json:"vaId"`
	AmountMinor   int64      `json:"amountMinor"`
	Currency      string     `json:"currency"`
	UTR           string     `json:"utr"`
	PayerName     string     `json:"payerName"`
	PayerRef      string     `json:"payerRef"`
	LedgerEntryID string     `json:"ledgerEntryId"`
	CreditedAt    *time.Time `json:"creditedAt"`
}

// VirtualAccountWithCredits is an account with its credit history.
type VirtualAccountWithCredits struct {
	Account VirtualAccount         `json:"account"`
	Credits []VirtualAccountCredit `json:"credits"`
}

// CreditInput is the body of VirtualAccounts.Credit. AmountMinor is in minor
// units; UTR is the bank transaction reference (idempotency key on the backend).
type CreditInput struct {
	AmountMinor int64  `json:"amountMinor"`
	Currency    string `json:"currency"`
	UTR         string `json:"utr"`
	PayerName   string `json:"payerName,omitempty"`
	PayerRef    string `json:"payerRef,omitempty"`
}

// Mint mints a new per-customer virtual account (HTTP 201).
func (s *VirtualAccountsService) Mint(ctx context.Context, customerRef string) (*VirtualAccount, error) {
	if err := validation.Required("customerRef", customerRef); err != nil {
		return nil, err
	}
	var out VirtualAccount
	err := s.t.Post(ctx, "/v1/virtual-accounts", map[string]string{"customerRef": customerRef}, &out)
	return &out, err
}

// List returns the merchant's virtual accounts.
func (s *VirtualAccountsService) List(ctx context.Context) ([]VirtualAccount, error) {
	var out []VirtualAccount
	err := s.t.Get(ctx, "/v1/virtual-accounts", transport.RequestOptions{}, &out)
	return out, err
}

// Get returns a virtual account with its credits.
func (s *VirtualAccountsService) Get(ctx context.Context, vaID string) (*VirtualAccountWithCredits, error) {
	if err := validation.Required("vaId", vaID); err != nil {
		return nil, err
	}
	var out VirtualAccountWithCredits
	err := s.t.Get(ctx, "/v1/virtual-accounts/"+url.PathEscape(vaID), transport.RequestOptions{}, &out)
	return &out, err
}

// Close closes a virtual account.
func (s *VirtualAccountsService) Close(ctx context.Context, vaID string) (*VirtualAccount, error) {
	if err := validation.Required("vaId", vaID); err != nil {
		return nil, err
	}
	var out VirtualAccount
	err := s.t.Post(ctx, "/v1/virtual-accounts/"+url.PathEscape(vaID)+"/close", nil, &out)
	return &out, err
}

// Credit ingests an inbound credit (typically from a bank webhook), auto-
// reconciling it to the ledger (HTTP 201).
func (s *VirtualAccountsService) Credit(ctx context.Context, vaID string, in CreditInput) (*VirtualAccountCredit, error) {
	if err := validation.Required("vaId", vaID); err != nil {
		return nil, err
	}
	if err := validation.Required("utr", in.UTR); err != nil {
		return nil, err
	}
	var out VirtualAccountCredit
	err := s.t.Post(ctx, "/v1/virtual-accounts/"+url.PathEscape(vaID)+"/credits", in, &out)
	return &out, err
}
