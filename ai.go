package qeetpay

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// AIService reads the AI gateway: its health and the audit log of every AI
// decision (feature, model, confidence, human-review/fallback flags) recorded
// across the platform's AI-assisted features (PRD Module 17 / AI safety matrix).
type AIService struct{ t *transport.Transport }

// AIGatewayHealth is the AI gateway's reported health.
type AIGatewayHealth struct {
	Status  string `json:"status"`
	Model   string `json:"model"`
	Sandbox bool   `json:"sandbox"`
}

// AIDecisionSummary is a list row of the AI decision log — the safety-matrix
// outcome without the (potentially large) input/output payloads.
type AIDecisionSummary struct {
	ID            string     `json:"id"`
	Feature       string     `json:"feature"`
	Model         string     `json:"model"`
	Confidence    float64    `json:"confidence"`
	HumanReviewed bool       `json:"humanReviewed"`
	FellBack      bool       `json:"fellBack"`
	CreatedAt     *time.Time `json:"createdAt"`
}

// AIDecision is the full audit view of one AI decision — adds the masked input,
// its hash, and the returned decision payload (JSON string).
type AIDecision struct {
	ID            string     `json:"id"`
	Feature       string     `json:"feature"`
	Model         string     `json:"model"`
	InputHash     string     `json:"inputHash"`
	MaskedInput   string     `json:"maskedInput"`
	OutputJSON    string     `json:"outputJson"`
	Confidence    float64    `json:"confidence"`
	HumanReviewed bool       `json:"humanReviewed"`
	FellBack      bool       `json:"fellBack"`
	CreatedAt     *time.Time `json:"createdAt"`
}

// Health probes the AI gateway.
func (s *AIService) Health(ctx context.Context) (*AIGatewayHealth, error) {
	var out AIGatewayHealth
	err := s.t.Get(ctx, "/v1/ai/health", transport.RequestOptions{}, &out)
	return &out, err
}

// ListDecisions returns the AI decision log (summaries).
func (s *AIService) ListDecisions(ctx context.Context) ([]AIDecisionSummary, error) {
	var out []AIDecisionSummary
	err := s.t.Get(ctx, "/v1/ai/decisions", transport.RequestOptions{}, &out)
	return out, err
}

// GetDecision returns the full audit view of one AI decision.
func (s *AIService) GetDecision(ctx context.Context, decisionID string) (*AIDecision, error) {
	if err := validation.Required("decisionId", decisionID); err != nil {
		return nil, err
	}
	var out AIDecision
	err := s.t.Get(ctx, "/v1/ai/decisions/"+url.PathEscape(decisionID), transport.RequestOptions{}, &out)
	return &out, err
}
