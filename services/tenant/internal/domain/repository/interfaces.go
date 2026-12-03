package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/bhukkad/tenant/internal/domain/entity"
)

type TenantRepository interface {
	Create(ctx context.Context, tenant *entity.Tenant) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Tenant, error)
	GetBySlug(ctx context.Context, slug string) (*entity.Tenant, error)
	GetByDomain(ctx context.Context, domain string) (*entity.Tenant, error)
	Update(ctx context.Context, tenant *entity.Tenant) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, limit, offset int) ([]*entity.Tenant, error)
	GetByOwnerID(ctx context.Context, ownerID uuid.UUID) ([]*entity.Tenant, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status string) error
	UpdateSettings(ctx context.Context, id uuid.UUID, settings map[string]string) error
	UpdateFeatureFlags(ctx context.Context, id uuid.UUID, flags map[string]string) error
}

type OnboardingRepository interface {
	CreateSession(ctx context.Context, session *entity.OnboardingSession) error
	GetSession(ctx context.Context, sessionID string) (*entity.OnboardingSession, error)
	UpdateSession(ctx context.Context, session *entity.OnboardingSession) error
	GetSessionByTenantID(ctx context.Context, tenantID uuid.UUID) (*entity.OnboardingSession, error)
}

type DomainVerificationRepository interface {
	Create(ctx context.Context, verification *entity.DomainVerification) error
	GetByDomain(ctx context.Context, domain string) (*entity.DomainVerification, error)
	GetByToken(ctx context.Context, token string) (*entity.DomainVerification, error)
	Update(ctx context.Context, verification *entity.DomainVerification) error
	Delete(ctx context.Context, domain string) error
	ListByTenant(ctx context.Context, tenantID uuid.UUID) ([]*entity.DomainVerification, error)
}

type FeatureFlagRepository interface {
	Create(ctx context.Context, flag *entity.FeatureFlag) error
	GetByID(ctx context.Context, id uuid.UUID) (*entity.FeatureFlag, error)
	GetByKey(ctx context.Context, tenantID uuid.UUID, key string) (*entity.FeatureFlag, error)
	GetByTenant(ctx context.Context, tenantID uuid.UUID) ([]*entity.FeatureFlag, error)
	Update(ctx context.Context, flag *entity.FeatureFlag) error
	Delete(ctx context.Context, id uuid.UUID) error
	BulkUpdate(ctx context.Context, tenantID uuid.UUID, flags map[string]*entity.FeatureFlag) error
}

type UsageRepository interface {
	Increment(ctx context.Context, tenantID uuid.UUID, metric string, count int64, window time.Duration) (int64, error)
	GetCurrentUsage(ctx context.Context, tenantID uuid.UUID, metric string, window time.Duration) (int64, error)
	GetUsageSeries(ctx context.Context, tenantID uuid.UUID, metric string, window time.Duration, buckets int) ([]BucketUsage, error)
	CheckQuota(ctx context.Context, tenantID uuid.UUID, metric string, limit int64, window time.Duration) (bool, int64, error)
}

type BucketUsage struct {
	Timestamp int64 `json:"timestamp"`
	Count     int64 `json:"count"`
}