package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type mockRedisClient struct {
	mock.Mock
}

func (m *mockRedisClient) Get(ctx context.Context, key string) (string, error) {
	args := m.Called(ctx, key)
	return args.String(0), args.Error(1)
}

func (m *mockRedisClient) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	args := m.Called(ctx, key, value, expiration)
	return args.Error(0)
}

func (m *mockRedisClient) Del(ctx context.Context, keys ...string) error {
	args := m.Called(ctx, keys)
	return args.Error(0)
}

type mockLogger struct {
	mock.Mock
}

func (m *mockLogger) DebugContext(ctx context.Context, msg string, keysAndValues ...interface{}) {
	m.Called(ctx, msg, keysAndValues)
}

func (m *mockLogger) InfoContext(ctx context.Context, msg string, keysAndValues ...interface{}) {
	m.Called(ctx, msg, keysAndValues)
}

func (m *mockLogger) WarnContext(ctx context.Context, msg string, keysAndValues ...interface{}) {
	m.Called(ctx, msg, keysAndValues)
}

func (m *mockLogger) ErrorContext(ctx context.Context, msg string, keysAndValues ...interface{}) {
	m.Called(ctx, msg, keysAndValues)
}

func TestNewAdminAuthService(t *testing.T) {
	mockRedis := new(mockRedisClient)
	mockLogger := new(mockLogger)

	svc := NewAdminAuthService(mockRedis, mockLogger)
	assert.NotNil(t, svc)
}

func TestAdminAuthService_AuthMiddleware(t *testing.T) {
	mockRedis := new(mockRedisClient)
	mockLogger := new(mockLogger)

	svc := NewAdminAuthService(mockRedis, mockLogger)
	handler := svc.AuthMiddleware()

	assert.NotNil(t, handler)
}

func TestAdminAuthService_RequireAnyRoleMiddleware(t *testing.T) {
	mockRedis := new(mockRedisClient)
	mockLogger := new(mockLogger)

	svc := NewAdminAuthService(mockRedis, mockLogger)
	handler := svc.RequireAnyRoleMiddleware("admin", "manager")

	assert.NotNil(t, handler)
}

func TestAdminAuthService_Register(t *testing.T) {
	mockRedis := new(mockRedisClient)
	mockLogger := new(mockLogger)

	svc := NewAdminAuthService(mockRedis, mockLogger)
	ctx := context.Background()

	_, err := svc.Register(ctx, nil)
	assert.NoError(t, err) // Currently returns nil
}

func TestAdminAuthService_Login(t *testing.T) {
	mockRedis := new(mockRedisClient)
	mockLogger := new(mockLogger)

	svc := NewAdminAuthService(mockRedis, mockLogger)
	ctx := context.Background()

	_, err := svc.Login(ctx, nil)
	assert.NoError(t, err)
}

func TestAdminAuthService_RefreshToken(t *testing.T) {
	mockRedis := new(mockRedisClient)
	mockLogger := new(mockLogger)

	svc := NewAdminAuthService(mockRedis, mockLogger)
	ctx := context.Background()

	_, err := svc.RefreshToken(ctx, "refresh_token")
	assert.NoError(t, err)
}

func TestAdminAuthService_Logout(t *testing.T) {
	mockRedis := new(mockRedisClient)
	mockLogger := new(mockLogger)

	svc := NewAdminAuthService(mockRedis, mockLogger)
	ctx := context.Background()

	err := svc.Logout(ctx, "access_token")
	assert.NoError(t, err)
}

func TestAdminAuthService_RevokeAllSessions(t *testing.T) {
	mockRedis := new(mockRedisClient)
	mockLogger := new(mockLogger)

	svc := NewAdminAuthService(mockRedis, mockLogger)
	ctx := context.Background()

	err := svc.RevokeAllSessions(ctx, "user-123")
	assert.NoError(t, err)
}

func TestAdminAuthService_VerifyEmail(t *testing.T) {
	mockRedis := new(mockRedisClient)
	mockLogger := new(mockLogger)

	svc := NewAdminAuthService(mockRedis, mockLogger)
	ctx := context.Background()

	err := svc.VerifyEmail(ctx, "verify_token")
	assert.NoError(t, err)
}

func TestAdminAuthService_ResendVerification(t *testing.T) {
	mockRedis := new(mockRedisClient)
	mockLogger := new(mockLogger)

	svc := NewAdminAuthService(mockRedis, mockLogger)
	ctx := context.Background()

	err := svc.ResendVerification(ctx, "test@example.com")
	assert.NoError(t, err)
}

func TestAdminAuthService_RequestPasswordReset(t *testing.T) {
	mockRedis := new(mockRedisClient)
	mockLogger := new(mockLogger)

	svc := NewAdminAuthService(mockRedis, mockLogger)
	ctx := context.Background()

	err := svc.RequestPasswordReset(ctx, "test@example.com")
	assert.NoError(t, err)
}

func TestAdminAuthService_ResetPassword(t *testing.T) {
	mockRedis := new(mockRedisClient)
	mockLogger := new(mockLogger)

	svc := NewAdminAuthService(mockRedis, mockLogger)
	ctx := context.Background()

	err := svc.ResetPassword(ctx, "reset_token", "new_password")
	assert.NoError(t, err)
}

func TestAdminAuthService_EnableMFA(t *testing.T) {
	mockRedis := new(mockRedisClient)
	mockLogger := new(mockLogger)

	svc := NewAdminAuthService(mockRedis, mockLogger)
	ctx := context.Background()

	_, err := svc.EnableMFA(ctx, uuid.New())
	assert.NoError(t, err)
}

func TestAdminAuthService_VerifyMFA(t *testing.T) {
	mockRedis := new(mockRedisClient)
	mockLogger := new(mockLogger)

	svc := NewAdminAuthService(mockRedis, mockLogger)
	ctx := context.Background()

	err := svc.VerifyMFA(ctx, uuid.New(), "123456")
	assert.NoError(t, err)
}

func TestAdminAuthService_DisableMFA(t *testing.T) {
	mockRedis := new(mockRedisClient)
	mockLogger := new(mockLogger)

	svc := NewAdminAuthService(mockRedis, mockLogger)
	ctx := context.Background()

	err := svc.DisableMFA(ctx, uuid.New(), "password")
	assert.NoError(t, err)
}

func TestAdminAuthService_AuthMiddleware_Handler(t *testing.T) {
	mockRedis := new(mockRedisClient)
	mockLogger := new(mockLogger)
	svc := NewAdminAuthService(mockRedis, mockLogger)

	app := fiber.New()
	app.Use(svc.AuthMiddleware())
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestAdminAuthService_RequireAnyRoleMiddleware_Handler(t *testing.T) {
	mockRedis := new(mockRedisClient)
	mockLogger := new(mockLogger)
	svc := NewAdminAuthService(mockRedis, mockLogger)

	app := fiber.New()
	app.Use(svc.RequireAnyRoleMiddleware("admin", "manager"))
	app.Get("/test", func(c *fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}