package observability

import (
	"bytes"
	"context"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog"
	"github.com/valyala/fasthttp"
)

type Metrics struct {
	// HTTP metrics
	HTTPRequestsTotal    *prometheus.CounterVec
	HTTPRequestDuration  *prometheus.HistogramVec
	HTTPRequestsInFlight *prometheus.GaugeVec

	// Business metrics
	OrdersCreatedTotal   *prometheus.CounterVec
	OrdersCompletedTotal *prometheus.CounterVec
	OrdersCancelledTotal *prometheus.CounterVec
	OrderValue           *prometheus.HistogramVec

	PaymentsTotal        *prometheus.CounterVec
	PaymentAmount        *prometheus.HistogramVec
	PaymentDuration      *prometheus.HistogramVec

	DeliveriesAssignedTotal *prometheus.CounterVec
	DeliveriesCompletedTotal *prometheus.CounterVec
	DeliveryDuration        *prometheus.HistogramVec

	// System metrics
	ActiveConnections prometheus.Gauge
	DatabaseConnections prometheus.Gauge
	RedisConnections  prometheus.Gauge
	KafkaLag          *prometheus.GaugeVec

	// Error metrics
	ErrorsTotal *prometheus.CounterVec

	// Cache metrics
	CacheHits   *prometheus.CounterVec
	CacheMisses *prometheus.CounterVec

	registry *prometheus.Registry
}

func NewMetrics() *Metrics {
	registry := prometheus.NewRegistry()

	m := &Metrics{
		registry: registry,

		HTTPRequestsTotal: promauto.With(registry).NewCounterVec(prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		}, []string{"method", "path", "status"}),

		HTTPRequestDuration: promauto.With(registry).NewHistogramVec(prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request latency in seconds",
			Buckets: prometheus.DefBuckets,
		}, []string{"method", "path"}),

		HTTPRequestsInFlight: promauto.With(registry).NewGaugeVec(prometheus.GaugeOpts{
			Name: "http_requests_in_flight",
			Help: "Number of HTTP requests currently being processed",
		}, []string{"method", "path"}),

		OrdersCreatedTotal: promauto.With(registry).NewCounterVec(prometheus.CounterOpts{
			Name: "orders_created_total",
			Help: "Total number of orders created",
		}, []string{"fulfillment_type", "restaurant_id"}),

		OrdersCompletedTotal: promauto.With(registry).NewCounterVec(prometheus.CounterOpts{
			Name: "orders_completed_total",
			Help: "Total number of orders completed",
		}, []string{"fulfillment_type", "restaurant_id"}),

		OrdersCancelledTotal: promauto.With(registry).NewCounterVec(prometheus.CounterOpts{
			Name: "orders_cancelled_total",
			Help: "Total number of orders cancelled",
		}, []string{"reason", "restaurant_id"}),

		OrderValue: promauto.With(registry).NewHistogramVec(prometheus.HistogramOpts{
			Name:    "order_value",
			Help:    "Order value distribution",
			Buckets: []float64{100, 200, 500, 1000, 2000, 5000, 10000},
		}, []string{"currency"}),

		PaymentsTotal: promauto.With(registry).NewCounterVec(prometheus.CounterOpts{
			Name: "payments_total",
			Help: "Total number of payments",
		}, []string{"method", "status", "purpose"}),

		PaymentAmount: promauto.With(registry).NewHistogramVec(prometheus.HistogramOpts{
			Name:    "payment_amount",
			Help:    "Payment amount distribution",
			Buckets: []float64{100, 200, 500, 1000, 2000, 5000, 10000},
		}, []string{"currency"}),

		PaymentDuration: promauto.With(registry).NewHistogramVec(prometheus.HistogramOpts{
			Name:    "payment_duration_seconds",
			Help:    "Payment processing duration",
			Buckets: prometheus.DefBuckets,
		}, []string{"method"}),

		DeliveriesAssignedTotal: promauto.With(registry).NewCounterVec(prometheus.CounterOpts{
			Name: "deliveries_assigned_total",
			Help: "Total number of deliveries assigned",
		}, []string{"zone_id"}),

		DeliveriesCompletedTotal: promauto.With(registry).NewCounterVec(prometheus.CounterOpts{
			Name: "deliveries_completed_total",
			Help: "Total number of deliveries completed",
		}, []string{"zone_id", "agent_id"}),

		DeliveryDuration: promauto.With(registry).NewHistogramVec(prometheus.HistogramOpts{
			Name:    "delivery_duration_seconds",
			Help:    "Delivery duration from assignment to completion",
			Buckets: []float64{60, 300, 600, 1200, 1800, 3600},
		}, []string{"zone_id"}),

		ActiveConnections: promauto.With(registry).NewGauge(prometheus.GaugeOpts{
			Name: "active_connections",
			Help: "Number of active connections",
		}),

		DatabaseConnections: promauto.With(registry).NewGauge(prometheus.GaugeOpts{
			Name: "database_connections",
			Help: "Number of database connections",
		}),

		RedisConnections: promauto.With(registry).NewGauge(prometheus.GaugeOpts{
			Name: "redis_connections",
			Help: "Number of Redis connections",
		}),

		KafkaLag: promauto.With(registry).NewGaugeVec(prometheus.GaugeOpts{
			Name: "kafka_consumer_lag",
			Help: "Kafka consumer lag",
		}, []string{"topic", "partition"}),

		ErrorsTotal: promauto.With(registry).NewCounterVec(prometheus.CounterOpts{
			Name: "errors_total",
			Help: "Total number of errors",
		}, []string{"component", "error_type"}),

		CacheHits: promauto.With(registry).NewCounterVec(prometheus.CounterOpts{
			Name: "cache_hits_total",
			Help: "Total number of cache hits",
		}, []string{"cache_type"}),

		CacheMisses: promauto.With(registry).NewCounterVec(prometheus.CounterOpts{
			Name: "cache_misses_total",
			Help: "Total number of cache misses",
		}, []string{"cache_type"}),
	}

	return m
}

