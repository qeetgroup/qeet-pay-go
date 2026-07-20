package qeetpay

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// AMLService runs anti-money-laundering controls: sanctions/PEP screening,
// mule-account scoring, transaction monitoring, case management, and STR/FIU
// reporting (PRD Module 16).
type AMLService struct{ t *transport.Transport }

// AMLPartyType is the kind of party being screened.
type AMLPartyType string

const (
	AMLPartyIndividual  AMLPartyType = "INDIVIDUAL"
	AMLPartyBusiness    AMLPartyType = "BUSINESS"
	AMLPartyBeneficiary AMLPartyType = "BENEFICIARY"
)

// AMLDisposition is the closing disposition of a case.
type AMLDisposition string

const (
	AMLDispositionCleared       AMLDisposition = "CLEARED"
	AMLDispositionFalsePositive AMLDisposition = "FALSE_POSITIVE"
	AMLDispositionSTRFiled      AMLDisposition = "STR_FILED"
)

// CreateSTRInput is the body of AML.CreateSTR. Subject and Grounds are required;
// FileImmediately files with the FIU on create.
type CreateSTRInput struct {
	CaseID          string `json:"caseId,omitempty"`
	Subject         string `json:"subject"`
	Grounds         string `json:"grounds"`
	FileImmediately bool   `json:"fileImmediately,omitempty"`
}

// SuspiciousTransactionReport is an STR filed (or draft) with the FIU.
type SuspiciousTransactionReport struct {
	ID             string     `json:"id"`
	CaseID         string     `json:"caseId"`
	Subject        string     `json:"subject"`
	Grounds        string     `json:"grounds"`
	Status         string     `json:"status"`
	FIUReferenceID string     `json:"fiuReferenceId"`
	CreatedAt      *time.Time `json:"createdAt"`
	FiledAt        *time.Time `json:"filedAt"`
}

// ScreenInput is the body of AML.Screen.
type ScreenInput struct {
	PartyType  AMLPartyType `json:"partyType"`
	PartyName  string       `json:"partyName"`
	Identifier string       `json:"identifier,omitempty"`
}

// Screening is the result of a sanctions/PEP screen.
type Screening struct {
	ID         string     `json:"id"`
	PartyType  string     `json:"partyType"`
	PartyName  string     `json:"partyName"`
	Identifier string     `json:"identifier"`
	Result     string     `json:"result"`
	MatchCount int        `json:"matchCount"`
	RiskScore  int        `json:"riskScore"`
	ScreenedAt *time.Time `json:"screenedAt"`
}

// MuleScanInput is the body of AML.MuleScan. All *Minor amounts are in minor
// units.
type MuleScanInput struct {
	BeneficiaryRef         string `json:"beneficiaryRef"`
	InboundMinor           int64  `json:"inboundMinor,omitempty"`
	OutboundMinor          int64  `json:"outboundMinor,omitempty"`
	InboundCount           int    `json:"inboundCount,omitempty"`
	OutboundCount          int    `json:"outboundCount,omitempty"`
	MedianHoldSeconds      int64  `json:"medianHoldSeconds,omitempty"`
	DistinctCounterparties int    `json:"distinctCounterparties,omitempty"`
}

// MuleScanResult is the explainable output of a mule-account scan.
type MuleScanResult struct {
	BeneficiaryRef string   `json:"beneficiaryRef"`
	RiskScore      int      `json:"riskScore"`
	Severity       string   `json:"severity"`
	Flagged        bool     `json:"flagged"`
	Reasons        []string `json:"reasons"`
}

// MonitorInput is the body of AML.Monitor. All *Minor amounts are in minor
// units.
type MonitorInput struct {
	TransactionRef string `json:"transactionRef"`
	AmountMinor    int64  `json:"amountMinor"`
	Currency       string `json:"currency"`
	MCC            int    `json:"mcc,omitempty"`
	CountryCode    string `json:"countryCode,omitempty"`
	TxnCount24h    int    `json:"txnCount24h,omitempty"`
	Amount24hMinor int64  `json:"amount24hMinor,omitempty"`
	BeneficiaryRef string `json:"beneficiaryRef,omitempty"`
}

// AMLAlert is a monitoring alert raised against a transaction or subject.
type AMLAlert struct {
	ID             string     `json:"id"`
	SubjectRef     string     `json:"subjectRef"`
	TransactionRef string     `json:"transactionRef"`
	RuleCode       string     `json:"ruleCode"`
	Category       string     `json:"category"`
	RiskScore      int        `json:"riskScore"`
	Severity       string     `json:"severity"`
	Status         string     `json:"status"`
	CaseID         string     `json:"caseId"`
	CreatedAt      *time.Time `json:"createdAt"`
}

