package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhukkad/catalog/pkg/logger"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func TestClientIP_NoHeader(t *testing.T) {
	app := fiber.New()
	app.Get("/test", func(c *fiber.Ctx) error {
		ip := clientIP(c)
		assert.NotEmpty(t, ip)
		return c.JSON(fiber.Map{"ip": ip})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestClientIP_XRealIP(t *testing.T) {
	app := fiber.New()
	app.Get("/test", func(c *fiber.Ctx) error {
		ip := clientIP(c)
		assert.NotEmpty(t, ip)
		return c.JSON(fiber.Map{"ip": ip})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Real-IP", "10.0.0.5")
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, readBody(t, resp), "10.0.0.5")
}

func TestTraceMiddleware_MultipleRequests(t *testing.T) {
	log := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})
	mw := NewTraceMiddleware(log, "test-service")

	app := fiber.New()
	app.Use(mw.Handler())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"ok": true})
	})

	requestIDs := make(map[string]bool)
	for i := 0; i < 10; i++ {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		reqID := resp.Header.Get("X-Request-ID")
		assert.NotEmpty(t, reqID)
		assert.False(t, requestIDs[reqID], "request IDs should be unique")
		requestIDs[reqID] = true
	}
}

func TestTraceMiddleware_TraceParentParsing(t *testing.T) {
	tests := []struct {
		name            string
		traceparent     string
		expectedTraceID string
	}{
		{
			name:            "valid traceparent",
			traceparent:     "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01",
			expectedTraceID: "4bf92f3577b34da6a3ce929d0e0e4736",
		},
		{
			name:            "traceparent with different version",
			traceparent:     "01-1234567890abcdef1234567890abcdef-1234567890abcdef-01",
			expectedTraceID: "1234567890abcdef1234567890abcdef",
		},
		{
			name:            "invalid format",
			traceparent:     "invalid-format",
			expectedTraceID: "",
		},
		{
			name:            "empty",
			traceparent:     "",
			expectedTraceID: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			log := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})
			mw := NewTraceMiddleware(log, "test-service")

			app := fiber.New()
			app.Use(mw.Handler())
			app.Get("/test", func(c *fiber.Ctx) error {
				return c.JSON(fiber.Map{"ok": true})
			})

			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			if tc.traceparent != "" {
				req.Header.Set("traceparent", tc.traceparent)
			}
			req.Header.Set("Content-Type", "application/json")
			resp, err := app.Test(req)
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)

			respTraceID := resp.Header.Get("X-Trace-ID")
			assert.NotEmpty(t, respTraceID)
			if tc.expectedTraceID != "" {
				assert.Equal(t, tc.expectedTraceID, respTraceID)
			}
		})
	}
}

func TestTraceMiddleware_ServiceNamePropagation(t *testing.T) {
	log := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})
	mw := NewTraceMiddleware(log, "catalog-service")

	app := fiber.New()
	app.Use(mw.Handler())
	app.Get("/test", func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		service := logger.GetService(ctx)
		assert.Equal(t, "catalog-service", service)
		return c.JSON(fiber.Map{"service": service})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var body map[string]string
	require.NoError(t, json.Unmarshal([]byte(readBody(t, resp)), &body))
	assert.Equal(t, "catalog-service", body["service"])
}

func TestTraceMiddleware_RequestIDFormat(t *testing.T) {
	log := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})
	mw := NewTraceMiddleware(log, "test-service")

	app := fiber.New()
	app.Use(mw.Handler())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"ok": true})
	})

	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		require.NoError(t, err)

		reqID := resp.Header.Get("X-Request-ID")
		assert.NotEmpty(t, reqID)
		assert.GreaterOrEqual(t, len(reqID), 8)
	}
}

func TestTraceMiddleware_ErrorHandling(t *testing.T) {
	log := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})
	mw := NewTraceMiddleware(log, "test-service")

	app := fiber.New()
	app.Use(mw.Handler())
	app.Get("/error", func(c *fiber.Ctx) error {
		return assert.AnError
	})

	req := httptest.NewRequest(http.MethodGet, "/error", nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	assert.NotEmpty(t, resp.Header.Get("X-Request-ID"))
	assert.NotEmpty(t, resp.Header.Get("X-Trace-ID"))
}

func TestTraceMiddleware_PanicRecovery(t *testing.T) {
	log := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})
	mw := NewTraceMiddleware(log, "test-service")

	app := fiber.New()
	app.Use(mw.Handler())
	app.Get("/panic", func(c *fiber.Ctx) error {
		panic("test panic")
	})

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	assert.NotEmpty(t, resp.Header.Get("X-Request-ID"))
	assert.NotEmpty(t, resp.Header.Get("X-Trace-ID"))
}

func TestTraceMiddleware_ConcurrentRequests(t *testing.T) {
	log := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})
	mw := NewTraceMiddleware(log, "test-service")

	app := fiber.New()
	app.Use(mw.Handler())
	app.Get("/test", func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		traceID := logger.GetTraceID(ctx)
		requestID := logger.GetRequestID(ctx)
		assert.NotEmpty(t, traceID)
		assert.NotEmpty(t, requestID)
		return c.JSON(fiber.Map{"ok": true})
	})

	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			req.Header.Set("Content-Type", "application/json")
			resp, err := app.Test(req)
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestMiddlewareChain_BuildsAndApplies(t *testing.T) {
	log := logger.New(logger.Config{Level: "info", Format: "json", Output: "stdout"})

	traceMw := NewTraceMiddleware(log, "test-service")
	app := fiber.New()
	app.Use(traceMw.Handler())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"ok": true})
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.NotEmpty(t, resp.Header.Get("X-Request-ID"))
}