package cache

import (
	"context"
	"crypto/tls"
	"fmt"
	"strings"
	"time"

	"github.com/bhukkad/auth/internal/config"
	"github.com/redis/go-redis/v9"
)

// RedisClient is an interface that both single-node and cluster clients implement
type RedisClient interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Del(ctx context.Context, keys ...string) (int64, error)
	Exists(ctx context.Context, keys ...string) (int64, error)
	Incr(ctx context.Context, key string) (int64, error)
	Expire(ctx context.Context, key string, expiration time.Duration) (bool, error)
	TTL(ctx context.Context, key string) (time.Duration, error)
	Ping(ctx context.Context) error
	Close() error
}

// singleClient wraps *redis.Client to implement RedisClient
type singleClient struct {
	client *redis.Client
}

func (c *singleClient) Get(ctx context.Context, key string) (string, error) {
	return c.client.Get(ctx, key).Result()
}

func (c *singleClient) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return c.client.Set(ctx, key, value, expiration).Err()
}

func (c *singleClient) Del(ctx context.Context, keys ...string) (int64, error) {
	return c.client.Del(ctx, keys...).Result()
}

func (c *singleClient) Exists(ctx context.Context, keys ...string) (int64, error) {
	return c.client.Exists(ctx, keys...).Result()
}

func (c *singleClient) Incr(ctx context.Context, key string) (int64, error) {
	return c.client.Incr(ctx, key).Result()
}

func (c *singleClient) Expire(ctx context.Context, key string, expiration time.Duration) (bool, error) {
	return c.client.Expire(ctx, key, expiration).Result()
}

func (c *singleClient) TTL(ctx context.Context, key string) (time.Duration, error) {
	return c.client.TTL(ctx, key).Result()
}

func (c *singleClient) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

func (c *singleClient) Close() error {
	return c.client.Close()
}

// clusterWrapper wraps *redis.ClusterClient to implement RedisClient
type clusterWrapper struct {
	client *redis.ClusterClient
}

func (c *clusterWrapper) Get(ctx context.Context, key string) (string, error) {
	return c.client.Get(ctx, key).Result()
}

func (c *clusterWrapper) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	return c.client.Set(ctx, key, value, expiration).Err()
}

func (c *clusterWrapper) Del(ctx context.Context, keys ...string) (int64, error) {
	return c.client.Del(ctx, keys...).Result()
}

func (c *clusterWrapper) Exists(ctx context.Context, keys ...string) (int64, error) {
	return c.client.Exists(ctx, keys...).Result()
}

func (c *clusterWrapper) Incr(ctx context.Context, key string) (int64, error) {
	return c.client.Incr(ctx, key).Result()
}

func (c *clusterWrapper) Expire(ctx context.Context, key string, expiration time.Duration) (bool, error) {
	return c.client.Expire(ctx, key, expiration).Result()
}

func (c *clusterWrapper) TTL(ctx context.Context, key string) (time.Duration, error) {
	return c.client.TTL(ctx, key).Result()
}

func (c *clusterWrapper) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

func (c *clusterWrapper) Close() error {
	return c.client.Close()
}

func NewRedisClient(cfg config.RedisConfig) (RedisClient, error) {
	var tlsConfig *tls.Config
	if cfg.TLSEnabled {
		tlsConfig = &tls.Config{
			MinVersion:         tls.VersionTLS12,
			InsecureSkipVerify: cfg.TLSSkipVerify,
		}
	}

	if cfg.ClusterEnabled {
		return newClusterClient(cfg, tlsConfig)
	}
	return newSingleClient(cfg, tlsConfig)
}

func newSingleClient(cfg config.RedisConfig, tlsConfig *tls.Config) (RedisClient, error) {
	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	client := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: 5,
		TLSConfig:    tlsConfig,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &singleClient{client: client}, nil
}

func newClusterClient(cfg config.RedisConfig, tlsConfig *tls.Config) (RedisClient, error) {
	nodes := strings.Split(cfg.ClusterNodes, ",")
	if len(nodes) == 0 {
		return nil, fmt.Errorf("no cluster nodes provided")
	}

	clusterClient := redis.NewClusterClient(&redis.ClusterOptions{
		Addrs:         strings.Split(cfg.ClusterNodes, ","),
		Password:      cfg.Password,
		PoolSize:      cfg.PoolSize,
		MinIdleConns:  5,
		TLSConfig:     tlsConfig,
		ReadOnly:      false,
		RouteByLatency: true,
		RouteRandomly:  false,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := clusterClient.Ping(ctx).Err(); err != nil {
		clusterClient.Close()
		return nil, fmt.Errorf("failed to connect to Redis Cluster: %w", err)
	}

	if err := verifyClusterSlots(ctx, clusterClient); err != nil {
		return nil, fmt.Errorf("cluster slots verification failed: %w", err)
	}

	return &clusterWrapper{client: clusterClient}, nil
}

func verifyClusterSlots(ctx context.Context, client *redis.ClusterClient) error {
	slots, err := client.ClusterSlots(ctx).Result()
	if err != nil {
		return fmt.Errorf("failed to get cluster slots: %w", err)
	}

	totalSlots := 0
	for _, slot := range slots {
		totalSlots += int(slot.End - slot.Start + 1)
	}

	if totalSlots != 16384 {
		return fmt.Errorf("incomplete slot coverage: %d/16384", totalSlots)
	}

	return nil
}

func IsClusterMode(cfg config.RedisConfig) bool {
	return cfg.ClusterEnabled
}