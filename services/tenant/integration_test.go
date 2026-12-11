//go:build integration
package tenant
package tenant

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bhukkad/tenant/internal/entity"
	"github.com/bhukkad/tenant/internal/repository"
	"github.com/bhukkad/tenant/internal/service"
	"github.com/bhukkad/platform/testcontainers"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTenantService_Integration tests the tenant service
func TestTenantService_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testcontainers.WithTestContainers(t, func(ctx context.Context, tc *testcontainers.TestContainers) {
		// Setup repositories
		tenantRepo := repository.NewTenantRepository(tc.PostgresPool)

		// Setup services
		tenantSvc := service.NewTenantService(tenantRepo, tc.RedisClient)

		app := fiber.New()

		// Test 1: Create tenant
		t.Run("Create Tenant", func(t *testing.T) {
			reqBody := map[string]interface{}{
				"name":  "Tenant Integration Test",
				"domain": "tenant-test.example.com",
			}
			body, _ := json.Marshal(reqBody)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/tenants", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			resp, err := app.Test(req, -1)
			require.NoError(t, err)
			assert.Equal(t, http.StatusCreated, resp.StatusCode)

			var result map[string]interface{}
			json.NewDecoder(resp.Body).Decode(&result)
			assert.NotEmpty(t, result["id"])
			assert.Equal(t, "Tenant Integration Test", result["name"])
		})

		// Test 2: Get tenant by domain
		t.Run("Get Tenant By Domain", func(t *testing.T) {
			tenant := &entity.Tenant{
				Name:   "Domain Test Tenant",
				Domain: "domain-test.example.com",
			}
			err := tenantRepo.Create(ctx, tenant)
			require.NoError(t, err)

			req := httptest.NewRequest(http.MethodGet, "/api/v1/tenants/by-domain?domain="+tenant.Domain, nil)
			resp, err := app.Test(req, -1)
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)
		})

		// Test 3: Verify domain
		t.Run("Verify Domain", func(t *testing.T) {
			reqBody := map[string]interface{}{
				"domain": "verify-test.example.com",
			}
			body, _ := json.Marshal(reqBody)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/tenants/verify-domain", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			resp, err := app.Test(req, -1)
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)
		})
	})
}

// TestTenantRepository_Integration tests tenant repository
func TestTenantRepository_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testcontainers.WithTestContainers(t, func(ctx context.Context, tc *testcontainers.TestContainers) {
		repo := repository.NewTenantRepository(tc.PostgresPool)

		tenant := &entity.Tenant{
			Name:   "Repo Integration Test",
			Domain: "repo-test.example.com",
		}

		err := repo.Create(ctx, tenant)
		require.NoError(t, err)
		require.NotEqual(t, uuid.Nil, tenant.ID)

		found, err := repo.GetByID(ctx, tenant.ID)
		require.NoError(t, err)
		assert.Equal(t, tenant.Name, found.Name)

		found, err = repo.GetByDomain(ctx, tenant.Domain)
		require.NoError(t, err)
		assert.Equal(t, tenant.ID, found.ID)
	})
}