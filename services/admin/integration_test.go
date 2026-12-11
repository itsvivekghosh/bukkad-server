//go:build integration
package admin
package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bhukkad/admin/internal/entity"
	"github.com/bhukkad/admin/internal/repository"
	"github.com/bhukkad/admin/internal/service"
	"github.com/bhukkad/platform/testcontainers"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestAdminService_Integration tests the admin service
func TestAdminService_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testcontainers.WithTestContainers(t, func(ctx context.Context, tc *testcontainers.TestContainers) {
		// Setup repositories
		tenantRepo := repository.NewTenantRepository(tc.PostgresPool)
		auditRepo := repository.NewAuditRepository(tc.PostgresPool)

		// Setup services
		adminSvc := service.NewAdminService(tenantRepo, auditRepo, tc.RedisClient)

		app := fiber.New()

		// Test 1: Create tenant
		t.Run("Create Tenant", func(t *testing.T) {
			reqBody := map[string]interface{}{
				"name":  "Integration Test Tenant",
				"domain": "test.example.com",
			}
			body, _ := json.Marshal(reqBody)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/tenants", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			resp, err := app.Test(req, -1)
			require.NoError(t, err)
			assert.Equal(t, http.StatusCreated, resp.StatusCode)

			var result map[string]interface{}
			json.NewDecoder(resp.Body).Decode(&result)
			assert.NotEmpty(t, result["id"])
			assert.Equal(t, "Integration Test Tenant", result["name"])
		})

		// Test 2: Get tenant
		t.Run("Get Tenant", func(t *testing.T) {
			tenant := &entity.Tenant{
				Name:   "Test Tenant",
				Domain: "get-test.example.com",
			}
			err := tenantRepo.Create(ctx, tenant)
			require.NoError(t, err)

			req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/tenants/"+tenant.ID.String(), nil)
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
			Name:   "Integration Test Tenant",
			Domain: "integration.example.com",
		}

		err := repo.Create(ctx, tenant)
		require.NoError(t, err)
		require.NotEqual(t, uuid.Nil, tenant.ID)

		found, err := repo.GetByID(ctx, tenant.ID)
		require.NoError(t, err)
		assert.Equal(t, tenant.Name, found.Name)
	})
}