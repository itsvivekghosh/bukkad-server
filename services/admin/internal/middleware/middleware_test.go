package middleware

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace"

	"github.com/bhukkad/admin/pkg/logger"
)

func newTestLogger() *logger.Logger {
	return logger.New(logger.Config{Level: "info", Format: "json", Output: "stderr"})
}

func newTestApp() *fiber.App {
	return fiber.New()
}

func makeRequest(app *fiber.App, method, path string, headers map[string]string) (*http.Response, error) {
	req := httptest.NewRequest(method, path, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return app.Test(req)
}

// ===== AuthMiddleware =====

func TestNewAuthMiddleware(t *testing.T) {
	log := newTestLogger()
	mw := NewAuthMiddleware(AuthConfig{Secret: "secret", Issuer: "iss", Audience: "aud"}, log)
	assert.NotNil(t, mw)
	assert.Equal(t, "secret", mw.secret)
	assert.Equal(t, "iss", mw.issuer)
	assert.Equal(t, "aud", mw.audience)
	assert.False(t, mw.optional)
	assert.Same(t, log, mw.log)
}

func TestAuthMiddleware_Handler_SkipPath(t *testing.T) {
	log := newTestLogger()
	mw := NewAuthMiddleware(AuthConfig{Secret: "secret", SkipPaths: []string{"/skip"}}, log)
	app := newTestApp()
	app.Use(mw.Handler())
	app.Get("/skip", func(c *fiber.Ctx) error { return c.SendString("ok") })

	resp, err := makeRequest(app, "GET", "/skip", nil)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestAuthMiddleware_Handler_HealthMetrics(t *testing.T) {
	log := newTestLogger()
	mw := NewAuthMiddleware(AuthConfig{Secret: "secret"}, log)
	app := newTestApp()
	app.Use(mw.Handler())
	app.Get("/health", func(c *fiber.Ctx) error { return c.SendString("ok") })
	app.Get("/metrics", func(c *fiber.Ctx) error { return c.SendString("ok") })

	resp, err := makeRequest(app, "GET", "/health", nil)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)

	resp, err = makeRequest(app, "GET", "/metrics", nil)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestAuthMiddleware_Handler_MissingAuth(t *testing.T) {
	log := newTestLogger()
	mw := NewAuthMiddleware(AuthConfig{Secret: "secret"}, log)
	app := newTestApp()
	app.Use(mw.Handler())
	app.Get("/api", func(c *fiber.Ctx) error { return c.SendString("ok") })

	resp, err := makeRequest(app, "GET", "/api", nil)
	require.NoError(t, err)
	assert.Equal(t, 401, resp.StatusCode)
}

func TestAuthMiddleware_Handler_MissingAuth_Optional(t *testing.T) {
	log := newTestLogger()
	mw := NewAuthMiddleware(AuthConfig{Secret: "secret", OptionalAuth: true}, log)
	app := newTestApp()
	app.Use(mw.Handler())
	app.Get("/api", func(c *fiber.Ctx) error { return c.SendString("ok") })

	resp, err := makeRequest(app, "GET", "/api", nil)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestAuthMiddleware_Handler_InvalidFormat(t *testing.T) {
	log := newTestLogger()
	mw := NewAuthMiddleware(AuthConfig{Secret: "secret"}, log)
	app := newTestApp()
	app.Use(mw.Handler())
	app.Get("/api", func(c *fiber.Ctx) error { return c.SendString("ok") })

	resp, err := makeRequest(app, "GET", "/api", map[string]string{"Authorization": "InvalidFormat"})
	require.NoError(t, err)
	assert.Equal(t, 401, resp.StatusCode)
}

func TestAuthMiddleware_Handler_ValidToken(t *testing.T) {
	log := newTestLogger()
	mw := NewAuthMiddleware(AuthConfig{Secret: "secret", Issuer: "iss", Audience: "aud"}, log)
	app := newTestApp()
	app.Use(mw.Handler())
	app.Get("/api", func(c *fiber.Ctx) error {
		uid := GetUserID(c)
		claims := GetClaims(c)
		assert.NotNil(t, claims)
		assert.Equal(t, "user-123", claims.Subject)
		assert.Equal(t, "user-123", uid)
		return c.SendString("ok")
	})

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   "user-123",
		Issuer:    "iss",
		Audience:  []string{"aud"},
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	})
	tokenString, _ := token.SignedString([]byte("secret"))

	resp, err := makeRequest(app, "GET", "/api", map[string]string{"Authorization": "Bearer " + tokenString})
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestAuthMiddleware_Handler_InvalidToken(t *testing.T) {
	log := newTestLogger()
	mw := NewAuthMiddleware(AuthConfig{Secret: "secret"}, log)
	app := newTestApp()
	app.Use(mw.Handler())
	app.Get("/api", func(c *fiber.Ctx) error { return c.SendString("ok") })

	resp, err := makeRequest(app, "GET", "/api", map[string]string{"Authorization": "Bearer invalid.token.string"})
	require.NoError(t, err)
	assert.Equal(t, 401, resp.StatusCode)
}

func TestGetUserID(t *testing.T) {
	app := newTestApp()
	app.Get("/test", func(c *fiber.Ctx) error {
		c.Locals("user_id", "user-456")
		uid := GetUserID(c)
		assert.Equal(t, "user-456", uid)
		return c.SendString("ok")
	})

	resp, err := makeRequest(app, "GET", "/test", nil)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestGetUserID_NotSet(t *testing.T) {
	app := newTestApp()
	app.Get("/test", func(c *fiber.Ctx) error {
		uid := GetUserID(c)
		assert.Equal(t, "", uid)
		return c.SendString("ok")
	})

	resp, err := makeRequest(app, "GET", "/test", nil)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestGetClaims(t *testing.T) {
	app := newTestApp()
	app.Get("/test", func(c *fiber.Ctx) error {
		c.Locals("claims", &jwt.RegisteredClaims{Subject: "user-789"})
		claims := GetClaims(c)
		require.NotNil(t, claims)
		assert.Equal(t, "user-789", claims.Subject)
		return c.SendString("ok")
	})

	resp, err := makeRequest(app, "GET", "/test", nil)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestGetClaims_NotSet(t *testing.T) {
	app := newTestApp()
	app.Get("/test", func(c *fiber.Ctx) error {
		claims := GetClaims(c)
		assert.Nil(t, claims)
		return c.SendString("ok")
	})

	resp, err := makeRequest(app, "GET", "/test", nil)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

// ===== ErrorHandlerMiddleware =====

func TestNewErrorHandlerMiddleware(t *testing.T) {
	log := newTestLogger()
	mw := NewErrorHandlerMiddleware(log)
	assert.NotNil(t, mw)
	assert.Same(t, log, mw.log)
}

// ===== RecoverMiddleware =====

func TestNewRecoverMiddleware(t *testing.T) {
	log := newTestLogger()
	mw := NewRecoverMiddleware(log)
	assert.NotNil(t, mw)
	assert.Same(t, log, mw.log)
}

func TestRecoverMiddleware_Handler_Panic(t *testing.T) {
	log := newTestLogger()
	mw := NewRecoverMiddleware(log)
	app := newTestApp()
	app.Use(mw.Handler())
	app.Get("/panic", func(c *fiber.Ctx) error {
		panic("test panic")
	})

	resp, err := makeRequest(app, "GET", "/panic", nil)
	require.NoError(t, err)
	assert.Equal(t, 500, resp.StatusCode)
}

func TestRecoverMiddleware_Handler_NoPanic(t *testing.T) {
	log := newTestLogger()
	mw := NewRecoverMiddleware(log)
	app := newTestApp()
	app.Use(mw.Handler())
	app.Get("/ok", func(c *fiber.Ctx) error { return c.SendString("ok") })

	resp, err := makeRequest(app, "GET", "/ok", nil)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

// ===== TimeoutMiddleware =====

func TestNewTimeoutMiddleware(t *testing.T) {
	mw := NewTimeoutMiddleware(5000)
	assert.NotNil(t, mw)
	assert.Equal(t, 5000, mw.timeoutMs)
}

func TestTimeoutMiddleware_Handler(t *testing.T) {
	mw := NewTimeoutMiddleware(5000)
	app := newTestApp()
	app.Use(mw.Handler())
	app.Get("/api", func(c *fiber.Ctx) error { return c.SendString("ok") })

	resp, err := makeRequest(app, "GET", "/api", nil)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestWithDeadline_DeadlineFromContext(t *testing.T) {
	ctx := context.Background()
	deadline := time.Now().Add(time.Second)
	ctx = withDeadline(ctx, deadline)
	d, ok := DeadlineFromContext(ctx)
	require.True(t, ok)
	assert.True(t, d.Equal(deadline))
}

func TestDeadlineFromContext_NotSet(t *testing.T) {
	ctx := context.Background()
	_, ok := DeadlineFromContext(ctx)
	assert.False(t, ok)
}

// ===== MetricsMiddleware =====

func TestNewMetricsMiddleware(t *testing.T) {
	log := newTestLogger()
	mw := NewMetricsMiddleware(log)
	assert.NotNil(t, mw)
	assert.Same(t, log, mw.log)
}

func TestMetricsMiddleware_Handler(t *testing.T) {
	log := newTestLogger()
	mw := NewMetricsMiddleware(log)
	app := newTestApp()
	app.Use(mw.Handler())
	app.Get("/api", func(c *fiber.Ctx) error { return c.SendString("ok") })

	resp, err := makeRequest(app, "GET", "/api", nil)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestMetricsHandler(t *testing.T) {
	app := newTestApp()
	app.Get("/metrics", MetricsHandler())

	resp, err := makeRequest(app, "GET", "/metrics", nil)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
	bodyBytes, _ := io.ReadAll(resp.Body)
	assert.Contains(t, string(bodyBytes), "http_requests_total")
	assert.Contains(t, string(bodyBytes), "http_request_duration_seconds")
}

// ===== TracingMiddleware =====

func TestNewTracingMiddleware(t *testing.T) {
	log := newTestLogger()
	tracer := trace.NewNoopTracerProvider().Tracer("test")
	mw := NewTracingMiddleware(tracer, log)
	assert.NotNil(t, mw)
	assert.Same(t, log, mw.log)
}

func TestTracingMiddleware_Handler(t *testing.T) {
	log := newTestLogger()
	tracer := trace.NewNoopTracerProvider().Tracer("test")
	mw := NewTracingMiddleware(tracer, log)
	app := newTestApp()
	app.Use(mw.Handler())
	app.Get("/api", func(c *fiber.Ctx) error { return c.SendString("ok") })

	resp, err := makeRequest(app, "GET", "/api", nil)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestSpanFromContext(t *testing.T) {
	ctx := context.Background()
	span := SpanFromContext(ctx)
	assert.NotNil(t, span)
}

func TestWithSpan(t *testing.T) {
	tracer := trace.NewNoopTracerProvider().Tracer("test")
	ctx := context.Background()
	err := WithSpan(ctx, tracer, "test-op", func(ctx context.Context, span trace.Span) error {
		assert.NotNil(t, span)
		return nil
	})
	require.NoError(t, err)
}

func TestAddSpanAttribute(t *testing.T) {
	ctx := context.Background()
	AddSpanAttribute(ctx, "key", "value")
	// Should not panic even without a span
}

// ===== RequestLoggingMiddleware =====

func TestNewRequestLoggingMiddleware(t *testing.T) {
	log := newTestLogger()
	mw := NewRequestLoggingMiddleware(log)
	assert.NotNil(t, mw)
	assert.Same(t, log, mw.log)
}

func TestRequestLoggingMiddleware_Handler(t *testing.T) {
	log := newTestLogger()
	mw := NewRequestLoggingMiddleware(log)
	app := newTestApp()
	app.Use(mw.Handler())
	app.Get("/api", func(c *fiber.Ctx) error { return c.SendString("ok") })

	resp, err := makeRequest(app, "GET", "/api", nil)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestStatusClass(t *testing.T) {
	tests := []struct {
		sc   int
		want string
	}{
		{200, "success"},
		{299, "success"},
		{300, "redirect"},
		{399, "redirect"},
		{400, "client_error"},
		{499, "client_error"},
		{500, "server_error"},
		{599, "server_error"},
		{100, "unknown"},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, statusClass(tt.sc), fmt.Sprintf("status %d", tt.sc))
	}
}

// ===== ResponseLoggingMiddleware =====

func TestNewResponseLoggingMiddleware(t *testing.T) {
	log := newTestLogger()
	mw := NewResponseLoggingMiddleware(log)
	assert.NotNil(t, mw)
	assert.Same(t, log, mw.log)
}

func TestResponseLoggingMiddleware_Handler(t *testing.T) {
	log := newTestLogger()
	mw := NewResponseLoggingMiddleware(log)
	app := newTestApp()
	app.Use(mw.Handler())
	app.Get("/api", func(c *fiber.Ctx) error { return c.SendString("ok") })

	resp, err := makeRequest(app, "GET", "/api", nil)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

// ===== TraceMiddleware =====

func TestNewTraceMiddleware(t *testing.T) {
	log := newTestLogger()
	mw := NewTraceMiddleware(log, "test-service")
	assert.NotNil(t, mw)
	assert.Equal(t, "test-service", mw.serviceName)
	assert.Same(t, log, mw.log)
}

func TestTraceMiddleware_Handler(t *testing.T) {
	log := newTestLogger()
	mw := NewTraceMiddleware(log, "test-service")
	app := newTestApp()
	app.Use(mw.Handler())
	app.Get("/api", func(c *fiber.Ctx) error { return c.SendString("ok") })

	resp, err := makeRequest(app, "GET", "/api", nil)
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestGenerateID(t *testing.T) {
	id1 := generateID()
	id2 := generateID()
	assert.NotEmpty(t, id1)
	assert.NotEqual(t, id1, id2)
	assert.Equal(t, 32, len(id1))
}

func TestExtractTraceID(t *testing.T) {
	id := extractTraceID("00-1234567890abcdef-1234567890abcdef-01")
	assert.Equal(t, "1234567890abcdef", id)

	id = extractTraceID("invalid")
	assert.NotEmpty(t, id)
	assert.Equal(t, 32, len(id))
}

func TestValidateID(t *testing.T) {
	assert.Equal(t, "valid-id", validateID("valid-id"))
	assert.NotEmpty(t, validateID(""))
	assert.NotEmpty(t, validateID(strings.Repeat("a", 200)))
	assert.Equal(t, "short", validateID("short"))
}

func TestClientIP(t *testing.T) {
	app := newTestApp()
	app.Get("/ip", func(c *fiber.Ctx) error {
		ip := clientIP(c)
		assert.NotEmpty(t, ip)
		return c.SendString(ip)
	})

	resp, err := makeRequest(app, "GET", "/ip", map[string]string{"X-Forwarded-For": "1.2.3.4, 5.6.7.8"})
	require.NoError(t, err)
	assert.Equal(t, 200, resp.StatusCode)
	bodyBytes, _ := io.ReadAll(resp.Body)
	assert.Equal(t, "1.2.3.4", strings.TrimSpace(string(bodyBytes)))
}
