//go:build integration
package catalog
package catalog

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bhukkad/catalog/internal/entity"
	"github.com/bhukkad/catalog/internal/repository"
	"github.com/bhukkad/catalog/internal/service"
	"github.com/bhukkad/catalog/internal/handler"
	"github.com/bhukkad/platform/testcontainers"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCatalogService_Integration tests the catalog service with real database
func TestCatalogService_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testcontainers.WithTestContainers(t, func(ctx context.Context, tc *testcontainers.TestContainers) {
		// Setup repositories
		restaurantRepo := repository.NewRestaurantRepository(tc.PostgresPool)
		menuRepo := repository.NewMenuItemRepository(tc.PostgresPool)

		// Setup services
		catalogSvc := service.NewCatalogService(restaurantRepo, menuRepo, tc.RedisClient)

		// Setup handler
		catalogHandler := handler.NewCatalogHandler(catalogSvc, nil, nil, nil)

		app := fiber.New()
		catalogHandler.RegisterRoutes(app)

		// Test 1: Create restaurant
		t.Run("Create Restaurant", func(t *testing.T) {
			reqBody := map[string]interface{}{
				"name":        "Test Restaurant",
				"description": "Test Description",
				"address":     "123 Test St",
				"phone":       "555-1234",
			}
			body, _ := json.Marshal(reqBody)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/restaurants", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			resp, err := app.Test(req, -1)
			require.NoError(t, err)
			assert.Equal(t, http.StatusCreated, resp.StatusCode)

			var result map[string]interface{}
			json.NewDecoder(resp.Body).Decode(&result)
			assert.NotEmpty(t, result["id"])
			assert.Equal(t, "Test Restaurant", result["name"])
		})

		// Test 2: Search restaurants
		t.Run("Search Restaurants", func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/restaurants?query=test&page=1&page_size=20", nil)
			resp, err := app.Test(req, -1)
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)

			var result map[string]interface{}
			json.NewDecoder(resp.Body).Decode(&result)
			assert.Contains(t, result, "data")
		})
	})
}

// TestRestaurantRepository_Integration tests restaurant repository
func TestRestaurantRepository_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testcontainers.WithTestContainers(t, func(ctx context.Context, tc *testcontainers.TestContainers) {
		repo := repository.NewRestaurantRepository(tc.PostgresPool)

		restaurant := &entity.Restaurant{
			Name:        "Integration Test Restaurant",
			Description: "Test Description",
			Address:     "456 Test Ave",
			Phone:       "555-5678",
			TenantID:    uuid.New(),
		}

		err := repo.Create(ctx, restaurant)
		require.NoError(t, err)
		require.NotEqual(t, uuid.Nil, restaurant.ID)

		found, err := repo.GetByID(ctx, restaurant.ID)
		require.NoError(t, err)
		assert.Equal(t, restaurant.Name, found.Name)
	})
}