package qeetpay

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// AccountingService syncs the ledger to external accounting systems (Tally /
// Zoho / SAP / webhook): per-target connections plus point-in-time export runs
// (PRD Module 18).
type AccountingService struct{ t *transport.Transport }

// ConnectionInput is the body of Accounting.UpsertConnection. Target is the
// external system ("tally" / "zoho" / "sap" / "webhook").
type ConnectionInput struct {
	Target             string `json:"target"`
	Enabled            bool   `json:"enabled,omitempty"`
	WebhookURL         string `json:"webhookUrl,omitempty"`
	ZohoOrganizationID string `json:"zohoOrganizationId,omitempty"`
}

// AccountingConnection is a configured per-target accounting connection.
type AccountingConnection struct {
	Target             string     `json:"target"`
	ID                 string     `json:"id"`
	Enabled            bool       `json:"enabled"`
	WebhookURL         string     `json:"webhookUrl"`
	ZohoOrganizationID string     `json:"zohoOrganizationId"`
	UpdatedAt          *time.Time `json:"updatedAt"`
}

// CreateExportInput is the body of Accounting.CreateExport. PeriodStart/PeriodEnd
// bound the ledger window exported to the target.
type CreateExportInput struct {
	Target      string     `json:"target"`
	PeriodStart *time.Time `json:"periodStart"`
	PeriodEnd   *time.Time `json:"periodEnd"`
}

// AccountingExport is one export run to an external accounting system.
type AccountingExport struct {
	ID          string     `json:"id"`
	Target      string     `json:"target"`
	PeriodStart *time.Time `json:"periodStart"`
	PeriodEnd   *time.Time `json:"periodEnd"`
	Status      string     `json:"status"`
	RecordCount int        `json:"recordCount"`
	ExternalRef string     `json:"externalRef"`
	Detail      string     `json:"detail"`
	CreatedAt   *time.Time `json:"createdAt"`
	CompletedAt *time.Time `json:"completedAt"`
}

// ListConnections returns the merchant's accounting connections.
func (s *AccountingService) ListConnections(ctx context.Context) ([]AccountingConnection, error) {
	var out []AccountingConnection
	err := s.t.Get(ctx, "/v1/accounting/connections", transport.RequestOptions{}, &out)
	return out, err
}

// UpsertConnection creates or updates a per-target accounting connection.
func (s *AccountingService) UpsertConnection(ctx context.Context, in ConnectionInput) (*AccountingConnection, error) {
	if err := validation.Required("target", in.Target); err != nil {
		return nil, err
	}
	var out AccountingConnection
	err := s.t.Put(ctx, "/v1/accounting/connections", in, &out)
	return &out, err
}

// ListExports returns the merchant's export runs.
func (s *AccountingService) ListExports(ctx context.Context) ([]AccountingExport, error) {
	var out []AccountingExport
	err := s.t.Get(ctx, "/v1/accounting/exports", transport.RequestOptions{}, &out)
	return out, err
}

// CreateExport starts an export run for a ledger window to a target.
func (s *AccountingService) CreateExport(ctx context.Context, in CreateExportInput) (*AccountingExport, error) {
	if err := validation.Required("target", in.Target); err != nil {
		return nil, err
	}
	var out AccountingExport
	err := s.t.Post(ctx, "/v1/accounting/exports", in, &out)
	return &out, err
}

// GetExport returns one export run.
func (s *AccountingService) GetExport(ctx context.Context, exportID string) (*AccountingExport, error) {
	if err := validation.Required("exportId", exportID); err != nil {
		return nil, err
	}
	var out AccountingExport
	err := s.t.Get(ctx, "/v1/accounting/exports/"+url.PathEscape(exportID), transport.RequestOptions{}, &out)
	return &out, err
}
