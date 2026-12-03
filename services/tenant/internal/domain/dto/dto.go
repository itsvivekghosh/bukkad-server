package dto

import (
	"time"

	"github.com/bhukkad/tenant/internal/domain/entity"
)

type TenantDTO struct {
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	Slug          string            `json:"slug"`
	Domain        *string           `json:"domain,omitempty"`
	LogoURL       *string           `json:"logo_url,omitempty"`
	Status        string            `json:"status"`
	Settings      map[string]string `json:"settings"`
	FeatureFlags  map[string]string `json:"feature_flags"`
	BillingEmail  *string           `json:"billing_email,omitempty"`
	TrialEndsAt   *time.Time        `json:"trial_ends_at,omitempty"`
	SubscriptionID *string          `json:"subscription_id,omitempty"`
	OwnerID       string            `json:"owner_id"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
}

type UserDTO struct {
	ID          string   `json:"id"`
	Email       string   `json:"email"`
	FirstName   string   `json:"first_name"`
	LastName    string   `json:"last_name"`
	Phone       *string  `json:"phone,omitempty"`
	AvatarURL   *string  `json:"avatar_url,omitempty"`
	IsActive    bool     `json:"is_active"`
	IsVerified  bool     `json:"is_verified"`
	MFAEnabled  bool     `json:"mfa_enabled"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
}

type OnboardingSessionDTO struct {
	SessionID   string             `json:"session_id"`
	TenantID    string             `json:"tenant_id"`
	CurrentStep int                `json:"current_step"`
	TotalSteps  int                `json:"total_steps"`
	Steps       []*OnboardingStepDTO `json:"steps"`
	StartedAt   time.Time          `json:"started_at"`
	CompletedAt *time.Time         `json:"completed_at,omitempty"`
}

type OnboardingStepDTO struct {
	StepNumber  int    `json:"step_number"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
	Completed   bool   `json:"completed"`
	Data        map[string]string `json:"data"`
}

type DomainVerificationDTO struct {
	Domain               string    `json:"domain"`
	Status               string    `json:"status"`
	VerificationMethod   string    `json:"verification_method"`
	VerificationToken    string    `json:"verification_token"`
	VerifiedAt           *time.Time `json:"verified_at,omitempty"`
	ExpiresAt            time.Time  `json:"expires_at"`
}

type FeatureFlagDTO struct {
	Key             string            `json:"key"`
	Name            string            `json:"name"`
	Description     string            `json:"description"`
	DefaultValue    string            `json:"default_value"`
	ValueType       string            `json:"value_type"`
	Overridden      bool              `json:"overridden"`
	Value           string            `json:"value,omitempty"`
	TargetingRules  map[string]string `json:"targeting_rules"`
}

func (f *FeatureFlagDTO) ToEntity() *entity.FeatureFlag {
	return &entity.FeatureFlag{
		Key:             f.Key,
		Name:            f.Name,
		Description:     f.Description,
		DefaultValue:    f.DefaultValue,
		ValueType:       entity.FeatureFlagValueType(f.ValueType),
		Overridden:      f.Overridden,
		Value:           f.Value,
		TargetingRules:  f.TargetingRules,
	}
}

type UsageMetricDTO struct {
	Metric    string   `json:"metric"`
	Current   int64    `json:"current"`
	Limit     int64    `json:"limit"`
	Utilization float64 `json:"utilization"`
	Series    []BucketUsage `json:"series"`
}

type BucketUsage struct {
	Timestamp int64 `json:"timestamp"`
	Count     int64 `json:"count"`
}

type UsageResponse struct {
	Metrics map[string]*UsageMetricDTO `json:"metrics"`
}

type GetUsageRequest struct {
	TenantID   string    `json:"tenant_id" validate:"required"`
	Metrics    []string  `json:"metrics,omitempty"`
	WindowStart time.Time `json:"window_start"`
	WindowEnd   time.Time `json:"window_end"`
	Buckets    int       `json:"buckets,omitempty"`
}

type GetQuotaRequest struct {
	TenantID string   `json:"tenant_id" validate:"required"`
	Metrics  []string `json:"metrics,omitempty"`
}

type QuotaMetricDTO struct {
	Metric      string  `json:"metric"`
	Current     int64   `json:"current"`
	Limit       int64   `json:"limit"`
	Utilization float64 `json:"utilization"`
}

type QuotaResponse struct {
	Metrics map[string]*QuotaMetricDTO `json:"metrics"`
}

type SetQuotaRequest struct {
	TenantID string         `json:"tenant_id" validate:"required"`
	Quotas   map[string]int64 `json:"quotas" validate:"required"`
}