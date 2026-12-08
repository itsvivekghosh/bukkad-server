package middleware

import (
	"time"
	"github.com/gofiber/fiber/v2"
	"github.com/bhukkad/commerce/pkg/logger"
)

type RequestLoggingMiddleware struct{ log *logger.Logger }
func NewRequestLoggingMiddleware(log *logger.Logger) *RequestLoggingMiddleware { return &RequestLoggingMiddleware{log: log} }
func (m *RequestLoggingMiddleware) Handler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		m.log.InfoContext(c.UserContext(), "http_request_started", "trace_id", logger.GetTraceID(c.UserContext()), "request_id", logger.GetRequestID(c.UserContext()), "method", c.Method(), "route", c.Route().Path, "path", c.Path(), "content_type", c.Get("Content-Type"), "request_size_bytes", len(c.Body()), "remote_ip", c.IP(), "start_time", start.UTC().Format(time.RFC3339))
		c.Locals("request_start_time", start)
		err := c.Next()
		duration := time.Since(start)
		m.log.InfoContext(c.UserContext(), "http_request_completed", "trace_id", logger.GetTraceID(c.UserContext()), "request_id", logger.GetRequestID(c.UserContext()), "method", c.Method(), "route", c.Route().Path, "status_code", c.Response().StatusCode(), "response_size_bytes", len(c.Response().Body()), "latency_ms", duration.Milliseconds(), "status", statusClass(c.Response().StatusCode()), "error", err)
		return err
	}
}
func statusClass(sc int) string {
	switch { case sc >= 200 && sc < 300: return "success"; case sc >= 300 && sc < 400: return "redirect"; case sc >= 400 && sc < 500: return "client_error"; case sc >= 500: return "server_error"; default: return "unknown" }
}
