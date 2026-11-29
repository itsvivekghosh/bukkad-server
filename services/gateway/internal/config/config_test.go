package config

import (
	"testing"
	"time"
)

func TestGatewayConfig_Defaults(t *testing.T) {
	cfg := NewGatewayConfig()
	if cfg.Port != "8080" {
		t.Fatalf("expected port 8080, got %s", cfg.Port)
	}
	if cfg.ReadTimeout != 30*time.Second {
		t.Fatalf("expected read timeout 30s, got %v", cfg.ReadTimeout)
	}
	if cfg.WriteTimeout != 30*time.Second {
		t.Fatalf("expected write timeout 30s, got %v", cfg.WriteTimeout)
	}
	if cfg.IdleTimeout != 120*time.Second {
		t.Fatalf("expected idle timeout 120s, got %v", cfg.IdleTimeout)
	}
	if cfg.MaxRequestBytes != 2*1024*1024 {
		t.Fatalf("expected max request bytes 2MB, got %d", cfg.MaxRequestBytes)
	}
	if cfg.MaxResponseBytes != 10*1024*1024 {
		t.Fatalf("expected max response bytes 10MB, got %d", cfg.MaxResponseBytes)
	}
	if cfg.AuthEnabled {
		t.Fatal("expected auth disabled by default")
	}
	if cfg.CacheEnabled != true {
		t.Fatal("expected cache enabled by default")
	}
	if !cfg.RateLimitEnabled {
		t.Fatal("expected rate limit enabled by default")
	}
}

func TestGatewayRedisPoolProperties_Defaults(t *testing.T) {
	props := NewGatewayRedisPoolProperties()
	if props.Shared.IoThreads != 4 {
		t.Fatalf("expected shared io threads 4, got %d", props.Shared.IoThreads)
	}
	if props.Shared.MaxConnections != 256 {
		t.Fatalf("expected shared max connections 256, got %d", props.Shared.MaxConnections)
	}
	if props.SseRelay.IoThreads != 2 {
		t.Fatalf("expected SSE relay io threads 2, got %d", props.SseRelay.IoThreads)
	}
	if props.SseRelay.MaxConnections != 64 {
		t.Fatalf("expected SSE relay max connections 64, got %d", props.SseRelay.MaxConnections)
	}
}

func TestGatewayValidationProperties_Defaults(t *testing.T) {
	props := NewGatewayValidationProperties()
	if props.MaxDepth != 10 {
		t.Fatalf("expected max depth 10, got %d", props.MaxDepth)
	}
	if props.MaxKeyCount != 1000 {
		t.Fatalf("expected max key count 1000, got %d", props.MaxKeyCount)
	}
}

func TestSSEConfig_Defaults(t *testing.T) {
	cfg := NewSSEConfig()
	if len(cfg.RealtimeInstances) != 0 {
		t.Fatalf("expected empty realtime instances, got %v", cfg.RealtimeInstances)
	}
}

func TestRouteConfig_Defaults(t *testing.T) {
	cfg := NewRouteConfig()
	if len(cfg.Methods) != 0 {
		t.Fatalf("expected empty methods, got %v", cfg.Methods)
	}
	if cfg.Cacheable {
		t.Fatal("expected cacheable false by default")
	}
}
