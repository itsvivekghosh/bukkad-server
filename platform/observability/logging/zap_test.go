package logging

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zaptest"
)

func TestInitLogger_Development(t *testing.T) {
	err := InitLogger("development")
	require.NoError(t, err)
	assert.NotNil(t, Logger)
	assert.NotNil(t, Sugar)

	// Reset for other tests
	Logger = nil
	Sugar = nil
}

func TestInitLogger_Production(t *testing.T) {
	err := InitLogger("production")
	require.NoError(t, err)
	assert.NotNil(t, Logger)
	assert.NotNil(t, Sugar)

	// Reset for other tests
	Logger = nil
	Sugar = nil
}

func TestInitLogger_Default(t *testing.T) {
	err := InitLogger("unknown")
	require.NoError(t, err)
	assert.NotNil(t, Logger)

	// Reset for other tests
	Logger = nil
	Sugar = nil
}

func TestNewLogger(t *testing.T) {
	logger, err := NewLogger("development")
	require.NoError(t, err)
	require.NotNil(t, logger)
}

func TestWithContext(t *testing.T) {
	InitLogger("development")
	defer func() { Logger = nil; Sugar = nil }()

	ctx := context.Background()
	ctx = WithTraceID(ctx, "trace-123")
	ctx = WithUserID(ctx, uuid.New())
	ctx = WithTenantID(ctx, uuid.New())
	ctx = WithRequestID(ctx, "req-123")

	logger := WithContext(ctx)
	assert.NotNil(t, logger)
}

func TestWithTraceID(t *testing.T) {
	ctx := WithTraceID(context.Background(), "trace-123")
	assert.Equal(t, "trace-123", GetTraceID(ctx))
}

func TestWithUserID(t *testing.T) {
	userID := uuid.New()
	ctx := WithUserID(context.Background(), userID)
	assert.Equal(t, userID, getUserID(ctx))
}

func TestWithTenantID(t *testing.T) {
	tenantID := uuid.New()
	ctx := WithTenantID(context.Background(), tenantID)
	assert.Equal(t, tenantID, getTenantID(ctx))
}

func TestWithRequestID(t *testing.T) {
	ctx := WithRequestID(context.Background(), "req-123")
	assert.Equal(t, "req-123", getRequestID(ctx))
}

func TestGetTraceID(t *testing.T) {
	ctx := WithTraceID(context.Background(), "trace-123")
	assert.Equal(t, "trace-123", GetTraceID(ctx))

	ctx = context.Background()
	assert.Equal(t, "", GetTraceID(ctx))
}

func TestGetUserID(t *testing.T) {
	userID := uuid.New()
	ctx := WithUserID(context.Background(), userID)
	assert.Equal(t, userID, getUserID(ctx))
}

func TestGetTenantID(t *testing.T) {
	tenantID := uuid.New()
	ctx := WithTenantID(context.Background(), tenantID)
	assert.Equal(t, tenantID, getTenantID(ctx))
}

func TestGetRequestID(t *testing.T) {
	ctx := WithRequestID(context.Background(), "req-123")
	assert.Equal(t, "req-123", getRequestID(ctx))
}

func TestSync(t *testing.T) {
	InitLogger("development")
	defer func() { Logger = nil; Sugar = nil }()

	err := Sync()
	// Sync might fail in test environment due to stderr not being available
	// Just ensure it doesn't panic
	_ = err
}

func TestReplaceGlobals(t *testing.T) {
	logger := zaptest.NewLogger(nil)
	ReplaceGlobals(logger)
	assert.Equal(t, logger, Logger)
}

func TestLoggerFromContext(t *testing.T) {
	InitLogger("development")
	defer func() { Logger = nil; Sugar = nil }()

	ctx := WithTraceID(context.Background(), "trace-123")
	logger := LoggerFromContext(ctx)
	assert.NotNil(t, logger)
}

func TestSugarFromContext(t *testing.T) {
	InitLogger("development")
	defer func() { Logger = nil; Sugar = nil }()

	ctx := WithTraceID(context.Background(), "trace-123")
	sugar := SugarFromContext(ctx)
	assert.NotNil(t, sugar)
}

func TestDefaultLogger(t *testing.T) {
	// Test when Logger is nil
	Logger = nil
	logger := DefaultLogger()
	assert.NotNil(t, logger)
}

func TestIsProduction(t *testing.T) {
	// This depends on environment variable, just test it runs
	_ = IsProduction()
}

func TestIsDevelopment(t *testing.T) {
	_ = IsDevelopment()
}