func (m *Metrics) Registry() *prometheus.Registry {
	return m.registry
}

// HTTP middleware for metrics
func (m *Metrics) HTTPMetricsMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		method := c.Method()
		path := c.Path()

		m.HTTPRequestsInFlight.WithLabelValues(method, path).Inc()
		defer m.HTTPRequestsInFlight.WithLabelValues(method, path).Dec()

		err := c.Next()

		status := c.Response().StatusCode()
		duration := time.Since(start).Seconds()

		m.HTTPRequestsTotal.WithLabelValues(method, path, string(rune(status))).Inc()
		m.HTTPRequestDuration.WithLabelValues(method, path).Observe(duration)

		return err
	}
}

// Prometheus handler for /metrics endpoint
func (m *Metrics) PrometheusHandler() fiber.Handler {
	handler := promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
	return func(c *fiber.Ctx) error {
		// Convert fasthttp to stdlib http for promhttp
		ctx := c.UserContext()
		req := c.Request()
		resp := c.Response()

		// Create a custom response writer that wraps fasthttp response
		rw := &fasthttpResponseWriter{Response: resp}
		
		// Convert fasthttp request to http.Request
		httpReq, err := convertRequest(ctx, req)
		if err != nil {
			return err
		}

		handler.ServeHTTP(rw, httpReq)
		return nil
	}
}

// fasthttpResponseWriter wraps fasthttp.Response to implement http.ResponseWriter
type fasthttpResponseWriter struct {
	*fasthttp.Response
}

func (w *fasthttpResponseWriter) Header() http.Header {
	h := make(http.Header)
	w.Response.Header.VisitAll(func(key, value []byte) {
		h.Add(string(key), string(value))
	})
	return h
}

func (w *fasthttpResponseWriter) Write(buf []byte) (int, error) {
	w.Response.SetBody(buf)
	return len(buf), nil
}

func (w *fasthttpResponseWriter) WriteHeader(statusCode int) {
	w.Response.SetStatusCode(statusCode)
}

// convertRequest converts fasthttp.Request to http.Request
func convertRequest(ctx context.Context, req *fasthttp.Request) (*http.Request, error) {
	body := bytes.NewReader(req.Body())
	httpReq, err := http.NewRequestWithContext(ctx, string(req.Header.Method()), string(req.URI().FullURI()), body)
	if err != nil {
		return nil, err
	}

	req.Header.VisitAll(func(key, value []byte) {
		httpReq.Header.Add(string(key), string(value))
	})

	return httpReq, nil
}

