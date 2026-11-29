package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
)

// closeClient closes the Redis client
func closeClient(client redis.Cmdable) error {
	if standaloneClient, ok := client.(*redis.Client); ok {
		return standaloneClient.Close()
	}
	if clusterClient, ok := client.(*redis.ClusterClient); ok {
		return clusterClient.Close()
	}
	return nil
}

// subscribeClient subscribes to channels
func subscribeClient(client redis.Cmdable, ctx context.Context, channels ...string) *redis.PubSub {
	if standaloneClient, ok := client.(*redis.Client); ok {
		return standaloneClient.Subscribe(ctx, channels...)
	}
	if clusterClient, ok := client.(*redis.ClusterClient); ok {
		return clusterClient.Subscribe(ctx, channels...)
	}
	return nil
}

// RedisConfig holds Redis connection configuration
type RedisConfig struct {
	Host         string
	Port         int
	Password     string
	DB           int
	PoolSize     int
	MinIdleConns int
	DialTimeout  time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	MaxRetries   int
	EnableCluster bool
	ClusterNodes []string
}

// Client wraps redis.Client or redis.ClusterClient with additional functionality
type Client struct {
	client  redis.Cmdable
	config  *redis.Options
	isCluster bool
}

// New creates a new Redis client
func New(ctx context.Context, cfg RedisConfig) (*Client, error) {
	var client redis.Cmdable
	isCluster := false

	if cfg.EnableCluster && len(cfg.ClusterNodes) > 0 {
		client = redis.NewClusterClient(&redis.ClusterOptions{
			Addrs:        cfg.ClusterNodes,
			Password:     cfg.Password,
			PoolSize:     cfg.PoolSize,
			MinIdleConns: cfg.MinIdleConns,
			DialTimeout:  cfg.DialTimeout,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
			MaxRetries:   cfg.MaxRetries,
		})
		isCluster = true
	} else {
		client = redis.NewClient(&redis.Options{
			Addr:         fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
			Password:     cfg.Password,
			DB:           cfg.DB,
			PoolSize:     cfg.PoolSize,
			MinIdleConns: cfg.MinIdleConns,
			DialTimeout:  cfg.DialTimeout,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
			MaxRetries:   cfg.MaxRetries,
		})
	}

	// Test connection
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := client.Ping(pingCtx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping: %w", err)
	}

	c := &Client{
		client:    client,
		config:    &redis.Options{
			Addr:         fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
			Password:     cfg.Password,
			DB:           cfg.DB,
			PoolSize:     cfg.PoolSize,
			MinIdleConns: cfg.MinIdleConns,
			DialTimeout:  cfg.DialTimeout,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
			MaxRetries:   cfg.MaxRetries,
		},
		isCluster: isCluster,
	}

	log.Info().
		Str("host", cfg.Host).
		Int("port", cfg.Port).
		Int("db", cfg.DB).
		Bool("cluster", cfg.EnableCluster).
		Msg("Redis connected successfully")

	return c, nil
}

// Close closes the Redis connection
func (c *Client) Close() error {
	log.Info().Msg("Redis connection closed")
	if standaloneClient, ok := c.client.(*redis.Client); ok {
		return standaloneClient.Close()
	}
	if clusterClient, ok := c.client.(*redis.ClusterClient); ok {
		return clusterClient.Close()
	}
	return nil
}

// HealthCheck performs a health check on Redis
func (c *Client) HealthCheck(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return c.client.Ping(ctx).Err()
}

// GetStats returns Redis pool statistics
func (c *Client) GetStats() *redis.PoolStats {
	if standaloneClient, ok := c.client.(*redis.Client); ok {
		return standaloneClient.PoolStats()
	}
	return nil
}

// GetUnderlyingClient returns the underlying go-redis client
func (c *Client) GetUnderlyingClient() *redis.Client {
	if standaloneClient, ok := c.client.(*redis.Client); ok {
		return standaloneClient
	}
	return nil
}

// WithContext returns a new client with the given context
func (c *Client) WithContext(ctx context.Context) *Client {
	return &Client{client: c.client}
}

// ========== Key Operations ==========

// Set sets a key with expiration
func (c *Client) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return c.client.Set(ctx, key, value, expiration).Err()
}

