package qeetpay

import (
	"context"
	"net/url"
	"strconv"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
)

// AnalyticsService reads aggregate metrics: TPV, MRR/ARR, success rate, and a
// cash-flow forecast.
type AnalyticsService struct{ t *transport.Transport }

// TPVBucket is one period's total-payment-volume bucket. TotalMinor is in minor
// units.
type TPVBucket struct {
	Period     time.Time `json:"period"`
	TotalMinor int64     `json:"totalMinor"`
	TxCount    int64     `json:"txCount"`
}

// MRRWaterfallRow is one period of the MRR waterfall. All values are in minor
// units.
type MRRWaterfallRow struct {
	Period       time.Time `json:"period"`
	NewMRR       int64     `json:"newMrr"`
	Expansion    int64     `json:"expansion"`
	Contraction  int64     `json:"contraction"`
	Churn        int64     `json:"churn"`
	Reactivation int64     `json:"reactivation"`
	NetChange    int64     `json:"netChange"`
}

// ARR is the current MRR/ARR snapshot, both in minor units.
type ARR struct {
	MRRMinor int64 `json:"mrrMinor"`
	ARRMinor int64 `json:"arrMinor"`
}

// SuccessRate is the payment success rate over a window.
type SuccessRate struct {
	Captured    int64   `json:"captured"`
	Failed      int64   `json:"failed"`
	RatePercent float64 `json:"ratePercent"`
}

// ForecastPoint is one day of a cash-flow projection. ProjectedBalanceMinor is
// in minor units.
type ForecastPoint struct {
	Day                   int    `json:"day"`
	Date                  string `json:"date"`
	ProjectedBalanceMinor int64  `json:"projectedBalanceMinor"`
}

// CashFlowForecast is a settlement-balance projection plus a working-capital
// recommendation. All *Minor amounts are in minor units.
type CashFlowForecast struct {
	StartingBalanceMinor     int64           `json:"startingBalanceMinor"`
	AvgDailyNetMinor         int64           `json:"avgDailyNetMinor"`
	HorizonDays              int             `json:"horizonDays"`
	ProjectedEndBalanceMinor int64           `json:"projectedEndBalanceMinor"`
	Recommendation           string          `json:"recommendation"`
	Points                   []ForecastPoint `json:"points"`
}

// TPV returns total-payment-volume buckets over a window. granularity is one of
// "DAY", "WEEK", "MONTH" (default DAY when empty).
func (s *AnalyticsService) TPV(ctx context.Context, from, to time.Time, granularity string) ([]TPVBucket, error) {
	q := url.Values{}
	q.Set("from", from.Format(time.RFC3339))
	q.Set("to", to.Format(time.RFC3339))
	if granularity != "" {
		q.Set("granularity", granularity)
	}
	var out []TPVBucket
	err := s.t.Get(ctx, "/v1/analytics/tpv", transport.RequestOptions{Query: q}, &out)
	return out, err
}

// MRR returns the MRR waterfall over a window.
func (s *AnalyticsService) MRR(ctx context.Context, from, to time.Time) ([]MRRWaterfallRow, error) {
	q := url.Values{}
	q.Set("from", from.Format(time.RFC3339))
	q.Set("to", to.Format(time.RFC3339))
	var out []MRRWaterfallRow
	err := s.t.Get(ctx, "/v1/analytics/mrr", transport.RequestOptions{Query: q}, &out)
	return out, err
}

// ARR returns the current MRR/ARR snapshot.
func (s *AnalyticsService) ARR(ctx context.Context) (*ARR, error) {
	var out ARR
	err := s.t.Get(ctx, "/v1/analytics/arr", transport.RequestOptions{}, &out)
	return &out, err
}

// SuccessRate returns the payment success rate over a window, optionally
// filtered by method (empty = all methods).
func (s *AnalyticsService) SuccessRate(ctx context.Context, from, to time.Time, method string) (*SuccessRate, error) {
	q := url.Values{}
	q.Set("from", from.Format(time.RFC3339))
	q.Set("to", to.Format(time.RFC3339))
	if method != "" {
		q.Set("method", method)
	}
	var out SuccessRate
	err := s.t.Get(ctx, "/v1/analytics/success-rate", transport.RequestOptions{Query: q}, &out)
	return &out, err
}

