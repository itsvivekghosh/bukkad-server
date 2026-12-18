//go:build integration

package repository

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/platform/testcontainers"
	"github.com/bhukkad/tenant/internal/domain/entity"
	infraDB "github.com/bhukkad/tenant/internal/infrastructure/database"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestTenantRepositoryIntegration(t *testing.T) {
	testcontainers.WithPostgres(t, func(ctx context.Context, tc *testcontainers.TestContainers) {
		dsn, err := tc.Postgres.ConnectionString(ctx, "sslmode=disable")
		require.NoError(t, err)
		db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Discard})
		require.NoError(t, err)
		require.NoError(t, infraDB.RunMigrations(db))

		repo := NewTenantRepository(db)
		dom := "acme.example.com"
		tn := &entity.Tenant{Name: "Acme", Slug: "acme", Domain: &dom, Status: entity.TenantStatusPending, Settings: entity.StringMap{"plan": "pro"}, OwnerID: uuid.New()}
		require.NoError(t, repo.Create(ctx, tn))

		got, err := repo.GetByID(ctx, tn.ID)
		require.NoError(t, err)
		assert.Equal(t, "acme", got.Slug)

		got, err = repo.GetBySlug(ctx, "acme")
		require.NoError(t, err)
		assert.Equal(t, tn.ID, got.ID)

		got, err = repo.GetByDomain(ctx, "acme.example.com")
		require.NoError(t, err)
		assert.Equal(t, tn.ID, got.ID)

		tn.Name = "Acme2"
		require.NoError(t, repo.Update(ctx, tn))
		require.NoError(t, repo.UpdateStatus(ctx, tn.ID, "active"))
		require.NoError(t, repo.UpdateSettings(ctx, tn.ID, map[string]string{"plan": "free"}))
		require.NoError(t, repo.UpdateFeatureFlags(ctx, tn.ID, map[string]string{"beta": "true"}))

		list, err := repo.List(ctx, 10, 0)
		require.NoError(t, err)
		assert.NotEmpty(t, list)

		byOwner, err := repo.GetByOwnerID(ctx, tn.OwnerID)
		require.NoError(t, err)
		assert.NotEmpty(t, byOwner)

		require.NoError(t, repo.Delete(ctx, tn.ID))
	})
}

func TestUsageRepositoryIntegration(t *testing.T) {
	testcontainers.WithRedis(t, func(ctx context.Context, tc *testcontainers.TestContainers) {
		repo := NewUsageRepository(tc.RedisClient)
		tid := uuid.New()
		total, err := repo.Increment(ctx, tid, "api_calls", 3, time.Minute)
		require.NoError(t, err)
		assert.Equal(t, int64(3), total)

		cur, err := repo.GetCurrentUsage(ctx, tid, "api_calls", time.Minute)
		require.NoError(t, err)
		assert.Equal(t, int64(3), cur)

		series, err := repo.GetUsageSeries(ctx, tid, "api_calls", time.Minute, 5)
		require.NoError(t, err)
		assert.Len(t, series, 5)

		allowed, cur2, err := repo.CheckQuota(ctx, tid, "api_calls", 100, time.Minute)
		require.NoError(t, err)
		assert.True(t, allowed)
		assert.GreaterOrEqual(t, cur2, int64(1))
	})
}
