package repository

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/tenant/internal/domain/entity"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func deadGORM(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(postgres.Open("host=127.0.0.1 port=1 user=x password=x dbname=x sslmode=disable connect_timeout=1"), &gorm.Config{DisableAutomaticPing: true, Logger: logger.Discard})
	require.NoError(t, err)
	return db
}

func deadRedis() *redis.Client {
	return redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", DialTimeout: 100 * time.Millisecond, ReadTimeout: 100 * time.Millisecond, WriteTimeout: 100 * time.Millisecond, MaxRetries: 0})
}

func TestTenantRepositoryDeadDB(t *testing.T) {
	ctx := context.Background()
	repo := NewTenantRepository(deadGORM(t))
	assert.NotNil(t, repo)
	tn := &entity.Tenant{Name: "A", Slug: "a", OwnerID: uuid.New()}
	assert.Error(t, repo.Create(ctx, tn))
	_, err := repo.GetByID(ctx, uuid.New())
	assert.Error(t, err)
	_, err = repo.GetBySlug(ctx, "a")
	assert.Error(t, err)
	_, err = repo.GetByDomain(ctx, "x.com")
	assert.Error(t, err)
	assert.Error(t, repo.Update(ctx, tn))
	assert.Error(t, repo.Delete(ctx, uuid.New()))
	_, err = repo.List(ctx, 10, 0)
	assert.Error(t, err)
	_, err = repo.GetByOwnerID(ctx, uuid.New())
	assert.Error(t, err)
	assert.Error(t, repo.UpdateStatus(ctx, uuid.New(), "active"))
	assert.Error(t, repo.UpdateSettings(ctx, uuid.New(), map[string]string{"a": "1"}))
	assert.Error(t, repo.UpdateFeatureFlags(ctx, uuid.New(), map[string]string{"a": "1"}))
}

func TestOnboardingRepositoryDeadDB(t *testing.T) {
	ctx := context.Background()
	repo := NewOnboardingRepository(deadGORM(t))
	sess := &entity.OnboardingSession{SessionID: "s1", TenantID: uuid.New()}
	assert.Error(t, repo.CreateSession(ctx, sess))
	_, err := repo.GetSession(ctx, "s1")
	assert.Error(t, err)
	assert.Error(t, repo.UpdateSession(ctx, sess))
	_, err = repo.GetSessionByTenantID(ctx, uuid.New())
	assert.Error(t, err)
}

func TestDomainVerificationRepositoryDeadDB(t *testing.T) {
	ctx := context.Background()
	repo := NewDomainVerificationRepository(deadGORM(t))
	v := &entity.DomainVerification{Domain: "x.com"}
	assert.Error(t, repo.Create(ctx, v))
	_, err := repo.GetByDomain(ctx, "x.com")
	assert.Error(t, err)
	_, err = repo.GetByToken(ctx, "tok")
	assert.Error(t, err)
	assert.Error(t, repo.Update(ctx, v))
	assert.Error(t, repo.Delete(ctx, "x.com"))
	_, err = repo.ListByTenant(ctx, uuid.New())
	assert.Error(t, err)
}

func TestFeatureFlagRepositoryDeadDB(t *testing.T) {
	ctx := context.Background()
	repo := NewFeatureFlagRepository(deadGORM(t))
	f := &entity.FeatureFlag{Key: "k", TenantID: uuid.New()}
	assert.Error(t, repo.Create(ctx, f))
	_, err := repo.GetByID(ctx, uuid.New())
	assert.Error(t, err)
	_, err = repo.GetByKey(ctx, uuid.New(), "k")
	assert.Error(t, err)
	_, err = repo.GetByTenant(ctx, uuid.New())
	assert.Error(t, err)
	assert.Error(t, repo.Update(ctx, f))
	assert.Error(t, repo.Delete(ctx, uuid.New()))
	assert.Error(t, repo.BulkUpdate(ctx, uuid.New(), map[string]*entity.FeatureFlag{"k": f}))
	// empty bulk update is a no-op success path in some impls; just ensure no panic
	_ = repo.BulkUpdate(ctx, uuid.New(), map[string]*entity.FeatureFlag{})
}

func TestUsageRepositoryDeadRedis(t *testing.T) {
	ctx := context.Background()
	r := NewUsageRepository(deadRedis())
	assert.NotNil(t, r)
	impl := r.(*usageRepository)
	tid := uuid.New()
	assert.Equal(t, "metering:"+tid.String()+":api_calls", impl.buildKey(tid, "api_calls"))

	ctx2, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	_, err := r.Increment(ctx2, tid, "api_calls", 1, time.Minute)
	assert.Error(t, err)
	_, err = r.GetCurrentUsage(ctx2, tid, "api_calls", time.Minute)
	assert.Error(t, err)
	_, err = r.GetUsageSeries(ctx2, tid, "api_calls", time.Minute, 5)
	assert.Error(t, err)
	// guard branches: buckets<1 and window<=0 normalize before redis call
	_, err = r.GetUsageSeries(ctx2, tid, "api_calls", 0, 0)
	assert.Error(t, err)
	_, _, err = r.CheckQuota(ctx2, tid, "api_calls", 10, time.Minute)
	assert.Error(t, err)
}
