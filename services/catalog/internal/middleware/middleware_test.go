package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bhukkad/catalog/pkg/logger"
)

func TestTraceMiddleware_GenerateRequestID(t *testing.T) {
	log := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})
	mw := NewTraceMiddleware(log, "test-service")

	app := fiber.New()
	app.Use(mw.Handler())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"ok": true})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	respReqID := resp.Header.Get("X-Request-ID")
	assert.NotEmpty(t, respReqID)
}

func TestTraceMiddleware_ExtractTraceID(t *testing.T) {
	log := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})
	mw := NewTraceMiddleware(log, "test-service")

	app := fiber.New()
	app.Use(mw.Handler())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"ok": true})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("traceparent", "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01")
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	respTraceID := resp.Header.Get("X-Trace-ID")
	assert.NotEmpty(t, respTraceID)
	assert.Equal(t, "4bf92f3577b34da6a3ce929d0e0e4736", respTraceID)
}

func TestTraceMiddleware_CorrelationID(t *testing.T) {
	log := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})
	mw := NewTraceMiddleware(log, "test-service")

	app := fiber.New()
	app.Use(mw.Handler())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"ok": true})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Correlation-ID", "custom-corr-id")
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	respCorrID := resp.Header.Get("X-Correlation-ID")
	assert.Equal(t, "custom-corr-id", respCorrID)
}

func TestTraceMiddleware_ContextPropagation(t *testing.T) {
	log := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})
	mw := NewTraceMiddleware(log, "test-service")

	app := fiber.New()
	app.Use(mw.Handler())
	app.Get("/test", func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		traceID := logger.GetTraceID(ctx)
		requestID := logger.GetRequestID(ctx)
		service := logger.GetService(ctx)

		assert.NotEmpty(t, traceID)
		assert.NotEmpty(t, requestID)
		assert.Equal(t, "test-service", service)

		return c.JSON(fiber.Map{
			"trace_id":   traceID,
			"request_id": requestID,
			"service":    service,
		})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, readBody(t, resp), "test-service")
}

func TestTraceMiddleware_ValidateID(t *testing.T) {
	assert.NotEmpty(t, validateID(""))
	assert.LessOrEqual(t, len(validateID("very-long-id-that-exceeds-one-hundred-twenty-eight-characters-limit-xxxx")), 128)
	assert.Equal(t, "valid-id", validateID("valid-id"))
}

func TestExtractTraceID(t *testing.T) {
	traceID := extractTraceID("00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01")
	assert.Equal(t, "4bf92f3577b34da6a3ce929d0e0e4736", traceID)

	traceID = extractTraceID("invalid")
	assert.NotEmpty(t, traceID)

	traceID = extractTraceID("")
	assert.NotEmpty(t, traceID)
}

func TestClientIP(t *testing.T) {
	app := fiber.New()
	app.Get("/test", func(c *fiber.Ctx) error {
		ip := clientIP(c)
		assert.NotEmpty(t, ip)
		return c.JSON(fiber.Map{"ip": ip})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Forwarded-For", "192.168.1.1, 10.0.0.1")
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, readBody(t, resp), "192.168.1.1")
}

var _ = context.Background
var _ = strings.Contains
var _ = require.NoError
