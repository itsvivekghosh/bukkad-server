package integration

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bhukkad/commerce/pkg/logger"
	"github.com/bhukkad/commerce/internal/middleware"
)

func TestHealthLiveEndpoint(t *testing.T) {
	log := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})

	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.NewErrorHandlerMiddleware(log).Handler(),
	})
	app.Get("/health/live", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/health/live", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	body, _ := io.ReadAll(resp.Body)
	assert.Equal(t, "OK", strings.TrimSpace(string(body)))
}

func TestHealthReadyEndpoint(t *testing.T) {
	log := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})

	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.NewErrorHandlerMiddleware(log).Handler(),
	})
	app.Get("/health/ready", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	body, _ := io.ReadAll(resp.Body)
	assert.Equal(t, "OK", strings.TrimSpace(string(body)))
}

func TestMetricsEndpoint(t *testing.T) {
	log := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})

	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.NewErrorHandlerMiddleware(log).Handler(),
	})
	app.Get("/metrics", middleware.MetricsHandler())

	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	body, _ := io.ReadAll(resp.Body)
	assert.Contains(t, string(body), "http_requests_total")
	assert.Contains(t, string(body), "http_request_duration_seconds")
}

func TestTraceMiddlewarePropagation(t *testing.T) {
	log := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})

	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.NewErrorHandlerMiddleware(log).Handler(),
	})
	app.Use(middleware.NewTraceMiddleware(log, "test-service").Handler())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})

	// Test with traceparent header
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("traceparent", "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.NotEmpty(t, resp.Header.Get("X-Request-ID"))
	assert.NotEmpty(t, resp.Header.Get("X-Trace-ID"))
	assert.NotEmpty(t, resp.Header.Get("X-Correlation-ID"))
	assert.Equal(t, "4bf92f3577b34da6a3ce929d0e0e4736", resp.Header.Get("X-Trace-ID"))

	// Test without traceparent - should generate new IDs
	req = httptest.NewRequest(http.MethodGet, "/test", nil)
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.NotEmpty(t, resp.Header.Get("X-Request-ID"))
	assert.NotEmpty(t, resp.Header.Get("X-Trace-ID"))
	assert.NotEqual(t, "", resp.Header.Get("X-Request-ID"))
}

func TestAuthMiddleware(t *testing.T) {
	log := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})

	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.NewErrorHandlerMiddleware(log).Handler(),
	})
	app.Use(middleware.NewAuthMiddleware(middleware.AuthConfig{
		Secret:       "test-secret",
		SkipPaths:    []string{"/health", "/metrics"},
	}, log).Handler())
	app.Get("/test", func(c *fiber.Ctx) error {
		userID := middleware.GetUserID(c)
		return c.SendString("user:" + userID)
	})

	// Test missing auth header
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	// Test invalid auth format
	req = httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "InvalidFormat")
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	// Test invalid token
	req = httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer invalid.token.string")
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	// Test skipped path returns 404 (no handler) not 401
	req = httptest.NewRequest(http.MethodGet, "/health", nil)
	resp, err = app.Test(req)
	require.NoError(t, err)
	assert.NotEqual(t, http.StatusUnauthorized, resp.StatusCode)
}
