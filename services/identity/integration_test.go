//go:build integration

package identity

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bhukkad/identity/internal/domain/entity"
	"github.com/bhukkad/identity/internal/domain/repository"
	"github.com/bhukkad/identity/internal/domain/service"
	"github.com/bhukkad/identity/internal/handler/http"
	"github.com/bhukkad/platform/testcontainers"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIdentityService_Integration tests the identity service with real database
func TestIdentityService_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testcontainers.WithTestContainers(t, func(ctx context.Context, tc *testcontainers.TestContainers) {
		// Setup repositories
		userRepo := repository.NewUserRepository(tc.PostgresPool)
		sessionRepo := repository.NewSessionRepository(tc.PostgresPool)

		// Setup services
		identitySvc := service.NewIdentityService(userRepo, sessionRepo, tc.RedisClient)

		// Setup handler
		authHandler := http.NewAuthHandler(identitySvc, nil)

		app := fiber.New()
		authHandler.RegisterRoutes(app)

		// Test 1: Register a new user
		t.Run("Register User", func(t *testing.T) {
			reqBody := map[string]interface{}{
				"email":      "test@example.com",
				"password":   "password123",
				"first_name": "John",
				"last_name":  "Doe",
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
			assert.Equal(t, "test@example.com", result["email"])
		})

		// Test 2: Login with registered user
		t.Run("Login User", func(t *testing.T) {
			reqBody := map[string]interface{}{
				"email":    "test@example.com",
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

		// Test 3: Get user profile
		t.Run("Get User Profile", func(t *testing.T) {
			// First login to get token
			reqBody := map[string]interface{}{
				"email":    "test@example.com",
				"password": "password123",
			}
			body, _ := json.Marshal(reqBody)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			resp, _ := app.Test(req, -1)
			var loginResult map[string]interface{}
			json.NewDecoder(resp.Body).Decode(&loginResult)
			accessToken := loginResult["access_token"].(string)

			// Get profile
			req = httptest.NewRequest(http.MethodGet, "/api/v1/users/profile", nil)
			req.Header.Set("Authorization", "Bearer "+accessToken)
			resp, err := app.Test(req, -1)
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)

			var profile map[string]interface{}
			json.NewDecoder(resp.Body).Decode(&profile)
			assert.Equal(t, "test@example.com", profile["email"])
			assert.Equal(t, "John", profile["first_name"])
		})

		// Test 4: Refresh token
		t.Run("Refresh Token", func(t *testing.T) {
			// First login to get refresh token
			reqBody := map[string]interface{}{
				"email":    "test@example.com",
				"password": "password123",
			}
			body, _ := json.Marshal(reqBody)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			resp, _ := app.Test(req, -1)
			var loginResult map[string]interface{}
			json.NewDecoder(resp.Body).Decode(&loginResult)
			refreshToken := loginResult["refresh_token"].(string)

			// Refresh token
			reqBody = map[string]interface{}{
				"refresh_token": refreshToken,
			}
			body, _ = json.Marshal(reqBody)
			req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			resp, err := app.Test(req, -1)
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)

			var result map[string]interface{}
			json.NewDecoder(resp.Body).Decode(&result)
			assert.NotEmpty(t, result["access_token"])
		})

		// Test 5: Logout
		t.Run("Logout", func(t *testing.T) {
			reqBody := map[string]interface{}{
				"email":    "test@example.com",
				"password": "password123",
			}
			body, _ := json.Marshal(reqBody)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			resp, _ := app.Test(req, -1)
			var loginResult map[string]interface{}
			json.NewDecoder(resp.Body).Decode(&loginResult)
			accessToken := loginResult["access_token"].(string)

			// Logout
			req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/logout", nil)
			req.Header.Set("Authorization", "Bearer "+accessToken)
			resp, err := app.Test(req, -1)
			require.NoError(t, err)
			assert.Equal(t, http.StatusNoContent, resp.StatusCode)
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

		// Create user
		user := &entity.User{
			Email:     "repo_test@example.com",
			FirstName: "Repo",
			LastName:  "Test",
			TenantID:  uuid.New(),
		}

		err := repo.Create(ctx, user)
		require.NoError(t, err)
		require.NotEqual(t, uuid.Nil, user.ID)

		// Get by ID
		found, err := repo.GetByID(ctx, user.ID)
		require.NoError(t, err)
		assert.Equal(t, user.Email, found.Email)

		// Get by email
		found, err = repo.GetByEmail(ctx, user.Email)
		require.NoError(t, err)
		assert.Equal(t, user.ID, found.ID)

		// Update user
		user.FirstName = "Updated"
		err = repo.Update(ctx, user)
		require.NoError(t, err)

		found, err = repo.GetByID(ctx, user.ID)
		require.NoError(t, err)
		assert.Equal(t, "Updated", found.FirstName)

		// Delete user
		err = repo.Delete(ctx, user.ID)
		require.NoError(t, err)

		_, err = repo.GetByID(ctx, user.ID)
		assert.Error(t, err)
	})
}

// TestSessionRepository_Integration tests session repository
func TestSessionRepository_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testcontainers.WithTestContainers(t, func(ctx context.Context, tc *testcontainers.TestContainers) {
		sessionRepo := repository.NewSessionRepository(tc.PostgresPool)

		userID := uuid.New()
		tenantID := uuid.New()

		session := &entity.Session{
			UserID:       userID,
			TenantID:     tenantID,
			AccessToken:  "access_token_" + uuid.New().String(),
			RefreshToken: "refresh_token_" + uuid.New().String(),
			ExpiresAt:    time.Now().Add(24 * time.Hour),
			UserAgent:    "test-agent",
			IPAddress:    "127.0.0.1",
		}

		err := sessionRepo.Create(ctx, session)
		require.NoError(t, err)
		require.NotEqual(t, uuid.Nil, session.ID)

		// Get by access token
		found, err := sessionRepo.GetByAccessToken(ctx, session.AccessToken)
		require.NoError(t, err)
		assert.Equal(t, session.ID, found.ID)

		// Get by refresh token
		found, err = sessionRepo.GetByRefreshToken(ctx, session.RefreshToken)
		require.NoError(t, err)
		assert.Equal(t, session.ID, found.ID)

		// Revoke session
		err = sessionRepo.Revoke(ctx, session.ID)
		require.NoError(t, err)

		// Verify revoked
		found, err = sessionRepo.GetByID(ctx, session.ID)
		require.NoError(t, err)
		assert.NotNil(t, found.RevokedAt)
	})
}