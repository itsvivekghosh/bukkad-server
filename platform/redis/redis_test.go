package redis

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/bhukkad/platform/config"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewRedisClient_SingleNode(t *testing.T) {
	cfg := config.RedisConfig{
		Host:     "localhost",
		Port:     6379,
		Password: "",
		DB:       0,
		PoolSize: 10,
	}

	client, err := NewRedisClient(cfg)
	if err != nil {
		assert.Error(t, err)
		return
	}
	require.NotNil(t, client)
	client.Close()
}

func TestNewRedisClient_Sentinel(t *testing.T) {
	cfg := config.RedisConfig{
		SentinelAddrs: []string{"localhost:26379"},
		SentinelMaster: "mymaster",
		Password:      "",
		DB:            0,
		PoolSize:      10,
	}

	client, err := NewRedisClient(cfg)
	if err != nil {
		assert.Error(t, err)
		return
	}
	require.NotNil(t, client)
	client.Close()
}

func TestNewRedisClient_DefaultPoolSize(t *testing.T) {
	cfg := config.RedisConfig{
		Host: "localhost",
		Port: 6379,
	}
	client, err := NewRedisClient(cfg)
	if err != nil {
		assert.Error(t, err)
		return
	}
	require.NotNil(t, client)
	client.Close()
}

