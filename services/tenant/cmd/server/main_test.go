package main

import (
	"testing"

	"github.com/bhukkad/tenant/internal/config"
	"github.com/stretchr/testify/assert"
)

func TestCmdHelpers(t *testing.T) {
	cfg := &config.Config{}
	assert.Equal(t, "fallback", getServiceName(cfg, "fallback"))
	assert.Equal(t, "1.0.0", getServiceVersion(cfg))
	assert.Equal(t, "development", getEnvironment(cfg))
	cfg.Tracing.ServiceName = "svc"
	cfg.Tracing.ServiceVersion = "2.0"
	cfg.Tracing.Environment = "production"
	assert.Equal(t, "svc", getServiceName(cfg, "fallback"))
	assert.Equal(t, "2.0", getServiceVersion(cfg))
	assert.Equal(t, "production", getEnvironment(cfg))
}
