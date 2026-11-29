package router

import (
	"testing"
	"time"

	"com.bhukkad/gateway/internal/config"
)

func TestUpstreamProxy_NewUpstreamProxy(t *testing.T) {
	proxy := NewUpstreamProxy(nil)
	if proxy == nil {
		t.Fatal("expected non-nil proxy")
	}
	if proxy.client == nil {
		t.Fatal("expected non-nil client")
	}
}

func TestCircuitBreaker_NewCircuitBreaker(t *testing.T) {
	cb := NewCircuitBreaker("test-service", 3, 10*time.Second)
	if cb == nil {
		t.Fatal("expected non-nil circuit breaker")
	}
	if cb.isOpen() {
		t.Fatal("expected circuit breaker to be closed initially")
	}
}

func TestCircuitBreaker_OpenAfterMaxFails(t *testing.T) {
	cb := NewCircuitBreaker("test-service", 2, 10*time.Second)

	cb.recordFailure()
	if cb.isOpen() {
		t.Fatal("expected circuit breaker to be closed after 1 failure")
	}

	cb.recordFailure()
	if !cb.isOpen() {
		t.Fatal("expected circuit breaker to be open after 2 failures")
	}
}

func TestCircuitBreaker_RecordSuccessCloses(t *testing.T) {
	cb := NewCircuitBreaker("test-service", 2, 10*time.Second)

	cb.recordFailure()
	cb.recordFailure()
	if !cb.isOpen() {
		t.Fatal("expected circuit breaker to be open")
	}

	cb.recordSuccess()
	if cb.isOpen() {
		t.Fatal("expected circuit breaker to be closed after success")
	}
}

func TestCircuitBreakerRegistry(t *testing.T) {
	registry := NewCircuitBreakerRegistry(3, 10*time.Second)
	if registry == nil {
		t.Fatal("expected non-nil registry")
	}

	cb1 := registry.GetOrCreate("service-1")
	cb2 := registry.GetOrCreate("service-1")
	if cb1 != cb2 {
		t.Fatal("expected same circuit breaker for same service")
	}

	cb3 := registry.GetOrCreate("service-2")
	if cb1 == cb3 {
		t.Fatal("expected different circuit breaker for different service")
	}
}

func TestGatewayConfig_NewGatewayConfig(t *testing.T) {
	cfg := config.NewGatewayConfig()
	if cfg.Port == "" {
		t.Fatal("expected non-empty port")
	}
	if cfg.MaxRequestBytes <= 0 {
		t.Fatal("expected positive max request bytes")
	}
	if cfg.MaxResponseBytes <= 0 {
		t.Fatal("expected positive max response bytes")
	}
	if !cfg.RateLimitEnabled {
		t.Fatal("expected rate limit enabled by default")
	}
}

func TestGatewayRedisPoolProperties(t *testing.T) {
	props := config.NewGatewayRedisPoolProperties()
	if props.Shared.MaxConnections <= 0 {
		t.Fatal("expected positive max connections for shared pool")
	}
	if props.SseRelay.MaxConnections <= 0 {
		t.Fatal("expected positive max connections for SSE relay pool")
	}
}

func TestGatewayValidationProperties(t *testing.T) {
	props := config.NewGatewayValidationProperties()
	if props.MaxDepth <= 0 {
		t.Fatal("expected positive max depth")
	}
	if props.MaxKeyCount <= 0 {
		t.Fatal("expected positive max key count")
	}
}

func TestSSEConfig(t *testing.T) {
	cfg := config.NewSSEConfig()
	if cfg.RealtimeInstances == nil {
		t.Fatal("expected non-nil realtime instances")
	}
}

func TestRouteConfig(t *testing.T) {
	cfg := config.NewRouteConfig()
	if cfg.Methods == nil {
		t.Fatal("expected non-nil methods")
	}
	if cfg.Cacheable {
		t.Fatal("expected cacheable to be false by default")
	}
}