// SetNX sets a key only if it doesn't exist
func (c *Client) SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error) {
	return c.client.SetNX(ctx, key, value, expiration).Result()
}

// Get gets a value by key
func (c *Client) Get(ctx context.Context, key string) (string, error) {
	return c.client.Get(ctx, key).Result()
}

// GetDel gets and deletes a key
func (c *Client) GetDel(ctx context.Context, key string) (string, error) {
	return c.client.GetDel(ctx, key).Result()
}

// MGet gets multiple keys
func (c *Client) MGet(ctx context.Context, keys ...string) ([]interface{}, error) {
	return c.client.MGet(ctx, keys...).Result()
}

// Del deletes keys
func (c *Client) Del(ctx context.Context, keys ...string) (int64, error) {
	return c.client.Del(ctx, keys...).Result()
}

// Exists checks if keys exist
func (c *Client) Exists(ctx context.Context, keys ...string) (int64, error) {
	return c.client.Exists(ctx, keys...).Result()
}

// Expire sets expiration on a key
func (c *Client) Expire(ctx context.Context, key string, expiration time.Duration) (bool, error) {
	return c.client.Expire(ctx, key, expiration).Result()
}

// TTL returns the TTL of a key
func (c *Client) TTL(ctx context.Context, key string) (time.Duration, error) {
	return c.client.TTL(ctx, key).Result()
}

// Keys finds keys matching a pattern
func (c *Client) Keys(ctx context.Context, pattern string) ([]string, error) {
	return c.client.Keys(ctx, pattern).Result()
}

// Scan iterates over keys matching a pattern
func (c *Client) Scan(ctx context.Context, cursor uint64, match string, count int64) ([]string, uint64, error) {
	return c.client.Scan(ctx, cursor, match, count).Result()
}

// ========== Hash Operations ==========

// HSet sets field in hash
func (c *Client) HSet(ctx context.Context, key string, values ...interface{}) (int64, error) {
	return c.client.HSet(ctx, key, values...).Result()
}

// HGet gets field from hash
func (c *Client) HGet(ctx context.Context, key, field string) (string, error) {
	return c.client.HGet(ctx, key, field).Result()
}

// HMGet gets multiple fields from hash
func (c *Client) HMGet(ctx context.Context, key string, fields ...string) ([]interface{}, error) {
	return c.client.HMGet(ctx, key, fields...).Result()
}

// HGetAll gets all fields from hash
func (c *Client) HGetAll(ctx context.Context, key string) (map[string]string, error) {
	return c.client.HGetAll(ctx, key).Result()
}

// HDel deletes fields from hash
func (c *Client) HDel(ctx context.Context, key string, fields ...string) (int64, error) {
	return c.client.HDel(ctx, key, fields...).Result()
}

// HExists checks if field exists in hash
func (c *Client) HExists(ctx context.Context, key, field string) (bool, error) {
	return c.client.HExists(ctx, key, field).Result()
}

// HLen returns the number of fields in hash
func (c *Client) HLen(ctx context.Context, key string) (int64, error) {
	return c.client.HLen(ctx, key).Result()
}

// HKeys returns all fields in hash
func (c *Client) HKeys(ctx context.Context, key string) ([]string, error) {
	return c.client.HKeys(ctx, key).Result()
}

// HVals returns all values in hash
func (c *Client) HVals(ctx context.Context, key string) ([]string, error) {
	return c.client.HVals(ctx, key).Result()
}

// ========== List Operations ==========

// LPush pushes to left of list
func (c *Client) LPush(ctx context.Context, key string, values ...interface{}) (int64, error) {
	return c.client.LPush(ctx, key, values...).Result()
}

// RPush pushes to right of list
func (c *Client) RPush(ctx context.Context, key string, values ...interface{}) (int64, error) {
	return c.client.RPush(ctx, key, values...).Result()
}

// LPop pops from left of list
func (c *Client) LPop(ctx context.Context, key string) (string, error) {
	return c.client.LPop(ctx, key).Result()
}

// RPop pops from right of list
func (c *Client) RPop(ctx context.Context, key string) (string, error) {
	return c.client.RPop(ctx, key).Result()
}

