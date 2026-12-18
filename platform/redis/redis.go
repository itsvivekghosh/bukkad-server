package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/platform/config"
	"github.com/redis/go-redis/v9"
)

// NewRedisClient creates a hardened Redis client with explicit timeouts and a
// warm idle pool so bursts at high TPS do not trigger connection storms.
func NewRedisClient(cfg config.RedisConfig) (*redis.Client, error) {
	poolSize := cfg.PoolSize
	if poolSize <= 0 {
		poolSize = 100
	}
	minIdle := poolSize / 4
	if minIdle < 1 {
		minIdle = 1
	}

	var client *redis.Client
	if len(cfg.SentinelAddrs) > 0 {
		master := cfg.SentinelMaster
		if master == "" {
			master = "mymaster"
		}
		client = redis.NewFailoverClient(&redis.FailoverOptions{
			MasterName:    master,
			SentinelAddrs: cfg.SentinelAddrs,
			Password:      cfg.Password,
			DB:            cfg.DB,
			PoolSize:      poolSize,
			MinIdleConns:  minIdle,
		})
	} else {
		client = redis.NewClient(&redis.Options{
			Addr:         fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
			Password:     cfg.Password,
			DB:           cfg.DB,
			PoolSize:     poolSize,
			MinIdleConns: minIdle,
			// Explicit timeouts so a slow Redis cannot stall request goroutines.
			DialTimeout:     5 * time.Second,
			ReadTimeout:     3 * time.Second,
			WriteTimeout:    3 * time.Second,
			PoolTimeout:     4 * time.Second,
			MaxRetries:      3,
			MinRetryBackoff: 8 * time.Millisecond,
			MaxRetryBackoff: 512 * time.Millisecond,
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return client, nil
}
