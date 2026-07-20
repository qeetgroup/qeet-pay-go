package qeetpay

import (
	"context"
	"net/http"
	"net/url"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// LedgerService reads accounts and balances and posts balanced double-entry
// journal entries (the money core).
type LedgerService struct{ t *transport.Transport }

// Direction is a journal line's side.
type Direction string

const (
	DirectionDebit  Direction = "DEBIT"
	DirectionCredit Direction = "CREDIT"
)

// Account is a ledger account in the merchant's chart of accounts.
type Account struct {
	ID       string `json:"id"`
	Code     string `json:"code"`
	Type     string `json:"type"`
	Currency string `json:"currency"`
}

// Balance is an account's balance in minor units.
type Balance struct {
	AccountID    string `json:"accountId"`
	BalanceMinor int64  `json:"balanceMinor"`
}

// LedgerLine is one line of a journal entry. AmountMinor is in minor units and
// must be positive; the Direction sets the side.
type LedgerLine struct {
	AccountID   string    `json:"accountId"`
	Direction   Direction `json:"direction"`
	AmountMinor int64     `json:"amountMinor"`
}

// PostEntryInput is the body of Ledger.PostEntry. The lines must balance
// (Σdebits = Σcredits) or the backend rejects the entry.
type PostEntryInput struct {
	Description string       `json:"description"`
	Currency    string       `json:"currency"`
	Lines       []LedgerLine `json:"lines"`
}

// Accounts returns the merchant's chart of accounts.
func (s *LedgerService) Accounts(ctx context.Context) ([]Account, error) {
	var out []Account
	err := s.t.Get(ctx, "/v1/ledger/accounts", transport.RequestOptions{}, &out)
	return out, err
}

// Balance returns an account's balance in minor units.
func (s *LedgerService) Balance(ctx context.Context, accountID string) (*Balance, error) {
	if err := validation.Required("accountId", accountID); err != nil {
		return nil, err
	}
	var out Balance
	err := s.t.Get(ctx, "/v1/ledger/accounts/"+url.PathEscape(accountID)+"/balance", transport.RequestOptions{}, &out)
	return &out, err
}

// PostEntry posts a balanced journal entry and returns the new entry ID (HTTP
// 201). Idempotent via an Idempotency-Key (auto-set; override with
// WithIdempotencyKey).
func (s *LedgerService) PostEntry(ctx context.Context, in PostEntryInput, opts ...RequestOption) (string, error) {
	if err := validation.Required("description", in.Description); err != nil {
		return "", err
	}
	if err := validation.Required("currency", in.Currency); err != nil {
		return "", err
	}
	var out struct {
		EntryID string `json:"entryId"`
	}
	err := s.t.Do(ctx, http.MethodPost, "/v1/ledger/entries", idempotentOptions(in, opts), &out)
	return out.EntryID, err
}
