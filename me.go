package qeetpay

import (
	"context"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
)

// MeService surfaces the resolved request identity and the service health
// probes.
type MeService struct{ t *transport.Transport }

// Identity is the resolved request identity: the merchant (tenant) plus, under a
// Qeet ID JWT, the subject and roles. Subject/Roles are empty under an API key.
type Identity struct {
	MerchantID    string   `json:"merchantId"`
	Subject       string   `json:"subject"`
	Roles         []string `json:"roles"`
	Authenticated bool     `json:"authenticated"`
}

// Get returns the resolved identity for the current credentials (GET /v1/me).
func (s *MeService) Get(ctx context.Context) (*Identity, error) {
	var out Identity
	err := s.t.Get(ctx, "/v1/me", transport.RequestOptions{}, &out)
	return &out, err
}

// Health probes liveness (GET /healthz), returning the reported status string
// (e.g. "ok"). Unauthenticated.
func (s *MeService) Health(ctx context.Context) (string, error) {
	var out struct {
		Status string `json:"status"`
	}
	err := s.t.Get(ctx, "/healthz", transport.RequestOptions{}, &out)
	return out.Status, err
}

// Ready probes readiness (GET /readyz), returning the reported status string
// (e.g. "ready"). Unauthenticated.
func (s *MeService) Ready(ctx context.Context) (string, error) {
	var out struct {
		Status string `json:"status"`
	}
	err := s.t.Get(ctx, "/readyz", transport.RequestOptions{}, &out)
	return out.Status, err
}
