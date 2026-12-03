package redis

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/bhukkad/catalog/pkg/logger"
)

// RedisClient wraps go-redis client with logging.
type RedisClient struct {
	client *redis.Client
	log    *logger.Logger
}

// RedisConfig holds Redis configuration.
type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
	PoolSize int
}

// NewRedisClient creates a new Redis client.
func NewRedisClient(cfg RedisConfig, log *logger.Logger) *RedisClient {
	client := redis.NewClient(&redis.Options{
		Addr:         cfg.Host + ":" + string(rune(cfg.Port)),
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: 5,
	})

	return &RedisClient{client: client, log: log}
}

// Client returns the underlying go-redis client.
func (r *RedisClient) Client() *redis.Client {
	return r.client
}

// Get retrieves a value from Redis.
func (r *RedisClient) Get(ctx context.Context, key string) (string, error) {
	start := time.Now()
	val, err := r.client.Get(ctx, key).Result()
	duration := time.Since(start)
	if err != nil && err != redis.Nil {
		r.log.ErrorContext(ctx, "redis_get_error", "key", key, "error", err, "duration_ms", duration.Milliseconds())
		return "", err
	}
	if err == nil {
		r.log.DebugContext(ctx, "redis_get_hit", "key", key, "duration_ms", duration.Milliseconds())
	} else {
		r.log.DebugContext(ctx, "redis_get_miss", "key", key, "duration_ms", duration.Milliseconds())
	}
	return val, err
}

// Set stores a value in Redis with expiration.
func (r *RedisClient) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	start := time.Now()
	err := r.client.Set(ctx, key, value, expiration).Err()
	duration := time.Since(start)
	if err != nil {
		r.log.ErrorContext(ctx, "redis_set_error", "key", key, "error", err, "duration_ms", duration.Milliseconds())
		return err
	}
	r.log.DebugContext(ctx, "redis_set", "key", key, "duration_ms", duration.Milliseconds())
	return nil
}

// Del deletes a key from Redis.
func (r *RedisClient) Del(ctx context.Context, keys ...string) error {
	start := time.Now()
	err := r.client.Del(ctx, keys...).Err()
	duration := time.Since(start)
	if err != nil {
		r.log.ErrorContext(ctx, "redis_del_error", "keys", keys, "error", err, "duration_ms", duration.Milliseconds())
		return err
	}
	r.log.DebugContext(ctx, "redis_del", "keys", keys, "duration_ms", duration.Milliseconds())
	return nil
}

// Exists checks if a key exists in Redis.
func (r *RedisClient) Exists(ctx context.Context, keys ...string) (int64, error) {
	start := time.Now()
	count, err := r.client.Exists(ctx, keys...).Result()
	duration := time.Since(start)
	if err != nil {
		r.log.ErrorContext(ctx, "redis_exists_error", "keys", keys, "error", err, "duration_ms", duration.Milliseconds())
		return 0, err
	}
	r.log.DebugContext(ctx, "redis_exists", "keys", keys, "count", count, "duration_ms", duration.Milliseconds())
	return count, nil
}

// Close closes the Redis connection.
func (r *RedisClient) Close() error {
	return r.client.Close()
}

var _ = context.Background
