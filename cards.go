package qeetpay

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// CardsService issues and operates virtual expense/wallet cards (PRD Module 10).
type CardsService struct{ t *transport.Transport }

// CardType is the kind of virtual card.
type CardType string

const (
	CardTypeExpense CardType = "EXPENSE"
	CardTypeWallet  CardType = "WALLET"
)

// IssueCardInput is the body of Cards.Issue.
type IssueCardInput struct {
	HolderRef string   `json:"holderRef"`
	Type      CardType `json:"type"`
	Currency  string   `json:"currency"`
}

// CardTransaction is one card ledger movement. AmountMinor is in minor units.
type CardTransaction struct {
	Type          string     `json:"type"`
	AmountMinor   int64      `json:"amountMinor"`
	LedgerEntryID string     `json:"ledgerEntryId"`
	Description   string     `json:"description"`
	CreatedAt     *time.Time `json:"createdAt"`
}

// CardSummary is a card header. BalanceMinor is in minor units.
type CardSummary struct {
	ID           string     `json:"id"`
	HolderRef    string     `json:"holderRef"`
	Type         string     `json:"type"`
	MaskedPAN    string     `json:"maskedPan"`
	Currency     string     `json:"currency"`
	BalanceMinor int64      `json:"balanceMinor"`
	Status       string     `json:"status"`
	CreatedAt    *time.Time `json:"createdAt"`
	ClosedAt     *time.Time `json:"closedAt"`
}

// Card is a card with its transaction history.
type Card struct {
	Card         CardSummary       `json:"card"`
	Transactions []CardTransaction `json:"transactions"`
}

// Issue issues a virtual card (HTTP 201).
func (s *CardsService) Issue(ctx context.Context, in IssueCardInput) (*Card, error) {
	if err := validation.Required("holderRef", in.HolderRef); err != nil {
		return nil, err
	}
	if err := validation.Required("currency", in.Currency); err != nil {
		return nil, err
	}
	var out Card
	err := s.t.Post(ctx, "/v1/cards", in, &out)
	return &out, err
}

// List returns the merchant's cards.
func (s *CardsService) List(ctx context.Context) ([]CardSummary, error) {
	var out []CardSummary
	err := s.t.Get(ctx, "/v1/cards", transport.RequestOptions{}, &out)
	return out, err
}

// Get returns a card with its transactions.
func (s *CardsService) Get(ctx context.Context, cardID string) (*Card, error) {
	if err := validation.Required("cardId", cardID); err != nil {
		return nil, err
	}
	var out Card
	err := s.t.Get(ctx, "/v1/cards/"+url.PathEscape(cardID), transport.RequestOptions{}, &out)
	return &out, err
}

// Load loads funds onto a card (amountMinor in minor units).
func (s *CardsService) Load(ctx context.Context, cardID string, amountMinor int64) (*Card, error) {
	if err := validation.Required("cardId", cardID); err != nil {
		return nil, err
	}
	var out Card
	err := s.t.Post(ctx, "/v1/cards/"+url.PathEscape(cardID)+"/load", map[string]int64{"amountMinor": amountMinor}, &out)
	return &out, err
}

// Spend spends from a card (amountMinor in minor units).
func (s *CardsService) Spend(ctx context.Context, cardID string, amountMinor int64, description string) (*Card, error) {
	if err := validation.Required("cardId", cardID); err != nil {
		return nil, err
	}
	body := map[string]any{"amountMinor": amountMinor}
	if description != "" {
		body["description"] = description
	}
	var out Card
	err := s.t.Post(ctx, "/v1/cards/"+url.PathEscape(cardID)+"/spend", body, &out)
	return &out, err
}

// Freeze freezes a card.
func (s *CardsService) Freeze(ctx context.Context, cardID string) (*Card, error) {
	return s.action(ctx, cardID, "freeze")
}

// Unfreeze unfreezes a card.
func (s *CardsService) Unfreeze(ctx context.Context, cardID string) (*Card, error) {
	return s.action(ctx, cardID, "unfreeze")
}

// Close closes a card (terminal).
func (s *CardsService) Close(ctx context.Context, cardID string) (*Card, error) {
	return s.action(ctx, cardID, "close")
}

func (s *CardsService) action(ctx context.Context, cardID, verb string) (*Card, error) {
	if err := validation.Required("cardId", cardID); err != nil {
		return nil, err
	}
	var out Card
	err := s.t.Post(ctx, "/v1/cards/"+url.PathEscape(cardID)+"/"+verb, nil, &out)
	return &out, err
}
