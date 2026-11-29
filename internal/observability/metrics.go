package observability

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	// HTTP metrics
	httpRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "Total number of HTTP requests",
	}, []string{"method", "path", "status"})

	httpRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_request_duration_seconds",
		Help:    "HTTP request duration in seconds",
		Buckets: prometheus.DefBuckets,
	}, []string{"method", "path", "status"})

	httpRequestsInFlight = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "http_requests_in_flight",
		Help: "Number of HTTP requests currently being processed",
	}, []string{"method", "path"})

	// Business metrics
	ordersCreated = promauto.NewCounter(prometheus.CounterOpts{
		Name: "orders_created_total",
		Help: "Total number of orders created",
	})

	ordersCompleted = promauto.NewCounter(prometheus.CounterOpts{
		Name: "orders_completed_total",
		Help: "Total number of orders completed",
	})

	ordersCancelled = promauto.NewCounter(prometheus.CounterOpts{
		Name: "orders_cancelled_total",
		Help: "Total number of orders cancelled",
	})

	// Database metrics
	dbQueryDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "db_query_duration_seconds",
		Help:    "Database query duration in seconds",
		Buckets: prometheus.DefBuckets,
	}, []string{"query", "status"})

	// Cache metrics
	cacheHits = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "cache_hits_total",
		Help: "Total number of cache hits",
	}, []string{"cache"})

	cacheMisses = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "cache_misses_total",
		Help: "Total number of cache misses",
	}, []string{"cache"})

	// Outbox metrics
	outboxEventsPublished = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "outbox_events_published_total",
		Help: "Total number of outbox events published",
	}, []string{"event_type", "status"})

	outboxEventsFailed = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "outbox_events_failed_total",
		Help: "Total number of outbox events failed to publish",
	}, []string{"event_type"})
)

// Logger creates a production-ready zap logger
func NewLogger(serviceName string) (*zap.Logger, error) {
	config := zap.NewProductionConfig()
	config.EncoderConfig.TimeKey = "timestamp"
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	config.EncoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	config.EncoderConfig.EncodeCaller = zapcore.ShortCallerEncoder
	config.InitialFields = map[string]interface{}{
		"service": serviceName,
	}
	return config.Build()
}

// MetricsMiddleware returns a Fiber middleware that records HTTP metrics
func MetricsMiddleware(serviceName string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		path := c.Path()
		method := c.Method()

		httpRequestsInFlight.WithLabelValues(method, path).Inc()
		defer httpRequestsInFlight.WithLabelValues(method, path).Dec()

		err := c.Next()

		status := c.Response().StatusCode()
		duration := time.Since(start).Seconds()

		httpRequestsTotal.WithLabelValues(method, path, strconv.Itoa(status)).Inc()
		httpRequestDuration.WithLabelValues(method, path, strconv.Itoa(status)).Observe(duration)

		return err
	}
}

// PrometheusHandler returns a handler that exposes Prometheus metrics
func PrometheusHandler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		return c.SendString(string(prometheus.GathererResponse(prometheus.DefaultGatherer)))
	}
}

// LoggingMiddleware returns a Fiber middleware that logs requests with structured logging
func LoggingMiddleware(logger *zap.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		path := c.Path()
		method := c.Method()
		ip := c.IP()
		userAgent := c.Get("User-Agent")

		err := c.Next()

		status := c.Response().StatusCode()
		duration := time.Since(start)

		logger.Info("HTTP request",
			zap.String("method", method),
			zap.String("path", path),
			zap.Int("status", status),
			zap.Duration("duration", duration),
			zap.String("ip", ip),
			zap.String("user_agent", userAgent),
			zap.String("request_id", c.GetRespHeader("X-Request-ID")),
		)

		return err
	}
}

// RecordDBQuery records a database query duration
func RecordDBQuery(query string, duration time.Duration, err error) {
	status := "success"
	if err != nil {
		status = "error"
	}
	dbQueryDuration.WithLabelValues(query, status).Observe(time.Since(time.Now().Add(-duration)).Seconds())
}

// RecordCacheHit records a cache hit
func RecordCacheHit(cacheName string) {
	cacheHits.WithLabelValues(cacheName).Inc()
}

// RecordCacheMiss records a cache miss
func RecordCacheMiss(cacheName string) {
	cacheMisses.WithLabelValues(cacheName).Inc()
}

// RecordOutboxEvent records an outbox event publication
func RecordOutboxEvent(eventType, status string) {
	if status == "success" {
		outboxEventsPublished.WithLabelValues(eventType, status).Inc()
	} else {
		outboxEventsFailed.WithLabelValues(eventType, status).Inc()
	}
}

// RecordOrderCreated records an order creation
func RecordOrderCreated() {
	ordersCreated.Inc()
}

// RecordOrderCompleted records an order completion
func RecordOrderCompleted() {
	ordersCompleted.Inc()
}

// RecordOrderCancelled records an order cancellation
func RecordOrderCancelled() {
	ordersCancelled.Inc()
}

// HealthCheckHandler returns a handler for health checks
func HealthCheckHandler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":    "UP",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
	}
}

// MetricsExporterHTTPHandler returns an HTTP handler for Prometheus scraping
func MetricsExporterHTTPHandler() http.Handler {
	return promhttp.Handler()
}