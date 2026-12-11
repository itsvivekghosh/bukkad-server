//go:build integration
package auth
package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bhukkad/auth/internal/domain/entity"
	"github.com/bhukkad/auth/internal/domain/repository"
	"github.com/bhukkad/auth/internal/domain/service"
	"github.com/bhukkad/auth/internal/handler/http"
	"github.com/bhukkad/platform/testcontainers"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestAuthService_Integration tests the auth service with real database
func TestAuthService_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testcontainers.WithTestContainers(t, func(ctx context.Context, tc *testcontainers.TestContainers) {
		// Setup repositories
		userRepo := repository.NewUserRepository(tc.PostgresPool)
		sessionRepo := repository.NewSessionRepository(tc.PostgresPool)

		// Setup services
		authSvc := service.NewAuthService(userRepo, sessionRepo, tc.RedisClient)

		// Setup handler
		authHandler := http.NewAuthHandler(authSvc)

		app := fiber.New()
		authHandler.RegisterRoutes(app)

		// Test 1: Register a new user
		t.Run("Register User", func(t *testing.T) {
			reqBody := map[string]interface{}{
				"email":      "auth_test@example.com",
				"password":   "password123",
				"first_name": "Auth",
				"last_name":  "Test",
			}
			body, _ := json.Marshal(reqBody)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			resp, err := app.Test(req, -1)
			require.NoError(t, err)
			assert.Equal(t, http.StatusCreated, resp.StatusCode)

			var result map[string]interface{}
			json.NewDecoder(resp.Body).Decode(&result)
			assert.NotEmpty(t, result["user_id"])
			assert.Equal(t, "auth_test@example.com", result["email"])
		})

		// Test 2: Login
		t.Run("Login User", func(t *testing.T) {
			reqBody := map[string]interface{}{
				"email":    "auth_test@example.com",
				"password": "password123",
			}
			body, _ := json.Marshal(reqBody)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			resp, err := app.Test(req, -1)
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)

			var result map[string]interface{}
			json.NewDecoder(resp.Body).Decode(&result)
			assert.NotEmpty(t, result["access_token"])
			assert.NotEmpty(t, result["refresh_token"])
		})
	})
}

// TestUserRepository_Integration tests user repository with real database
func TestUserRepository_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testcontainers.WithTestContainers(t, func(ctx context.Context, tc *testcontainers.TestContainers) {
		repo := repository.NewUserRepository(tc.PostgresPool)

		user := &entity.User{
			Email:     "auth_repo_test@example.com",
			FirstName: "Auth",
			LastName:  "Repo",
			TenantID:  uuid.New(),
		}

		err := repo.Create(ctx, user)
		require.NoError(t, err)
		require.NotEqual(t, uuid.Nil, user.ID)

		found, err := repo.GetByID(ctx, user.ID)
		require.NoError(t, err)
		assert.Equal(t, user.Email, found.Email)
	})
}