package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog/log"
)

// Metrics holds all Prometheus metrics
type Metrics struct {
	// HTTP metrics
	HTTPRequestsTotal    *prometheus.CounterVec
	HTTPRequestDuration  *prometheus.HistogramVec
	HTTPRequestSize      *prometheus.HistogramVec
	HTTPResponseSize     *prometheus.HistogramVec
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

	// Custom metrics registry
	registry *prometheus.Registry
}

// Config holds metrics configuration
type Config struct {
	Enabled     bool
	Path        string
	Port        string
	Namespace   string
	Subsystem   string
}

// DefaultConfig returns default metrics configuration
func DefaultConfig() Config {
	return Config{
		Enabled:   true,
		Path:      "/metrics",
		Port:      "9090",
		Namespace: "bhukkad",
		Subsystem: "",
	}
}

// New creates a new metrics instance
func New(cfg Config) *Metrics {
	var registry *prometheus.Registry
	if cfg.Enabled {
		registry = prometheus.NewRegistry()
	} else {
		registry = prometheus.DefaultRegisterer.(*prometheus.Registry)
	}

	namespace := cfg.Namespace
	subsystem := cfg.Subsystem

	m := &Metrics{
		registry: registry,

		HTTPRequestsTotal: promauto.With(registry).NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "http_requests_total",
			Help:      "Total number of HTTP requests",
		}, []string{"method", "path", "status"}),

		HTTPRequestDuration: promauto.With(registry).NewHistogramVec(prometheus.HistogramOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "http_request_duration_seconds",
			Help:      "HTTP request latency in seconds",
			Buckets:   []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10},
		}, []string{"method", "path"}),

		HTTPRequestSize: promauto.With(registry).NewHistogramVec(prometheus.HistogramOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "http_request_size_bytes",
			Help:      "HTTP request size in bytes",
			Buckets:   []float64{100, 500, 1000, 5000, 10000, 50000, 100000},
		}, []string{"method", "path"}),

		HTTPResponseSize: promauto.With(registry).NewHistogramVec(prometheus.HistogramOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "http_response_size_bytes",
			Help:      "HTTP response size in bytes",
			Buckets:   []float64{100, 500, 1000, 5000, 10000, 50000, 100000},
		}, []string{"method", "path"}),

		HTTPRequestsInFlight: promauto.With(registry).NewGaugeVec(prometheus.GaugeOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "http_requests_in_flight",
			Help:      "Number of HTTP requests currently being processed",
		}, []string{"method", "path"}),

		OrdersCreatedTotal: promauto.With(registry).NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "orders_created_total",
			Help:      "Total number of orders created",
		}, []string{"fulfillment_type", "restaurant_id"}),

		OrdersCompletedTotal: promauto.With(registry).NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "orders_completed_total",
			Help:      "Total number of orders completed",
		}, []string{"fulfillment_type", "restaurant_id"}),

		OrdersCancelledTotal: promauto.With(registry).NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "orders_cancelled_total",
			Help:      "Total number of orders cancelled",
		}, []string{"reason", "restaurant_id"}),

		OrderValue: promauto.With(registry).NewHistogramVec(prometheus.HistogramOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "order_value",
			Help:      "Order value distribution",
			Buckets:   []float64{100, 200, 500, 1000, 2000, 5000, 10000, 20000},
		}, []string{"currency"}),

		PaymentsTotal: promauto.With(registry).NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "payments_total",
			Help:      "Total number of payments",
		}, []string{"method", "status", "purpose"}),

		PaymentAmount: promauto.With(registry).NewHistogramVec(prometheus.HistogramOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "payment_amount",
			Help:      "Payment amount distribution",
			Buckets:   []float64{100, 200, 500, 1000, 2000, 5000, 10000, 20000},
		}, []string{"currency"}),

		PaymentDuration: promauto.With(registry).NewHistogramVec(prometheus.HistogramOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "payment_duration_seconds",
			Help:      "Payment processing duration",
			Buckets:   []float64{.1, .25, .5, 1, 2.5, 5, 10, 30},
		}, []string{"method"}),

		DeliveriesAssignedTotal: promauto.With(registry).NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "deliveries_assigned_total",
			Help:      "Total number of deliveries assigned",
		}, []string{"zone_id"}),

		DeliveriesCompletedTotal: promauto.With(registry).NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "deliveries_completed_total",
			Help:      "Total number of deliveries completed",
		}, []string{"zone_id", "agent_id"}),

		DeliveryDuration: promauto.With(registry).NewHistogramVec(prometheus.HistogramOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "delivery_duration_seconds",
			Help:      "Delivery duration from assignment to completion",
			Buckets:   []float64{60, 300, 600, 1200, 1800, 3600, 7200},
		}, []string{"zone_id"}),

		ActiveConnections: promauto.With(registry).NewGauge(prometheus.GaugeOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "active_connections",
			Help:      "Number of active connections",
		}),

		DatabaseConnections: promauto.With(registry).NewGauge(prometheus.GaugeOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "database_connections",
			Help:      "Number of database connections",
		}),

		RedisConnections: promauto.With(registry).NewGauge(prometheus.GaugeOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "redis_connections",
			Help:      "Number of Redis connections",
		}),

		KafkaLag: promauto.With(registry).NewGaugeVec(prometheus.GaugeOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "kafka_consumer_lag",
			Help:      "Kafka consumer lag",
		}, []string{"topic", "partition"}),

		ErrorsTotal: promauto.With(registry).NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "errors_total",
			Help:      "Total number of errors",
		}, []string{"component", "error_type"}),

		CacheHits: promauto.With(registry).NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "cache_hits_total",
			Help:      "Total number of cache hits",
		}, []string{"cache_type"}),

		CacheMisses: promauto.With(registry).NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace,
			Subsystem: subsystem,
			Name:      "cache_misses_total",
			Help:      "Total number of cache misses",
		}, []string{"cache_type"}),
	}

	return m
}

