package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type MetricsConfig struct {
	Namespace string
	Subsystem string
}

type Metrics struct {
	namespace   string
	subsystem   string
	registry    *prometheus.Registry
	httpRequests *prometheus.CounterVec
	httpDuration *prometheus.HistogramVec
	httpInFlight *prometheus.GaugeVec
	grpcRequests *prometheus.CounterVec
	grpcDuration *prometheus.HistogramVec
	dbQueries   *prometheus.CounterVec
	dbDuration   *prometheus.HistogramVec
	cacheHits   *prometheus.CounterVec
	cacheMisses *prometheus.CounterVec
	kafkaProduced *prometheus.CounterVec
	kafkaConsumed *prometheus.CounterVec
	kafkaErrors *prometheus.CounterVec
	redisOps *prometheus.CounterVec
	redisDuration *prometheus.HistogramVec
	businessEvents *prometheus.CounterVec
	activeUsers prometheus.Gauge
}

func NewMetrics(config MetricsConfig) *Metrics {
	registry := prometheus.NewRegistry()
	factory := promauto.With(registry)

	m := &Metrics{
		namespace: config.Namespace,
		subsystem: config.Subsystem,
		registry:  registry,
	}

	m.httpRequests = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: config.Namespace,
		Subsystem: config.Subsystem,
		Name:      "http_requests_total",
		Help:      "Total number of HTTP requests",
	}, []string{"method", "path", "status"})

	m.httpDuration = factory.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: config.Namespace,
		Subsystem: config.Subsystem,
		Name:      "http_request_duration_seconds",
		Help:      "HTTP request duration in seconds",
		Buckets:   prometheus.DefBuckets,
	}, []string{"method", "path"})

	m.httpInFlight = factory.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: config.Namespace,
		Subsystem: config.Subsystem,
		Name:      "http_requests_in_flight",
		Help:      "Number of HTTP requests currently being processed",
	}, []string{"method", "path"})

	m.grpcRequests = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: config.Namespace,
		Subsystem: config.Subsystem,
		Name:      "grpc_requests_total",
		Help:      "Total number of gRPC requests",
	}, []string{"method", "status"})

	m.grpcDuration = factory.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: config.Namespace,
		Subsystem: config.Subsystem,
		Name:      "grpc_request_duration_seconds",
		Help:      "gRPC request duration in seconds",
		Buckets:   prometheus.DefBuckets,
	}, []string{"method"})

	m.dbQueries = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: config.Namespace,
		Subsystem: config.Subsystem,
		Name:      "db_queries_total",
		Help:      "Total number of database queries",
	}, []string{"operation", "table", "status"})

	m.dbDuration = factory.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: config.Namespace,
		Subsystem: config.Subsystem,
		Name:      "db_query_duration_seconds",
		Help:      "Database query duration in seconds",
		Buckets:   prometheus.DefBuckets,
	}, []string{"operation", "table"})

	m.cacheHits = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: config.Namespace,
		Subsystem: config.Subsystem,
		Name:      "cache_hits_total",
		Help:      "Total number of cache hits",
	}, []string{"cache", "operation"})

	m.cacheMisses = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: config.Namespace,
		Subsystem: config.Subsystem,
		Name:      "cache_misses_total",
		Help:      "Total number of cache misses",
	}, []string{"cache", "operation"})

	m.kafkaProduced = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: config.Namespace,
		Subsystem: config.Subsystem,
		Name:      "kafka_messages_produced_total",
		Help:      "Total number of Kafka messages produced",
	}, []string{"topic", "status"})

	m.kafkaConsumed = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: config.Namespace,
		Subsystem: config.Subsystem,
		Name:      "kafka_messages_consumed_total",
		Help:      "Total number of Kafka messages consumed",
	}, []string{"topic", "status"})

	m.kafkaErrors = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: config.Namespace,
		Subsystem: config.Subsystem,
		Name:      "kafka_errors_total",
		Help:      "Total number of Kafka errors",
	}, []string{"topic", "operation", "error"})

	m.redisOps = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: config.Namespace,
		Subsystem: config.Subsystem,
		Name:      "redis_operations_total",
		Help:      "Total number of Redis operations",
	}, []string{"operation", "status"})

	m.redisDuration = factory.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: config.Namespace,
		Subsystem: config.Subsystem,
		Name:      "redis_operation_duration_seconds",
		Help:      "Redis operation duration in seconds",
		Buckets:   prometheus.DefBuckets,
	}, []string{"operation"})

	m.businessEvents = factory.NewCounterVec(prometheus.CounterOpts{
		Namespace: config.Namespace,
		Subsystem: config.Subsystem,
		Name:      "business_events_total",
		Help:      "Total number of business events",
	}, []string{"event_type", "entity", "status"})

	m.activeUsers = factory.NewGauge(prometheus.GaugeOpts{
		Namespace: config.Namespace,
		Subsystem: config.Subsystem,
		Name:      "active_users",
		Help:      "Number of active users",
	})

	return m
}

