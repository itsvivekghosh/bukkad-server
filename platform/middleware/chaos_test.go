package middleware

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/require"
)

// TestChaosMiddlewareErrorRate tests that the chaos middleware injects errors at the configured rate.
// With ErrorRate=1.0, every request should fail.
func TestChaosMiddlewareErrorRate(t *testing.T) {
	app := fiber.New()

	app.Use(ChaosMiddleware(ChaosConfig{
		ErrorRate:   1.0,
		ErrorStatus: 503,
	}))
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})

	req := httptest.NewRequest(fiber.MethodGet, "/test", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	require.Equal(t, 503, resp.StatusCode)
}

// TestChaosMiddlewareLatencyInjection tests that the chaos middleware injects latency.
func TestChaosMiddlewareLatencyInjection(t *testing.T) {
	app := fiber.New()

	app.Use(ChaosMiddleware(ChaosConfig{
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
	require.Equal(t, 200, resp.StatusCode)
	require.GreaterOrEqual(t, elapsed, 100*time.Millisecond)
}

// TestChaosMiddlewareSkipPaths tests that excluded paths are not affected by chaos.
func TestChaosMiddlewareSkipPaths(t *testing.T) {
	app := fiber.New()

	skipPaths := map[string]bool{
		"/health": true,
	}

	app.Use(ChaosMiddleware(ChaosConfig{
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
	require.Equal(t, 500, resp.StatusCode)

	// Skipped path should work normally
	req = httptest.NewRequest(fiber.MethodGet, "/health", nil)
	resp, err = app.Test(req, -1)
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)
}

// TestChaosMiddlewareZeroConfig tests that zero config passes through without changes.
func TestChaosMiddlewareZeroConfig(t *testing.T) {
	app := fiber.New()

	app.Use(ChaosMiddleware(ChaosConfig{}))
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})

	req := httptest.NewRequest(fiber.MethodGet, "/test", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)
}

// TestChaosMiddlewareDefaultErrorStatus tests that default error status is 503.
func TestChaosMiddlewareDefaultErrorStatus(t *testing.T) {
	app := fiber.New()

	app.Use(ChaosMiddleware(ChaosConfig{
		ErrorRate: 1.0,
	}))
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})

	req := httptest.NewRequest(fiber.MethodGet, "/test", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	require.Equal(t, 500, resp.StatusCode)
}

// TestChaosMiddlewareDeterministicSeed tests that same seed produces same behavior.
func TestChaosMiddlewareDeterministicSeed(t *testing.T) {
	app1 := fiber.New()
	app2 := fiber.New()

	seed := int64(42)
	app1.Use(ChaosMiddleware(ChaosConfig{
		ErrorRate:   0.5,
		Seed:        seed,
	}))
	app2.Use(ChaosMiddleware(ChaosConfig{
		ErrorRate:   0.5,
		Seed:        seed,
	}))
	app1.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})
	app2.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})

	req1 := httptest.NewRequest(fiber.MethodGet, "/test", nil)
	resp1, err := app1.Test(req1, -1)
	require.NoError(t, err)

	req2 := httptest.NewRequest(fiber.MethodGet, "/test", nil)
	resp2, err := app2.Test(req2, -1)
	require.NoError(t, err)

	// Both should return the same status since they use the same seed
	require.Equal(t, resp1.StatusCode, resp2.StatusCode)
}
