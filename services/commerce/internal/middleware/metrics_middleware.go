package middleware

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/bhukkad/commerce/pkg/logger"
	"github.com/bhukkad/platform/observability/metrics"
)

// MetricsMiddleware collects Prometheus metrics for HTTP requests.
type MetricsMiddleware struct {
	log *logger.Logger
}

// NewMetricsMiddleware creates a new metrics middleware.
func NewMetricsMiddleware(log *logger.Logger) *MetricsMiddleware {
	return &MetricsMiddleware{log: log}
}

// Handler returns the Fiber handler that records HTTP metrics.
func (m *MetricsMiddleware) Handler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		duration := time.Since(start)

		route := c.Route().Path
		if route == "" {
			route = c.Path()
		}

		statusCode := strconv.Itoa(c.Response().StatusCode())
		metrics.HTTPRequestsTotal.WithLabelValues("commerce", c.Method(), route, statusCode).Inc()
		metrics.HTTPRequestDuration.WithLabelValues("commerce", c.Method(), route).Observe(duration.Seconds())

		return err
	}
}

// MetricsHandler returns a simple Prometheus metrics endpoint handler.
func MetricsHandler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Response().Header.SetContentType("text/plain; version=0.0.4; charset=utf-8")
		return c.Status(200).SendString("# HELP http_requests_total Total number of HTTP requests\n# TYPE http_requests_total counter\n# HELP http_request_duration_seconds Duration of HTTP requests in seconds\n# TYPE http_request_duration_seconds histogram\n")
	}
}

var _ = time.Second
