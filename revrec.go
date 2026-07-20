package qeetpay

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// RevRecService manages IndAS 115 revenue-recognition schedules (TAD §5
// "RevRec").
type RevRecService struct{ t *transport.Transport }

// RecognitionMethod is how a schedule's revenue is recognised.
type RecognitionMethod string

const (
	RecognitionMethodStraightLine RecognitionMethod = "STRAIGHT_LINE"
	RecognitionMethodImmediate    RecognitionMethod = "IMMEDIATE"
)

// CreateScheduleInput is the body of RevRec.CreateSchedule. TotalMinor is in
// minor units. Method defaults to STRAIGHT_LINE, Periods to 1, Start to today.
type CreateScheduleInput struct {
	SourceType string            `json:"sourceType"`
	SourceRef  string            `json:"sourceRef,omitempty"`
	TotalMinor int64             `json:"totalMinor"`
	Currency   string            `json:"currency"`
	Method     RecognitionMethod `json:"method,omitempty"`
	Start      string            `json:"start,omitempty"` // ISO date
	Periods    int               `json:"periods,omitempty"`
}

// RecognitionScheduleSummary is a schedule header. *Minor amounts are in minor
// units; dates are ISO strings.
type RecognitionScheduleSummary struct {
	ID              string     `json:"id"`
	SourceType      string     `json:"sourceType"`
	SourceRef       string     `json:"sourceRef"`
	Currency        string     `json:"currency"`
	TotalMinor      int64      `json:"totalMinor"`
	RecognizedMinor int64      `json:"recognizedMinor"`
	Method          string     `json:"method"`
	Status          string     `json:"status"`
	PeriodStart     string     `json:"periodStart"`
	PeriodEnd       string     `json:"periodEnd"`
	CreatedAt       *time.Time `json:"createdAt"`
}

// RecognitionEntry is one period slice of a schedule. AmountMinor is in minor
// units.
type RecognitionEntry struct {
	ID            string     `json:"id"`
	Seq           int        `json:"seq"`
	PeriodStart   string     `json:"periodStart"`
	PeriodEnd     string     `json:"periodEnd"`
	AmountMinor   int64      `json:"amountMinor"`
	Status        string     `json:"status"`
	LedgerEntryID string     `json:"ledgerEntryId"`
	RecognizedAt  *time.Time `json:"recognizedAt"`
}

// RecognitionSchedule is a schedule with its per-period slices.
type RecognitionSchedule struct {
	Schedule        RecognitionScheduleSummary `json:"schedule"`
	DeferralEntryID string                     `json:"deferralEntryId"`
	Entries         []RecognitionEntry         `json:"entries"`
}

// CreateSchedule defers revenue over the given periods.
func (s *RevRecService) CreateSchedule(ctx context.Context, in CreateScheduleInput) (*RecognitionSchedule, error) {
	if err := validation.Required("sourceType", in.SourceType); err != nil {
		return nil, err
	}
	if err := validation.Required("currency", in.Currency); err != nil {
		return nil, err
	}
	var out RecognitionSchedule
	err := s.t.Post(ctx, "/v1/revrec/schedules", in, &out)
	return &out, err
}

// List returns the merchant's recognition schedules.
func (s *RevRecService) List(ctx context.Context) ([]RecognitionScheduleSummary, error) {
	var out []RecognitionScheduleSummary
	err := s.t.Get(ctx, "/v1/revrec/schedules", transport.RequestOptions{}, &out)
	return out, err
}

// Get returns a schedule with its slices.
func (s *RevRecService) Get(ctx context.Context, scheduleID string) (*RecognitionSchedule, error) {
	if err := validation.Required("scheduleId", scheduleID); err != nil {
		return nil, err
	}
	var out RecognitionSchedule
	err := s.t.Get(ctx, "/v1/revrec/schedules/"+url.PathEscape(scheduleID), transport.RequestOptions{}, &out)
	return &out, err
}

// Recognize recognises all slices due on or before asOf (ISO date; empty =
// today) and returns the updated schedule.
func (s *RevRecService) Recognize(ctx context.Context, scheduleID, asOf string) (*RecognitionSchedule, error) {
	if err := validation.Required("scheduleId", scheduleID); err != nil {
		return nil, err
	}
	q := url.Values{}
	if asOf != "" {
		q.Set("asOf", asOf)
	}
	var out RecognitionSchedule
	err := s.t.Do(ctx, "POST", "/v1/revrec/schedules/"+url.PathEscape(scheduleID)+"/recognize", transport.RequestOptions{Query: q}, &out)
	return &out, err
}
