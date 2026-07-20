package qeetpay

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// InsuranceService issues embedded protection policies and settles claims (PRD
// Module 10).
type InsuranceService struct{ t *transport.Transport }

// InsuranceProduct is the cover product.
type InsuranceProduct string

const (
	InsuranceProductPaymentProtection        InsuranceProduct = "PAYMENT_PROTECTION"
	InsuranceProductFraudCover               InsuranceProduct = "FRAUD_COVER"
	InsuranceProductSubscriptionInterruption InsuranceProduct = "SUBSCRIPTION_INTERRUPTION"
)

// IssuePolicyInput is the body of Insurance.IssuePolicy. PremiumMinor and
// CoverAmountMinor are in minor units.
type IssuePolicyInput struct {
	Product          InsuranceProduct `json:"product"`
	HolderRef        string           `json:"holderRef"`
	PremiumMinor     int64            `json:"premiumMinor"`
	CoverAmountMinor int64            `json:"coverAmountMinor"`
	Currency         string           `json:"currency"`
}

// InsuranceClaim is a claim against a policy. AmountMinor is in minor units.
type InsuranceClaim struct {
	ID            string     `json:"id"`
	PolicyID      string     `json:"policyId"`
	AmountMinor   int64      `json:"amountMinor"`
	Reason        string     `json:"reason"`
	Status        string     `json:"status"`
	PayoutEntryID string     `json:"payoutEntryId"`
	CreatedAt     *time.Time `json:"createdAt"`
	DecidedAt     *time.Time `json:"decidedAt"`
}

// PolicySummary is a policy header. *Minor amounts are in minor units.
type PolicySummary struct {
	ID               string     `json:"id"`
	Product          string     `json:"product"`
	HolderRef        string     `json:"holderRef"`
	Currency         string     `json:"currency"`
	PremiumMinor     int64      `json:"premiumMinor"`
	CoverAmountMinor int64      `json:"coverAmountMinor"`
	Status           string     `json:"status"`
	CreatedAt        *time.Time `json:"createdAt"`
	CancelledAt      *time.Time `json:"cancelledAt"`
}

// Policy is a policy with its claim history.
type Policy struct {
	Policy PolicySummary    `json:"policy"`
	Claims []InsuranceClaim `json:"claims"`
}

// FileClaimInput is the body of Insurance.FileClaim. AmountMinor is in minor
// units.
type FileClaimInput struct {
	AmountMinor int64  `json:"amountMinor"`
	Reason      string `json:"reason,omitempty"`
}

// IssuePolicy issues a policy, collecting its premium into the reserve (HTTP
// 201).
func (s *InsuranceService) IssuePolicy(ctx context.Context, in IssuePolicyInput) (*Policy, error) {
	if err := validation.Required("product", string(in.Product)); err != nil {
		return nil, err
	}
	if err := validation.Required("holderRef", in.HolderRef); err != nil {
		return nil, err
	}
	if err := validation.Required("currency", in.Currency); err != nil {
		return nil, err
	}
	var out Policy
	err := s.t.Post(ctx, "/v1/insurance/policies", in, &out)
	return &out, err
}

// ListPolicies returns the merchant's policies.
func (s *InsuranceService) ListPolicies(ctx context.Context) ([]PolicySummary, error) {
	var out []PolicySummary
	err := s.t.Get(ctx, "/v1/insurance/policies", transport.RequestOptions{}, &out)
	return out, err
}

// GetPolicy returns a policy with its claims.
func (s *InsuranceService) GetPolicy(ctx context.Context, policyID string) (*Policy, error) {
	if err := validation.Required("policyId", policyID); err != nil {
		return nil, err
	}
	var out Policy
	err := s.t.Get(ctx, "/v1/insurance/policies/"+url.PathEscape(policyID), transport.RequestOptions{}, &out)
	return &out, err
}

// CancelPolicy cancels a policy and returns the updated policy.
func (s *InsuranceService) CancelPolicy(ctx context.Context, policyID string) (*Policy, error) {
	if err := validation.Required("policyId", policyID); err != nil {
		return nil, err
	}
	var out Policy
	err := s.t.Post(ctx, "/v1/insurance/policies/"+url.PathEscape(policyID)+"/cancel", nil, &out)
	return &out, err
}

// FileClaim files a claim against a policy (HTTP 201).
func (s *InsuranceService) FileClaim(ctx context.Context, policyID string, in FileClaimInput) (*InsuranceClaim, error) {
	if err := validation.Required("policyId", policyID); err != nil {
		return nil, err
	}
	var out InsuranceClaim
	err := s.t.Post(ctx, "/v1/insurance/policies/"+url.PathEscape(policyID)+"/claims", in, &out)
	return &out, err
}

// ApproveClaim approves (pays out) a claim.
func (s *InsuranceService) ApproveClaim(ctx context.Context, claimID string) (*InsuranceClaim, error) {
	if err := validation.Required("claimId", claimID); err != nil {
		return nil, err
	}
	var out InsuranceClaim
	err := s.t.Post(ctx, "/v1/insurance/claims/"+url.PathEscape(claimID)+"/approve", nil, &out)
	return &out, err
}

// RejectClaim rejects a claim, optionally with a note.
func (s *InsuranceService) RejectClaim(ctx context.Context, claimID, note string) (*InsuranceClaim, error) {
	if err := validation.Required("claimId", claimID); err != nil {
		return nil, err
	}
	var body any
	if note != "" {
		body = map[string]string{"note": note}
	}
	var out InsuranceClaim
	err := s.t.Post(ctx, "/v1/insurance/claims/"+url.PathEscape(claimID)+"/reject", body, &out)
	return &out, err
}
