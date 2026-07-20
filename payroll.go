package qeetpay

import (
	"context"
	"net/http"
	"net/url"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// PayrollService runs salary batches: statutory deductions (PF/ESI/PT/TDS) are
// computed per employee and net pay is disbursed through a maker-checker payout
// batch (PRD Module 15). All *Minor amounts are in minor units.
type PayrollService struct{ t *transport.Transport }

// PayrollLineInput is one employee line of a payroll batch. Rail/Destination
// route the net-pay disbursement; the statutory *Minor amounts are deducted from
// GrossMinor. All *Minor amounts are in minor units.
type PayrollLineInput struct {
	EmployeeRef   string     `json:"employeeRef"`
	EmployeeName  string     `json:"employeeName,omitempty"`
	Rail          PayoutRail `json:"rail"`
	Destination   string     `json:"destination"`
	AccountNumber string     `json:"accountNumber,omitempty"`
	IFSC          string     `json:"ifsc,omitempty"`
	GrossMinor    int64      `json:"grossMinor,omitempty"`
	PFMinor       int64      `json:"pfMinor,omitempty"`
	ESIMinor      int64      `json:"esiMinor,omitempty"`
	PTMinor       int64      `json:"ptMinor,omitempty"`
	TDSMinor      int64      `json:"tdsMinor,omitempty"`
}

// CreatePayrollBatchInput is the body of Payroll.Create. The batch is staged
// PENDING_APPROVAL until approved.
type CreatePayrollBatchInput struct {
	Currency    string             `json:"currency"`
	Period      string             `json:"period,omitempty"`
	Description string             `json:"description,omitempty"`
	Lines       []PayrollLineInput `json:"lines"`
}

// PayrollLine is one computed employee line of a payroll batch. All *Minor
// amounts are in minor units.
type PayrollLine struct {
	ID             string `json:"id"`
	EmployeeRef    string `json:"employeeRef"`
	EmployeeName   string `json:"employeeName"`
	Rail           string `json:"rail"`
	Destination    string `json:"destination"`
	Verified       bool   `json:"verified"`
	GrossMinor     int64  `json:"grossMinor"`
	PFMinor        int64  `json:"pfMinor"`
	ESIMinor       int64  `json:"esiMinor"`
	PTMinor        int64  `json:"ptMinor"`
	TDSMinor       int64  `json:"tdsMinor"`
	StatutoryMinor int64  `json:"statutoryMinor"`
	NetPayMinor    int64  `json:"netPayMinor"`
	Status         string `json:"status"`
	PayoutID       string `json:"payoutId"`
	LedgerEntryID  string `json:"ledgerEntryId"`
	FailureReason  string `json:"failureReason"`
}

// PayrollBatch is a payroll batch with its computed lines. All *Minor amounts
// are in minor units.
type PayrollBatch struct {
	ID                  string        `json:"id"`
	Currency            string        `json:"currency"`
	Period              string        `json:"period"`
	Status              string        `json:"status"`
	LineCount           int           `json:"lineCount"`
	TotalGrossMinor     int64         `json:"totalGrossMinor"`
	TotalStatutoryMinor int64         `json:"totalStatutoryMinor"`
	TotalNetMinor       int64         `json:"totalNetMinor"`
	PaidCount           int           `json:"paidCount"`
	FailedCount         int           `json:"failedCount"`
	PayoutBatchID       string        `json:"payoutBatchId"`
	Description         string        `json:"description"`
	Lines               []PayrollLine `json:"lines"`
}

// PayrollBatchSummary is a payroll-batch header (list view). All *Minor amounts
// are in minor units.
type PayrollBatchSummary struct {
	ID              string `json:"id"`
	Currency        string `json:"currency"`
	Period          string `json:"period"`
	Status          string `json:"status"`
	LineCount       int    `json:"lineCount"`
	TotalGrossMinor int64  `json:"totalGrossMinor"`
	TotalNetMinor   int64  `json:"totalNetMinor"`
	PaidCount       int    `json:"paidCount"`
	FailedCount     int    `json:"failedCount"`
	Description     string `json:"description"`
}

// SalarySlip is a per-employee salary slip for one line of a batch. All *Minor
// amounts are in minor units.
type SalarySlip struct {
	LineID         string `json:"lineId"`
	BatchID        string `json:"batchId"`
	EmployeeRef    string `json:"employeeRef"`
	EmployeeName   string `json:"employeeName"`
	Period         string `json:"period"`
	Currency       string `json:"currency"`
	GrossMinor     int64  `json:"grossMinor"`
	PFMinor        int64  `json:"pfMinor"`
	ESIMinor       int64  `json:"esiMinor"`
	PTMinor        int64  `json:"ptMinor"`
	TDSMinor       int64  `json:"tdsMinor"`
	StatutoryMinor int64  `json:"statutoryMinor"`
	NetPayMinor    int64  `json:"netPayMinor"`
	Status         string `json:"status"`
	PayoutRef      string `json:"payoutRef"`
	LedgerEntryID  string `json:"ledgerEntryId"`
}

// List returns the merchant's payroll batches.
func (s *PayrollService) List(ctx context.Context) ([]PayrollBatchSummary, error) {
	var out []PayrollBatchSummary
	err := s.t.Get(ctx, "/v1/payroll/batches", transport.RequestOptions{}, &out)
	return out, err
}

// Create stages a payroll batch for approval, computing statutory deductions.
func (s *PayrollService) Create(ctx context.Context, in CreatePayrollBatchInput) (*PayrollBatch, error) {
	if err := validation.Required("currency", in.Currency); err != nil {
		return nil, err
	}
	var out PayrollBatch
	err := s.t.Post(ctx, "/v1/payroll/batches", in, &out)
	return &out, err
}

// Get returns a payroll batch with its lines.
func (s *PayrollService) Get(ctx context.Context, batchID string) (*PayrollBatch, error) {
	if err := validation.Required("batchId", batchID); err != nil {
		return nil, err
	}
	var out PayrollBatch
	err := s.t.Get(ctx, "/v1/payroll/batches/"+url.PathEscape(batchID), transport.RequestOptions{}, &out)
	return &out, err
}

// Approve is the maker-checker step: it disburses the batch's net pay via a
// payout batch. Idempotent via an Idempotency-Key (auto-set; override with
// WithIdempotencyKey).
func (s *PayrollService) Approve(ctx context.Context, batchID string, opts ...RequestOption) (*PayrollBatch, error) {
	if err := validation.Required("batchId", batchID); err != nil {
		return nil, err
	}
	var out PayrollBatch
	err := s.t.Do(ctx, http.MethodPost, "/v1/payroll/batches/"+url.PathEscape(batchID)+"/approve", idempotentOptions(nil, opts), &out)
	return &out, err
}

// Reject closes a pending payroll batch without disbursing.
func (s *PayrollService) Reject(ctx context.Context, batchID string) (*PayrollBatch, error) {
	if err := validation.Required("batchId", batchID); err != nil {
		return nil, err
	}
	var out PayrollBatch
	err := s.t.Post(ctx, "/v1/payroll/batches/"+url.PathEscape(batchID)+"/reject", nil, &out)
	return &out, err
}

// Lines returns the computed lines of a payroll batch.
func (s *PayrollService) Lines(ctx context.Context, batchID string) ([]PayrollLine, error) {
	if err := validation.Required("batchId", batchID); err != nil {
		return nil, err
	}
	var out []PayrollLine
	err := s.t.Get(ctx, "/v1/payroll/batches/"+url.PathEscape(batchID)+"/lines", transport.RequestOptions{}, &out)
	return out, err
}

// Slip returns the salary slip for one line of a batch.
func (s *PayrollService) Slip(ctx context.Context, batchID, lineID string) (*SalarySlip, error) {
	if err := validation.Required("batchId", batchID); err != nil {
		return nil, err
	}
	if err := validation.Required("lineId", lineID); err != nil {
		return nil, err
	}
	var out SalarySlip
	err := s.t.Get(ctx, "/v1/payroll/batches/"+url.PathEscape(batchID)+"/lines/"+url.PathEscape(lineID)+"/slip", transport.RequestOptions{}, &out)
	return &out, err
}
