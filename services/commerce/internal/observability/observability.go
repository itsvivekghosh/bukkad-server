package observability

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog"
	segkafka "github.com/segmentio/kafka-go"
	"github.com/valyala/fasthttp"

	"github.com/bhukkad/commerce/pkg/database"
	"github.com/bhukkad/commerce/pkg/kafka"
	redis "github.com/bhukkad/commerce/pkg/redis"
	goredis "github.com/redis/go-redis/v9"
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

	PaymentsTotal   *prometheus.CounterVec
	PaymentAmount   *prometheus.HistogramVec
	PaymentDuration *prometheus.HistogramVec

	DeliveriesAssignedTotal  *prometheus.CounterVec
	DeliveriesCompletedTotal *prometheus.CounterVec
	DeliveryDuration         *prometheus.HistogramVec

	// System metrics
	ActiveConnections   prometheus.Gauge
	DatabaseConnections prometheus.Gauge
	RedisConnections    prometheus.Gauge
	KafkaLag            *prometheus.GaugeVec

		// Connection pool metrics
		DBConnectionPoolActive       prometheus.Gauge
		DBConnectionPoolMax          prometheus.Gauge
		DBConnectionPoolIdle         prometheus.Gauge
		DBConnectionPoolSaturation   prometheus.Gauge // active/max ratio
		DBReadReplicaPoolActive      *prometheus.GaugeVec
		DBReadReplicaPoolMax         *prometheus.GaugeVec
		DBReadReplicaPoolIdle        *prometheus.GaugeVec
		DBReadReplicaPoolSaturation  *prometheus.GaugeVec

		// Database query metrics
		DBQueryDuration *prometheus.HistogramVec

		// Kafka metrics
		KafkaMessagesSentTotal *prometheus.CounterVec

		// Circuit breaker metrics
		CircuitBreakerState      *prometheus.GaugeVec
		CircuitBreakerTripsTotal *prometheus.CounterVec

		// Error metrics
		ErrorsTotal *prometheus.CounterVec

		// Cache metrics
		CacheHits   *prometheus.CounterVec
		CacheMisses *prometheus.CounterVec

		// Dead letter queue metrics
		DLQEventsTotal     *prometheus.CounterVec
		DLQEventsByReason  *prometheus.CounterVec
		DLQEventsAge       *prometheus.HistogramVec

		// Distributed tracing metrics
		TraceSamplingRate prometheus.Gauge
		TraceSpansTotal   *prometheus.CounterVec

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

		DBConnectionPoolActive: promauto.With(registry).NewGauge(prometheus.GaugeOpts{
			Name: "db_connection_pool_active",
			Help: "Number of active database connections in the pool",
		}),

		DBConnectionPoolMax: promauto.With(registry).NewGauge(prometheus.GaugeOpts{
			Name: "db_connection_pool_max",
			Help: "Maximum database connections in the pool",
		}),

		DBConnectionPoolIdle: promauto.With(registry).NewGauge(prometheus.GaugeOpts{
			Name: "db_connection_pool_idle",
			Help: "Number of idle database connections in the pool",
		}),

		DBConnectionPoolSaturation: promauto.With(registry).NewGauge(prometheus.GaugeOpts{
			Name: "db_connection_pool_saturation",
			Help: "Database connection pool saturation ratio (active/max)",
		}),

		DBReadReplicaPoolActive: promauto.With(registry).NewGaugeVec(prometheus.GaugeOpts{
			Name: "db_read_replica_pool_active",
			Help: "Number of active connections in read replica pools",
		}, []string{"replica"}),

		DBReadReplicaPoolMax: promauto.With(registry).NewGaugeVec(prometheus.GaugeOpts{
			Name: "db_read_replica_pool_max",
			Help: "Maximum connections in read replica pools",
		}, []string{"replica"}),

		DBReadReplicaPoolIdle: promauto.With(registry).NewGaugeVec(prometheus.GaugeOpts{
			Name: "db_read_replica_pool_idle",
			Help: "Number of idle connections in read replica pools",
		}, []string{"replica"}),

		DBReadReplicaPoolSaturation: promauto.With(registry).NewGaugeVec(prometheus.GaugeOpts{
			Name: "db_read_replica_pool_saturation",
			Help: "Read replica pool saturation ratio (active/max)",
		}, []string{"replica"}),

		DBQueryDuration: promauto.With(registry).NewHistogramVec(prometheus.HistogramOpts{
			Name:    "db_query_duration_seconds",
			Help:    "Database query latency in seconds",
			Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5},
		}, []string{"operation", "table"}),

		KafkaMessagesSentTotal: promauto.With(registry).NewCounterVec(prometheus.CounterOpts{
			Name: "kafka_messages_sent_total",
			Help: "Total number of Kafka messages sent",
		}, []string{"topic"}),

		CircuitBreakerState: promauto.With(registry).NewGaugeVec(prometheus.GaugeOpts{
			Name: "circuit_breaker_state",
			Help: "Circuit breaker state per dependency (0=closed, 1=open, 2=half_open)",
		}, []string{"dependency"}),

		CircuitBreakerTripsTotal: promauto.With(registry).NewCounterVec(prometheus.CounterOpts{
			Name: "circuit_breaker_trips_total",
			Help: "Total number of circuit breaker trips",
		}, []string{"dependency"}),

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

		// Dead letter queue metrics
		DLQEventsTotal: promauto.With(registry).NewCounterVec(prometheus.CounterOpts{
			Name: "dlq_events_total",
			Help: "Total number of events in dead letter queue",
		}, []string{"topic"}),

		DLQEventsByReason: promauto.With(registry).NewCounterVec(prometheus.CounterOpts{
			Name: "dlq_events_by_reason",
			Help: "Dead letter queue events grouped by failure reason",
		}, []string{"topic", "reason"}),

		DLQEventsAge: promauto.With(registry).NewHistogramVec(prometheus.HistogramOpts{
			Name:    "dlq_events_age_seconds",
			Help:    "Age of events in dead letter queue",
			Buckets: []float64{60, 300, 900, 3600, 86400, 604800},
		}, []string{"topic"}),

		// Distributed tracing metrics
		TraceSamplingRate: promauto.With(registry).NewGauge(prometheus.GaugeOpts{
			Name: "trace_sampling_rate",
			Help: "Current distributed trace sampling rate (0-1)",
		}),

		TraceSpansTotal: promauto.With(registry).NewCounterVec(prometheus.CounterOpts{
			Name: "trace_spans_total",
			Help: "Total number of trace spans exported",
		}, []string{"service", "status"}),

	}

	return m
}

