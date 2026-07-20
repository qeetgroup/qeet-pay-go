package qeetpay

import (
	"context"
	"net/url"
	"time"

	"github.com/qeetgroup/qeet-pay-go/internal/transport"
	"github.com/qeetgroup/qeet-pay-go/internal/validation"
)

// KYBService submits and reads the merchant's KYB verification (PAN / GSTIN /
// bank) (TAD Module 06).
type KYBService struct{ t *transport.Transport }

// KYBStatus is the merchant's KYB verification state across each check.
type KYBStatus struct {
	MerchantID    string     `json:"merchantId"`
	OverallStatus string     `json:"overallStatus"`
	PANStatus     string     `json:"panStatus"`
	GSTINStatus   string     `json:"gstinStatus"`
	BankStatus    string     `json:"bankStatus"`
	VerifiedAt    *time.Time `json:"verifiedAt"`
}

// SubmitPAN submits the merchant's PAN for verification.
func (s *KYBService) SubmitPAN(ctx context.Context, pan string) (*KYBStatus, error) {
	if err := validation.Required("pan", pan); err != nil {
		return nil, err
	}
	var out KYBStatus
	err := s.t.Post(ctx, "/v1/merchants/kyb/pan", map[string]string{"pan": pan}, &out)
	return &out, err
}

// SubmitGSTIN submits the merchant's GSTIN for verification.
func (s *KYBService) SubmitGSTIN(ctx context.Context, gstin string) (*KYBStatus, error) {
	if err := validation.Required("gstin", gstin); err != nil {
		return nil, err
	}
	var out KYBStatus
	err := s.t.Post(ctx, "/v1/merchants/kyb/gstin", map[string]string{"gstin": gstin}, &out)
	return &out, err
}

// SubmitBank submits the merchant's bank account for verification.
func (s *KYBService) SubmitBank(ctx context.Context, accountNumber, ifsc string) (*KYBStatus, error) {
	if err := validation.Required("accountNumber", accountNumber); err != nil {
		return nil, err
	}
	if err := validation.Required("ifsc", ifsc); err != nil {
		return nil, err
	}
	var out KYBStatus
	err := s.t.Post(ctx, "/v1/merchants/kyb/bank", map[string]string{"accountNumber": accountNumber, "ifsc": ifsc}, &out)
	return &out, err
}

// Status returns the merchant's overall KYB status.
func (s *KYBService) Status(ctx context.Context) (*KYBStatus, error) {
	var out KYBStatus
	err := s.t.Get(ctx, "/v1/merchants/kyb/status", transport.RequestOptions{}, &out)
	return &out, err
}

// ── V-CIP (video customer identification) ───────────────────────────────────

// ScheduleVCIPInput is the body of KYB.ScheduleVCIP.
type ScheduleVCIPInput struct {
	SubjectName string     `json:"subjectName"`
	SubjectRef  string     `json:"subjectRef,omitempty"`
	AgentID     string     `json:"agentId,omitempty"`
	ScheduledAt *time.Time `json:"scheduledAt,omitempty"`
}

// CompleteVCIPInput is the body of KYB.CompleteVCIP. LivenessScore is 0–100.
type CompleteVCIPInput struct {
	BiometricRef  string `json:"biometricRef"`
	LivenessScore int    `json:"livenessScore,omitempty"`
	GeoTag        string `json:"geoTag,omitempty"`
}

// VCIPSession is a video-CIP verification session.
type VCIPSession struct {
	ID                 string     `json:"id"`
	MerchantID         string     `json:"merchantId"`
	SubjectName        string     `json:"subjectName"`
	SubjectRef         string     `json:"subjectRef"`
	Status             string     `json:"status"`
	AgentID            string     `json:"agentId"`
	ScheduledAt        *time.Time `json:"scheduledAt"`
	StartedAt          *time.Time `json:"startedAt"`
	CompletedAt        *time.Time `json:"completedAt"`
	LivenessScore      int        `json:"livenessScore"`
	GeoTag             string     `json:"geoTag"`
	RetentionExpiresAt *time.Time `json:"retentionExpiresAt"`
	FailureReason      string     `json:"failureReason"`
}

// ListVCIP returns the merchant's V-CIP sessions.
func (s *KYBService) ListVCIP(ctx context.Context) ([]VCIPSession, error) {
	var out []VCIPSession
	err := s.t.Get(ctx, "/v1/merchants/kyb/vcip", transport.RequestOptions{}, &out)
	return out, err
}

// ScheduleVCIP schedules a V-CIP session.
func (s *KYBService) ScheduleVCIP(ctx context.Context, in ScheduleVCIPInput) (*VCIPSession, error) {
	if err := validation.Required("subjectName", in.SubjectName); err != nil {
		return nil, err
	}
	var out VCIPSession
	err := s.t.Post(ctx, "/v1/merchants/kyb/vcip", in, &out)
	return &out, err
}

