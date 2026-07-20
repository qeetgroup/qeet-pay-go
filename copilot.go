package qeetpay

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// CopilotService answers natural-language questions about the merchant's Qeet Pay
// data — a general query surface plus treasury- and reconciliation-focused
// surfaces — and reads the resulting conversation history (PRD Module 17.2).
type CopilotService struct{ t *transport.Transport }

// AskInput is the body of the Copilot ask/query calls. Question is required;
// ConversationID continues an existing conversation when set.
type AskInput struct {
	ConversationID string `json:"conversationId,omitempty"`
	Question       string `json:"question"`
}

// CopilotFigure is one structured figure cited in a Copilot answer. Value is the
// raw JSON value (number, string, …).
type CopilotFigure struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Value any    `json:"value"`
	Unit  string `json:"unit"`
}

// CopilotAnswer is a Copilot response, with its supporting figures, citations,
// confidence, and the AI-safety flags (fellBack / requiresHumanReview).
type CopilotAnswer struct {
	ConversationID      string          `json:"conversationId"`
	MessageID           string          `json:"messageId"`
	Surface             string          `json:"surface"`
	Question            string          `json:"question"`
	Answer              string          `json:"answer"`
	Figures             []CopilotFigure `json:"figures"`
	Citations           []string        `json:"citations"`
	Confidence          float64         `json:"confidence"`
	FellBack            bool            `json:"fellBack"`
	RequiresHumanReview bool            `json:"requiresHumanReview"`
	AIDecisionID        string          `json:"aiDecisionId"`
	Model               string          `json:"model"`
	Sandbox             bool            `json:"sandbox"`
}

// CopilotConversationSummary is a conversation header (list view).
type CopilotConversationSummary struct {
	ID        string     `json:"id"`
	Surface   string     `json:"surface"`
	Title     string     `json:"title"`
	CreatedAt *time.Time `json:"createdAt"`
	UpdatedAt *time.Time `json:"updatedAt"`
}

// CopilotMessage is one message of a conversation. FiguresJSON carries the
// message's figures as a raw JSON string.
type CopilotMessage struct {
	ID           string     `json:"id"`
	Role         string     `json:"role"`
	Content      string     `json:"content"`
	FiguresJSON  string     `json:"figuresJson"`
	Confidence   float64    `json:"confidence"`
	FellBack     bool       `json:"fellBack"`
	AIDecisionID string     `json:"aiDecisionId"`
	CreatedAt    *time.Time `json:"createdAt"`
}

// CopilotConversation is a conversation with its full message history.
type CopilotConversation struct {
	ID       string           `json:"id"`
	Surface  string           `json:"surface"`
	Title    string           `json:"title"`
	Messages []CopilotMessage `json:"messages"`
}

// Query asks a question on the general Copilot surface.
func (s *CopilotService) Query(ctx context.Context, in AskInput) (*CopilotAnswer, error) {
	return s.ask(ctx, "/v1/copilot/query", in)
}

// TreasuryAsk asks a question on the treasury Copilot surface.
func (s *CopilotService) TreasuryAsk(ctx context.Context, in AskInput) (*CopilotAnswer, error) {
	return s.ask(ctx, "/v1/copilot/treasury/ask", in)
}

// ReconciliationAsk asks a question on the reconciliation Copilot surface.
func (s *CopilotService) ReconciliationAsk(ctx context.Context, in AskInput) (*CopilotAnswer, error) {
	return s.ask(ctx, "/v1/copilot/reconciliation/ask", in)
}

func (s *CopilotService) ask(ctx context.Context, path string, in AskInput) (*CopilotAnswer, error) {
	if err := validation.Required("question", in.Question); err != nil {
		return nil, err
	}
	var out CopilotAnswer
	err := s.t.Post(ctx, path, in, &out)
	return &out, err
}

// ListConversations returns the merchant's Copilot conversations.
func (s *CopilotService) ListConversations(ctx context.Context) ([]CopilotConversationSummary, error) {
	var out []CopilotConversationSummary
	err := s.t.Get(ctx, "/v1/copilot/conversations", transport.RequestOptions{}, &out)
	return out, err
}

// GetConversation returns a conversation with its message history.
func (s *CopilotService) GetConversation(ctx context.Context, conversationID string) (*CopilotConversation, error) {
	if err := validation.Required("conversationId", conversationID); err != nil {
		return nil, err
	}
	var out CopilotConversation
	err := s.t.Get(ctx, "/v1/copilot/conversations/"+url.PathEscape(conversationID), transport.RequestOptions{}, &out)
	return &out, err
}
