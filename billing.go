package qeetpay

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// BillingService manages plans, subscriptions, invoices, and usage metering
// (TAD Module 03).
type BillingService struct{ t *transport.Transport }

// BillingInterval is a plan's billing cadence.
type BillingInterval string

const (
	BillingIntervalMonth BillingInterval = "MONTH"
	BillingIntervalYear  BillingInterval = "YEAR"
)

// PricingModel is a plan's pricing scheme.
type PricingModel string

const (
	PricingModelFlat    PricingModel = "FLAT"
	PricingModelPerUnit PricingModel = "PER_UNIT"
	PricingModelTiered  PricingModel = "TIERED"
	PricingModelVolume  PricingModel = "VOLUME"
)

// CreatePlanInput is the body of Billing.CreatePlan. AmountMinor is in minor
// units. PricingModel defaults to FLAT; Tiers is a JSON-encoded tier table for
// TIERED/VOLUME models; UsageMetricKey ties PER_UNIT pricing to a metric.
type CreatePlanInput struct {
	Code           string          `json:"code"`
	Name           string          `json:"name"`
	AmountMinor    int64           `json:"amountMinor"`
	Currency       string          `json:"currency"`
	Interval       BillingInterval `json:"interval"`
	PricingModel   PricingModel    `json:"pricingModel,omitempty"`
	Tiers          string          `json:"tiers,omitempty"`
	UsageMetricKey string          `json:"usageMetricKey,omitempty"`
	TrialDays      int             `json:"trialDays,omitempty"`
}

// Plan is a billing plan. AmountMinor is in minor units.
type Plan struct {
	ID           string `json:"id"`
	Code         string `json:"code"`
	AmountMinor  int64  `json:"amountMinor"`
	Currency     string `json:"currency"`
	Interval     string `json:"interval"`
	PricingModel string `json:"pricingModel"`
	TrialDays    int    `json:"trialDays"`
}

// CreateSubscriptionInput is the body of Billing.CreateSubscription.
type CreateSubscriptionInput struct {
	PlanID      string `json:"planId"`
	CustomerRef string `json:"customerRef"`
}

// Subscription is a subscription. FirstInvoiceID is set only on the create
// response.
type Subscription struct {
	ID                string `json:"id"`
	PlanID            string `json:"planId"`
	Status            string `json:"status"`
	FirstInvoiceID    string `json:"firstInvoiceId"`
	CancelAtPeriodEnd bool   `json:"cancelAtPeriodEnd"`
}

// UpgradeResult is the response of Billing.UpgradeSubscription. ProrationMinor
// is in minor units.
type UpgradeResult struct {
	SubscriptionID     string `json:"subscriptionId"`
	NewPlanID          string `json:"newPlanId"`
	ProrationMinor     int64  `json:"prorationMinor"`
	ProrationInvoiceID string `json:"prorationInvoiceId"`
}

// Invoice is a billing invoice. AmountMinor is in minor units.
type Invoice struct {
	ID             string `json:"id"`
	SubscriptionID string `json:"subscriptionId"`
	AmountMinor    int64  `json:"amountMinor"`
	Currency       string `json:"currency"`
	Status         string `json:"status"`
	LedgerEntryID  string `json:"ledgerEntryId"`
}

// UsageInput is the body of Billing.IngestUsage.
type UsageInput struct {
	SubscriptionID string `json:"subscriptionId"`
	MetricKey      string `json:"metricKey"`
	Quantity       int64  `json:"quantity"`
}

// UsageSummary aggregates metered quantity over a window.
type UsageSummary struct {
	SubscriptionID string `json:"subscriptionId"`
	MetricKey      string `json:"metricKey"`
	TotalQuantity  int64  `json:"totalQuantity"`
	From           string `json:"from"`
	To             string `json:"to"`
}

// CreatePlan defines a new billing plan (HTTP 201).
func (s *BillingService) CreatePlan(ctx context.Context, in CreatePlanInput) (*Plan, error) {
	if err := validation.Required("code", in.Code); err != nil {
		return nil, err
	}
	if err := validation.Required("currency", in.Currency); err != nil {
		return nil, err
	}
	var out Plan
	err := s.t.Post(ctx, "/v1/plans", in, &out)
	return &out, err
}

// CreateSubscription subscribes a customer to a plan and raises the first
// invoice (HTTP 201).
func (s *BillingService) CreateSubscription(ctx context.Context, in CreateSubscriptionInput) (*Subscription, error) {
	if err := validation.Required("planId", in.PlanID); err != nil {
		return nil, err
	}
	if err := validation.Required("customerRef", in.CustomerRef); err != nil {
		return nil, err
	}
	var out Subscription
	err := s.t.Post(ctx, "/v1/subscriptions", in, &out)
	return &out, err
}