// Registry returns the Prometheus registry
func (m *Metrics) Registry() *prometheus.Registry {
	return m.registry
}

// Handler returns the Prometheus HTTP handler
func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{
		EnableOpenMetrics: true,
	})
}

// GinMiddleware returns a Gin middleware for HTTP metrics
func (m *Metrics) GinMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}

		m.HTTPRequestsInFlight.WithLabelValues(c.Request.Method, path).Inc()
		defer m.HTTPRequestsInFlight.WithLabelValues(c.Request.Method, path).Dec()

		// Capture request size
		requestSize := c.Request.ContentLength
		if requestSize > 0 {
			m.HTTPRequestSize.WithLabelValues(c.Request.Method, path).Observe(float64(requestSize))
		}

		c.Next()

		status := strconv.Itoa(c.Writer.Status())
		duration := time.Since(start).Seconds()

		m.HTTPRequestsTotal.WithLabelValues(c.Request.Method, path, status).Inc()
		m.HTTPRequestDuration.WithLabelValues(c.Request.Method, path).Observe(duration)

		responseSize := float64(c.Writer.Size())
		if responseSize > 0 {
			m.HTTPResponseSize.WithLabelValues(c.Request.Method, path).Observe(responseSize)
		}
	}
}

// StartMetricsServer starts the metrics HTTP server
func (m *Metrics) StartMetricsServer(cfg Config) error {
	if !cfg.Enabled {
		return nil
	}

	go func() {
		http.Handle(cfg.Path, m.Handler())
		log.Info().
			Str("port", cfg.Port).
			Str("path", cfg.Path).
			Msg("Metrics server started")
		if err := http.ListenAndServe(":"+cfg.Port, nil); err != nil {
			log.Error().Err(err).Msg("Metrics server error")
		}
	}()

	return nil
}

// RecordOrderCreated records an order creation
func (m *Metrics) RecordOrderCreated(fulfillmentType, restaurantID string) {
	m.OrdersCreatedTotal.WithLabelValues(fulfillmentType, restaurantID).Inc()
}