// MonitorResult is the set of alerts raised by a monitoring evaluation.
type MonitorResult struct {
	AlertCount int        `json:"alertCount"`
	Alerts     []AMLAlert `json:"alerts"`
}

// CreateAMLCaseInput is the body of AML.CreateCase.
type CreateAMLCaseInput struct {
	Subject     string   `json:"subject"`
	Description string   `json:"description,omitempty"`
	AlertIDs    []string `json:"alertIds,omitempty"`
}

// AMLCase is an investigation case.
type AMLCase struct {
	ID          string     `json:"id"`
	Subject     string     `json:"subject"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	Disposition string     `json:"disposition"`
	RiskScore   int        `json:"riskScore"`
	AlertCount  int        `json:"alertCount"`
	OpenedAt    *time.Time `json:"openedAt"`
	ClosedAt    *time.Time `json:"closedAt"`
}

// ListSTRs returns the merchant's STRs.
func (s *AMLService) ListSTRs(ctx context.Context) ([]SuspiciousTransactionReport, error) {
	var out []SuspiciousTransactionReport
	err := s.t.Get(ctx, "/v1/aml/str-reports", transport.RequestOptions{}, &out)
	return out, err
}

// CreateSTR drafts (or files) a suspicious-transaction report.
func (s *AMLService) CreateSTR(ctx context.Context, in CreateSTRInput) (*SuspiciousTransactionReport, error) {
	if err := validation.Required("subject", in.Subject); err != nil {
		return nil, err
	}
	if err := validation.Required("grounds", in.Grounds); err != nil {
		return nil, err
	}
	var out SuspiciousTransactionReport
	err := s.t.Post(ctx, "/v1/aml/str-reports", in, &out)
	return &out, err
}

// Screen runs a sanctions/PEP screen on a party.
func (s *AMLService) Screen(ctx context.Context, in ScreenInput) (*Screening, error) {
	if err := validation.Required("partyType", string(in.PartyType)); err != nil {
		return nil, err
	}
	if err := validation.Required("partyName", in.PartyName); err != nil {
		return nil, err
	}
	var out Screening
	err := s.t.Post(ctx, "/v1/aml/screen", in, &out)
	return &out, err
}

// MuleScan scores a beneficiary's mule-account risk.
func (s *AMLService) MuleScan(ctx context.Context, in MuleScanInput) (*MuleScanResult, error) {
	if err := validation.Required("beneficiaryRef", in.BeneficiaryRef); err != nil {
		return nil, err
	}
	var out MuleScanResult
	err := s.t.Post(ctx, "/v1/aml/mule-scan", in, &out)
	return &out, err
}

// Monitor evaluates a transaction against the monitoring rules, returning any
// alerts raised.
func (s *AMLService) Monitor(ctx context.Context, in MonitorInput) (*MonitorResult, error) {
	if err := validation.Required("transactionRef", in.TransactionRef); err != nil {
		return nil, err
	}
	if err := validation.Required("currency", in.Currency); err != nil {
		return nil, err
	}
	var out MonitorResult
	err := s.t.Post(ctx, "/v1/aml/monitor", in, &out)
	return &out, err
}

// Alerts returns the merchant's monitoring alerts, optionally filtered by status
// ("OPEN", "DISMISSED", "ESCALATED"; empty = all).
func (s *AMLService) Alerts(ctx context.Context, status string) ([]AMLAlert, error) {
	q := url.Values{}
	if status != "" {
		q.Set("status", status)
	}
	var out []AMLAlert
	err := s.t.Get(ctx, "/v1/aml/alerts", transport.RequestOptions{Query: q}, &out)
	return out, err
}

// ListCases returns the merchant's investigation cases.
func (s *AMLService) ListCases(ctx context.Context) ([]AMLCase, error) {
	var out []AMLCase
	err := s.t.Get(ctx, "/v1/aml/cases", transport.RequestOptions{}, &out)
	return out, err
}

// CreateCase opens an investigation case, optionally linking alerts.
func (s *AMLService) CreateCase(ctx context.Context, in CreateAMLCaseInput) (*AMLCase, error) {
	if err := validation.Required("subject", in.Subject); err != nil {
		return nil, err
	}
	var out AMLCase
	err := s.t.Post(ctx, "/v1/aml/cases", in, &out)
	return &out, err
}

// CloseCase closes a case with a disposition.
func (s *AMLService) CloseCase(ctx context.Context, caseID string, disposition AMLDisposition) (*AMLCase, error) {
	if err := validation.Required("caseId", caseID); err != nil {
		return nil, err
	}
	if err := validation.Required("disposition", string(disposition)); err != nil {
		return nil, err
	}
	var out AMLCase
	err := s.t.Post(ctx, "/v1/aml/cases/"+url.PathEscape(caseID)+"/close", map[string]string{"disposition": string(disposition)}, &out)
	return &out, err
}
