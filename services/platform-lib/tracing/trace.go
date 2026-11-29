package tracing

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// Span represents a tracing span.
type Span struct {
	TraceID     string    `json:"trace_id"`
	SpanID      string    `json:"span_id"`
	Name        string    `json:"name"`
	Start       time.Time `json:"start"`
	End         *time.Time `json:"end,omitempty"`
}

// Tracer is a tracing interface.
type Tracer interface {
	StartSpan(ctx context.Context, name string) (context.Context, Span)
	EndSpan(ctx context.Context, span Span, err error)
	WithAttribute(ctx context.Context, key, value string) context.Context
}

// NoopTracer is a no-op tracer implementation.
type NoopTracer struct{}

// NewNoopTracer creates a no-op tracer.
func NewNoopTracer() *NoopTracer {
	return &NoopTracer{}
}

// StartSpan starts a no-op span.
func (t *NoopTracer) StartSpan(ctx context.Context, name string) (context.Context, Span) {
	return ctx, Span{
		TraceID: "noop",
		SpanID:  "noop",
		Name:    name,
		Start:   time.Now(),
	}
}

// EndSpan ends a no-op span.
func (t *NoopTracer) EndSpan(ctx context.Context, span Span, err error) {
	// no-op
}

// WithAttribute adds an attribute to a no-op span (no-op).
func (t *NoopTracer) WithAttribute(ctx context.Context, key, value string) context.Context {
	return ctx
}

// TraceID returns the trace ID from context.
func TraceID(ctx context.Context) string {
	return ""
}

// SpanID returns the span ID from context.
func SpanID(ctx context.Context) string {
	return ""
}

// FormatTraceParent formats a traceparent header.
func FormatTraceParent(traceID, spanID string) string {
	return fmt.Sprintf("00-%s-%s-01", traceID, spanID)
}

// ParseTraceParent parses a traceparent header.
func ParseTraceParent(header string) (traceID, spanID string, ok bool) {
	if len(header) < 55 {
		return "", "", false
	}
	parts := strings.SplitN(header, "-", 4)
	if len(parts) != 4 {
		return "", "", false
	}
	return parts[1], parts[2], true
}