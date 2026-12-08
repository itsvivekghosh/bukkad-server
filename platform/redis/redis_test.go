package redis_test

import (
	"testing"

	"github.com/bhukkad/platform/config"
	"github.com/bhukkad/platform/redis"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewRedisClient(t *testing.T) {
	t.Skip("Requires Redis connection")
	
	client, err := redis.NewRedisClient(config.RedisConfig{
		Host: "localhost",
		Port: 6379,
	})
	require.NoError(t, err)
	require.NotNil(t, client)
}

func TestNewRedisClient_InvalidConfig(t *testing.T) {
	_, err := redis.NewRedisClient(config.RedisConfig{})
	assert.Error(t, err)
}
