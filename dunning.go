package qeetpay

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// DunningService configures retry rules and runs AI-driven UPI-failure
// classification (TAD Module 04 / PRD Module 04.1).
type DunningService struct{ t *transport.Transport }

// CreateDunningRuleInput is the body of Dunning.CreateRule. NotifyChannels is a
// comma-separated channel list.
type CreateDunningRuleInput struct {
	Name               string `json:"name"`
	FailureCodePattern string `json:"failureCodePattern,omitempty"`
	RetryIntervalHours int    `json:"retryIntervalHours"`
	MaxAttempts        int    `json:"maxAttempts"`
	NotifyChannels     string `json:"notifyChannels,omitempty"`
}

// DunningRule is a configured retry rule.
type DunningRule struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	FailureCodePattern string `json:"failureCodePattern"`
	RetryIntervalHours int    `json:"retryIntervalHours"`
	MaxAttempts        int    `json:"maxAttempts"`
	NotifyChannels     string `json:"notifyChannels"`
	Active             bool   `json:"active"`
}

// Classification is the explainable output of Dunning.Classify — no state
// change.
type Classification struct {
	Category              string `json:"category"`
	Retryable             bool   `json:"retryable"`
	RecommendedDelayHours int    `json:"recommendedDelayHours"`
	RecommendedChannels   string `json:"recommendedChannels"`
	Rationale             string `json:"rationale"`
}

// DunningAttempt is one recorded (or scheduled) retry attempt.
type DunningAttempt struct {
	ID                      string     `json:"id"`
	SubscriptionID          string     `json:"subscriptionId"`
	AttemptNumber           int        `json:"attemptNumber"`
	ScheduledAt             *time.Time `json:"scheduledAt"`
	AttemptedAt             *time.Time `json:"attemptedAt"`
	Result                  string     `json:"result"`
	FailureReason           string     `json:"failureReason"`
	FailureCategory         string     `json:"failureCategory"`
	RecommendedDelayHours   *int       `json:"recommendedDelayHours"`
	RecommendedChannels     string     `json:"recommendedChannels"`
	ClassificationRationale string     `json:"classificationRationale"`
}

// CreateRule adds a dunning retry rule (HTTP 201).
func (s *DunningService) CreateRule(ctx context.Context, in CreateDunningRuleInput) (*DunningRule, error) {
	if err := validation.Required("name", in.Name); err != nil {
		return nil, err
	}
	var out DunningRule
	err := s.t.Post(ctx, "/v1/dunning/rules", in, &out)
	return &out, err
}

// ListRules returns the merchant's dunning rules.
func (s *DunningService) ListRules(ctx context.Context) ([]DunningRule, error) {
	var out []DunningRule
	err := s.t.Get(ctx, "/v1/dunning/rules", transport.RequestOptions{}, &out)
	return out, err
}

// Attempts returns the retry-attempt history for a subscription.
func (s *DunningService) Attempts(ctx context.Context, subscriptionID string) ([]DunningAttempt, error) {
	if err := validation.Required("subscriptionId", subscriptionID); err != nil {
		return nil, err
	}
	var out []DunningAttempt
	err := s.t.Get(ctx, "/v1/dunning/subscriptions/"+url.PathEscape(subscriptionID)+"/attempts", transport.RequestOptions{}, &out)
	return out, err
}

// Classify returns an explainable classification of a UPI failure code without
// changing any state.
func (s *DunningService) Classify(ctx context.Context, failureCode string) (*Classification, error) {
	if err := validation.Required("failureCode", failureCode); err != nil {
		return nil, err
	}
	var out Classification
	err := s.t.Post(ctx, "/v1/dunning/classify", map[string]string{"failureCode": failureCode}, &out)
	return &out, err
}

// TriggerSmart classifies the failure and schedules an adaptive retry for the
// subscription accordingly.
func (s *DunningService) TriggerSmart(ctx context.Context, subscriptionID, failureCode string) (*DunningAttempt, error) {
	if err := validation.Required("subscriptionId", subscriptionID); err != nil {
		return nil, err
	}
	if err := validation.Required("failureCode", failureCode); err != nil {
		return nil, err
	}
	var out DunningAttempt
	err := s.t.Post(ctx, "/v1/dunning/subscriptions/"+url.PathEscape(subscriptionID)+"/trigger-smart", map[string]string{"failureCode": failureCode}, &out)
	return &out, err
}

// DunningAIRecommendInput is the body of Dunning.AIRecommend. FailureCode is
// required; the optional customer signals sharpen the recommendation.
// EngagementScore is 0–1.
type DunningAIRecommendInput struct {
	FailureCode         string  `json:"failureCode"`
	DaysUntilPayday     int     `json:"daysUntilPayday,omitempty"`
	EngagementScore     float64 `json:"engagementScore,omitempty"`
	PreferredChannel    string  `json:"preferredChannel,omitempty"`
	PreferredLanguage   string  `json:"preferredLanguage,omitempty"`
	CustomerContactHint string  `json:"customerContactHint,omitempty"`
}

// DunningAIRecommendation is the AI-assisted recovery recommendation for a failed
// subscription payment. No state change.
type DunningAIRecommendation struct {
	SubscriptionID        string   `json:"subscriptionId"`
	Category              string   `json:"category"`
	Retryable             bool     `json:"retryable"`
	RecommendedDelayHours int      `json:"recommendedDelayHours"`
	ChannelOrder          []string `json:"channelOrder"`
	MessageTone           string   `json:"messageTone"`
	Reasons               []string `json:"reasons"`
	AIAssisted            bool     `json:"aiAssisted"`
	DecisionID            string   `json:"decisionId"`
}

// AIRecommend returns an AI-assisted recovery recommendation (retry timing,
// channel order, message tone) for a failed subscription payment. No state
// change.
func (s *DunningService) AIRecommend(ctx context.Context, subscriptionID string, in DunningAIRecommendInput) (*DunningAIRecommendation, error) {
	if err := validation.Required("subscriptionId", subscriptionID); err != nil {
		return nil, err
	}
	if err := validation.Required("failureCode", in.FailureCode); err != nil {
		return nil, err
	}
	var out DunningAIRecommendation
	err := s.t.Post(ctx, "/v1/dunning/subscriptions/"+url.PathEscape(subscriptionID)+"/ai-recommend", in, &out)
	return &out, err
}
