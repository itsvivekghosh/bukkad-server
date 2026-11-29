package mtls

import (
	"testing"
)

func TestConfig(t *testing.T) {
	c := &Config{}
	if c == nil {
		t.Fatal("expected non-nil config")
	}
}

func TestNewClientConfig(t *testing.T) {
	cfg := &Config{}
	c, err := NewTLSConfig(cfg)
	if err != nil {
		t.Fatalf("failed to create client config: %v", err)
	}
	if c == nil {
		t.Fatal("expected non-nil TLS config")
	}
}

func TestServerConfig(t *testing.T) {
	cfg := &ServerConfig{}
	c, err := NewServerTLSConfig(cfg)
	if err != nil {
		t.Fatalf("failed to create server config: %v", err)
	}
	if c == nil {
		t.Fatal("expected non-nil TLS config")
	}
}

func TestConfigEmpty(t *testing.T) {
	cfg := &Config{}
	c, err := NewTLSConfig(cfg)
	if err != nil {
		t.Fatalf("failed to create client config with empty config: %v", err)
	}
	if c == nil {
		t.Fatal("expected non-nil TLS config for empty config")
	}
}