// LRange gets a range of elements from list
func (c *Client) LRange(ctx context.Context, key string, start, stop int64) ([]string, error) {
	return c.client.LRange(ctx, key, start, stop).Result()
}

// LLen returns the length of list
func (c *Client) LLen(ctx context.Context, key string) (int64, error) {
	return c.client.LLen(ctx, key).Result()
}

// ========== Set Operations ==========

// SAdd adds members to set
func (c *Client) SAdd(ctx context.Context, key string, members ...interface{}) (int64, error) {
	return c.client.SAdd(ctx, key, members...).Result()
}

// SRem removes members from set
func (c *Client) SRem(ctx context.Context, key string, members ...interface{}) (int64, error) {
	return c.client.SRem(ctx, key, members...).Result()
}

// SMembers returns all members of set
func (c *Client) SMembers(ctx context.Context, key string) ([]string, error) {
	return c.client.SMembers(ctx, key).Result()
}

// SIsMember checks if member exists in set
func (c *Client) SIsMember(ctx context.Context, key string, member interface{}) (bool, error) {
	return c.client.SIsMember(ctx, key, member).Result()
}

// SCard returns the cardinality of set
func (c *Client) SCard(ctx context.Context, key string) (int64, error) {
	return c.client.SCard(ctx, key).Result()
}

// ========== Sorted Set Operations ==========

// ZAdd adds members to sorted set
func (c *Client) ZAdd(ctx context.Context, key string, members ...redis.Z) (int64, error) {
	return c.client.ZAdd(ctx, key, members...).Result()
}

// ZRem removes members from sorted set
func (c *Client) ZRem(ctx context.Context, key string, members ...interface{}) (int64, error) {
	return c.client.ZRem(ctx, key, members...).Result()
}

// ZRange returns a range of members from sorted set
func (c *Client) ZRange(ctx context.Context, key string, start, stop int64) ([]string, error) {
	return c.client.ZRange(ctx, key, start, stop).Result()
}

// ZRevRange returns a range of members from sorted set in reverse
func (c *Client) ZRevRange(ctx context.Context, key string, start, stop int64) ([]string, error) {
	return c.client.ZRevRange(ctx, key, start, stop).Result()
}

// ZScore returns the score of a member in sorted set
func (c *Client) ZScore(ctx context.Context, key, member string) (float64, error) {
	return c.client.ZScore(ctx, key, member).Result()
}

// ZCard returns the cardinality of sorted set
func (c *Client) ZCard(ctx context.Context, key string) (int64, error) {
	return c.client.ZCard(ctx, key).Result()
}

// ========== Pub/Sub Operations ==========

// Publish publishes a message to a channel
func (c *Client) Publish(ctx context.Context, channel string, message interface{}) (int64, error) {
	return c.client.Publish(ctx, channel, message).Result()
}

// Subscribe subscribes to channels
func (c *Client) Subscribe(ctx context.Context, channels ...string) *redis.PubSub {
	if standaloneClient, ok := c.client.(*redis.Client); ok {
		return standaloneClient.Subscribe(ctx, channels...)
	}
	if clusterClient, ok := c.client.(*redis.ClusterClient); ok {
		return clusterClient.Subscribe(ctx, channels...)
	}
	return nil
}

// ========== Pipeline Operations ==========

// Pipeline creates a new pipeline
func (c *Client) Pipeline() redis.Pipeliner {
	return c.client.Pipeline()
}

// Pipelined executes commands in a pipeline
func (c *Client) Pipelined(ctx context.Context, fn func(redis.Pipeliner) error) ([]redis.Cmder, error) {
	return c.client.Pipelined(ctx, fn)
}

// TxPipeline creates a transaction pipeline
func (c *Client) TxPipeline() redis.Pipeliner {
	return c.client.TxPipeline()
}

// ========== Lua Scripting ==========

// Eval executes a Lua script
func (c *Client) Eval(ctx context.Context, script string, keys []string, args ...interface{}) (interface{}, error) {
	return c.client.Eval(ctx, script, keys, args...).Result()
}

// EvalSha executes a Lua script by SHA
func (c *Client) EvalSha(ctx context.Context, sha1 string, keys []string, args ...interface{}) (interface{}, error) {
	return c.client.EvalSha(ctx, sha1, keys, args...).Result()
}