// RecordOrderCompleted records an order completion
func (m *Metrics) RecordOrderCompleted(fulfillmentType, restaurantID string) {
	m.OrdersCompletedTotal.WithLabelValues(fulfillmentType, restaurantID).Inc()
}

// RecordOrderCancelled records an order cancellation
func (m *Metrics) RecordOrderCancelled(reason, restaurantID string) {
	m.OrdersCancelledTotal.WithLabelValues(reason, restaurantID).Inc()
}

// RecordOrderValue records an order value
func (m *Metrics) RecordOrderValue(value float64, currency string) {
	m.OrderValue.WithLabelValues(currency).Observe(value)
}

// RecordPayment records a payment
func (m *Metrics) RecordPayment(method, status, purpose string) {
	m.PaymentsTotal.WithLabelValues(method, status, purpose).Inc()
}

// RecordPaymentAmount records a payment amount
func (m *Metrics) RecordPaymentAmount(amount float64, currency string) {
	m.PaymentAmount.WithLabelValues(currency).Observe(amount)
}

// RecordPaymentDuration records a payment duration
func (m *Metrics) RecordPaymentDuration(duration time.Duration, method string) {
	m.PaymentDuration.WithLabelValues(method).Observe(duration.Seconds())
}

// RecordDeliveryAssigned records a delivery assignment
func (m *Metrics) RecordDeliveryAssigned(zoneID string) {
	m.DeliveriesAssignedTotal.WithLabelValues(zoneID).Inc()
}

// RecordDeliveryCompleted records a delivery completion
func (m *Metrics) RecordDeliveryCompleted(zoneID, agentID string) {
	m.DeliveriesCompletedTotal.WithLabelValues(zoneID, agentID).Inc()
}

// RecordDeliveryDuration records a delivery duration
func (m *Metrics) RecordDeliveryDuration(duration time.Duration, zoneID string) {
	m.DeliveryDuration.WithLabelValues(zoneID).Observe(duration.Seconds())
}

// SetActiveConnections sets the active connections gauge
func (m *Metrics) SetActiveConnections(count float64) {
	m.ActiveConnections.Set(count)
}

// SetDatabaseConnections sets the database connections gauge
func (m *Metrics) SetDatabaseConnections(count float64) {
	m.DatabaseConnections.Set(count)
}

// SetRedisConnections sets the Redis connections gauge
func (m *Metrics) SetRedisConnections(count float64) {
	m.RedisConnections.Set(count)
}

// SetKafkaLag sets the Kafka lag gauge
func (m *Metrics) SetKafkaLag(topic string, partition int, lag float64) {
	m.KafkaLag.WithLabelValues(topic, strconv.Itoa(partition)).Set(lag)
}

// RecordError records an error
func (m *Metrics) RecordError(component, errorType string) {
	m.ErrorsTotal.WithLabelValues(component, errorType).Inc()
}

// RecordCacheHit records a cache hit
func (m *Metrics) RecordCacheHit(cacheType string) {
	m.CacheHits.WithLabelValues(cacheType).Inc()
}

// RecordCacheMiss records a cache miss
func (m *Metrics) RecordCacheMiss(cacheType string) {
	m.CacheMisses.WithLabelValues(cacheType).Inc()
}

// ============================================================================
// Custom Metrics Builder
// ============================================================================

// CounterBuilder builds a counter metric
type CounterBuilder struct {
	m       *Metrics
	name    string
	help    string
	labels  []string
	constLabels prometheus.Labels
}

// Counter creates a new counter builder
func (m *Metrics) Counter(name, help string) *CounterBuilder {
	return &CounterBuilder{
		m:      m,
		name:   name,
		help:   help,
		labels: []string{},
	}
}

// Labels adds labels to the counter
func (b *CounterBuilder) Labels(labels ...string) *CounterBuilder {
	b.labels = labels
	return b
}

// ConstLabels adds constant labels to the counter
func (b *CounterBuilder) ConstLabels(labels prometheus.Labels) *CounterBuilder {
	b.constLabels = labels
	return b
}

