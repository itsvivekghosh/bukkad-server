package cache

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/tenant/internal/config"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIsClusterMode(t *testing.T) {
	assert.False(t, IsClusterMode(config.RedisConfig{}))
	assert.True(t, IsClusterMode(config.RedisConfig{ClusterEnabled: true}))
}

func TestNewRedisClientUnreachable(t *testing.T) {
	// single: ping timeout 5s in impl; use closed port for fast refuse
	cfg := config.RedisConfig{Host: "127.0.0.1", Port: 1, PoolSize: 1}
	_, err := NewRedisClient(cfg)
	assert.Error(t, err)

	cfg2 := config.RedisConfig{Host: "127.0.0.1", Port: 1, ClusterEnabled: true, ClusterNodes: "127.0.0.1:1", PoolSize: 1}
	_, err = NewRedisClient(cfg2)
	assert.Error(t, err)
}

func TestSingleAndClusterClientDead(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	rc := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", DialTimeout: 100 * time.Millisecond, ReadTimeout: 100 * time.Millisecond, MaxRetries: 0})
	sc := &singleClient{client: rc}
	assert.Error(t, sc.Ping(ctx))
	_, err := sc.Get(ctx, "k")
	assert.Error(t, err)
	assert.Error(t, sc.Set(ctx, "k", "v", time.Minute))
	_, err = sc.Del(ctx, "k")
	assert.Error(t, err)
	_, err = sc.Exists(ctx, "k")
	assert.Error(t, err)
	_, err = sc.Incr(ctx, "k")
	assert.Error(t, err)
	_, err = sc.Expire(ctx, "k", time.Minute)
	assert.Error(t, err)
	_, err = sc.TTL(ctx, "k")
	assert.Error(t, err)
	assert.Same(t, rc, sc.UnderlyingClient())
	require.NoError(t, sc.Close())

	cc := redis.NewClusterClient(&redis.ClusterOptions{Addrs: []string{"127.0.0.1:1"}, DialTimeout: 100 * time.Millisecond, ReadTimeout: 100 * time.Millisecond, MaxRetries: 0})
	cl := &clusterCliType{client: cc}
	assert.Error(t, cl.Ping(ctx))
	_, err = cl.Get(ctx, "k")
	assert.Error(t, err)
	assert.Error(t, cl.Set(ctx, "k", "v", time.Minute))
	_, err = cl.Del(ctx, "k")
	assert.Error(t, err)
	_, err = cl.Exists(ctx, "k")
	assert.Error(t, err)
	_, err = cl.Incr(ctx, "k")
	assert.Error(t, err)
	_, err = cl.Expire(ctx, "k", time.Minute)
	assert.Error(t, err)
	_, err = cl.TTL(ctx, "k")
	assert.Error(t, err)
	assert.Nil(t, cl.UnderlyingClient()) // documented cluster limitation
	require.NoError(t, cl.Close())

	// verifyClusterSlots against dead cluster errors
	err = verifyClusterSlots(ctx, cc)
	assert.Error(t, err)
}