func (m *Metrics) Registry() *prometheus.Registry {
	return m.registry
}

func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
}

func (m *Metrics) RecordHTTPRequest(method, path string, status int, duration time.Duration) {
	m.httpRequests.WithLabelValues(method, path, strconv.Itoa(status)).Inc()
	m.httpDuration.WithLabelValues(method, path).Observe(duration.Seconds())
}

func (m *Metrics) IncHTTPInFlight(method, path string) {
	m.httpInFlight.WithLabelValues(method, path).Inc()
}

func (m *Metrics) DecHTTPInFlight(method, path string) {
	m.httpInFlight.WithLabelValues(method, path).Dec()
}

func (m *Metrics) RecordGRPCRequest(method, status string) {
	m.grpcRequests.WithLabelValues(method, status).Inc()
}

func (m *Metrics) RecordGRPCDuration(method string, duration time.Duration) {
	m.grpcDuration.WithLabelValues(method).Observe(duration.Seconds())
}

func (m *Metrics) RecordDBQuery(operation, table, status string) {
	m.dbQueries.WithLabelValues(operation, table, status).Inc()
}

func (m *Metrics) RecordDBDuration(operation, table string, duration time.Duration) {
	m.dbDuration.WithLabelValues(operation, table).Observe(duration.Seconds())
}

func (m *Metrics) RecordCacheHit(cache, operation string) {
	m.cacheHits.WithLabelValues(cache, operation).Inc()
}

func (m *Metrics) RecordCacheMiss(cache, operation string) {
	m.cacheMisses.WithLabelValues(cache, operation).Inc()
}

func (m *Metrics) RecordKafkaProduced(topic, status string) {
	m.kafkaProduced.WithLabelValues(topic, status).Inc()
}

func (m *Metrics) RecordKafkaConsumed(topic, status string) {
	m.kafkaConsumed.WithLabelValues(topic, status).Inc()
}

func (m *Metrics) RecordKafkaError(topic, operation, error string) {
	m.kafkaErrors.WithLabelValues(topic, operation, error).Inc()
}

func (m *Metrics) RecordRedisOp(operation, status string) {
	m.redisOps.WithLabelValues(operation, status).Inc()
}

func (m *Metrics) RecordRedisDuration(operation string, duration time.Duration) {
	m.redisDuration.WithLabelValues(operation).Observe(duration.Seconds())
}

func (m *Metrics) RecordBusinessEvent(eventType, entity, status string) {
	m.businessEvents.WithLabelValues(eventType, entity, status).Inc()
}

func (m *Metrics) SetActiveUsers(count int) {
	m.activeUsers.Set(float64(count))
}

func (m *Metrics) IncActiveUsers() {
	m.activeUsers.Inc()
}

func (m *Metrics) DecActiveUsers() {
	m.activeUsers.Dec()
}

type MetricsMiddleware struct {
	metrics *Metrics
}

func NewMetricsMiddleware(m *Metrics) *MetricsMiddleware {
	return &MetricsMiddleware{metrics: m}
}

func (mm *MetricsMiddleware) HTTPMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			mm.metrics.IncHTTPInFlight(r.Method, r.URL.Path)
			defer mm.metrics.DecHTTPInFlight(r.Method, r.URL.Path)

			wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
			next.ServeHTTP(wrapped, r)

			duration := time.Since(start)
			mm.metrics.RecordHTTPRequest(r.Method, r.URL.Path, wrapped.statusCode, duration)
		})
	}
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func NewMetricsServer(metrics *Metrics, port string) *http.Server {
	mux := http.NewServeMux()
	mux.Handle("/metrics", metrics.Handler())
	return &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}
}