// ScriptLoad loads a Lua script
func (c *Client) ScriptLoad(ctx context.Context, script string) (string, error) {
	return c.client.ScriptLoad(ctx, script).Result()
}

// ========== Lock (Distributed Lock) ==========

// Lock represents a distributed lock
type Lock struct {
	client   redis.Cmdable
	key      string
	value    string
	expiry   time.Duration
	acquired bool
}

// TryLock attempts to acquire a lock
func (c *Client) TryLock(ctx context.Context, key, value string, expiry time.Duration) (*Lock, error) {
	lock := &Lock{
		client: c.client,
		key:    key,
		value:  value,
		expiry: expiry,
	}

	acquired, err := c.client.SetNX(ctx, key, value, expiry).Result()
	if err != nil {
		return nil, err
	}

	lock.acquired = acquired
	return lock, nil
}

// Lock attempts to acquire a lock with retries
func (c *Client) Lock(ctx context.Context, key, value string, expiry time.Duration, retries int, retryDelay time.Duration) (*Lock, error) {
	for i := 0; i < retries; i++ {
		lock, err := c.TryLock(ctx, key, value, expiry)
		if err != nil {
			return nil, err
		}
		if lock.acquired {
			return lock, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(retryDelay):
		}
	}
	return nil, fmt.Errorf("failed to acquire lock after %d retries", retries)
}

// Unlock releases the lock
func (l *Lock) Unlock(ctx context.Context) (bool, error) {
	if !l.acquired {
		return false, nil
	}

	// Use Lua script for atomic check-and-delete
	script := redis.NewScript(`
		if redis.call("get", KEYS[1]) == ARGV[1] then
			return redis.call("del", KEYS[1])
		else
			return 0
		end
	`)

	result, err := script.Run(ctx, l.client, []string{l.key}, l.value).Int()
	if err != nil {
		return false, err
	}

	l.acquired = false
	return result == 1, nil
}

// Extend extends the lock expiry
func (l *Lock) Extend(ctx context.Context, expiry time.Duration) (bool, error) {
	if !l.acquired {
		return false, nil
	}

	script := redis.NewScript(`
		if redis.call("get", KEYS[1]) == ARGV[1] then
			return redis.call("expire", KEYS[1], ARGV[2])
		else
			return 0
		end
	`)

	result, err := script.Run(ctx, l.client, []string{l.key}, l.value, int(expiry.Seconds())).Int()
	if err != nil {
		return false, err
	}

	return result == 1, nil
}

// ========== Rate Limiter ==========

// RateLimiter implements a sliding window rate limiter
type RateLimiter struct {
	client redis.Cmdable
	key    string
	limit  int
	window time.Duration
}

// NewRateLimiter creates a new rate limiter
func (c *Client) NewRateLimiter(key string, limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		client: c.client,
		key:    "ratelimit:" + key,
		limit:  limit,
		window: window,
	}
}

// Allow checks if a request is allowed
func (rl *RateLimiter) Allow(ctx context.Context) (bool, error) {
	now := time.Now().UnixNano()
	windowStart := now - rl.window.Nanoseconds()

	script := redis.NewScript(`
		redis.call("zremrangebyscore", KEYS[1], 0, ARGV[1])
		local count = redis.call("zcard", KEYS[1])
		if count < tonumber(ARGV[3]) then
			redis.call("zadd", KEYS[1], ARGV[2], ARGV[2])
			redis.call("expire", KEYS[1], ARGV[4])
			return 1
		end
		return 0
	`)

	result, err := script.Run(ctx, rl.client, []string{rl.key}, windowStart, now, rl.limit, int(rl.window.Seconds())).Int()
	if err != nil {
		return false, err
	}

	return result == 1, nil
}

// GetCurrentCount returns the current request count
func (rl *RateLimiter) GetCurrentCount(ctx context.Context) (int64, error) {
	now := time.Now().UnixNano()
	windowStart := now - rl.window.Nanoseconds()

	return rl.client.ZCount(ctx, rl.key, fmt.Sprintf("%d", windowStart), fmt.Sprintf("%d", now)).Result()
}