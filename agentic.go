package qeetpay

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// AgenticService issues scoped mandates of authority to AI agents and enforces
// them at authorization time, and serves the MCP tool manifest (PRD Module 17.5,
// Novel N1). AmountMinor/*Minor fields are in minor units.
type AgenticService struct{ t *transport.Transport }

// IssueAgenticMandateInput is the body of Agentic.Issue. AgentID is required;
// MaxTxnMinor caps a single authorization and CumulativeCapMinor the lifetime
// spend. AllowedOperations/AllowedPayees, when set, restrict what the agent may
// do. Both *Minor amounts are in minor units.
type IssueAgenticMandateInput struct {
	AgentID            string     `json:"agentId"`
	Label              string     `json:"label,omitempty"`
	MaxTxnMinor        int64      `json:"maxTxnMinor"`
	CumulativeCapMinor int64      `json:"cumulativeCapMinor"`
	AllowedOperations  []string   `json:"allowedOperations,omitempty"`
	AllowedPayees      []string   `json:"allowedPayees,omitempty"`
	ValidFrom          *time.Time `json:"validFrom,omitempty"`
	ExpiresAt          *time.Time `json:"expiresAt,omitempty"`
}

// AgenticMandate is a scoped mandate of authority granted to an AI agent. All
// *Minor amounts are in minor units.
type AgenticMandate struct {
	ID                 string     `json:"id"`
	AgentID            string     `json:"agentId"`
	Label              string     `json:"label"`
	MaxTxnMinor        int64      `json:"maxTxnMinor"`
	CumulativeCapMinor int64      `json:"cumulativeCapMinor"`
	SpentMinor         int64      `json:"spentMinor"`
	RemainingMinor     int64      `json:"remainingMinor"`
	AllowedOperations  []string   `json:"allowedOperations"`
	AllowedPayees      []string   `json:"allowedPayees"`
	ValidFrom          *time.Time `json:"validFrom"`
	ExpiresAt          *time.Time `json:"expiresAt"`
	Status             string     `json:"status"`
	CreatedAt          *time.Time `json:"createdAt"`
	RevokedAt          *time.Time `json:"revokedAt"`
}

// AgenticMandateUse is one recorded authorization attempt against a mandate.
type AgenticMandateUse struct {
	ID          string     `json:"id"`
	Operation   string     `json:"operation"`
	PayeeRef    string     `json:"payeeRef"`
	AmountMinor int64      `json:"amountMinor"`
	Allowed     bool       `json:"allowed"`
	Reason      string     `json:"reason"`
	CreatedAt   *time.Time `json:"createdAt"`
}

// AgenticMandateDetail is a mandate with its authorization-use history.
type AgenticMandateDetail struct {
	Mandate AgenticMandate      `json:"mandate"`
	Uses    []AgenticMandateUse `json:"uses"`
}

// AuthorizeMandateInput is the body of Agentic.Authorize. Operation and
// AmountMinor are required. Capture, when nil, defaults to true (the mandate's
// spend is committed); set it false to only test the decision.
type AuthorizeMandateInput struct {
	Operation   string `json:"operation"`
	PayeeRef    string `json:"payeeRef,omitempty"`
	AmountMinor int64  `json:"amountMinor"`
	Capture     *bool  `json:"capture,omitempty"`
}

// AuthorizationDecision is the outcome of an agentic-mandate authorization. All
// *Minor amounts are in minor units.
type AuthorizationDecision struct {
	MandateID      string `json:"mandateId"`
	Allowed        bool   `json:"allowed"`
	Reason         string `json:"reason"`
	Operation      string `json:"operation"`
	PayeeRef       string `json:"payeeRef"`
	AmountMinor    int64  `json:"amountMinor"`
	SpentMinor     int64  `json:"spentMinor"`
	RemainingMinor int64  `json:"remainingMinor"`
	UseID          string `json:"useId"`
}

// MCPManifest is the Model Context Protocol tool manifest Qeet Pay exposes to
// agents.
type MCPManifest struct {
	ProtocolVersion string    `json:"protocolVersion"`
	Server          string    `json:"server"`
	Version         string    `json:"version"`
	Description     string    `json:"description"`
	Tools           []MCPTool `json:"tools"`
}

// MCPTool is one tool of the MCP manifest.
type MCPTool struct {
	Name          string         `json:"name"`
	Description   string         `json:"description"`
	RequiredScope string         `json:"requiredScope"`
	InputSchema   map[string]any `json:"inputSchema"`
}

// Issue grants a scoped mandate of authority to an AI agent.
func (s *AgenticService) Issue(ctx context.Context, in IssueAgenticMandateInput) (*AgenticMandate, error) {
	if err := validation.Required("agentId", in.AgentID); err != nil {
		return nil, err
	}
	var out AgenticMandate
	err := s.t.Post(ctx, "/v1/agentic/mandates", in, &out)
	return &out, err
}

// List returns the merchant's agentic mandates.
func (s *AgenticService) List(ctx context.Context) ([]AgenticMandate, error) {
	var out []AgenticMandate
	err := s.t.Get(ctx, "/v1/agentic/mandates", transport.RequestOptions{}, &out)
	return out, err
}

// Get returns a mandate with its authorization-use history.
func (s *AgenticService) Get(ctx context.Context, mandateID string) (*AgenticMandateDetail, error) {
	if err := validation.Required("mandateId", mandateID); err != nil {
		return nil, err
	}
	var out AgenticMandateDetail
	err := s.t.Get(ctx, "/v1/agentic/mandates/"+url.PathEscape(mandateID), transport.RequestOptions{}, &out)
	return &out, err
}

// Authorize checks (and, unless Capture is false, commits) a spend against a
// mandate. Idempotent via an Idempotency-Key (auto-set; override with
// WithIdempotencyKey) so a retry never double-commits the mandate's spend.
func (s *AgenticService) Authorize(ctx context.Context, mandateID string, in AuthorizeMandateInput, opts ...RequestOption) (*AuthorizationDecision, error) {
	if err := validation.Required("mandateId", mandateID); err != nil {
		return nil, err
	}
	if err := validation.Required("operation", in.Operation); err != nil {
		return nil, err
	}
	var out AuthorizationDecision
	err := s.t.Do(ctx, http.MethodPost, "/v1/agentic/mandates/"+url.PathEscape(mandateID)+"/authorize", idempotentOptions(in, opts), &out)
	return &out, err
}

// Revoke revokes a mandate, denying all future authorizations.
func (s *AgenticService) Revoke(ctx context.Context, mandateID, reason string) (*AgenticMandate, error) {
	if err := validation.Required("mandateId", mandateID); err != nil {
		return nil, err
	}
	var out AgenticMandate
	err := s.t.Post(ctx, "/v1/agentic/mandates/"+url.PathEscape(mandateID)+"/revoke", map[string]string{"reason": reason}, &out)
	return &out, err
}

// MCPManifest returns the MCP tool manifest for agents.
func (s *AgenticService) MCPManifest(ctx context.Context) (*MCPManifest, error) {
	var out MCPManifest
	err := s.t.Get(ctx, "/v1/agentic/mcp/manifest", transport.RequestOptions{}, &out)
	return &out, err
}