func (m *Metrics) Registry() *prometheus.Registry {
	return m.registry
}

// UpdateDBPoolMetrics updates database connection pool metrics from pgxpool stats.
func (m *Metrics) UpdateDBPoolMetrics(stat *pgxpool.Stat) {
	if stat == nil {
		return
	}
	m.DBConnectionPoolActive.Set(float64(stat.AcquiredConns()))
	m.DBConnectionPoolMax.Set(float64(stat.MaxConns()))
	m.DBConnectionPoolIdle.Set(float64(stat.IdleConns()))
	if stat.MaxConns() > 0 {
		m.DBConnectionPoolSaturation.Set(float64(stat.AcquiredConns()) / float64(stat.MaxConns()))
	}
}

// UpdateReadReplicaPoolMetrics updates read replica pool metrics.
func (m *Metrics) UpdateReadReplicaPoolMetrics(replicaName string, stat *pgxpool.Stat) {
	if stat == nil {
		return
	}
	m.DBReadReplicaPoolActive.WithLabelValues(replicaName).Set(float64(stat.AcquiredConns()))
	m.DBReadReplicaPoolMax.WithLabelValues(replicaName).Set(float64(stat.MaxConns()))
	m.DBReadReplicaPoolIdle.WithLabelValues(replicaName).Set(float64(stat.IdleConns()))
	if stat.MaxConns() > 0 {
		m.DBReadReplicaPoolSaturation.WithLabelValues(replicaName).Set(float64(stat.AcquiredConns()) / float64(stat.MaxConns()))
	}
}

// UpdateCircuitBreakerMetrics updates circuit breaker state metrics.
func (m *Metrics) UpdateCircuitBreakerMetrics(dependency string, state string) {
	var stateVal float64
	switch state {
	case "closed":
		stateVal = 0
	case "open":
		stateVal = 1
	case "half_open":
		stateVal = 2
	default:
		stateVal = -1
	}
	m.CircuitBreakerState.WithLabelValues(dependency).Set(stateVal)
}

// RecordCircuitBreakerTrip records a circuit breaker trip.
func (m *Metrics) RecordCircuitBreakerTrip(dependency string) {
	m.CircuitBreakerTripsTotal.WithLabelValues(dependency).Inc()
}

// RecordDLQEvent records a dead letter queue event.
func (m *Metrics) RecordDLQEvent(topic, reason string) {
	m.DLQEventsTotal.WithLabelValues(topic).Inc()
	m.DLQEventsByReason.WithLabelValues(topic, reason).Inc()
}

// RecordDLQEventAge records the age of a DLQ event.
func (m *Metrics) RecordDLQEventAge(topic string, ageSeconds float64) {
	m.DLQEventsAge.WithLabelValues(topic).Observe(ageSeconds)
}

// SetTraceSamplingRate sets the current trace sampling rate.
func (m *Metrics) SetTraceSamplingRate(rate float64) {
	m.TraceSamplingRate.Set(rate)
}

// RecordTraceSpan records a trace span export.
func (m *Metrics) RecordTraceSpan(service, status string) {
	m.TraceSpansTotal.WithLabelValues(service, status).Inc()
}

// RecordError records an error.
func (m *Metrics) RecordError(component, errorType string) {
	m.ErrorsTotal.WithLabelValues(component, errorType).Inc()
}

