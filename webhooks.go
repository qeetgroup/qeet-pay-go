package qeetpay

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// WebhooksService registers outbound webhook endpoints and reads their delivery
// history (TAD Module 05).
type WebhooksService struct{ t *transport.Transport }

// RegisterWebhookInput is the body of Webhooks.RegisterEndpoint. Events is a
// comma-separated event filter (empty = all); SigningSecret keys the delivery
// HMAC.
type RegisterWebhookInput struct {
	URL           string `json:"url"`
	Events        string `json:"events,omitempty"`
	SigningSecret string `json:"signingSecret"`
}

// WebhookEndpoint is a registered outbound webhook endpoint.
type WebhookEndpoint struct {
	ID     string `json:"id"`
	URL    string `json:"url"`
	Events string `json:"events"`
	Status string `json:"status"`
}

// WebhookDelivery is one delivery attempt record.
type WebhookDelivery struct {
	ID               string     `json:"id"`
	EventType        string     `json:"eventType"`
	Status           string     `json:"status"`
	AttemptCount     int        `json:"attemptCount"`
	LastResponseCode *int       `json:"lastResponseCode"`
	LastError        string     `json:"lastError"`
	DeliveredAt      *time.Time `json:"deliveredAt"`
}

// RegisterEndpoint registers an outbound webhook endpoint (HTTP 201).
func (s *WebhooksService) RegisterEndpoint(ctx context.Context, in RegisterWebhookInput) (*WebhookEndpoint, error) {
	if err := validation.Required("url", in.URL); err != nil {
		return nil, err
	}
	if err := validation.Required("signingSecret", in.SigningSecret); err != nil {
		return nil, err
	}
	var out WebhookEndpoint
	err := s.t.Post(ctx, "/v1/webhooks/endpoints", in, &out)
	return &out, err
}

// ListEndpoints returns the merchant's webhook endpoints.
func (s *WebhooksService) ListEndpoints(ctx context.Context) ([]WebhookEndpoint, error) {
	var out []WebhookEndpoint
	err := s.t.Get(ctx, "/v1/webhooks/endpoints", transport.RequestOptions{}, &out)
	return out, err
}

// DisableEndpoint disables (deletes) a webhook endpoint (HTTP 204).
func (s *WebhooksService) DisableEndpoint(ctx context.Context, id string) error {
	if err := validation.Required("id", id); err != nil {
		return err
	}
	return s.t.Delete(ctx, "/v1/webhooks/endpoints/"+url.PathEscape(id), nil)
}

// Deliveries returns an endpoint's delivery history.
func (s *WebhooksService) Deliveries(ctx context.Context, id string) ([]WebhookDelivery, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	var out []WebhookDelivery
	err := s.t.Get(ctx, "/v1/webhooks/endpoints/"+url.PathEscape(id)+"/deliveries", transport.RequestOptions{}, &out)
	return out, err
}
