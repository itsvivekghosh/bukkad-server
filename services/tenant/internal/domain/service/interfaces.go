package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/bhukkad/tenant/internal/domain/dto"
)

var (
	ErrTenantNotFound        = errors.New("tenant not found")
	ErrTenantSlugExists      = errors.New("tenant slug already exists")
	ErrTenantDomainExists    = errors.New("tenant domain already exists")
	ErrTenantNotActive       = errors.New("tenant is not active")
	ErrOnboardingNotFound    = errors.New("onboarding session not found")
	ErrInvalidStep           = errors.New("invalid onboarding step")
	ErrDomainNotVerified     = errors.New("domain not verified")
	ErrFeatureFlagNotFound   = errors.New("feature flag not found")
	ErrQuotaExceeded         = errors.New("quota exceeded")
)

type TenantService interface {
	CreateTenant(ctx context.Context, req *CreateTenantRequest) (*dto.TenantDTO, error)
	GetTenant(ctx context.Context, id string) (*dto.TenantDTO, error)
	GetTenantBySlug(ctx context.Context, slug string) (*dto.TenantDTO, error)
	GetTenantByDomain(ctx context.Context, domain string) (*dto.TenantDTO, error)
	UpdateTenant(ctx context.Context, id string, req *UpdateTenantRequest) (*dto.TenantDTO, error)
	DeleteTenant(ctx context.Context, id string) error
	ListTenants(ctx context.Context, limit, offset int) ([]*dto.TenantDTO, int, error)
	GetTenantByOwner(ctx context.Context, ownerID uuid.UUID) ([]*dto.TenantDTO, error)

	StartOnboarding(ctx context.Context, req *StartOnboardingRequest) (*dto.OnboardingSessionDTO, error)
	CompleteOnboardingStep(ctx context.Context, req *CompleteOnboardingStepRequest) (*dto.OnboardingSessionDTO, error)
	GetOnboardingStatus(ctx context.Context, sessionID string) (*dto.OnboardingSessionDTO, error)

	VerifyDomain(ctx context.Context, req *VerifyDomainRequest) (*dto.DomainVerificationDTO, error)
	GetDomainStatus(ctx context.Context, domain string) (*dto.DomainVerificationDTO, error)
	RequestDomainVerification(ctx context.Context, req *RequestDomainVerificationRequest) (*dto.DomainVerificationDTO, error)

	GetFeatureFlags(ctx context.Context, tenantID string) (map[string]*dto.FeatureFlagDTO, error)
	UpdateFeatureFlags(ctx context.Context, tenantID string, flags map[string]*dto.FeatureFlagDTO) error
	GetFeatureFlag(ctx context.Context, tenantID, key string) (*dto.FeatureFlagDTO, error)
	SetFeatureFlagOverride(ctx context.Context, tenantID, key string, flag *dto.FeatureFlagDTO) error

	GetUsage(ctx context.Context, req *dto.GetUsageRequest) (*dto.UsageResponse, error)
	GetQuota(ctx context.Context, req *dto.GetQuotaRequest) (*dto.QuotaResponse, error)
	SetQuota(ctx context.Context, req *dto.SetQuotaRequest) (*dto.QuotaResponse, error)
}

type CreateTenantRequest struct {
	Name        string            `json:"name" validate:"required"`
	Slug        string            `json:"slug" validate:"required"`
	Domain      string            `json:"domain,omitempty"`
	OwnerID     uuid.UUID         `json:"owner_id" validate:"required"`
	Settings    map[string]string `json:"settings,omitempty"`
	FeatureFlags map[string]string `json:"feature_flags,omitempty"`
}

type UpdateTenantRequest struct {
	Name         string            `json:"name,omitempty"`
	Domain       string            `json:"domain,omitempty"`
	LogoURL      string            `json:"logo_url,omitempty"`
	Status       string            `json:"status,omitempty"`
	Settings     map[string]string `json:"settings,omitempty"`
	FeatureFlags map[string]string `json:"feature_flags,omitempty"`
}

type StartOnboardingRequest struct {
	Name      string    `json:"name" validate:"required"`
	Slug      string    `json:"slug" validate:"required"`
	OwnerID   uuid.UUID `json:"owner_id" validate:"required"`
}

type CompleteOnboardingStepRequest struct {
	SessionID string            `json:"session_id" validate:"required"`
	Step      int               `json:"step" validate:"required,min=1,max=5"`
	Data      map[string]string `json:"data,omitempty"`
}

type VerifyDomainRequest struct {
	Domain string `json:"domain" validate:"required"`
	Method string `json:"method" validate:"required,oneof=dns_txt dns_cname http"`
}

type RequestDomainVerificationRequest struct {
	Domain string `json:"domain" validate:"required"`
}

type GetFeatureFlagsRequest struct {
	TenantID string `json:"tenant_id" validate:"required"`
}

type UpdateFeatureFlagsRequest struct {
	TenantID string                    `json:"tenant_id" validate:"required"`
	Flags    map[string]*dto.FeatureFlagDTO `json:"flags" validate:"required"`
}

type GetFeatureFlagRequest struct {
	TenantID string `json:"tenant_id" validate:"required"`
	Key      string `json:"key" validate:"required"`
}

type SetFeatureFlagOverrideRequest struct {
	TenantID string               `json:"tenant_id" validate:"required"`
	Key      string               `json:"key" validate:"required"`
	Flag     *dto.FeatureFlagDTO  `json:"flag" validate:"required"`
}

type GetUsageRequest struct {
	TenantID   string    `json:"tenant_id" validate:"required"`
	Metrics    []string  `json:"metrics,omitempty"`
	WindowStart time.Time `json:"window_start"`
	WindowEnd   time.Time `json:"window_end"`
	Buckets    int       `json:"buckets,omitempty"`
}

type UsageResponse struct {
	Metrics map[string]*dto.UsageMetricDTO `json:"metrics"`
}

type GetQuotaRequest struct {
	TenantID string   `json:"tenant_id" validate:"required"`
	Metrics  []string `json:"metrics,omitempty"`
}

type QuotaResponse struct {
	Metrics map[string]*dto.QuotaMetricDTO `json:"metrics"`
}

type SetQuotaRequest struct {
	TenantID string         `json:"tenant_id" validate:"required"`
	Quotas   map[string]int64 `json:"quotas" validate:"required"`
}