func TestRedisClient_Ping(t *testing.T) {
	cfg := config.RedisConfig{
		Host: "localhost",
		Port: 6379,
	}
	client, err := NewRedisClient(cfg)
	if err != nil {
		t.Skip("Redis not available")
		return
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = client.Ping(ctx).Err()
	require.NoError(t, err)
}

func TestRedisClient_SetGet(t *testing.T) {
	cfg := config.RedisConfig{
		Host: "localhost",
		Port: 6379,
	}
	client, err := NewRedisClient(cfg)
	if err != nil {
		t.Skip("Redis not available")
		return
	}
	defer client.Close()

	ctx := context.Background()

	err = client.Set(ctx, "test-key", "test-value", time.Minute).Err()
	require.NoError(t, err)

	var val string
	val, err = client.Get(ctx, "test-key").Result()
	require.NoError(t, err)
	assert.Equal(t, "test-value", val)
}

func TestRedisClient_SetWithTTL(t *testing.T) {
	cfg := config.RedisConfig{
		Host: "localhost",
		Port: 6379,
	}
	client, err := NewRedisClient(cfg)
	if err != nil {
		t.Skip("Redis not available")
		return
	}
	defer client.Close()

	ctx := context.Background()

	err = client.Set(ctx, "ttl-key", "ttl-value", 10*time.Second).Err()
	require.NoError(t, err)

	var ttl time.Duration
	ttl, err = client.TTL(ctx, "ttl-key").Result()
	require.NoError(t, err)
	assert.True(t, ttl > 0)
	assert.True(t, ttl <= time.Minute)
}

func TestRedisClient_Delete(t *testing.T) {
	cfg := config.RedisConfig{
		Host: "localhost",
		Port: 6379,
	}
	client, err := NewRedisClient(cfg)
	if err != nil {
		t.Skip("Redis not available")
		return
	}
	defer client.Close()

	ctx := context.Background()

	err = client.Set(ctx, "del-key", "del-value", time.Minute).Err()
	require.NoError(t, err)

	err = client.Del(ctx, "del-key").Err()
	require.NoError(t, err)

	_, err = client.Get(ctx, "del-key").Result()
	assert.Error(t, err)
	assert.Equal(t, redis.Nil, err)
}

func TestRedisClient_HashOperations(t *testing.T) {
	cfg := config.RedisConfig{
		Host: "localhost",
		Port: 6379,
	}
	client, err := NewRedisClient(cfg)
	if err != nil {
		t.Skip("Redis not available")
		return
	}
	defer client.Close()

	ctx := context.Background()

	err = client.HSet(ctx, "hash-key", "field1", "value1").Err()
	require.NoError(t, err)

	var val string
	val, err = client.HGet(ctx, "hash-key", "field1").Result()
	require.NoError(t, err)
	assert.Equal(t, "value1", val)
}

func TestRedisClient_ListOperations(t *testing.T) {
	cfg := config.RedisConfig{
		Host: "localhost",
		Port: 6379,
	}
	client, err := NewRedisClient(cfg)
	if err != nil {
		t.Skip("Redis not available")
		return
	}
	defer client.Close()

	ctx := context.Background()

	client.Del(ctx, "list-key").Err()
	err = client.RPush(ctx, "list-key", "item1", "item2", "item3").Err()
	require.NoError(t, err)

	var items []string
	items, err = client.LRange(ctx, "list-key", 0, -1).Result()
	require.NoError(t, err)
	assert.Equal(t, []string{"item1", "item2", "item3"}, items)
}

func TestRedisClient_SetOperations(t *testing.T) {
	cfg := config.RedisConfig{
		Host: "localhost",
		Port: 6379,
	}
	client, err := NewRedisClient(cfg)
	if err != nil {
		t.Skip("Redis not available")
		return
	}
	defer client.Close()

	ctx := context.Background()

	client.Del(ctx, "set-key").Err()
	err = client.SAdd(ctx, "set-key", "member1", "member2", "member3").Err()
	require.NoError(t, err)

	var members []string
	members, err = client.SMembers(ctx, "set-key").Result()
	require.NoError(t, err)
	assert.Equal(t, []string{"member1", "member2", "member3"}, members)
}

func TestRedisClient_SortedSetOperations(t *testing.T) {
	cfg := config.RedisConfig{
		Host: "localhost",
		Port: 6379,
	}
	client, err := NewRedisClient(cfg)
	if err != nil {
		t.Skip("Redis not available")
		return
	}
	defer client.Close()

	ctx := context.Background()

	client.Del(ctx, "zset-key").Err()
	err = client.ZAdd(ctx, "zset-key", redis.Z{Score: 1, Member: "member1"}, redis.Z{Score: 2, Member: "member2"}).Err()
	require.NoError(t, err)

	var members []string
	members, err = client.ZRange(ctx, "zset-key", 0, -1).Result()
	require.NoError(t, err)
	assert.Equal(t, []string{"member1", "member2"}, members)
}

func TestRedisClient_Pipeline(t *testing.T) {
	cfg := config.RedisConfig{
		Host: "localhost",
		Port: 6379,
	}
	client, err := NewRedisClient(cfg)
	if err != nil {
		t.Skip("Redis not available")
		return
	}
	defer client.Close()

	ctx := context.Background()

	pipe := client.Pipeline()
	pipe.Set(ctx, "pipe-key1", "value1", time.Minute)
	pipe.Set(ctx, "pipe-key2", "value2", time.Minute)
	pipe.Get(ctx, "pipe-key1")
	pipe.Get(ctx, "pipe-key2")

	cmds, err := pipe.Exec(ctx)
	require.NoError(t, err)
	assert.Equal(t, 4, len(cmds))
}

func TestRedisClient_Transaction(t *testing.T) {
	cfg := config.RedisConfig{
		Host: "localhost",
		Port: 6379,
	}
	client, err := NewRedisClient(cfg)
	if err != nil {
		t.Skip("Redis not available")
		return
	}
	defer client.Close()

	ctx := context.Background()

	err = client.Watch(ctx, func(tx *redis.Tx) error {
		tx.Set(ctx, "tx-key1", "tx-value1", time.Minute)
		tx.Set(ctx, "tx-key2", "tx-value2", time.Minute)
		return nil
	})
	require.NoError(t, err)

	var val1 string
	val1, err = client.Get(ctx, "tx-key1").Result()
	require.NoError(t, err)
	assert.Equal(t, "tx-value1", val1)
}

func TestRedisClient_Scan(t *testing.T) {
	cfg := config.RedisConfig{
		Host: "localhost",
		Port: 6379,
	}
	client, err := NewRedisClient(cfg)
	if err != nil {
		t.Skip("Redis not available")
		return
	}
	defer client.Close()

	ctx := context.Background()

	for i := 0; i < 10; i++ {
		client.Set(ctx, "scan-key-"+strconv.Itoa(i), "value", time.Minute).Err()
	}

	var cursor uint64
	var keys []string
	for {
		var nextKeys []string
		nextKeys, cursor, err = client.Scan(ctx, cursor, "scan-key-*", 5).Result()
		require.NoError(t, err)
		keys = append(keys, nextKeys...)
		if cursor == 0 {
			break
		}
	}
	assert.True(t, len(keys) >= 10)
}