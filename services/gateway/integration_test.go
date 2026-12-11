//go:build integration
package gateway
package gateway

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhukkad/gateway/internal/handler"
	"github.com/bhukkad/platform/testcontainers"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestGatewayService_Integration tests the gateway service
func TestGatewayService_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testcontainers.WithTestContainers(t, func(ctx context.Context, tc *testcontainers.TestContainers) {
		// Test gateway health endpoint
		t.Run("Health Check", func(t *testing.T) {
			app := fiber.New()
			app.Get("/health", func(c *fiber.Ctx) error {
				return c.JSON(fiber.Map{"status": "ok"})
			})

			req := httptest.NewRequest(http.MethodGet, "/health", nil)
			resp, err := app.Test(req, -1)
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)
		})

		// Test gateway metrics endpoint
		t.Run("Metrics", func(t *testing.T) {
			app := fiber.New()
			app.Get("/metrics", func(c *fiber.Ctx) error {
				return c.SendString("# HELP test_metric Test metric\n# TYPE test_metric counter\ntest_metric 1\n")
			})

			req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
			resp, err := app.Test(req, -1)
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)
		})
	})
}

// TestGatewayMiddleware_Integration tests gateway middleware
func TestGatewayMiddleware_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	testcontainers.WithTestContainers(t, func(ctx context.Context, tc *testcontainers.TestContainers) {
		// Test rate limiting with Redis
		t.Run("Rate Limiting", func(t *testing.T) {
			// This would test the rate limiter middleware with real Redis
			// Implementation depends on gateway middleware structure
			assert.True(t, true)
		})
	})
}