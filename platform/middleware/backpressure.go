package middleware

import (
	"context"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bhukkad/platform/resilience"
	"github.com/gofiber/fiber/v2"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	backpressureRejectedTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "backpressure_rejected_total",
		Help: "Total number of requests rejected by backpressure",
	}, []string{"service"})

	backpressureQueueDepth = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "backpressure_queue_depth",
		Help: "Current depth of the backpressure queue",
	}, []string{"service"})

	backpressureActiveRequests = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "backpressure_active_requests",
		Help: "Number of currently active requests",
	}, []string{"service"})
)

// BackpressureConfig holds backpressure configuration
type BackpressureConfig struct {
	ServiceName        string
	MaxConcurrent      int
	MaxQueueSize       int
	RequestTimeout     time.Duration
	EnableLoadShedding bool
	RejectStatusCode   int
	RejectMessage      string
}

// DefaultBackpressureConfig returns default backpressure configuration
func DefaultBackpressureConfig(serviceName string) BackpressureConfig {
	return BackpressureConfig{
		ServiceName:        serviceName,
		MaxConcurrent:      1000,
		MaxQueueSize:       5000,
		RequestTimeout:     30 * time.Second,
		EnableLoadShedding: true,
		RejectStatusCode:   http.StatusServiceUnavailable,
		RejectMessage:      "service overloaded, please retry later",
	}
}

// BackpressureMiddleware provides backpressure and load shedding
type BackpressureMiddleware struct {
	config    BackpressureConfig
	bulkhead  *resilience.Bulkhead
	active    int64
	queueLen  int64
}

// NewBackpressureMiddleware creates a new backpressure middleware
func NewBackpressureMiddleware(cfg BackpressureConfig) *BackpressureMiddleware {
	bh := resilience.NewBulkhead(resilience.BulkheadConfig{
		MaxConcurrent: cfg.MaxConcurrent,
		MaxQueue:      cfg.MaxQueueSize,
	})

	return &BackpressureMiddleware{
		config:   cfg,
		bulkhead: bh,
	}
}

// Middleware returns the Fiber middleware handler
func (m *BackpressureMiddleware) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Skip health checks and metrics
		path := c.Path()
		if path == "/health/live" || path == "/health/ready" || path == "/metrics" {
			return c.Next()
		}

		atomic.AddInt64(&m.active, 1)
		backpressureActiveRequests.WithLabelValues(m.config.ServiceName).Set(float64(atomic.LoadInt64(&m.active)))
		defer func() {
			atomic.AddInt64(&m.active, -1)
			backpressureActiveRequests.WithLabelValues(m.config.ServiceName).Set(float64(atomic.LoadInt64(&m.active)))
		}()

		ctx, cancel := context.WithTimeout(c.Context(), m.config.RequestTimeout)
		defer cancel()

		// Execute with bulkhead (backpressure)
		err := m.bulkhead.Execute(ctx, func() error {
			return c.Next()
		})

		if err != nil {
			if err == context.DeadlineExceeded {
				backpressureRejectedTotal.WithLabelValues(m.config.ServiceName).Inc()
				return c.Status(http.StatusGatewayTimeout).JSON(fiber.Map{
					"error":   "request timeout",
					"message": "request exceeded time limit",
				})
			}
			if m.config.EnableLoadShedding {
				backpressureRejectedTotal.WithLabelValues(m.config.ServiceName).Inc()
				return c.Status(m.config.RejectStatusCode).JSON(fiber.Map{
					"error":   "service overloaded",
					"message": m.config.RejectMessage,
				})
			}
			return err
		}

		return nil
	}
}

// GetStats returns current backpressure statistics
func (m *BackpressureMiddleware) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"active_requests": atomic.LoadInt64(&m.active),
		"queue_depth":     atomic.LoadInt64(&m.queueLen),
		"max_concurrent":  m.config.MaxConcurrent,
		"max_queue_size":  m.config.MaxQueueSize,
	}
}

// Close cleans up the bulkhead
func (m *BackpressureMiddleware) Close() {
	m.bulkhead.Close()
}

// LoadSheddingMiddleware provides simple load shedding based on request rate
type LoadSheddingMiddleware struct {
	serviceName     string
	maxRequestsPerSec int
	requestCount    int64
	windowStart     time.Time
	mu              sync.Mutex
}

// NewLoadSheddingMiddleware creates a new load shedding middleware
func NewLoadSheddingMiddleware(serviceName string, maxRequestsPerSec int) *LoadSheddingMiddleware {
	return &LoadSheddingMiddleware{
		serviceName:     serviceName,
		maxRequestsPerSec: maxRequestsPerSec,
		windowStart:     time.Now(),
	}
}

// Middleware returns the Fiber middleware handler
func (m *LoadSheddingMiddleware) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		m.mu.Lock()
		now := time.Now()
		if now.Sub(m.windowStart) >= time.Second {
			m.requestCount = 0
			m.windowStart = now
		}
		m.requestCount++
		currentCount := m.requestCount
		m.mu.Unlock()

		if currentCount > int64(m.maxRequestsPerSec) {
			backpressureRejectedTotal.WithLabelValues(m.serviceName).Inc()
			return c.Status(http.StatusTooManyRequests).JSON(fiber.Map{
				"error":   "rate limit exceeded",
				"message": "too many requests, please slow down",
			})
		}

		return c.Next()
	}
}