// CashFlowForecast returns a settlement-balance projection. horizonDays and
// windowDays default to 30 on the backend when non-positive.
func (s *AnalyticsService) CashFlowForecast(ctx context.Context, horizonDays, windowDays int) (*CashFlowForecast, error) {
	q := url.Values{}
	if horizonDays > 0 {
		q.Set("horizonDays", strconv.Itoa(horizonDays))
	}
	if windowDays > 0 {
		q.Set("windowDays", strconv.Itoa(windowDays))
	}
	var out CashFlowForecast
	err := s.t.Get(ctx, "/v1/analytics/cash-flow-forecast", transport.RequestOptions{Query: q}, &out)
	return &out, err
}

// ── Compliance health ───────────────────────────────────────────────────────

// ReconHealth is the reconciliation section of the compliance-health snapshot.
// NodalBalanceMinor is in minor units.
type ReconHealth struct {
	TotalSettlements  int        `json:"totalSettlements"`
	ReconciledCount   int        `json:"reconciledCount"`
	DiscrepancyCount  int        `json:"discrepancyCount"`
	PendingCount      int        `json:"pendingCount"`
	NodalBalanceMinor int64      `json:"nodalBalanceMinor"`
	NodalHealthy      bool       `json:"nodalHealthy"`
	Status            string     `json:"status"`
	AsOf              *time.Time `json:"asOf"`
}

// FilingSummary is the GST-return-filing section of the compliance-health
// snapshot. TotalTaxFiledMinor is in minor units.
type FilingSummary struct {
	TotalReturns       int        `json:"totalReturns"`
	FiledCount         int        `json:"filedCount"`
	PreparedCount      int        `json:"preparedCount"`
	DraftCount         int        `json:"draftCount"`
	ErrorCount         int        `json:"errorCount"`
	TotalTaxFiledMinor int64      `json:"totalTaxFiledMinor"`
	LatestFiledPeriod  string     `json:"latestFiledPeriod"`
	Status             string     `json:"status"`
	AsOf               *time.Time `json:"asOf"`
}

// FraudPosture is the fraud-scoring section of the compliance-health snapshot.
type FraudPosture struct {
	ScoringEnabled bool       `json:"scoringEnabled"`
	Mode           string     `json:"mode"`
	Description    string     `json:"description"`
	AsOf           *time.Time `json:"asOf"`
}

// KYBOnboarding is the merchant-onboarding section of the compliance-health
// snapshot.
type KYBOnboarding struct {
	OverallStatus      string     `json:"overallStatus"`
	PANStatus          string     `json:"panStatus"`
	GSTINStatus        string     `json:"gstinStatus"`
	BankStatus         string     `json:"bankStatus"`
	OnboardingComplete bool       `json:"onboardingComplete"`
	VerifiedAt         *time.Time `json:"verifiedAt"`
	AsOf               *time.Time `json:"asOf"`
}

// FinancialKPIs is the financial-metrics section of the compliance-health
// snapshot. All *Minor amounts are in minor units.
type FinancialKPIs struct {
	CurrentMRRMinor            int64      `json:"currentMrrMinor"`
	CurrentARRMinor            int64      `json:"currentArrMinor"`
	TrailingTPVMinor           int64      `json:"trailingTpvMinor"`
	TrailingSuccessRatePercent float64    `json:"trailingSuccessRatePercent"`
	WindowDays                 int        `json:"windowDays"`
	AsOf                       *time.Time `json:"asOf"`
}

// ComplianceHealth is a consolidated compliance-health snapshot across
// reconciliation, GST filing, fraud posture, KYB onboarding, and financial KPIs.
type ComplianceHealth struct {
	MerchantID     string         `json:"merchantId"`
	GeneratedAt    *time.Time     `json:"generatedAt"`
	OverallStatus  string         `json:"overallStatus"`
	Reconciliation *ReconHealth   `json:"reconciliation"`
	Filing         *FilingSummary `json:"filing"`
	Fraud          *FraudPosture  `json:"fraud"`
	KYB            *KYBOnboarding `json:"kyb"`
	KPIs           *FinancialKPIs `json:"kpis"`
}

// ComplianceHealth returns the consolidated compliance-health snapshot.
// windowDays defaults to 30 on the backend when non-positive.
func (s *AnalyticsService) ComplianceHealth(ctx context.Context, windowDays int) (*ComplianceHealth, error) {
	q := url.Values{}
	if windowDays > 0 {
		q.Set("windowDays", strconv.Itoa(windowDays))
	}
	var out ComplianceHealth
	err := s.t.Get(ctx, "/v1/analytics/compliance-health", transport.RequestOptions{Query: q}, &out)
	return &out, err
}
