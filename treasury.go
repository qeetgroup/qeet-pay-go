package qeetpay

import (
	"context"
	"net/url"
	"strconv"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// TreasuryService automates cash management: threshold/scheduled sweep rules that
// move idle balances between ledger accounts, plus an idle-cash recommendation
// (PRD Module 20). All *Minor amounts are in minor units.
type TreasuryService struct{ t *transport.Transport }

// SweepTrigger is what fires a sweep rule.
type SweepTrigger string

const (
	SweepTriggerThreshold SweepTrigger = "THRESHOLD"
	SweepTriggerSchedule  SweepTrigger = "SCHEDULE"
)

// CreateSweepRuleInput is the body of Treasury.CreateRule. ThresholdMinor fires a
// THRESHOLD rule; KeepMinor is the buffer left behind. All *Minor amounts are in
// minor units.
type CreateSweepRuleInput struct {
	Name              string       `json:"name"`
	SourceAccountCode string       `json:"sourceAccountCode"`
	TargetAccountCode string       `json:"targetAccountCode"`
	Trigger           SweepTrigger `json:"trigger"`
	ThresholdMinor    int64        `json:"thresholdMinor,omitempty"`
	Schedule          string       `json:"schedule,omitempty"`
	KeepMinor         int64        `json:"keepMinor,omitempty"`
}

// SweepRule is a configured sweep rule. All *Minor amounts are in minor units.
type SweepRule struct {
	ID                string     `json:"id"`
	Name              string     `json:"name"`
	SourceAccountCode string     `json:"sourceAccountCode"`
	TargetAccountCode string     `json:"targetAccountCode"`
	Trigger           string     `json:"trigger"`
	ThresholdMinor    int64      `json:"thresholdMinor"`
	Schedule          string     `json:"schedule"`
	KeepMinor         int64      `json:"keepMinor"`
	Currency          string     `json:"currency"`
	Status            string     `json:"status"`
	CreatedAt         *time.Time `json:"createdAt"`
	UpdatedAt         *time.Time `json:"updatedAt"`
}

// SweepExecution is one recorded sweep movement. All *Minor amounts are in minor
// units.
type SweepExecution struct {
	ID                       string     `json:"id"`
	RuleID                   string     `json:"ruleId"`
	AmountMinor              int64      `json:"amountMinor"`
	SourceBalanceBeforeMinor int64      `json:"sourceBalanceBeforeMinor"`
	LedgerEntryID            string     `json:"ledgerEntryId"`
	CreatedAt                *time.Time `json:"createdAt"`
}

// SweepRun is the outcome of a sweep evaluation pass. TotalSweptMinor is in minor
// units.
type SweepRun struct {
	Evaluated       int              `json:"evaluated"`
	Fired           int              `json:"fired"`
	TotalSweptMinor int64            `json:"totalSweptMinor"`
	Executions      []SweepExecution `json:"executions"`
}

// IdleCashRecommendation projects idle settlement cash available to sweep. All
// *Minor amounts are in minor units.
type IdleCashRecommendation struct {
	SettlementBalanceMinor   int64  `json:"settlementBalanceMinor"`
	SuggestedBufferMinor     int64  `json:"suggestedBufferMinor"`
	IdleCashMinor            int64  `json:"idleCashMinor"`
	AvgDailyNetMinor         int64  `json:"avgDailyNetMinor"`
	ProjectedEndBalanceMinor int64  `json:"projectedEndBalanceMinor"`
	HorizonDays              int    `json:"horizonDays"`
	Recommendation           string `json:"recommendation"`
}

// RunSweeps evaluates all threshold rules now and executes any that fire.
func (s *TreasuryService) RunSweeps(ctx context.Context) (*SweepRun, error) {
	var out SweepRun
	err := s.t.Post(ctx, "/v1/treasury/sweeps/run", nil, &out)
	return &out, err
}

// ListSweeps returns the merchant's recorded sweep executions.
func (s *TreasuryService) ListSweeps(ctx context.Context) ([]SweepExecution, error) {
	var out []SweepExecution
	err := s.t.Get(ctx, "/v1/treasury/sweeps", transport.RequestOptions{}, &out)
	return out, err
}

// ListRules returns the merchant's sweep rules.
func (s *TreasuryService) ListRules(ctx context.Context) ([]SweepRule, error) {
	var out []SweepRule
	err := s.t.Get(ctx, "/v1/treasury/rules", transport.RequestOptions{}, &out)
	return out, err
}

// CreateRule adds a sweep rule.
func (s *TreasuryService) CreateRule(ctx context.Context, in CreateSweepRuleInput) (*SweepRule, error) {
	if err := validation.Required("name", in.Name); err != nil {
		return nil, err
	}
	if err := validation.Required("sourceAccountCode", in.SourceAccountCode); err != nil {
		return nil, err
	}
	if err := validation.Required("targetAccountCode", in.TargetAccountCode); err != nil {
		return nil, err
	}
	if err := validation.Required("trigger", string(in.Trigger)); err != nil {
		return nil, err
	}
	var out SweepRule
	err := s.t.Post(ctx, "/v1/treasury/rules", in, &out)
	return &out, err
}

// GetRule returns a sweep rule by ID.
func (s *TreasuryService) GetRule(ctx context.Context, ruleID string) (*SweepRule, error) {
	if err := validation.Required("ruleId", ruleID); err != nil {
		return nil, err
	}
	var out SweepRule
	err := s.t.Get(ctx, "/v1/treasury/rules/"+url.PathEscape(ruleID), transport.RequestOptions{}, &out)
	return &out, err
}

// PauseRule pauses a sweep rule.
func (s *TreasuryService) PauseRule(ctx context.Context, ruleID string) (*SweepRule, error) {
	if err := validation.Required("ruleId", ruleID); err != nil {
		return nil, err
	}
	var out SweepRule
	err := s.t.Post(ctx, "/v1/treasury/rules/"+url.PathEscape(ruleID)+"/pause", nil, &out)
	return &out, err
}

// ResumeRule resumes a paused sweep rule.
func (s *TreasuryService) ResumeRule(ctx context.Context, ruleID string) (*SweepRule, error) {
	if err := validation.Required("ruleId", ruleID); err != nil {
		return nil, err
	}
	var out SweepRule
	err := s.t.Post(ctx, "/v1/treasury/rules/"+url.PathEscape(ruleID)+"/resume", nil, &out)
	return &out, err
}

// Recommendations returns an idle-cash recommendation. horizonDays and windowDays
// default to 30 on the backend when non-positive.
func (s *TreasuryService) Recommendations(ctx context.Context, horizonDays, windowDays int) (*IdleCashRecommendation, error) {
	q := url.Values{}
	if horizonDays > 0 {
		q.Set("horizonDays", strconv.Itoa(horizonDays))
	}
	if windowDays > 0 {
		q.Set("windowDays", strconv.Itoa(windowDays))
	}
	var out IdleCashRecommendation
	err := s.t.Get(ctx, "/v1/treasury/recommendations", transport.RequestOptions{Query: q}, &out)
	return &out, err
}
