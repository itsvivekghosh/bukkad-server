package logger

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNew_DefaultLevel(t *testing.T) {
	log := New(Config{Level: LevelInfo, Format: "json", Output: "stdout"})
	assert.NotNil(t, log)
	assert.NotNil(t, log.Logger)
}

func TestNew_DebugLevel(t *testing.T) {
	log := New(Config{Level: LevelDebug, Format: "json", Output: "stdout"})
	assert.NotNil(t, log)
}

func TestNew_WarnLevel(t *testing.T) {
	log := New(Config{Level: LevelWarn, Format: "json", Output: "stdout"})
	assert.NotNil(t, log)
}

func TestNew_ErrorLevel(t *testing.T) {
	log := New(Config{Level: LevelError, Format: "json", Output: "stdout"})
	assert.NotNil(t, log)
}

func TestContextKeys(t *testing.T) {
	ctx := context.Background()
	ctx = SetTraceID(ctx, "trace-123")
	ctx = SetRequestID(ctx, "req-456")
	ctx = SetCorrelationID(ctx, "corr-789")
	ctx = SetService(ctx, "test-service")
	ctx = SetOperation(ctx, "GetUser")

	assert.Equal(t, "trace-123", GetTraceID(ctx))
	assert.Equal(t, "req-456", GetRequestID(ctx))
	assert.Equal(t, "corr-789", GetCorrelationID(ctx))
	assert.Equal(t, "test-service", GetService(ctx))
	assert.Equal(t, "GetUser", GetOperation(ctx))
}

func TestContextKeys_Empty(t *testing.T) {
	ctx := context.Background()
	assert.Equal(t, "", GetTraceID(ctx))
	assert.Equal(t, "", GetRequestID(ctx))
	assert.Equal(t, "", GetCorrelationID(ctx))
	assert.Equal(t, "", GetService(ctx))
	assert.Equal(t, "", GetOperation(ctx))
}

func TestFromContext(t *testing.T) {
	base := New(Config{Level: LevelInfo, Format: "json", Output: "stdout"})
	ctx := context.Background()
	ctx = SetTraceID(ctx, "trace-123")
	ctx = SetRequestID(ctx, "req-456")

	enriched := FromContext(ctx, base)
	assert.NotNil(t, enriched)
	assert.NotSame(t, base, enriched)
}

func TestFromContext_NoFields(t *testing.T) {
	base := New(Config{Level: LevelInfo, Format: "json", Output: "stdout"})
	ctx := context.Background()

	enriched := FromContext(ctx, base)
	assert.NotNil(t, enriched)
}

func TestLogField(t *testing.T) {
	f := String("key", "value")
	assert.Equal(t, "key", f.Key)
	assert.Equal(t, "value", f.Value)

	f2 := Int("count", 42)
	assert.Equal(t, "count", f2.Key)
	assert.Equal(t, 42, f2.Value)

	f3 := Err(errors.New("test error"))
	assert.Equal(t, "error", f3.Key)
}

func TestSensitiveKeys(t *testing.T) {
	assert.True(t, SensitiveKey("password"))
	assert.True(t, SensitiveKey("PASSWORD"))
	assert.True(t, SensitiveKey("token"))
	assert.True(t, SensitiveKey("authorization"))
	assert.True(t, SensitiveKey("secret"))
	assert.False(t, SensitiveKey("name"))
	assert.False(t, SensitiveKey("email"))

	val := RedactValue("password", "secret123")
	assert.Equal(t, "[REDACTED]", val)

	val2 := RedactValue("name", "John")
	assert.Equal(t, "John", val2)
}

func TestContextLogger(t *testing.T) {
	base := New(Config{Level: LevelInfo, Format: "json", Output: "stdout"})
	ctx := context.Background()
	ctx = SetTraceID(ctx, "trace-123")
	ctx = SetRequestID(ctx, "req-456")

	cl := NewContextLogger(ctx, base)
	assert.NotNil(t, cl)
	assert.Equal(t, ctx, cl.Ctx())

	// These should not panic
	cl.Debug("debug message")
	cl.Info("info message")
	cl.Warn("warn message")
	cl.Error("error message")

	cl2 := cl.With("extra", "field")
	assert.NotNil(t, cl2)
	cl2.Info("with extra field")
}
