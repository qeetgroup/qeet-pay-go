package qeetpay

import (
	"context"
	"net/url"
	"strconv"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// BNPLService opens buy-now-pay-later agreements and records their installment
// repayments (PRD Module 10).
type BNPLService struct{ t *transport.Transport }

// CreateAgreementInput is the body of BNPL.CreateAgreement. OrderAmountMinor is
// in minor units; InterestBps is basis points; FirstDueDate is an ISO date.
type CreateAgreementInput struct {
	CustomerRef      string `json:"customerRef"`
	OrderRef         string `json:"orderRef"`
	OrderAmountMinor int64  `json:"orderAmountMinor"`
	Currency         string `json:"currency"`
	Installments     int    `json:"installments"`
	InterestBps      int    `json:"interestBps"`
	FirstDueDate     string `json:"firstDueDate"`
}

// BNPLInstallment is one scheduled installment. AmountMinor is in minor units;
// DueDate is an ISO date.
type BNPLInstallment struct {
	Seq         int        `json:"seq"`
	DueDate     string     `json:"dueDate"`
	AmountMinor int64      `json:"amountMinor"`
	Status      string     `json:"status"`
	PaidAt      *time.Time `json:"paidAt"`
}

// BNPLAgreementSummary is an agreement header. *Minor amounts are in minor
// units.
type BNPLAgreementSummary struct {
	ID                string     `json:"id"`
	CustomerRef       string     `json:"customerRef"`
	OrderRef          string     `json:"orderRef"`
	Currency          string     `json:"currency"`
	OrderAmountMinor  int64      `json:"orderAmountMinor"`
	InterestBps       int        `json:"interestBps"`
	TotalPayableMinor int64      `json:"totalPayableMinor"`
	InstallmentsCount int        `json:"installmentsCount"`
	PaidInstallments  int        `json:"paidInstallments"`
	Status            string     `json:"status"`
	CreatedAt         *time.Time `json:"createdAt"`
	SettledAt         *time.Time `json:"settledAt"`
}

// BNPLAgreement is an agreement with its installment schedule.
type BNPLAgreement struct {
	Agreement    BNPLAgreementSummary `json:"agreement"`
	Installments []BNPLInstallment    `json:"installments"`
}

// CreateAgreement funds the merchant upfront and schedules the customer's
// installments (HTTP 201).
func (s *BNPLService) CreateAgreement(ctx context.Context, in CreateAgreementInput) (*BNPLAgreement, error) {
	if err := validation.Required("customerRef", in.CustomerRef); err != nil {
		return nil, err
	}
	if err := validation.Required("orderRef", in.OrderRef); err != nil {
		return nil, err
	}
	if err := validation.Required("firstDueDate", in.FirstDueDate); err != nil {
		return nil, err
	}
	var out BNPLAgreement
	err := s.t.Post(ctx, "/v1/bnpl/agreements", in, &out)
	return &out, err
}

// ListAgreements returns the merchant's BNPL agreements.
func (s *BNPLService) ListAgreements(ctx context.Context) ([]BNPLAgreementSummary, error) {
	var out []BNPLAgreementSummary
	err := s.t.Get(ctx, "/v1/bnpl/agreements", transport.RequestOptions{}, &out)
	return out, err
}

// GetAgreement returns an agreement with its schedule.
func (s *BNPLService) GetAgreement(ctx context.Context, agreementID string) (*BNPLAgreement, error) {
	if err := validation.Required("agreementId", agreementID); err != nil {
		return nil, err
	}
	var out BNPLAgreement
	err := s.t.Get(ctx, "/v1/bnpl/agreements/"+url.PathEscape(agreementID), transport.RequestOptions{}, &out)
	return &out, err
}

// PayInstallment records the seq-th installment repayment and returns the
// updated agreement.
func (s *BNPLService) PayInstallment(ctx context.Context, agreementID string, seq int) (*BNPLAgreement, error) {
	if err := validation.Required("agreementId", agreementID); err != nil {
		return nil, err
	}
	var out BNPLAgreement
	err := s.t.Post(ctx, "/v1/bnpl/agreements/"+url.PathEscape(agreementID)+"/installments/"+strconv.Itoa(seq)+"/pay", nil, &out)
	return &out, err
}
