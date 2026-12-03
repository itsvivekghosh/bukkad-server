package logger

import (
	"context"
	"io"
	"log/slog"
	"os"
	"strings"
)

type Level string
const ( LevelDebug Level = "debug"; LevelInfo Level = "info"; LevelWarn Level = "warn"; LevelError Level = "error" )

type Config struct { Level Level `json:"level" mapstructure:"level"`; Format string `json:"format" mapstructure:"format"`; Output string `json:"output" mapstructure:"output"` }

type Logger struct { *slog.Logger }

func New(cfg Config) *Logger {
	var output io.Writer = os.Stdout
	if cfg.Output == "stderr" { output = os.Stderr }
	var handler slog.Handler
	opts := &slog.HandlerOptions{Level: slogLevel(cfg.Level)}
	if strings.EqualFold(cfg.Format, "console") { handler = slog.NewTextHandler(output, opts) } else { handler = slog.NewJSONHandler(output, opts) }
	return &Logger{Logger: slog.New(handler)}
}

func slogLevel(level Level) slog.Level {
	switch level { case LevelDebug: return slog.LevelDebug; case LevelWarn: return slog.LevelWarn; case LevelError: return slog.LevelError; default: return slog.LevelInfo }
}

func (l *Logger) InfoContext(ctx context.Context, msg string, args ...any) { l.Logger.LogAttrs(ctx, slog.LevelInfo, msg, toSlogAttrs(args...)...) }
func (l *Logger) DebugContext(ctx context.Context, msg string, args ...any) { l.Logger.LogAttrs(ctx, slog.LevelDebug, msg, toSlogAttrs(args...)...) }
func (l *Logger) WarnContext(ctx context.Context, msg string, args ...any) { l.Logger.LogAttrs(ctx, slog.LevelWarn, msg, toSlogAttrs(args...)...) }
func (l *Logger) ErrorContext(ctx context.Context, msg string, args ...any) { l.Logger.LogAttrs(ctx, slog.LevelError, msg, toSlogAttrs(args...)...) }
func (l *Logger) With(args ...any) *Logger {
	attrs := toSlogAttrs(args...)
	return &Logger{Logger: slog.New(l.Logger.Handler().WithAttrs(attrs))}
}

func toSlogAttrs(args ...any) []slog.Attr {
	attrs := make([]slog.Attr, 0, len(args)/2)
	for i := 0; i < len(args); i += 2 { if i+1 < len(args) { key, _ := args[i].(string); attrs = append(attrs, slog.Any(key, args[i+1])) } }
	return attrs
}

type TraceIDKey struct{}; type RequestIDKey struct{}; type CorrelationIDKey struct{}; type ServiceKey struct{}; type OperationKey struct{}

func SetTraceID(ctx context.Context, traceID string) context.Context { return context.WithValue(ctx, TraceIDKey{}, traceID) }
func GetTraceID(ctx context.Context) string { v, _ := ctx.Value(TraceIDKey{}).(string); return v }
func SetRequestID(ctx context.Context, requestID string) context.Context { return context.WithValue(ctx, RequestIDKey{}, requestID) }
func GetRequestID(ctx context.Context) string { v, _ := ctx.Value(RequestIDKey{}).(string); return v }
func SetCorrelationID(ctx context.Context, correlationID string) context.Context { return context.WithValue(ctx, CorrelationIDKey{}, correlationID) }
func GetCorrelationID(ctx context.Context) string { v, _ := ctx.Value(CorrelationIDKey{}).(string); return v }
func SetService(ctx context.Context, service string) context.Context { return context.WithValue(ctx, ServiceKey{}, service) }
func GetService(ctx context.Context) string { v, _ := ctx.Value(ServiceKey{}).(string); return v }
func SetOperation(ctx context.Context, operation string) context.Context { return context.WithValue(ctx, OperationKey{}, operation) }
func GetOperation(ctx context.Context) string { v, _ := ctx.Value(OperationKey{}).(string); return v }

func FromContext(ctx context.Context, base *Logger) *Logger {
	args := make([]any, 0)
	if traceID := GetTraceID(ctx); traceID != "" { args = append(args, "trace_id", traceID) }
	if requestID := GetRequestID(ctx); requestID != "" { args = append(args, "request_id", requestID) }
	if correlationID := GetCorrelationID(ctx); correlationID != "" { args = append(args, "correlation_id", correlationID) }
	if service := GetService(ctx); service != "" { args = append(args, "service", service) }
	if operation := GetOperation(ctx); operation != "" { args = append(args, "operation", operation) }
	if len(args) == 0 { return base }
	return base.With(args...)
}

// Info logs with context.
func (l *Logger) Info(ctx context.Context, msg string, args ...any) { l.InfoContext(ctx, msg, args...) }

// Error logs with context.
func (l *Logger) Error(ctx context.Context, msg string, args ...any) { l.ErrorContext(ctx, msg, args...) }

// Warn logs with context.
func (l *Logger) Warn(ctx context.Context, msg string, args ...any) { l.WarnContext(ctx, msg, args...) }

// Debug logs with context.
func (l *Logger) Debug(ctx context.Context, msg string, args ...any) { l.DebugContext(ctx, msg, args...) }
