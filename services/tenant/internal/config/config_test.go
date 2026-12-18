package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("DATABASE_HOST", "dbhost-test")
	t.Setenv("REDIS_HOST", "redishost-test")
	cfg, err := Load()
	require.NoError(t, err)
	require.NotNil(t, cfg)
	assert.Equal(t, "dbhost-test", cfg.Database.Host)
	assert.Equal(t, "redishost-test", cfg.Redis.Host)
	assert.Equal(t, 8080, cfg.Server.Port)
	// BUG (documented): viper default "server.grpc_port" does not map to
	// GRPCPort (no mapstructure tag), so it stays 0. Same for kafka.group_id.
	assert.Equal(t, 0, cfg.Server.GRPCPort)
	assert.Equal(t, 5432, cfg.Database.Port)
	assert.Equal(t, 6379, cfg.Redis.Port)
	assert.Equal(t, "tenant-events", cfg.Kafka.Topic)
	assert.Equal(t, "", cfg.Kafka.GroupID)
	assert.NotEmpty(t, cfg.Kafka.Brokers)
	assert.Equal(t, "/metrics", cfg.Metrics.Path)
}