// GetSubscription returns a subscription by ID.
func (s *BillingService) GetSubscription(ctx context.Context, id string) (*Subscription, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out Subscription
	err := s.t.Get(ctx, "/v1/subscriptions/"+url.PathEscape(id), transport.RequestOptions{}, &out)
	return &out, err
}

// UpgradeSubscription moves a subscription to a higher plan, charging the
// prorated difference immediately.
func (s *BillingService) UpgradeSubscription(ctx context.Context, id, newPlanID string) (*UpgradeResult, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out UpgradeResult
	err := s.t.Post(ctx, "/v1/subscriptions/"+url.PathEscape(id)+"/upgrade", map[string]string{"newPlanId": newPlanID}, &out)
	return &out, err
}

// DowngradeSubscription moves a subscription to a lower plan (effective next
// period).
func (s *BillingService) DowngradeSubscription(ctx context.Context, id, newPlanID string) (*Subscription, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out Subscription
	err := s.t.Post(ctx, "/v1/subscriptions/"+url.PathEscape(id)+"/downgrade", map[string]string{"newPlanId": newPlanID}, &out)
	return &out, err
}

// PauseSubscription pauses billing for a subscription.
func (s *BillingService) PauseSubscription(ctx context.Context, id string) (*Subscription, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out Subscription
	err := s.t.Post(ctx, "/v1/subscriptions/"+url.PathEscape(id)+"/pause", nil, &out)
	return &out, err
}

// ResumeSubscription resumes a paused subscription.
func (s *BillingService) ResumeSubscription(ctx context.Context, id string) (*Subscription, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out Subscription
	err := s.t.Post(ctx, "/v1/subscriptions/"+url.PathEscape(id)+"/resume", nil, &out)
	return &out, err
}

// CancelSubscription cancels a subscription. When atPeriodEnd is true it ends at
// the current period boundary; otherwise immediately.
func (s *BillingService) CancelSubscription(ctx context.Context, id string, atPeriodEnd bool) (*Subscription, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Set("atPeriodEnd", strconv.FormatBool(atPeriodEnd))
	var out Subscription
	err := s.t.Do(ctx, http.MethodPost, "/v1/subscriptions/"+url.PathEscape(id)+"/cancel", transport.RequestOptions{Query: q}, &out)
	return &out, err
}

// PayInvoice pays an open invoice and posts the ledger entry. Idempotent via an
// Idempotency-Key (auto-set; override with WithIdempotencyKey).
func (s *BillingService) PayInvoice(ctx context.Context, id string, opts ...RequestOption) (*Invoice, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out Invoice
	err := s.t.Do(ctx, http.MethodPost, "/v1/invoices/"+url.PathEscape(id)+"/pay", idempotentOptions(nil, opts), &out)
	return &out, err
}

// GetInvoice returns an invoice by ID.
func (s *BillingService) GetInvoice(ctx context.Context, id string) (*Invoice, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out Invoice
	err := s.t.Get(ctx, "/v1/invoices/"+url.PathEscape(id), transport.RequestOptions{}, &out)
	return &out, err
}

// IngestUsage records a usage event for metered billing (HTTP 201, no body).
// Idempotent via an Idempotency-Key (auto-set; override with WithIdempotencyKey).
func (s *BillingService) IngestUsage(ctx context.Context, in UsageInput, opts ...RequestOption) error {
	if err := validation.Required("subscriptionId", in.SubscriptionID); err != nil {
		return err
	}
	if err := validation.Required("metricKey", in.MetricKey); err != nil {
		return err
	}
	return s.t.Do(ctx, http.MethodPost, "/v1/billing/usage", idempotentOptions(in, opts), nil)
}

// GetUsage aggregates a subscription's metered quantity for a metric over a
// window.
func (s *BillingService) GetUsage(ctx context.Context, subscriptionID, metricKey string, from, to time.Time) (*UsageSummary, error) {
	if err := validation.Required("subscriptionId", subscriptionID); err != nil {
		return nil, err
	}
	q := url.Values{}
	q.Set("metricKey", metricKey)
	q.Set("from", from.Format(time.RFC3339))
	q.Set("to", to.Format(time.RFC3339))
	var out UsageSummary
	err := s.t.Get(ctx, "/v1/billing/usage/"+url.PathEscape(subscriptionID), transport.RequestOptions{Query: q}, &out)
	return &out, err
}