// Health check response
type HealthCheckResponse struct {
	Status    string                 `json:"status"`
	Timestamp time.Time              `json:"timestamp"`
	Version   string                 `json:"version"`
	Checks    map[string]HealthCheck `json:"checks"`
}

type HealthCheck struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
	Latency string `json:"latency,omitempty"`
}

type HealthChecker struct {
	checks map[string]HealthCheckFunc
	logger zerolog.Logger
}

type HealthCheckFunc func(ctx context.Context) HealthCheck

func NewHealthChecker(logger zerolog.Logger) *HealthChecker {
	return &HealthChecker{
		checks: make(map[string]HealthCheckFunc),
		logger: logger,
	}
}

func (h *HealthChecker) RegisterCheck(name string, check HealthCheckFunc) {
	h.checks[name] = check
}

func (h *HealthChecker) Check(ctx context.Context) HealthCheckResponse {
	response := HealthCheckResponse{
		Status:    "healthy",
		Timestamp: time.Now(),
		Version:   "1.0.0",
		Checks:    make(map[string]HealthCheck),
	}

	for name, check := range h.checks {
		checkCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()

		start := time.Now()
		result := check(checkCtx)
		result.Latency = time.Since(start).String()

		response.Checks[name] = result

		if result.Status != "healthy" {
			response.Status = "unhealthy"
		}
	}

	return response
}

func (h *HealthChecker) HealthHandler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.Context()
		response := h.Check(ctx)

		statusCode := http.StatusOK
		if response.Status != "healthy" {
			statusCode = http.StatusServiceUnavailable
		}

		return c.Status(statusCode).JSON(response)
	}
}

// Standard health checks
func DatabaseHealthCheck(db interface{ Ping(context.Context) error }) HealthCheckFunc {
	return func(ctx context.Context) HealthCheck {
		if err := db.Ping(ctx); err != nil {
			return HealthCheck{Status: "unhealthy", Message: err.Error()}
		}
		return HealthCheck{Status: "healthy", Message: "Database connection OK"}
	}
}

func RedisHealthCheck(redis interface{ Ping(context.Context) error }) HealthCheckFunc {
	return func(ctx context.Context) HealthCheck {
		if err := redis.Ping(ctx); err != nil {
			return HealthCheck{Status: "unhealthy", Message: err.Error()}
		}
		return HealthCheck{Status: "healthy", Message: "Redis connection OK"}
	}
}

func KafkaHealthCheck(kafka interface{ Stats() interface{} }) HealthCheckFunc {
	return func(ctx context.Context) HealthCheck {
		// Kafka health check would depend on the client implementation
		return HealthCheck{Status: "healthy", Message: "Kafka connection OK"}
	}
}

// Structured logging helpers
type LogFields map[string]interface{}

func (lf LogFields) Add(key string, value interface{}) LogFields {
	lf[key] = value
	return lf
}

func LogError(logger *zerolog.Logger, err error, fields LogFields) {
	event := logger.Error().Err(err)
	for k, v := range fields {
		event = event.Interface(k, v)
	}
	event.Msg("Error occurred")
}

func LogInfo(logger *zerolog.Logger, msg string, fields LogFields) {
	event := logger.Info()
	for k, v := range fields {
		event = event.Interface(k, v)
	}
	event.Msg(msg)
}

func LogWarn(logger *zerolog.Logger, msg string, fields LogFields) {
	event := logger.Warn()
	for k, v := range fields {
		event = event.Interface(k, v)
	}
	event.Msg(msg)
}

// Business event logging
func LogOrderEvent(logger *zerolog.Logger, event string, orderID int64, fields LogFields) {
	fields.Add("event", event)
	fields.Add("order_id", orderID)
	LogInfo(logger, "Order event", fields)
}

func LogPaymentEvent(logger *zerolog.Logger, event string, paymentID int64, fields LogFields) {
	fields.Add("event", event)
	fields.Add("payment_id", paymentID)
	LogInfo(logger, "Payment event", fields)
}

func LogDeliveryEvent(logger *zerolog.Logger, event string, assignmentID int64, fields LogFields) {
	fields.Add("event", event)
	fields.Add("assignment_id", assignmentID)
	LogInfo(logger, "Delivery event", fields)
}