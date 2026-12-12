package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/bhukkad/platform/observability/metrics"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
)

// CacheAside provides a generic cache-aside pattern implementation.
type CacheAside struct {
	client     redis.UniversalClient
	defaultTTL time.Duration
	keyPrefix  string
	flights    singleflight.Group
}

// NewCacheAside creates a new CacheAside instance.
func NewCacheAside(client *redis.Client, keyPrefix string, defaultTTL time.Duration) *CacheAside {
	return NewCacheAsideUniversal(client, keyPrefix, defaultTTL)
}

// NewCacheAsideUniversal creates a CacheAside backed by any go-redis
// UniversalClient (standalone *redis.Client or *redis.ClusterClient).
func NewCacheAsideUniversal(client redis.UniversalClient, keyPrefix string, defaultTTL time.Duration) *CacheAside {
	if defaultTTL <= 0 {
		defaultTTL = 5 * time.Minute
	}
	if keyPrefix == "" {
		keyPrefix = "cache"
	}
	return &CacheAside{
		client:     client,
		defaultTTL: defaultTTL,
		keyPrefix:  keyPrefix,
	}
}

// Get retrieves a value from cache, or calls the loader function if not found.
func (c *CacheAside) Get(ctx context.Context, key string, dest interface{}, loader func() (interface{}, error)) error {
	fullKey := c.keyPrefix + ":" + key

	// Try to get from cache
	val, err := c.client.Get(ctx, fullKey).Bytes()
	if err == nil {
		// Cache hit - unmarshal
		if err := json.Unmarshal(val, dest); err != nil {
			metrics.RecordCacheMiss("platform", c.keyPrefix)
			return c.loadAndCache(ctx, fullKey, dest, loader)
		}
		metrics.RecordCacheHit("platform", c.keyPrefix)
		return nil
	}

	if err != redis.Nil {
		metrics.RecordCacheMiss("platform", c.keyPrefix)
		return c.loadAndCache(ctx, fullKey, dest, loader)
	}

	// Cache miss - load and cache
	metrics.RecordCacheMiss("platform", c.keyPrefix)
	return c.loadAndCache(ctx, fullKey, dest, loader)
}

// GetWithTTL retrieves a value with custom TTL.
func (c *CacheAside) GetWithTTL(ctx context.Context, key string, dest interface{}, ttl time.Duration, loader func() (interface{}, error)) error {
	fullKey := c.keyPrefix + ":" + key

	val, err := c.client.Get(ctx, fullKey).Bytes()
	if err == nil {
		if err := json.Unmarshal(val, dest); err != nil {
			metrics.RecordCacheMiss("platform", c.keyPrefix)
			return c.loadAndCacheWithTTL(ctx, fullKey, dest, ttl, loader)
		}
		metrics.RecordCacheHit("platform", c.keyPrefix)
		return nil
	}

	if err != redis.Nil {
		metrics.RecordCacheMiss("platform", c.keyPrefix)
		return c.loadAndCacheWithTTL(ctx, fullKey, dest, ttl, loader)
	}

	metrics.RecordCacheMiss("platform", c.keyPrefix)
	return c.loadAndCacheWithTTL(ctx, fullKey, dest, ttl, loader)
}

// loadAndCache loads data using loader and caches it.
func (c *CacheAside) loadAndCache(ctx context.Context, fullKey string, dest interface{}, loader func() (interface{}, error)) error {
	return c.loadAndCacheWithTTL(ctx, fullKey, dest, c.defaultTTL, loader)
}

// loadAndCacheWithTTL loads data with custom TTL and caches it.
// Concurrent misses for the same key are coalesced via singleflight so a
// hot key expiry does not stampede the underlying loader/DB.
func (c *CacheAside) loadAndCacheWithTTL(ctx context.Context, fullKey string, dest interface{}, ttl time.Duration, loader func() (interface{}, error)) error {
	v, err, _ := c.flights.Do(fullKey, func() (interface{}, error) {
		data, err := loader()
		if err != nil {
			return nil, err
		}
		val, err := json.Marshal(data)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal cache value: %w", err)
		}
		// Best-effort cache write: on Redis failure still return the
		// loaded value to all coalesced callers.
		_ = c.client.Set(ctx, fullKey, val, ttl).Err()
		return val, nil
	})
	if err != nil {
		return err
	}
	val, _ := v.([]byte)
	return json.Unmarshal(val, dest)
}

// Set manually sets a value in cache.
func (c *CacheAside) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	fullKey := c.keyPrefix + ":" + key
	val, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal cache value: %w", err)
	}
	if ttl <= 0 {
		ttl = c.defaultTTL
	}
	return c.client.Set(ctx, fullKey, val, ttl).Err()
}

// Delete removes a key from cache.
func (c *CacheAside) Delete(ctx context.Context, key string) error {
	fullKey := c.keyPrefix + ":" + key
	return c.client.Del(ctx, fullKey).Err()
}

// DeletePattern removes all keys matching a pattern using SCAN iteration
// (never KEYS, which blocks Redis on large keyspaces).
func (c *CacheAside) DeletePattern(ctx context.Context, pattern string) error {
	fullPattern := c.keyPrefix + ":" + pattern
	iter := c.client.Scan(ctx, 0, fullPattern, 500).Iterator()
	var batch []string
	for iter.Next(ctx) {
		batch = append(batch, iter.Val())
		if len(batch) >= 500 {
			if err := c.client.Del(ctx, batch...).Err(); err != nil {
				return err
			}
			batch = batch[:0]
		}
	}
	if err := iter.Err(); err != nil {
		return err
	}
	if len(batch) > 0 {
		return c.client.Del(ctx, batch...).Err()
	}
	return nil
}

// Exists checks if a key exists in cache.
func (c *CacheAside) Exists(ctx context.Context, key string) (bool, error) {
	fullKey := c.keyPrefix + ":" + key
	count, err := c.client.Exists(ctx, fullKey).Result()
	return count > 0, err
}

// Increment increments a numeric value in cache.
func (c *CacheAside) Increment(ctx context.Context, key string) (int64, error) {
	fullKey := c.keyPrefix + ":" + key
	return c.client.Incr(ctx, fullKey).Result()
}

// Expire sets expiration on a key.
func (c *CacheAside) Expire(ctx context.Context, key string, ttl time.Duration) error {
	fullKey := c.keyPrefix + ":" + key
	return c.client.Expire(ctx, fullKey, ttl).Err()
}

// TTL returns the time to live of a key.
func (c *CacheAside) TTL(ctx context.Context, key string) (time.Duration, error) {
	fullKey := c.keyPrefix + ":" + key
	return c.client.TTL(ctx, fullKey).Result()
}

// Ping checks Redis connectivity.
func (c *CacheAside) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

// Client returns the underlying Redis client for advanced operations.
func (c *CacheAside) Client() redis.UniversalClient {
	return c.client
}
