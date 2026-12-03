package logging

import (
	"context"
	"os"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Logger *zap.Logger
var Sugar *zap.SugaredLogger

func InitLogger(env string) error {
	var config zap.Config
	if env == "production" {
		config = zap.NewProductionConfig()
		config.EncoderConfig.TimeKey = "timestamp"
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	} else {
		config = zap.NewDevelopmentConfig()
		config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}

	config.DisableStacktrace = true
	config.Sampling = &zap.SamplingConfig{
		Initial:    100,
		Thereafter: 100,
	}

	logger, err := config.Build(zap.AddCallerSkip(1))
	if err != nil {
		return err
	}

	Logger = logger
	Sugar = logger.Sugar()
	return nil
}

func WithContext(ctx context.Context) *zap.Logger {
	fields := []zap.Field{}

	if traceID := getTraceID(ctx); traceID != "" {
		fields = append(fields, zap.String("trace_id", traceID))
	}

	if tenantID := getTenantID(ctx); tenantID != uuid.Nil {
		fields = append(fields, zap.String("tenant_id", tenantID.String()))
	}

	if userID := getUserID(ctx); userID != uuid.Nil {
		fields = append(fields, zap.String("user_id", userID.String()))
	}

	if requestID := getRequestID(ctx); requestID != "" {
		fields = append(fields, zap.String("request_id", requestID))
	}

	if len(fields) > 0 {
		return Logger.With(fields...)
	}
	return Logger
}

func getTraceID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if val := ctx.Value("trace_id"); val != nil {
		if s, ok := val.(string); ok {
			return s
		}
	}
	return ""
}

func getUserID(ctx context.Context) uuid.UUID {
	if ctx == nil {
		return uuid.Nil
	}
	if val := ctx.Value("user_id"); val != nil {
		if uid, ok := val.(uuid.UUID); ok {
			return uid
		}
	}
	return uuid.Nil
}

func getTenantID(ctx context.Context) uuid.UUID {
	if ctx == nil {
		return uuid.Nil
	}
	if val := ctx.Value("tenant_id"); val != nil {
		if tid, ok := val.(uuid.UUID); ok {
			return tid
		}
	}
	return uuid.Nil
}

func getRequestID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if val := ctx.Value("request_id"); val != nil {
		if s, ok := val.(string); ok {
			return s
		}
	}
	return ""
}

func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, "trace_id", traceID)
}

func WithUserID(ctx context.Context, userID uuid.UUID) context.Context {
	return context.WithValue(ctx, "user_id", userID)
}

func WithTenantID(ctx context.Context, tenantID uuid.UUID) context.Context {
	return context.WithValue(ctx, "tenant_id", tenantID)
}

func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, "request_id", requestID)
}

// GetTraceID returns the trace ID from context
func GetTraceID(ctx context.Context) string {
	return getTraceID(ctx)
}

// Sync flushes any buffered log entries
func Sync() error {
	if Logger != nil {
		return Logger.Sync()
	}
	return nil
}

// ReplaceGlobals replaces the global zap logger
func ReplaceGlobals(logger *zap.Logger) {
	zap.ReplaceGlobals(logger)
	Logger = logger
	Sugar = logger.Sugar()
}

// NewLogger creates a new logger with the given configuration
func NewLogger(env string) (*zap.Logger, error) {
	var config zap.Config
	if env == "production" {
		config = zap.NewProductionConfig()
		config.EncoderConfig.TimeKey = "timestamp"
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	} else {
		config = zap.NewDevelopmentConfig()
		config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	}

	logger, err := config.Build()
	if err != nil {
		return nil, err
	}
	return logger, nil
}

// LoggerFromContext returns a logger with context fields
func LoggerFromContext(ctx context.Context) *zap.Logger {
	return WithContext(ctx)
}

// SugarFromContext returns a sugared logger with context fields
func SugarFromContext(ctx context.Context) *zap.SugaredLogger {
	return WithContext(ctx).Sugar()
}

// Default logger for when context is not available
func DefaultLogger() *zap.Logger {
	if Logger != nil {
		return Logger
	}
	// Fallback to no-op logger
	return zap.NewNop()
}

// Environment detection
func IsProduction() bool {
	return os.Getenv("ENV") == "production"
}

func IsDevelopment() bool {
	return os.Getenv("ENV") == "development"
}