package middleware

import (
	"context"
	"strings"

	"github.com/bhukkad/platform/logger"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type traceIDKey struct{}
type spanIDKey struct{}

// CorrelationMiddleware propagates/generates X-Request-ID, X-Trace-ID and
// X-Span-ID, stores them as Fiber locals and in the request context, and
// seeds the platform logger correlation ID. Safe to apply globally.
func CorrelationMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		requestID := c.Get("X-Request-ID")
		if requestID == "" {
			requestID = uuid.NewString()
		}
		traceID := c.Get("X-Trace-ID")
		if traceID == "" {
			traceID = traceIDFromTraceparent(c.Get("Traceparent"))
		}
		if traceID == "" {
			traceID = uuid.NewString()
		}
		spanID := c.Get("X-Span-ID")
		if spanID == "" {
			spanID = uuid.NewString()[:16]
		}
		c.Set("X-Request-ID", requestID)
		c.Set("X-Trace-ID", traceID)
		c.Set("X-Span-ID", spanID)
		c.Locals("request_id", requestID)
		c.Locals("trace_id", traceID)
		c.Locals("span_id", spanID)

		ctx := c.UserContext()
		if ctx == nil {
			ctx = context.Background()
		}
		ctx = logger.SetCorrelationID(ctx, requestID)
		ctx = context.WithValue(ctx, traceIDKey{}, traceID)
		ctx = context.WithValue(ctx, spanIDKey{}, spanID)
		c.SetUserContext(ctx)
		return c.Next()
	}
}

func traceIDFromTraceparent(tp string) string {
	// W3C traceparent: version-traceid-spanid-flags
	parts := strings.Split(tp, "-")
	if len(parts) >= 2 && len(parts[1]) == 32 {
		return parts[1]
	}
	return ""
}

// TraceIDFromContext / SpanIDFromContext read correlation values set by CorrelationMiddleware.
func TraceIDFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(traceIDKey{}).(string); ok {
		return v
	}
	return ""
}

func SpanIDFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(spanIDKey{}).(string); ok {
		return v
	}
	return ""
}
