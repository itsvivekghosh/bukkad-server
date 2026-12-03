package metrics

import (
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// RED metrics (Request, Error, Duration)
	HTTPRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "Total number of HTTP requests",
	}, []string{"service", "method", "path", "status"})

	HTTPRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_request_duration_seconds",
		Help:    "HTTP request latency in seconds",
		Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5},
	}, []string{"service", "method", "path"})

	HTTPRequestSize = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_request_size_bytes",
		Help:    "HTTP request size in bytes",
		Buckets: []float64{100, 500, 1000, 5000, 10000, 50000, 100000},
	}, []string{"service", "method"})

	HTTPResponseSize = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_response_size_bytes",
		Help:    "HTTP response size in bytes",
		Buckets: []float64{100, 500, 1000, 5000, 10000, 50000, 100000},
	}, []string{"service", "method"})

	GRPCRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "grpc_requests_total",
		Help: "Total number of gRPC requests",
	}, []string{"service", "method", "status"})

	GRPCRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "grpc_request_duration_seconds",
		Help:    "gRPC request latency in seconds",
		Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5},
	}, []string{"service", "method"})

	GRPCRequestSize = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "grpc_request_size_bytes",
		Help:    "gRPC request size in bytes",
		Buckets: []float64{100, 500, 1000, 5000, 10000, 50000, 100000},
	}, []string{"service", "method"})

	GRPCResponseSize = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "grpc_response_size_bytes",
		Help:    "gRPC response size in bytes",
		Buckets: []float64{100, 500, 1000, 5000, 10000, 50000, 100000},
	}, []string{"service", "method"})

	// Database metrics
	DBQueryDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "db_query_duration_seconds",
		Help:    "Database query latency in seconds",
		Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5},
	}, []string{"service", "operation", "table"})

	DBConnectionsActive = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "db_connections_active",
		Help: "Active database connections",
	}, []string{"service", "pool"})

	DBConnectionsIdle = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "db_connections_idle",
		Help: "Idle database connections",
	}, []string{"service", "pool"})

	// Cache metrics
	CacheHitTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "cache_hit_total",
		Help: "Total cache hits",
	}, []string{"service", "cache"})

	CacheMissTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "cache_miss_total",
		Help: "Total cache misses",
	}, []string{"service", "cache"})

	CacheHitRatio = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "cache_hit_ratio",
		Help: "Cache hit ratio",
	}, []string{"service", "cache"})

	// Business metrics
	TenantActiveUsers = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "tenant_active_users",
		Help: "Active users per tenant",
	}, []string{"tenant_id"})

	TenantTotalUsers = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "tenant_total_users",
		Help: "Total users per tenant",
	}, []string{"tenant_id"})

	OrdersTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "orders_total",
		Help: "Total orders",
	}, []string{"tenant_id", "status"})

	RevenueTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "revenue_total",
		Help: "Total revenue",
	}, []string{"tenant_id", "currency"})

	// System metrics
	GoroutinesCount = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "goroutines_count",
		Help: "Number of goroutines",
	})

	GCDuration = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "gc_duration_seconds",
		Help:    "GC duration in seconds",
		Buckets: []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1},
	})
)

func RecordHTTPRequest(service, method, path string, status int, duration time.Duration, reqSize, respSize int64) {
	HTTPRequestsTotal.WithLabelValues(service, method, path, strconv.Itoa(status)).Inc()
	HTTPRequestDuration.WithLabelValues(service, method, path).Observe(duration.Seconds())
	if reqSize > 0 {
		HTTPRequestSize.WithLabelValues(service, method).Observe(float64(reqSize))
	}
	if respSize > 0 {
		HTTPResponseSize.WithLabelValues(service, method).Observe(float64(respSize))
	}
}

func RecordGRPCRequest(service, method string, status string, duration time.Duration, reqSize, respSize int64) {
	GRPCRequestsTotal.WithLabelValues(service, method, status).Inc()
	GRPCRequestDuration.WithLabelValues(service, method).Observe(duration.Seconds())
	if reqSize > 0 {
		GRPCRequestSize.WithLabelValues(service, method).Observe(float64(reqSize))
	}
	if respSize > 0 {
		GRPCResponseSize.WithLabelValues(service, method).Observe(float64(respSize))
	}
}

func RecordDBQuery(service, operation, table string, duration time.Duration) {
	DBQueryDuration.WithLabelValues(service, operation, table).Observe(duration.Seconds())
}

func RecordCacheHit(service, cache string) {
	CacheHitTotal.WithLabelValues(service, cache).Inc()
}

func RecordCacheMiss(service, cache string) {
	CacheMissTotal.WithLabelValues(service, cache).Inc()
}

func UpdateCacheHitRatio(service, cache string, ratio float64) {
	CacheHitRatio.WithLabelValues(service, cache).Set(ratio)
}

func UpdateTenantMetrics(tenantID string, activeUsers, totalUsers int64) {
	TenantActiveUsers.WithLabelValues(tenantID).Set(float64(activeUsers))
	TenantTotalUsers.WithLabelValues(tenantID).Set(float64(totalUsers))
}

func RecordOrder(tenantID, status string) {
	OrdersTotal.WithLabelValues(tenantID, status).Inc()
}

func RecordRevenue(tenantID, currency string, amount float64) {
	RevenueTotal.WithLabelValues(tenantID, currency).Add(amount)
}