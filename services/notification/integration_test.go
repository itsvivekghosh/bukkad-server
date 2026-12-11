//go:build integration
package notification
package notification

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bhukkad/notification/internal/entity"
	"github.com/bhukkad/notification/internal/repository"
	"github.com/bhukkad/notification/internal/service"
	"github.com/bhukkad/platform/testcontainers"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNotificationService_Integration tests the notification service
func TestNotificationService_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testcontainers.WithTestContainers(t, func(ctx context.Context, tc *testcontainers.TestContainers) {
		// Setup repositories
		notifRepo := repository.NewNotificationRepository(tc.PostgresPool)
		templateRepo := repository.NewTemplateRepository(tc.PostgresPool)

		// Setup services
		notifSvc := service.NewNotificationService(notifRepo, templateRepo, tc.RedisClient)

		app := fiber.New()

		// Test 1: Send notification
		t.Run("Send Notification", func(t *testing.T) {
			reqBody := map[string]interface{}{
				"user_id": uuid.New().String(),
				"channel": "email",
				"template": "welcome",
				"variables": map[string]string{"name": "Test"},
			}
			body, _ := json.Marshal(reqBody)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/notifications", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			resp, err := app.Test(req, -1)
			require.NoError(t, err)
			assert.Equal(t, http.StatusCreated, resp.StatusCode)

			var result map[string]interface{}
			json.NewDecoder(resp.Body).Decode(&result)
			assert.NotEmpty(t, result["id"])
		})

		// Test 2: Get notifications
		t.Run("Get Notifications", func(t *testing.T) {
			userID := uuid.New()
			notif := &entity.Notification{
				UserID:  userID,
				Channel: "email",
				Subject: "Test",
				Body:    "Test body",
			}
			notifRepo.Create(ctx, notif)

			req := httptest.NewRequest(http.MethodGet, "/api/v1/notifications?user_id="+userID.String()+"&limit=20&offset=0", nil)
			resp, err := app.Test(req, -1)
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)
		})
	})
}

// TestNotificationRepository_Integration tests notification repository
func TestNotificationRepository_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testcontainers.WithTestContainers(t, func(ctx context.Context, tc *testcontainers.TestContainers) {
		repo := repository.NewNotificationRepository(tc.PostgresPool)

		notif := &entity.Notification{
			UserID:  uuid.New(),
			Channel: "email",
			Subject: "Test Subject",
			Body:    "Test Body",
		}

		err := repo.Create(ctx, notif)
		require.NoError(t, err)
		require.NotEqual(t, uuid.Nil, notif.ID)

		found, err := repo.GetByID(ctx, notif.ID)
		require.NoError(t, err)
		assert.Equal(t, notif.Subject, found.Subject)
	})
}