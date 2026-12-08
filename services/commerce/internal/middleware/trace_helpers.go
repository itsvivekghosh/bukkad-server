package middleware

import "github.com/gofiber/fiber/v2"

// GetTraceID retrieves trace ID from context.
func GetTraceID(c *fiber.Ctx) string {
	if v := c.Locals("trace_id"); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// GetRequestID retrieves request ID from context.
func GetRequestID(c *fiber.Ctx) string {
	if v := c.Locals("request_id"); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// GetCorrelationID retrieves correlation ID from context.
func GetCorrelationID(c *fiber.Ctx) string {
	if v := c.Locals("correlation_id"); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}