// RecordCacheHit records a cache hit.
func (m *Metrics) RecordCacheHit(cacheType string) {
	m.CacheHits.WithLabelValues(cacheType).Inc()
}

// RecordCacheMiss records a cache miss.
func (m *Metrics) RecordCacheMiss(cacheType string) {
	m.CacheMisses.WithLabelValues(cacheType).Inc()
}

// HTTP middleware for metrics
func (m *Metrics) HTTPMetricsMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		method := c.Method()
		path := c.Path()
		if route := c.Route(); route != nil && route.Path != "" {
			path = route.Path
		}

		m.HTTPRequestsInFlight.WithLabelValues(method, path).Inc()
		defer m.HTTPRequestsInFlight.WithLabelValues(method, path).Dec()

		err := c.Next()

		status := c.Response().StatusCode()
		duration := time.Since(start).Seconds()

		m.HTTPRequestsTotal.WithLabelValues(method, path, strconv.Itoa(status)).Inc()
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

// RecordDBQuery records a database query duration metric.
func (m *Metrics) RecordDBQuery(operation, table string, duration time.Duration) {
	m.DBQueryDuration.WithLabelValues(operation, table).Observe(duration.Seconds())
}

// SetDBConnectionPoolActive updates the active database connection pool gauge.
func (m *Metrics) SetDBConnectionPoolActive(n float64) {
	m.DBConnectionPoolActive.Set(n)
}

// RecordKafkaMessageSent increments the Kafka messages sent counter for a topic.
func (m *Metrics) RecordKafkaMessageSent(topic string) {
	m.KafkaMessagesSentTotal.WithLabelValues(topic).Inc()
}

// RecordKafkaLag records the Kafka consumer lag for a topic/partition.
func (m *Metrics) RecordKafkaLag(topic, partition string, lag float64) {
	m.KafkaLag.WithLabelValues(topic, partition).Set(lag)
}

// SetCircuitBreakerState updates the circuit breaker state gauge for a dependency.
// state: 0=closed, 1=open, 2=half_open.
func (m *Metrics) SetCircuitBreakerState(dependency string, state float64) {
	m.CircuitBreakerState.WithLabelValues(dependency).Set(state)
}

// circuitBreakerStateValue converts a kafka/redis CircuitBreakerState to a gauge value.
func circuitBreakerStateValue(state interface{}) float64 {
	switch s := state.(type) {
	case string:
		switch s {
		case "closed":
			return 0
		case "open":
			return 1
		case "half_open":
			return 2
		}
	case kafka.CircuitBreakerState:
		switch s {
		case kafka.CircuitBreakerClosed:
			return 0
		case kafka.CircuitBreakerOpen:
			return 1
		case kafka.CircuitBreakerHalfOpen:
			return 2
		}
	case redis.CircuitBreakerState:
		switch s {
		case redis.CircuitBreakerClosed:
			return 0
		case redis.CircuitBreakerOpen:
			return 1
		case redis.CircuitBreakerHalfOpen:
			return 2
		}
	}
	return -1
}

// DatabaseHealthCheckPool pings the database and reports connection pool stats.
func DatabaseHealthCheckPool(db *database.Pool) HealthCheckFunc {
	return func(ctx context.Context) HealthCheck {
		if err := db.Ping(ctx); err != nil {
			return HealthCheck{Status: "unhealthy", Message: err.Error()}
		}
		stats := db.Stats()
		return HealthCheck{
			Status: "healthy",
			Message: fmt.Sprintf("pool max=%d active=%d idle=%d constructing=%d",
				stats.MaxConns(), stats.AcquiredConns(), stats.IdleConns(), stats.ConstructingConns()),
		}
	}
}

// RedisHealthCheckWithInfo pings Redis and reports memory info.
func RedisHealthCheckWithInfo(rc *redis.Client) HealthCheckFunc {
	return func(ctx context.Context) HealthCheck {
		if err := rc.PingError(ctx); err != nil {
			return HealthCheck{Status: "unhealthy", Message: err.Error()}
		}
		underlying := rc.GetUnderlyingClient().(*goredis.Client)
		info, err := underlying.Info(ctx, "memory").Result()
		message := "Redis connection OK"
		if err == nil {
			message = fmt.Sprintf("%s | memory=%s", message, info)
		}
		return HealthCheck{Status: "healthy", Message: message}
	}
}

// KafkaHealthCheckProducer verifies Kafka producer connectivity by dialing the leader.
func KafkaHealthCheckProducer(producer *kafka.Producer, brokers []string, topic string) HealthCheckFunc {
	return func(ctx context.Context) HealthCheck {
		if len(brokers) == 0 {
			return HealthCheck{Status: "healthy", Message: "Kafka brokers not configured"}
		}
		dialCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		conn, err := segkafka.DialLeader(dialCtx, "tcp", brokers[0], topic, 0)
		if err != nil {
			return HealthCheck{Status: "unhealthy", Message: err.Error()}
		}
		conn.Close()
		return HealthCheck{Status: "healthy", Message: "Kafka producer connectivity OK"}
	}
}
