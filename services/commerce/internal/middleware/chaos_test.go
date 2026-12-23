package middleware

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bhukkad/platform/middleware"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
)

// TestChaosMiddlewareErrorInjection verifies that chaos middleware injects
// errors at the configured rate.
func TestChaosMiddlewareErrorInjection(t *testing.T) {
	app := fiber.New()

	// 100% error rate - every request should fail
	app.Use(middleware.ChaosMiddleware(middleware.ChaosConfig{
		ErrorRate:   1.0,
		ErrorStatus: 503,
	}))
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})

	req := httptest.NewRequest(fiber.MethodGet, "/test", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusServiceUnavailable, resp.StatusCode)
}

// TestChaosMiddlewareLatencyInjection verifies that chaos middleware injects
// artificial latency.
func TestChaosMiddlewareLatencyInjection(t *testing.T) {
	app := fiber.New()

	// 100ms latency
	app.Use(middleware.ChaosMiddleware(middleware.ChaosConfig{
		LatencyMs: 100,
	}))
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})

	req := httptest.NewRequest(fiber.MethodGet, "/test", nil)
	start := time.Now()
	resp, err := app.Test(req, -1)
	elapsed := time.Since(start)

	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	require.GreaterOrEqual(t, elapsed, 100*time.Millisecond)
}

// TestChaosMiddlewareSkipPaths verifies that excluded paths are not affected.
func TestChaosMiddlewareSkipPaths(t *testing.T) {
	app := fiber.New()

	skipPaths := map[string]bool{
		"/health": true,
	}

	app.Use(middleware.ChaosMiddleware(middleware.ChaosConfig{
		ErrorRate:  1.0,
		SkipPaths:  skipPaths,
	}))
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.SendString("healthy")
	})

	// Non-skipped path should get injected error
	req := httptest.NewRequest(fiber.MethodGet, "/test", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusInternalServerError, resp.StatusCode)

	// Skipped path should work normally
	req2 := httptest.NewRequest(fiber.MethodGet, "/health", nil)
	resp2, err := app.Test(req2, -1)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp2.StatusCode)
}

// TestChaosMiddlewareZeroConfig verifies that zero config passes through.
func TestChaosMiddlewareZeroConfig(t *testing.T) {
	app := fiber.New()

	app.Use(middleware.ChaosMiddleware(middleware.ChaosConfig{}))
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})

	req := httptest.NewRequest(fiber.MethodGet, "/test", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
}

// TestGracefulDegradationFallbackFiber verifies the degraded response format.
func TestGracefulDegradationFallbackFiber(t *testing.T) {
	gd := middleware.NewGracefulDegradation("payment-service")

	app := fiber.New()
	app.Get("/test", func(c *fiber.Ctx) error {
		return gd.FallbackFiber(c)
	})

	req := httptest.NewRequest(fiber.MethodGet, "/test", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusServiceUnavailable, resp.StatusCode)
	require.Equal(t, "30", resp.Header.Get("Retry-After"))
	require.Equal(t, "true", resp.Header.Get("X-Degraded"))
	require.Equal(t, "payment-service", resp.Header.Get("X-Service"))
}

// TestGracefulDegradationCircuitBreakerMiddleware verifies the circuit breaker
// middleware returns degraded response when circuit is open.
func TestGracefulDegradationCircuitBreakerMiddleware(t *testing.T) {
	circuitOpen := true

	cbm := middleware.NewCircuitBreakerFallbackMiddleware("order-service", func() bool {
		return circuitOpen
	})

	app := fiber.New()
	app.Use(cbm.Middleware())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})

	req := httptest.NewRequest(fiber.MethodGet, "/test", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusServiceUnavailable, resp.StatusCode)

	// When circuit is closed, requests should pass through
	circuitOpen = false
	req2 := httptest.NewRequest(fiber.MethodGet, "/test", nil)
	resp2, err := app.Test(req2, -1)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp2.StatusCode)
}
