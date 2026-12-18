package metrics

import (
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
)

func TestRecordHTTPRequest(t *testing.T) {
	// Test the function executes without panic
	RecordHTTPRequest("test-service", "GET", "/api/test", 200, 100*time.Millisecond, 100, 200)
}

func TestRecordGRPCRequest(t *testing.T) {
	RecordGRPCRequest("test-service", "TestMethod", "OK", 50*time.Millisecond, 100, 200)
}

func TestRecordDBQuery(t *testing.T) {
	RecordDBQuery("test-service", "SELECT", "users", 50*time.Millisecond)
}

func TestRecordCacheHit(t *testing.T) {
	RecordCacheHit("test-service", "redis")
}

func TestRecordCacheMiss(t *testing.T) {
	RecordCacheMiss("test-service", "redis")
}

func TestUpdateCacheHitRatio(t *testing.T) {
	UpdateCacheHitRatio("test-service", "redis", 0.85)
}

func TestUpdateTenantMetrics(t *testing.T) {
	UpdateTenantMetrics("tenant-123", 100, 500)
}

func TestRecordOrder(t *testing.T) {
	RecordOrder("tenant-123", "completed")
}

func TestRecordRevenue(t *testing.T) {
	RecordRevenue("tenant-123", "USD", 99.99)
}

func TestRecordGauge(t *testing.T) {
	RecordGauge("circuit_breaker_state", 1.0, prometheus.Labels{"service": "test-service"})
	RecordGauge("circuit_breaker_consecutive_failures", 5.0, prometheus.Labels{"service": "test-service"})
	RecordGauge("circuit_breaker_consecutive_successes", 10.0, prometheus.Labels{"service": "test-service"})
}

func TestIncrementCounter(t *testing.T) {
	IncrementCounter("circuit_breaker_trips_total", 1.0, prometheus.Labels{"service": "test-service"})
	IncrementCounter("circuit_breaker_requests_total", 5.0, prometheus.Labels{"service": "test-service"})
	IncrementCounter("circuit_breaker_failures_total", 1.0, prometheus.Labels{"service": "test-service"})
	IncrementCounter("circuit_breaker_successes_total", 5.0, prometheus.Labels{"service": "test-service"})
	IncrementCounter("http_client_requests_total", 10.0, prometheus.Labels{"service": "test-service", "method": "GET", "status": "OK", "status_code": "200"})
}

func TestRecordHistogram(t *testing.T) {
	RecordHistogram("http_client_duration_seconds", 0.1, prometheus.Labels{"service": "test-service", "method": "GET", "status": "OK", "status_code": "200"})
}

func TestCircuitBreakerState(t *testing.T) {
	// Test circuit breaker state values
	RecordGauge("circuit_breaker_state", 0, prometheus.Labels{"service": "test-service"}) // closed
	RecordGauge("circuit_breaker_state", 1, prometheus.Labels{"service": "test-service"}) // open
	RecordGauge("circuit_breaker_state", 2, prometheus.Labels{"service": "test-service"}) // half-open
}

func TestCircuitBreakerMetrics(t *testing.T) {
	IncrementCounter("circuit_breaker_trips_total", 1, prometheus.Labels{"service": "test-service"})
	IncrementCounter("circuit_breaker_requests_total", 100, prometheus.Labels{"service": "test-service"})
	IncrementCounter("circuit_breaker_failures_total", 5, prometheus.Labels{"service": "test-service"})
	IncrementCounter("circuit_breaker_successes_total", 95, prometheus.Labels{"service": "test-service"})
	RecordGauge("circuit_breaker_consecutive_failures", 3, prometheus.Labels{"service": "test-service"})
	RecordGauge("circuit_breaker_consecutive_successes", 50, prometheus.Labels{"service": "test-service"})
}

func TestHTTPMetrics(t *testing.T) {
	RecordHTTPRequest("test-service", "GET", "/api/test", 200, 100*time.Millisecond, 100, 200)
	RecordHTTPRequest("test-service", "POST", "/api/test", 201, 200*time.Millisecond, 500, 300)
}

func TestGRPCMetrics(t *testing.T) {
	RecordGRPCRequest("test-service", "GetUser", "OK", 50*time.Millisecond, 100, 200)
	RecordGRPCRequest("test-service", "CreateUser", "INVALID_ARGUMENT", 100*time.Millisecond, 200, 100)
}

func TestDBMetrics(t *testing.T) {
	RecordDBQuery("test-service", "SELECT", "users", 50*time.Millisecond)
	RecordDBQuery("test-service", "INSERT", "orders", 100*time.Millisecond)
}

func TestCacheMetrics(t *testing.T) {
	RecordCacheHit("test-service", "redis")
	RecordCacheMiss("test-service", "redis")
	UpdateCacheHitRatio("test-service", "redis", 0.9)
}

func TestTenantMetrics(t *testing.T) {
	UpdateTenantMetrics("tenant-123", 100, 500)
	RecordOrder("tenant-123", "completed")
	RecordRevenue("tenant-123", "USD", 99.99)
}

func TestSystemMetrics(t *testing.T) {
	// These are auto-updated by the system, just verify they exist
	assert.NotNil(t, GoroutinesCount)
	assert.NotNil(t, GCDuration)
}