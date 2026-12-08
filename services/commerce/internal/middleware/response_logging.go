package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/bhukkad/commerce/pkg/logger"
)

type ResponseLoggingMiddleware struct {
	log *logger.Logger
}

func NewResponseLoggingMiddleware(log *logger.Logger) *ResponseLoggingMiddleware {
	return &ResponseLoggingMiddleware{log: log}
}

func (m *ResponseLoggingMiddleware) Handler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		duration := time.Since(start)
		statusCode := c.Response().StatusCode()
		fields := []any{
			"trace_id", logger.GetTraceID(c.UserContext()),
			"request_id", logger.GetRequestID(c.UserContext()),
			"method", c.Method(),
			"route", c.Route().Path,
			"status_code", statusCode,
			"response_size_bytes", len(c.Response().Body()),
			"latency_ms", duration.Milliseconds(),
			"status", statusClass(statusCode),
		}
		if err != nil || statusCode >= 500 {
			m.log.ErrorContext(c.UserContext(), "http_response_error", fields...)
		} else if duration > 5*time.Second {
			m.log.WarnContext(c.UserContext(), "http_response_slow", fields...)
		} else {
			m.log.InfoContext(c.UserContext(), "http_response_sent", fields...)
		}
		return err
	}
}
