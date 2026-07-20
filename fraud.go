package qeetpay

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// FraudService reads the fraud-scoring decision log: the risk score and decision
// recorded for each payment, with the top contributing reasons (TAD Module 07 /
// Python fraud-svc).
type FraudService struct{ t *transport.Transport }

// FraudDecisionSummary is a list row of the fraud decision log.
type FraudDecisionSummary struct {
	ID        string     `json:"id"`
	PaymentID string     `json:"paymentId"`
	Score     int        `json:"score"`
	Decision  string     `json:"decision"`
	Model     string     `json:"model"`
	CreatedAt *time.Time `json:"createdAt"`
}

// FraudReason is one feature's contribution to a fraud score (explainability).
type FraudReason struct {
	Feature      string  `json:"feature"`
	Contribution float64 `json:"contribution"`
	Value        float64 `json:"value"`
	Reason       string  `json:"reason"`
}

// FraudDecision is the full fraud decision for a payment, including the top
// contributing reasons.
type FraudDecision struct {
	ID           string        `json:"id"`
	PaymentID    string        `json:"paymentId"`
	Score        int           `json:"score"`
	Decision     string        `json:"decision"`
	Model        string        `json:"model"`
	TopReasons   []FraudReason `json:"topReasons"`
	AIDecisionID string        `json:"aiDecisionId"`
	CreatedAt    *time.Time    `json:"createdAt"`
}

// ListDecisions returns the merchant's fraud decisions (summaries).
func (s *FraudService) ListDecisions(ctx context.Context) ([]FraudDecisionSummary, error) {
	var out []FraudDecisionSummary
	err := s.t.Get(ctx, "/v1/fraud/decisions", transport.RequestOptions{}, &out)
	return out, err
}

// GetDecision returns the full fraud decision by ID.
func (s *FraudService) GetDecision(ctx context.Context, decisionID string) (*FraudDecision, error) {
	if err := validation.Required("id", decisionID); err != nil {
		return nil, err
	}
	var out FraudDecision
	err := s.t.Get(ctx, "/v1/fraud/decisions/"+url.PathEscape(decisionID), transport.RequestOptions{}, &out)
	return &out, err
}