// Build creates the counter
func (b *CounterBuilder) Build() *prometheus.CounterVec {
	return promauto.With(b.m.registry).NewCounterVec(prometheus.CounterOpts{
		Name:        b.name,
		Help:        b.help,
		ConstLabels: b.constLabels,
	}, b.labels)
}

// HistogramBuilder builds a histogram metric
type HistogramBuilder struct {
	m       *Metrics
	name    string
	help    string
	labels  []string
	buckets []float64
	constLabels prometheus.Labels
}

// Histogram creates a new histogram builder
func (m *Metrics) Histogram(name, help string) *HistogramBuilder {
	return &HistogramBuilder{
		m:       m,
		name:    name,
		help:    help,
		labels:  []string{},
		buckets: prometheus.DefBuckets,
	}
}

// Labels adds labels to the histogram
func (b *HistogramBuilder) Labels(labels ...string) *HistogramBuilder {
	b.labels = labels
	return b
}

// Buckets sets custom buckets
func (b *HistogramBuilder) Buckets(buckets []float64) *HistogramBuilder {
	b.buckets = buckets
	return b
}

// ConstLabels adds constant labels
func (b *HistogramBuilder) ConstLabels(labels prometheus.Labels) *HistogramBuilder {
	b.constLabels = labels
	return b
}

// Build creates the histogram
func (b *HistogramBuilder) Build() *prometheus.HistogramVec {
	return promauto.With(b.m.registry).NewHistogramVec(prometheus.HistogramOpts{
		Name:        b.name,
		Help:        b.help,
		Buckets:     b.buckets,
		ConstLabels: b.constLabels,
	}, b.labels)
}

// GaugeBuilder builds a gauge metric
type GaugeBuilder struct {
	m          *Metrics
	name       string
	help       string
	labels     []string
	constLabels prometheus.Labels
}

// Gauge creates a new gauge builder
func (m *Metrics) Gauge(name, help string) *GaugeBuilder {
	return &GaugeBuilder{
		m:      m,
		name:   name,
		help:   help,
		labels: []string{},
	}
}

// Labels adds labels to the gauge
func (b *GaugeBuilder) Labels(labels ...string) *GaugeBuilder {
	b.labels = labels
	return b
}

// ConstLabels adds constant labels
func (b *GaugeBuilder) ConstLabels(labels prometheus.Labels) *GaugeBuilder {
	b.constLabels = labels
	return b
}

// Build creates the gauge
func (b *GaugeBuilder) Build() *prometheus.GaugeVec {
	return promauto.With(b.m.registry).NewGaugeVec(prometheus.GaugeOpts{
		Name:        b.name,
		Help:        b.help,
		ConstLabels: b.constLabels,
	}, b.labels)
}

// SummaryBuilder builds a summary metric
type SummaryBuilder struct {
	m          *Metrics
	name       string
	help       string
	labels     []string
	constLabels prometheus.Labels
	objectives map[float64]float64
}

// Summary creates a new summary builder
func (m *Metrics) Summary(name, help string) *SummaryBuilder {
	return &SummaryBuilder{
		m:          m,
		name:       name,
		help:       help,
		labels:     []string{},
		objectives: map[float64]float64{0.5: 0.05, 0.9: 0.01, 0.99: 0.001},
	}
}

// Labels adds labels to the summary
func (b *SummaryBuilder) Labels(labels ...string) *SummaryBuilder {
	b.labels = labels
	return b
}

// Objectives sets quantile objectives
func (b *SummaryBuilder) Objectives(objectives map[float64]float64) *SummaryBuilder {
	b.objectives = objectives
	return b
}

// ConstLabels adds constant labels
func (b *SummaryBuilder) ConstLabels(labels prometheus.Labels) *SummaryBuilder {
	b.constLabels = labels
	return b
}

// Build creates the summary
func (b *SummaryBuilder) Build() *prometheus.SummaryVec {
	return promauto.With(b.m.registry).NewSummaryVec(prometheus.SummaryOpts{
		Name:        b.name,
		Help:        b.help,
		Objectives:  b.objectives,
		ConstLabels: b.constLabels,
	}, b.labels)
}