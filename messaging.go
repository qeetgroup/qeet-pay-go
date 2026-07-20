package qeetpay

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// MessagingService configures WhatsApp/SMS/email templates and dispatches
// rendered messages via the qeet-notify outbox (PRD Module 09).
type MessagingService struct{ t *transport.Transport }

// MessageChannel is the delivery channel.
type MessageChannel string

const (
	MessageChannelWhatsApp MessageChannel = "WHATSAPP"
	MessageChannelSMS      MessageChannel = "SMS"
	MessageChannelEmail    MessageChannel = "EMAIL"
)

// UpsertTemplateInput is the body of Messaging.UpsertTemplate.
type UpsertTemplateInput struct {
	TemplateKey string         `json:"templateKey"`
	Channel     MessageChannel `json:"channel"`
	Body        string         `json:"body"`
}

// MessageTemplate is a configured template.
type MessageTemplate struct {
	ID          string     `json:"id"`
	TemplateKey string     `json:"templateKey"`
	Channel     string     `json:"channel"`
	Body        string     `json:"body"`
	Active      bool       `json:"active"`
	CreatedAt   *time.Time `json:"createdAt"`
}

// DispatchInput is the body of Messaging.Dispatch. Variables fill the template
// placeholders.
type DispatchInput struct {
	TemplateKey string            `json:"templateKey"`
	Channel     MessageChannel    `json:"channel"`
	Recipient   string            `json:"recipient"`
	Variables   map[string]string `json:"variables,omitempty"`
	RelatedRef  string            `json:"relatedRef,omitempty"`
}

// MessageDispatch is a dispatched message.
type MessageDispatch struct {
	ID            string     `json:"id"`
	TemplateKey   string     `json:"templateKey"`
	Channel       string     `json:"channel"`
	Recipient     string     `json:"recipient"`
	RenderedBody  string     `json:"renderedBody"`
	Status        string     `json:"status"`
	ProviderRef   string     `json:"providerRef"`
	RelatedRef    string     `json:"relatedRef"`
	FailureReason string     `json:"failureReason"`
	CreatedAt     *time.Time `json:"createdAt"`
	SentAt        *time.Time `json:"sentAt"`
}

// UpsertTemplate creates or updates a message template.
func (s *MessagingService) UpsertTemplate(ctx context.Context, in UpsertTemplateInput) (*MessageTemplate, error) {
	if err := validation.Required("templateKey", in.TemplateKey); err != nil {
		return nil, err
	}
	if err := validation.Required("body", in.Body); err != nil {
		return nil, err
	}
	var out MessageTemplate
	err := s.t.Put(ctx, "/v1/messaging/templates", in, &out)
	return &out, err
}

// ListTemplates returns the merchant's templates.
func (s *MessagingService) ListTemplates(ctx context.Context) ([]MessageTemplate, error) {
	var out []MessageTemplate
	err := s.t.Get(ctx, "/v1/messaging/templates", transport.RequestOptions{}, &out)
	return out, err
}

// Dispatch renders and queues a message for delivery (HTTP 201).
func (s *MessagingService) Dispatch(ctx context.Context, in DispatchInput) (*MessageDispatch, error) {
	if err := validation.Required("templateKey", in.TemplateKey); err != nil {
		return nil, err
	}
	if err := validation.Required("recipient", in.Recipient); err != nil {
		return nil, err
	}
	var out MessageDispatch
	err := s.t.Post(ctx, "/v1/messaging/dispatch", in, &out)
	return &out, err
}

// ListDispatches returns the merchant's dispatches.
func (s *MessagingService) ListDispatches(ctx context.Context) ([]MessageDispatch, error) {
	var out []MessageDispatch
	err := s.t.Get(ctx, "/v1/messaging/dispatches", transport.RequestOptions{}, &out)
	return out, err
}

// GetDispatch returns a dispatch by ID.
func (s *MessagingService) GetDispatch(ctx context.Context, dispatchID string) (*MessageDispatch, error) {
	if err := validation.Required("dispatchId", dispatchID); err != nil {
		return nil, err
	}
	var out MessageDispatch
	err := s.t.Get(ctx, "/v1/messaging/dispatches/"+url.PathEscape(dispatchID), transport.RequestOptions{}, &out)
	return &out, err
}

// MarkDelivered marks a dispatch delivered (a provider callback).
func (s *MessagingService) MarkDelivered(ctx context.Context, dispatchID, providerRef string) (*MessageDispatch, error) {
	if err := validation.Required("dispatchId", dispatchID); err != nil {
		return nil, err
	}
	var out MessageDispatch
	err := s.t.Post(ctx, "/v1/messaging/dispatches/"+url.PathEscape(dispatchID)+"/delivered", map[string]string{"providerRef": providerRef}, &out)
	return &out, err
}

// MarkFailed marks a dispatch failed (a provider callback).
func (s *MessagingService) MarkFailed(ctx context.Context, dispatchID, reason string) (*MessageDispatch, error) {
	if err := validation.Required("dispatchId", dispatchID); err != nil {
		return nil, err
	}
	var out MessageDispatch
	err := s.t.Post(ctx, "/v1/messaging/dispatches/"+url.PathEscape(dispatchID)+"/failed", map[string]string{"reason": reason}, &out)
	return &out, err
}

