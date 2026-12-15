package middleware

import (
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/bhukkad/commerce/pkg/logger"
)

// TracingMiddleware creates OpenTelemetry spans for HTTP requests.
type TracingMiddleware struct {
	tracer trace.Tracer
	log    *logger.Logger
}

// NewTracingMiddleware creates a new tracing middleware.
func NewTracingMiddleware(tracer trace.Tracer, log *logger.Logger) *TracingMiddleware {
	return &TracingMiddleware{tracer: tracer, log: log}
}

// Handler returns the Fiber handler that creates spans for HTTP requests.
func (m *TracingMiddleware) Handler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		traceID := logger.GetTraceID(ctx)

		ctx, span := m.tracer.Start(
			ctx,
			c.Method()+" "+c.Route().Path,
			trace.WithAttributes(
				attribute.String("http.method", c.Method()),
				attribute.String("http.route", c.Route().Path),
				attribute.String("http.path", c.Path()),
				attribute.String("trace_id", traceID),
			),
		)
		defer span.End()

		c.SetUserContext(ctx)

		start := time.Now()
		err := c.Next()
		duration := time.Since(start)

		span.SetAttributes(
			attribute.Int("http.status_code", c.Response().StatusCode()),
			attribute.Int64("http.duration_ms", duration.Milliseconds()),
		)
		if err != nil {
			span.RecordError(err)
			span.SetAttributes(attribute.String("error", err.Error()))
		}

		return err
	}
}

// SpanFromContext extracts the current span from context.
func SpanFromContext(ctx context.Context) trace.Span {
	return trace.SpanFromContext(ctx)
}

// WithSpan creates a span for a named operation and executes a function within it.
func WithSpan(ctx context.Context, tracer trace.Tracer, name string, fn func(ctx context.Context, span trace.Span) error) error {
	ctx, span := tracer.Start(ctx, name)
	defer span.End()
	return fn(ctx, span)
}

// AddSpanAttribute adds an attribute to the current span.
func AddSpanAttribute(ctx context.Context, key string, value interface{}) {
	if span := trace.SpanFromContext(ctx); span != nil && span.IsRecording() {
		span.SetAttributes(attribute.String(key, fmt.Sprintf("%v", value)))
	}
}

var _ = otel.GetTracerProvider
