package metrics

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/prometheus/client_golang/prometheus"
)

var (
	httpDurationOnce sync.Once
	httpDuration     *prometheus.HistogramVec
	httpQueueDepth   *prometheus.GaugeVec
)

func ensureMetrics() {
	httpDurationOnce.Do(func() {
		// NOTE: must not reuse "http_request_duration_seconds" — that name is
		// already registered by platform/observability/metrics with labels
		// {service,method,path}. Registering the same fqName with different
		// labels panics at startup (duplicate descriptor). This middleware's
		// histogram carries {service,method,endpoint,status_code}, so it
		// needs its own metric name.
		httpDuration = prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "http_server_request_duration_seconds",
				Help:    "Duration of HTTP requests",
				Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10},
			},
			[]string{"service", "method", "endpoint", "status_code"},
		)
		httpQueueDepth = prometheus.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "http_request_queue_depth",
				Help: "Requests currently being processed",
			},
			[]string{"service"},
		)
		prometheus.MustRegister(httpDuration, httpQueueDepth)
	})
}

// MetricsMiddleware records per-endpoint request duration and in-flight
// queue depth. When in-flight requests exceed maxQueue (>0) it sheds load
// with 429 rather than queueing indefinitely.
func MetricsMiddleware(serviceName string, maxQueue int) fiber.Handler {
	ensureMetrics()
	var active int64
	return func(c *fiber.Ctx) error {
		current := atomic.AddInt64(&active, 1)
		defer atomic.AddInt64(&active, -1)
		httpQueueDepth.WithLabelValues(serviceName).Set(float64(current))
		if maxQueue > 0 && current > int64(maxQueue) {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error":     "SERVER_OVERLOADED",
				"message":   "server is overloaded, please retry",
				"retryable": true,
			})
		}
		start := time.Now()
		err := c.Next()
		endpoint := c.Path()
		if route := c.Route(); route != nil && route.Path != "" {
			endpoint = route.Path
		}
		status := c.Response().StatusCode()
		if err != nil {
			status = fiber.StatusInternalServerError
		}
		httpDuration.WithLabelValues(serviceName, c.Method(), endpoint, fmt.Sprintf("%d", status)).
			Observe(time.Since(start).Seconds())
		return err
	}
}

// SLOMiddleware records request outcomes into a SLOTracker (error-budget SLI).
func SLOMiddleware(tracker *SLOTracker, serviceName string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		failed := err != nil || c.Response().StatusCode() >= 500
		endpoint := c.Path()
		if route := c.Route(); route != nil && route.Path != "" {
			endpoint = route.Path
		}
		tracker.RecordRequest(serviceName, endpoint, time.Since(start), failed)
		return err
	}
}