// ── WhatsApp pay-by-chat + inbound bot ──────────────────────────────────────

// CreateWhatsAppPayInput is the body of Messaging.CreateWhatsAppPay. AmountMinor
// is in minor units and is required; PayerPhone/PayerVPA address the collection.
type CreateWhatsAppPayInput struct {
	PayerPhone  string `json:"payerPhone,omitempty"`
	PayerVPA    string `json:"payerVpa,omitempty"`
	AmountMinor int64  `json:"amountMinor"`
	Currency    string `json:"currency,omitempty"`
	Description string `json:"description,omitempty"`
	RelatedRef  string `json:"relatedRef,omitempty"`
}

// WhatsAppPayCollection is a WhatsApp pay-by-chat collection. AmountMinor is in
// minor units.
type WhatsAppPayCollection struct {
	ID            string     `json:"id"`
	PayerPhone    string     `json:"payerPhone"`
	PayerVPA      string     `json:"payerVpa"`
	AmountMinor   int64      `json:"amountMinor"`
	Currency      string     `json:"currency"`
	Status        string     `json:"status"`
	Description   string     `json:"description"`
	ProviderRef   string     `json:"providerRef"`
	LedgerEntryID string     `json:"ledgerEntryId"`
	RelatedRef    string     `json:"relatedRef"`
	CreatedAt     *time.Time `json:"createdAt"`
	ConfirmedAt   *time.Time `json:"confirmedAt"`
}

// InboundWhatsAppInput is the body of Messaging.ReceiveWhatsAppInbound — a
// WhatsApp Business/Meta-style inbound message.
type InboundWhatsAppInput struct {
	From      string `json:"from"`
	Text      string `json:"text,omitempty"`
	MessageID string `json:"messageId"`
}

// WhatsAppReply is the bot's reply dispatched in response to an inbound message.
type WhatsAppReply struct {
	DispatchID string `json:"dispatchId"`
	Channel    string `json:"channel"`
	Recipient  string `json:"recipient"`
	Body       string `json:"body"`
	Status     string `json:"status"`
}

// WhatsAppInboundResult is the outcome of processing an inbound WhatsApp message.
type WhatsAppInboundResult struct {
	MessageID string         `json:"messageId"`
	From      string         `json:"from"`
	Command   string         `json:"command"`
	Processed bool           `json:"processed"`
	Reply     *WhatsAppReply `json:"reply"`
}

// WhatsAppInboundMessage is one recorded inbound WhatsApp message.
type WhatsAppInboundMessage struct {
	ID         string     `json:"id"`
	MessageID  string     `json:"messageId"`
	From       string     `json:"from"`
	Body       string     `json:"body"`
	Command    string     `json:"command"`
	ReceivedAt *time.Time `json:"receivedAt"`
}

// ListWhatsAppPay returns the merchant's WhatsApp pay collections.
func (s *MessagingService) ListWhatsAppPay(ctx context.Context) ([]WhatsAppPayCollection, error) {
	var out []WhatsAppPayCollection
	err := s.t.Get(ctx, "/v1/messaging/whatsapp/pay", transport.RequestOptions{}, &out)
	return out, err
}

// CreateWhatsAppPay opens a WhatsApp pay-by-chat collection (HTTP 201).
func (s *MessagingService) CreateWhatsAppPay(ctx context.Context, in CreateWhatsAppPayInput) (*WhatsAppPayCollection, error) {
	var out WhatsAppPayCollection
	err := s.t.Post(ctx, "/v1/messaging/whatsapp/pay", in, &out)
	return &out, err
}

// ConfirmWhatsAppPay confirms (or fails) a WhatsApp pay collection — a provider
// callback. providerRef is optional; success posts the collection.
func (s *MessagingService) ConfirmWhatsAppPay(ctx context.Context, id, providerRef string, success bool) (*WhatsAppPayCollection, error) {
	if err := validation.Required("id", id); err != nil {
		return nil, err
	}
	body := map[string]any{"providerRef": providerRef, "success": success}
	var out WhatsAppPayCollection
	err := s.t.Post(ctx, "/v1/messaging/whatsapp/pay/"+url.PathEscape(id)+"/confirm", body, &out)
	return &out, err
}

// ListWhatsAppInbound returns the recorded inbound WhatsApp messages.
func (s *MessagingService) ListWhatsAppInbound(ctx context.Context) ([]WhatsAppInboundMessage, error) {
	var out []WhatsAppInboundMessage
	err := s.t.Get(ctx, "/v1/messaging/whatsapp/inbound", transport.RequestOptions{}, &out)
	return out, err
}

// ReceiveWhatsAppInbound ingests an inbound WhatsApp message and runs the bot
// command parser, returning any reply dispatched.
func (s *MessagingService) ReceiveWhatsAppInbound(ctx context.Context, in InboundWhatsAppInput) (*WhatsAppInboundResult, error) {
	if err := validation.Required("from", in.From); err != nil {
		return nil, err
	}
	if err := validation.Required("messageId", in.MessageID); err != nil {
		return nil, err
	}
	var out WhatsAppInboundResult
	err := s.t.Post(ctx, "/v1/messaging/whatsapp/inbound", in, &out)
	return &out, err
}
