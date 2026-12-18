package config

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfig_Load_Defaults(t *testing.T) {
	// Platform config Load() reads from env, so we need to set test env
	os.Setenv("SERVER_PORT", "8080")
	os.Setenv("DB_HOST", "localhost")
	os.Setenv("DB_PORT", "5432")
	os.Setenv("DB_USER", "postgres")
	os.Setenv("DB_PASSWORD", "postgres")
	os.Setenv("DB_DATABASE", "bhukkad")  // Platform uses DB_DATABASE not DB_NAME
	os.Setenv("DB_SSLMODE", "disable")
	os.Setenv("DB_MAX_CONNS", "500")
	os.Setenv("DB_MIN_CONNS", "100")
	os.Setenv("DB_MAX_CONN_LIFETIME", "5m")
	os.Setenv("DB_MAX_CONN_IDLE_TIME", "1m")
	os.Setenv("REDIS_HOST", "localhost")
	os.Setenv("REDIS_PORT", "6379")
	os.Setenv("REDIS_PASSWORD", "")
	os.Setenv("REDIS_DB", "0")
	os.Setenv("REDIS_POOL_SIZE", "200")
	os.Setenv("REDIS_MIN_IDLE_CONNS", "50")
	os.Setenv("KAFKA_BROKERS", "localhost:9092")
	os.Setenv("KAFKA_TOPIC", "events")
	os.Setenv("METRICS_ENABLED", "true")
	os.Setenv("METRICS_PATH", "/metrics")
	os.Setenv("METRICS_PORT", "9090")
	os.Setenv("TRACING_ENABLED", "true")
	os.Setenv("TRACING_EXPORTER_TYPE", "stdout")
	os.Setenv("TRACING_ENDPOINT", "localhost:4317")
	os.Setenv("TRACING_SAMPLE_RATE", "0.01")
	os.Setenv("LOG_LEVEL", "info")
	os.Setenv("LOG_FORMAT", "json")
	os.Setenv("LOG_OUTPUT", "stdout")
	defer func() {
		for _, k := range []string{
			"SERVER_PORT", "DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_DATABASE", "DB_SSLMODE",
			"DB_MAX_CONNS", "DB_MIN_CONNS", "DB_MAX_CONN_LIFETIME", "DB_MAX_CONN_IDLE_TIME",
			"REDIS_HOST", "REDIS_PORT", "REDIS_PASSWORD", "REDIS_DB", "REDIS_POOL_SIZE", "REDIS_MIN_IDLE_CONNS",
			"KAFKA_BROKERS", "KAFKA_TOPIC",
			"METRICS_ENABLED", "METRICS_PATH", "METRICS_PORT",
			"TRACING_ENABLED", "TRACING_EXPORTER_TYPE", "TRACING_ENDPOINT", "TRACING_SAMPLE_RATE",
			"LOG_LEVEL", "LOG_FORMAT", "LOG_OUTPUT",
		} {
			os.Unsetenv(k)
		}
	}()

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, 8084, cfg.Server.Port) // Admin overrides 8080 to 8084
	assert.Equal(t, "localhost", cfg.Database.Host)
	assert.Equal(t, 5432, cfg.Database.Port)
	assert.Equal(t, "postgres", cfg.Database.User)
	assert.Equal(t, "bhukkad", cfg.Database.Database)

	assert.Equal(t, "localhost", cfg.Redis.Host)
	assert.Equal(t, 6379, cfg.Redis.Port)

	assert.Equal(t, []string{"localhost:9092"}, cfg.Kafka.Brokers)
	assert.Equal(t, "events", cfg.Kafka.Topic)

	assert.Equal(t, 5*time.Minute, cfg.Search.SyncInterval)
	assert.Equal(t, 50, cfg.Search.MaxResults)
	assert.Equal(t, 0.8, cfg.Search.FuzzyThreshold)
	assert.True(t, cfg.Search.Enabled)
	assert.Equal(t, "postgres", cfg.Search.Provider)
}

func TestConfig_SearchConfig(t *testing.T) {
	cfg := &Config{
		Search: SearchConfig{
			Enabled:        true,
			Provider:       "elasticsearch",
			IndexName:      "test_index",
			SyncInterval:   10 * time.Minute,
			MaxResults:     100,
			FuzzyThreshold: 0.9,
		},
	}

	assert.True(t, cfg.Search.Enabled)
	assert.Equal(t, "elasticsearch", cfg.Search.Provider)
	assert.Equal(t, "test_index", cfg.Search.IndexName)
	assert.Equal(t, 10*time.Minute, cfg.Search.SyncInterval)
	assert.Equal(t, 100, cfg.Search.MaxResults)
	assert.Equal(t, 0.9, cfg.Search.FuzzyThreshold)
}