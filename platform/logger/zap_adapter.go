package logger

import (
	"context"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// ZapLoggerAdapter adapts the platform logger to implement zap.Logger interface
type ZapLoggerAdapter struct {
	logger *Logger
	fields []zap.Field
}

// NewZapLoggerAdapter creates a new adapter wrapping the platform logger
func NewZapLoggerAdapter(log *Logger) *ZapLoggerAdapter {
	return &ZapLoggerAdapter{
		logger: log,
		fields: []zap.Field{},
	}
}

// With returns a new logger with additional fields
func (a *ZapLoggerAdapter) With(fields ...zap.Field) *ZapLoggerAdapter {
	newFields := make([]zap.Field, len(a.fields)+len(fields))
	copy(newFields, a.fields)
	copy(newFields[len(a.fields):], fields)
	return &ZapLoggerAdapter{
		logger: a.logger,
		fields: newFields,
	}
}

// Named adds a sub-scope to the logger's name
func (a *ZapLoggerAdapter) Named(s string) *ZapLoggerAdapter {
	return a.With(zap.String("logger_name", s))
}

// WithOptions returns a logger with the given options applied
func (a *ZapLoggerAdapter) WithOptions(opts ...zap.Option) *ZapLoggerAdapter {
	return a
}

// Core returns the underlying Core
func (a *ZapLoggerAdapter) Core() zapcore.Core {
	// Return a no-op core since we use the platform logger
	return zapcore.NewNopCore()
}

// Level returns the logger's level
func (a *ZapLoggerAdapter) Level() zap.AtomicLevel {
	return zap.NewAtomicLevelAt(zap.InfoLevel)
}

// Check checks if the given level is enabled
func (a *ZapLoggerAdapter) Check(lvl zapcore.Level, msg string) *zapcore.CheckedEntry {
	return nil
}

// Sync flushes any buffered log entries
func (a *ZapLoggerAdapter) Sync() error {
	return a.logger.Shutdown()
}

// Debug logs at Debug level
func (a *ZapLoggerAdapter) Debug(msg string, fields ...zap.Field) {
	a.logWithFields(context.Background(), LevelDebug, msg, fields)
}

// Info logs at Info level
func (a *ZapLoggerAdapter) Info(msg string, fields ...zap.Field) {
	a.logWithFields(context.Background(), LevelInfo, msg, fields)
}

// Warn logs at Warn level
func (a *ZapLoggerAdapter) Warn(msg string, fields ...zap.Field) {
	a.logWithFields(context.Background(), LevelWarn, msg, fields)
}

// Error logs at Error level
func (a *ZapLoggerAdapter) Error(msg string, fields ...zap.Field) {
	a.logWithFields(context.Background(), LevelError, msg, fields)
}

// DPanic logs at DPanic level
func (a *ZapLoggerAdapter) DPanic(msg string, fields ...zap.Field) {
	a.logWithFields(context.Background(), LevelError, msg, fields)
}

// Panic logs at Panic level
func (a *ZapLoggerAdapter) Panic(msg string, fields ...zap.Field) {
	a.logWithFields(context.Background(), LevelFatal, msg, fields)
}

// Fatal logs at Fatal level
func (a *ZapLoggerAdapter) Fatal(msg string, fields ...zap.Field) {
	a.logWithFields(context.Background(), LevelFatal, msg, fields)
}

// DebugContext logs at Debug level with context
func (a *ZapLoggerAdapter) DebugContext(ctx context.Context, msg string, fields ...zap.Field) {
	a.logWithFields(ctx, LevelDebug, msg, fields)
}

// InfoContext logs at Info level with context
func (a *ZapLoggerAdapter) InfoContext(ctx context.Context, msg string, fields ...zap.Field) {
	a.logWithFields(ctx, LevelInfo, msg, fields)
}

// WarnContext logs at Warn level with context
func (a *ZapLoggerAdapter) WarnContext(ctx context.Context, msg string, fields ...zap.Field) {
	a.logWithFields(ctx, LevelWarn, msg, fields)
}

// ErrorContext logs at Error level with context
func (a *ZapLoggerAdapter) ErrorContext(ctx context.Context, msg string, fields ...zap.Field) {
	a.logWithFields(ctx, LevelError, msg, fields)
}

// DPanicContext logs at DPanic level with context
func (a *ZapLoggerAdapter) DPanicContext(ctx context.Context, msg string, fields ...zap.Field) {
	a.logWithFields(ctx, LevelError, msg, fields)
}

// PanicContext logs at Panic level with context
func (a *ZapLoggerAdapter) PanicContext(ctx context.Context, msg string, fields ...zap.Field) {
	a.logWithFields(ctx, LevelFatal, msg, fields)
}

// FatalContext logs at Fatal level with context
func (a *ZapLoggerAdapter) FatalContext(ctx context.Context, msg string, fields ...zap.Field) {
	a.logWithFields(ctx, LevelFatal, msg, fields)
}

// logWithFields logs a message with zap fields converted to platform logger args
func (a *ZapLoggerAdapter) logWithFields(ctx context.Context, level Level, msg string, zapFields []zap.Field) {
	// Convert all fields to platform logger args
	args := a.zapFieldsToArgs(a.fields)
	args = append(args, a.zapFieldsToArgs(zapFields)...)

	// Create a logger with the accumulated fields
	log := a.logger
	if len(args) > 0 {
		log = a.logger.With(args...)
	}

	// Log at the appropriate level
	switch level {
	case LevelDebug:
		log.DebugContext(ctx, msg)
	case LevelInfo:
		log.InfoContext(ctx, msg)
	case LevelWarn:
		log.WarnContext(ctx, msg)
	case LevelError:
		log.ErrorContext(ctx, msg)
	case LevelFatal:
		log.FatalContext(ctx, msg)
	}
}

// zapFieldsToArgs converts zap fields to platform logger args
func (a *ZapLoggerAdapter) zapFieldsToArgs(fields []zap.Field) []any {
	args := make([]any, 0, len(fields)*2)
	for _, f := range fields {
		key := f.Key
		val := f.Interface
		args = append(args, key, val)
	}
	return args
}

// Sugar returns a SugaredLogger (not fully implemented)
func (a *ZapLoggerAdapter) Sugar() *zap.SugaredLogger {
	// Return a no-op sugared logger
	return zap.NewNop().Sugar()
}

// ZapLoggerAdapter implements the zapcore.Core interface methods for compatibility
// Note: zap.Logger is a concrete type, not an interface, so we cannot implement it directly.
// This adapter provides zap-compatible logging methods for use where zap.Logger is expected.