// GetVCIP returns a V-CIP session by ID.
func (s *KYBService) GetVCIP(ctx context.Context, sessionID string) (*VCIPSession, error) {
	if err := validation.Required("sessionId", sessionID); err != nil {
		return nil, err
	}
	var out VCIPSession
	err := s.t.Get(ctx, "/v1/merchants/kyb/vcip/"+url.PathEscape(sessionID), transport.RequestOptions{}, &out)
	return &out, err
}

// StartVCIP moves a scheduled session into the live call.
func (s *KYBService) StartVCIP(ctx context.Context, sessionID string) (*VCIPSession, error) {
	if err := validation.Required("sessionId", sessionID); err != nil {
		return nil, err
	}
	var out VCIPSession
	err := s.t.Post(ctx, "/v1/merchants/kyb/vcip/"+url.PathEscape(sessionID)+"/start", nil, &out)
	return &out, err
}

// CompleteVCIP completes a session with its biometric/liveness capture.
func (s *KYBService) CompleteVCIP(ctx context.Context, sessionID string, in CompleteVCIPInput) (*VCIPSession, error) {
	if err := validation.Required("sessionId", sessionID); err != nil {
		return nil, err
	}
	if err := validation.Required("biometricRef", in.BiometricRef); err != nil {
		return nil, err
	}
	var out VCIPSession
	err := s.t.Post(ctx, "/v1/merchants/kyb/vcip/"+url.PathEscape(sessionID)+"/complete", in, &out)
	return &out, err
}

// FailVCIP marks a session failed with a reason.
func (s *KYBService) FailVCIP(ctx context.Context, sessionID, reason string) (*VCIPSession, error) {
	if err := validation.Required("sessionId", sessionID); err != nil {
		return nil, err
	}
	var out VCIPSession
	err := s.t.Post(ctx, "/v1/merchants/kyb/vcip/"+url.PathEscape(sessionID)+"/fail", map[string]string{"reason": reason}, &out)
	return &out, err
}

// ── UBO (ultimate beneficial owners) ────────────────────────────────────────

// AddBeneficialOwnerInput is the body of KYB.AddUBO. OwnershipBps is basis points
// (>10.00% ownership triggers UBO declaration).
type AddBeneficialOwnerInput struct {
	Name          string `json:"name"`
	PAN           string `json:"pan,omitempty"`
	DIN           string `json:"din,omitempty"`
	Nationality   string `json:"nationality,omitempty"`
	OwnershipBps  int    `json:"ownershipBps"`
	ControlPerson bool   `json:"controlPerson,omitempty"`
}

// BeneficialOwner is a declared ultimate beneficial owner. OwnershipBps is basis
// points.
type BeneficialOwner struct {
	ID            string     `json:"id"`
	MerchantID    string     `json:"merchantId"`
	Name          string     `json:"name"`
	PAN           string     `json:"pan"`
	DIN           string     `json:"din"`
	Nationality   string     `json:"nationality"`
	OwnershipBps  int        `json:"ownershipBps"`
	ControlPerson bool       `json:"controlPerson"`
	PANStatus     string     `json:"panStatus"`
	CreatedAt     *time.Time `json:"createdAt"`
}

// ListUBOs returns the merchant's declared beneficial owners.
func (s *KYBService) ListUBOs(ctx context.Context) ([]BeneficialOwner, error) {
	var out []BeneficialOwner
	err := s.t.Get(ctx, "/v1/merchants/kyb/ubo", transport.RequestOptions{}, &out)
	return out, err
}

// AddUBO declares a beneficial owner.
func (s *KYBService) AddUBO(ctx context.Context, in AddBeneficialOwnerInput) (*BeneficialOwner, error) {
	if err := validation.Required("name", in.Name); err != nil {
		return nil, err
	}
	var out BeneficialOwner
	err := s.t.Post(ctx, "/v1/merchants/kyb/ubo", in, &out)
	return &out, err
}

// GetUBO returns a beneficial owner by ID.
func (s *KYBService) GetUBO(ctx context.Context, uboID string) (*BeneficialOwner, error) {
	if err := validation.Required("id", uboID); err != nil {
		return nil, err
	}
	var out BeneficialOwner
	err := s.t.Get(ctx, "/v1/merchants/kyb/ubo/"+url.PathEscape(uboID), transport.RequestOptions{}, &out)
	return &out, err
}

// RemoveUBO deletes a declared beneficial owner.
func (s *KYBService) RemoveUBO(ctx context.Context, uboID string) error {
	if err := validation.Required("id", uboID); err != nil {
		return err
	}
	return s.t.Delete(ctx, "/v1/merchants/kyb/ubo/"+url.PathEscape(uboID), nil)
}
