package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"net"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/bhukkad/commerce/pkg/logger"
)

type TraceMiddleware struct { log *logger.Logger; serviceName string }
func NewTraceMiddleware(log *logger.Logger, serviceName string) *TraceMiddleware { return &TraceMiddleware{log: log, serviceName: serviceName} }
func (m *TraceMiddleware) Handler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		requestID := c.Get("X-Request-ID"); if requestID == "" { requestID = generateID() }
		traceID := c.Get("traceparent"); if traceID == "" { traceID = generateID() } else { traceID = extractTraceID(traceID) }
		correlationID := c.Get("X-Correlation-ID"); if correlationID == "" { correlationID = requestID }
		requestID = validateID(requestID); traceID = validateID(traceID); correlationID = validateID(correlationID)
		ctx := c.UserContext()
		ctx = logger.SetRequestID(ctx, requestID); ctx = logger.SetTraceID(ctx, traceID); ctx = logger.SetCorrelationID(ctx, correlationID); ctx = logger.SetService(ctx, m.serviceName)
		c.SetUserContext(ctx)
		c.Set("X-Request-ID", requestID); c.Set("X-Trace-ID", traceID); c.Set("X-Correlation-ID", correlationID)
		c.Locals("request_start_time", time.Now())
		m.log.InfoContext(ctx, "http_request_received", "trace_id", traceID, "request_id", requestID, "correlation_id", correlationID, "method", c.Method(), "route", c.Route().Path, "path", c.Path(), "content_type", c.Get("Content-Type"), "request_size_bytes", len(c.Body()), "remote_ip", clientIP(c), "user_agent", c.Get("User-Agent"))
		return c.Next()
	}
}
func generateID() string { id := make([]byte, 16); rand.Read(id); return hex.EncodeToString(id) }
func extractTraceID(traceparent string) string { parts := strings.Split(traceparent, "-"); if len(parts) >= 2 { return parts[1] }; return generateID() }
func validateID(id string) string { if id == "" || len(id) > 128 { return generateID() }; return id }
func clientIP(c *fiber.Ctx) string {
	ip := c.Get("X-Forwarded-For"); if ip != "" { parts := strings.Split(ip, ","); return strings.TrimSpace(parts[0]) }
	ip = c.Get("X-Real-IP"); if ip != "" { return ip }
	remoteIP := c.IP(); if remoteIP != "" { if host, _, err := net.SplitHostPort(remoteIP); err == nil { return host }; return remoteIP }
	return "unknown"
}

// GetTraceIDFromCtx extracts trace ID from Fiber context.
func GetTraceIDFromCtx(c *fiber.Ctx) string { return logger.GetTraceID(c.UserContext()) }
// GetRequestIDFromCtx extracts request ID from Fiber context.
func GetRequestIDFromCtx(c *fiber.Ctx) string { return logger.GetRequestID(c.UserContext()) }
// GetCorrelationIDFromCtx extracts correlation ID from Fiber context.
func GetCorrelationIDFromCtx(c *fiber.Ctx) string { return logger.GetCorrelationID(c.UserContext()) }
