package qeetpay

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// KYCService runs end-customer KYC: consent capture, PAN verification, and
// Aadhaar OTP e-KYC (initiate → verify) (PRD Module 06.2). This is the customer
// (payer) KYC — merchant KYB lives on KYBService.
type KYCService struct{ t *transport.Transport }

// CreateKYCCustomerInput is the body of KYC.Create.
type CreateKYCCustomerInput struct {
	CustomerRef     string `json:"customerRef"`
	FullName        string `json:"fullName"`
	ConsentGiven    bool   `json:"consentGiven,omitempty"`
	ConsentArtifact string `json:"consentArtifact,omitempty"`
}

// KYCCustomer is an end-customer's KYC record across each check.
type KYCCustomer struct {
	ID            string     `json:"id"`
	MerchantID    string     `json:"merchantId"`
	CustomerRef   string     `json:"customerRef"`
	FullName      string     `json:"fullName"`
	AadhaarLast4  string     `json:"aadhaarLast4"`
	AadhaarTxnID  string     `json:"aadhaarTxnId"`
	AadhaarStatus string     `json:"aadhaarStatus"`
	PAN           string     `json:"pan"`
	PANStatus     string     `json:"panStatus"`
	ConsentGiven  bool       `json:"consentGiven"`
	ConsentAt     *time.Time `json:"consentAt"`
	OverallStatus string     `json:"overallStatus"`
	VerifiedAt    *time.Time `json:"verifiedAt"`
}

// AadhaarVerifyInput is the body of KYC.VerifyAadhaar. TxnID is the id returned
// by InitiateAadhaar; OTP is the code the customer received.
type AadhaarVerifyInput struct {
	TxnID string `json:"txnId"`
	OTP   string `json:"otp"`
}

// List returns the merchant's customer-KYC records.
func (s *KYCService) List(ctx context.Context) ([]KYCCustomer, error) {
	var out []KYCCustomer
	err := s.t.Get(ctx, "/v1/kyc/customers", transport.RequestOptions{}, &out)
	return out, err
}

// Create creates a customer-KYC record.
func (s *KYCService) Create(ctx context.Context, in CreateKYCCustomerInput) (*KYCCustomer, error) {
	if err := validation.Required("customerRef", in.CustomerRef); err != nil {
		return nil, err
	}
	if err := validation.Required("fullName", in.FullName); err != nil {
		return nil, err
	}
	var out KYCCustomer
	err := s.t.Post(ctx, "/v1/kyc/customers", in, &out)
	return &out, err
}

// Get returns a customer-KYC record by ID.
func (s *KYCService) Get(ctx context.Context, customerID string) (*KYCCustomer, error) {
	if err := validation.Required("id", customerID); err != nil {
		return nil, err
	}
	var out KYCCustomer
	err := s.t.Get(ctx, "/v1/kyc/customers/"+url.PathEscape(customerID), transport.RequestOptions{}, &out)
	return &out, err
}

// SubmitPAN submits the customer's PAN for verification.
func (s *KYCService) SubmitPAN(ctx context.Context, customerID, pan string) (*KYCCustomer, error) {
	if err := validation.Required("id", customerID); err != nil {
		return nil, err
	}
	if err := validation.Required("pan", pan); err != nil {
		return nil, err
	}
	var out KYCCustomer
	err := s.t.Post(ctx, "/v1/kyc/customers/"+url.PathEscape(customerID)+"/pan", map[string]string{"pan": pan}, &out)
	return &out, err
}

// GiveConsent records the customer's KYC consent (consentArtifact optional).
func (s *KYCService) GiveConsent(ctx context.Context, customerID, consentArtifact string) (*KYCCustomer, error) {
	if err := validation.Required("id", customerID); err != nil {
		return nil, err
	}
	var out KYCCustomer
	err := s.t.Post(ctx, "/v1/kyc/customers/"+url.PathEscape(customerID)+"/consent", map[string]string{"consentArtifact": consentArtifact}, &out)
	return &out, err
}

// InitiateAadhaar starts Aadhaar OTP e-KYC, dispatching an OTP to the customer.
func (s *KYCService) InitiateAadhaar(ctx context.Context, customerID, aadhaar string) (*KYCCustomer, error) {
	if err := validation.Required("id", customerID); err != nil {
		return nil, err
	}
	if err := validation.Required("aadhaar", aadhaar); err != nil {
		return nil, err
	}
	var out KYCCustomer
	err := s.t.Post(ctx, "/v1/kyc/customers/"+url.PathEscape(customerID)+"/aadhaar/initiate", map[string]string{"aadhaar": aadhaar}, &out)
	return &out, err
}

// VerifyAadhaar completes Aadhaar OTP e-KYC with the OTP and initiate txn id.
func (s *KYCService) VerifyAadhaar(ctx context.Context, customerID string, in AadhaarVerifyInput) (*KYCCustomer, error) {
	if err := validation.Required("id", customerID); err != nil {
		return nil, err
	}
	if err := validation.Required("txnId", in.TxnID); err != nil {
		return nil, err
	}
	if err := validation.Required("otp", in.OTP); err != nil {
		return nil, err
	}
	var out KYCCustomer
	err := s.t.Post(ctx, "/v1/kyc/customers/"+url.PathEscape(customerID)+"/aadhaar/verify", in, &out)
	return &out, err
}
