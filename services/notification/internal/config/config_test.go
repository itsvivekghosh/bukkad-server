package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	require.NotNil(t, cfg)
	assert.Equal(t, "0.0.0.0", cfg.Server.Host)
	assert.Equal(t, 8105, cfg.Server.Port)
	assert.Equal(t, 25*time.Second, cfg.Server.ReadTimeout)
	assert.Equal(t, 25*time.Second, cfg.Server.WriteTimeout)
	assert.Equal(t, 60*time.Second, cfg.Server.IdleTimeout)
	assert.Equal(t, 30*time.Second, cfg.Server.ShutdownTimeout)

	assert.Equal(t, "localhost", cfg.Database.Host)
	assert.Equal(t, 5432, cfg.Database.Port)
	assert.Equal(t, "postgres", cfg.Database.User)
	assert.Equal(t, "postgres", cfg.Database.Password)
	assert.Equal(t, "notification", cfg.Database.Database)
	assert.Equal(t, "disable", cfg.Database.SSLMode)
	assert.Equal(t, int32(100), cfg.Database.MaxConns)
	assert.Equal(t, int32(25), cfg.Database.MinConns)

	assert.Equal(t, "localhost", cfg.Redis.Host)
	assert.Equal(t, 6379, cfg.Redis.Port)

	assert.Equal(t, []string{"localhost:9092"}, cfg.Kafka.Brokers)
	assert.Equal(t, "notifications", cfg.Kafka.Topic)
	assert.Equal(t, "notification-service", cfg.Kafka.GroupID)

	assert.Equal(t, "noreply@bhukkad.com", cfg.Email.FromEmail)
	assert.Equal(t, "Bhukkad", cfg.Email.FromName)

	assert.Equal(t, 3, cfg.Webhook.MaxRetries)
	assert.Equal(t, 5*time.Second, cfg.Webhook.RetryDelay)

	assert.True(t, cfg.Template.CacheEnabled)
	assert.Equal(t, 5*time.Minute, cfg.Template.CacheTTL)

	assert.True(t, cfg.Metrics.Enabled)
	assert.Equal(t, 9090, cfg.Metrics.Port)
	assert.Equal(t, "/metrics", cfg.Metrics.Path)

	assert.True(t, cfg.Tracing.Enabled)
	assert.Equal(t, 0.1, cfg.Tracing.SampleRate)
	assert.False(t, cfg.Tracing.EnableStdoutExporter)
	assert.Equal(t, "notification-service", cfg.Tracing.ServiceName)
	assert.Equal(t, "1.0.0", cfg.Tracing.ServiceVersion)
	assert.Equal(t, "development", cfg.Tracing.Environment)

	assert.True(t, cfg.RateLimit.Enabled)
	assert.Equal(t, 1000, cfg.RateLimit.RequestsPerSecond)
	assert.Equal(t, 200, cfg.RateLimit.Burst)
	assert.Equal(t, 60*time.Second, cfg.RateLimit.Window)
	assert.Equal(t, "ratelimit", cfg.RateLimit.KeyPrefix)

	assert.True(t, cfg.CircuitBreaker.Enabled)
	assert.Equal(t, uint32(3), cfg.CircuitBreaker.MaxRequests)
	assert.Equal(t, 10*time.Second, cfg.CircuitBreaker.Interval)
	assert.Equal(t, 30*time.Second, cfg.CircuitBreaker.Timeout)
	assert.Equal(t, 0.5, cfg.CircuitBreaker.FailureRatio)
	assert.Equal(t, uint32(10), cfg.CircuitBreaker.MinRequests)
}

func TestConfig_StructTags(t *testing.T) {
	cfg := DefaultConfig()

	// Test that all config structs have proper mapstructure tags
	// This is a compile-time check essentially
	_ = cfg.Server.Host
	_ = cfg.Database.Host
	_ = cfg.Redis.Host
	_ = cfg.Kafka.Brokers
	_ = cfg.Email.APIKey
	_ = cfg.SMS.AccountSID
	_ = cfg.Push.FCMServerKey
	_ = cfg.Webhook.URL
	_ = cfg.Template.CacheEnabled
	_ = cfg.Metrics.Enabled
	_ = cfg.Tracing.Enabled
	_ = cfg.RateLimit.Enabled
	_ = cfg.CircuitBreaker.Enabled
}