package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	// DefaultTTL is the default cache TTL
	DefaultTTL = 5 * time.Minute

	// LocalCacheTTL is the TTL for local cache
	LocalCacheTTL = time.Minute

	// RefreshThreshold is the fraction of TTL at which to trigger async refresh
	RefreshThreshold = 0.8
)

var (
	ErrCacheMiss = fmt.Errorf("cache miss")
	ErrCacheFull = fmt.Errorf("cache full")
)

// CacheAside provides a write-through cache pattern
type CacheAside struct {
	client redis.UniversalClient
	prefix string
	ttl    time.Duration
}

// NewCacheAside is a convenience constructor for a single Redis client.
// (Restored after the cache package restructure renamed the constructor to
// NewCacheAsideUniversal; admin and platform-lib still call this name.)
func NewCacheAside(client *redis.Client, prefix string, ttl time.Duration) *CacheAside {
	return NewCacheAsideUniversal(client, prefix, ttl)
}

func NewCacheAsideUniversal(client redis.UniversalClient, prefix string, ttl time.Duration) *CacheAside {
	if ttl <= 0 {
		ttl = DefaultTTL
	}
	if prefix == "" {
		prefix = "cache"
	}
	return &CacheAside{
		client: client,
		prefix: prefix,
		ttl:    ttl,
	}
}

func (c *CacheAside) Get(ctx context.Context, key string, dest interface{}, fn func() (interface{}, error)) error {
	fullKey := c.prefix + ":" + key

	// Try to get from Redis
	data, err := c.client.Get(ctx, fullKey).Bytes()
	if err == nil {
		if err := json.Unmarshal(data, dest); err == nil {
			return nil
		}
	}

	// Cache miss - call the function
	val, err := fn()
	if err != nil {
		if err == ErrCacheMiss {
			return ErrCacheMiss
		}
		return err
	}

	// Store in Redis
	data, err = json.Marshal(val)
	if err != nil {
		return fmt.Errorf("marshal cache value: %w", err)
	}

	if err := c.client.Set(ctx, fullKey, data, c.ttl).Err(); err != nil {
		// Log error but don't fail the request
		// logger.Warn("failed to set cache", zap.Error(err))
	}

	// Copy to destination
	destData, _ := json.Marshal(val)
	json.Unmarshal(destData, dest)

	return nil
}

// GetWithTTL retrieves a value from cache and returns the remaining TTL
// Deprecated: Use GetWithCustomTTL for custom TTL support
func (c *CacheAside) GetWithTTL(ctx context.Context, key string, dest interface{}, ttl time.Duration, fn func() (interface{}, error)) (time.Duration, error) {
	return c.GetWithCustomTTL(ctx, key, dest, ttl, fn)
}

// GetWithCustomTTL retrieves a value from cache with custom TTL and returns the remaining TTL
func (c *CacheAside) GetWithCustomTTL(ctx context.Context, key string, dest interface{}, ttl time.Duration, fn func() (interface{}, error)) (time.Duration, error) {
	fullKey := c.prefix + ":" + key

	// Try to get from Redis with TTL
	data, err := c.client.Get(ctx, fullKey).Bytes()
	if err == nil {
		if err := json.Unmarshal(data, dest); err == nil {
			ttl, _ := c.client.TTL(ctx, fullKey).Result()
			return ttl, nil
		}
	}

	// Cache miss - call the function
	val, err := fn()
	if err != nil {
		if err == ErrCacheMiss {
			return 0, ErrCacheMiss
		}
		return 0, err
	}

	// Use provided TTL or default
	effectiveTTL := ttl
	if effectiveTTL <= 0 {
		effectiveTTL = c.ttl
	}

	// Store in Redis
	data, err = json.Marshal(val)
	if err != nil {
		return 0, fmt.Errorf("marshal cache value: %w", err)
	}

	if err := c.client.Set(ctx, fullKey, data, effectiveTTL).Err(); err != nil {
		// Log error but don't fail the request
	}

	// Copy to destination
	destData, _ := json.Marshal(val)
	json.Unmarshal(destData, dest)

	return effectiveTTL, nil
}

func (c *CacheAside) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if ttl <= 0 {
		ttl = c.ttl
	}

	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal cache value: %w", err)
	}

	fullKey := c.prefix + ":" + key
	return c.client.Set(ctx, fullKey, data, ttl).Err()
}

func (c *CacheAside) Delete(ctx context.Context, key string) error {
	fullKey := c.prefix + ":" + key
	return c.client.Del(ctx, fullKey).Err()
}

func (c *CacheAside) DeletePattern(ctx context.Context, pattern string) error {
	fullPattern := c.prefix + ":" + pattern
	var cursor uint64
	var totalDeleted int64

	for {
		keys, nextCursor, err := c.client.Scan(ctx, cursor, fullPattern, 100).Result()
		if err != nil {
			return fmt.Errorf("scan failed: %w", err)
		}

		if len(keys) > 0 {
			deleted, err := c.client.Del(ctx, keys...).Result()
			if err != nil {
				return fmt.Errorf("delete failed: %w", err)
			}
			totalDeleted += deleted
		}

		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}

	return nil
}

// RedisCache wraps Redis with common operations
type RedisCache struct {
	client redis.UniversalClient
	prefix string
	ttl    time.Duration
}

func NewRedisCache(client redis.UniversalClient, prefix string, ttl time.Duration) *RedisCache {
	if ttl <= 0 {
		ttl = DefaultTTL
	}
	if prefix == "" {
		prefix = "cache"
	}
	return &RedisCache{
		client: client,
		prefix: prefix,
		ttl:    ttl,
	}
}

func (r *RedisCache) Get(ctx context.Context, key string) (string, error) {
	return r.client.Get(ctx, r.prefix+":"+key).Result()
}

func (r *RedisCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if ttl <= 0 {
		ttl = r.ttl
	}

	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal cache value: %w", err)
	}

	return r.client.Set(ctx, r.prefix+":"+key, data, ttl).Err()
}

func (r *RedisCache) Delete(ctx context.Context, key string) error {
	return r.client.Del(ctx, r.prefix+":"+key).Err()
}

func (r *RedisCache) DeletePattern(ctx context.Context, pattern string) error {
	fullPattern := r.prefix + ":" + pattern
	var cursor uint64

	for {
		keys, nextCursor, err := r.client.Scan(ctx, cursor, fullPattern, 100).Result()
		if err != nil {
			return fmt.Errorf("scan failed: %w", err)
		}

		if len(keys) > 0 {
			if err := r.client.Del(ctx, keys...).Err(); err != nil {
				return fmt.Errorf("delete failed: %w", err)
			}
		}

		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}

	return nil
}

// LocalCache provides in-memory LRU cache with TTL
type LocalCache struct {
	mu         sync.RWMutex
	items      map[string]*CacheEntry
	maxSize    int
	defaultTTL time.Duration
	onEvict    func(key string, value interface{})
}

type CacheEntry struct {
	value      interface{}
	expiresAt  time.Time
	accessTime time.Time
}

func NewLocalCache(maxSize int, defaultTTL time.Duration, onEvict func(key string, value interface{})) *LocalCache {
	if maxSize <= 0 {
		maxSize = 10000
	}
	if defaultTTL <= 0 {
		defaultTTL = LocalCacheTTL
	}

	c := &LocalCache{
		items:      make(map[string]*CacheEntry),
		maxSize:    maxSize,
		defaultTTL: defaultTTL,
		onEvict:    onEvict,
	}

	// Start cleanup goroutine
	go c.cleanupLoop()

	return c
}

func (c *LocalCache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, ok := c.items[key]
	if !ok {
		return nil, false
	}

	if time.Now().After(entry.expiresAt) {
		return nil, false // Expired
	}

	entry.accessTime = time.Now()
	return entry.value, true
}

func (c *LocalCache) Set(key string, value interface{}, ttl time.Duration) {
	if ttl <= 0 {
		ttl = c.defaultTTL
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	// Evict if at capacity
	if len(c.items) >= c.maxSize {
		c.evictLRU()
	}

	c.items[key] = &CacheEntry{
		value:      value,
		expiresAt:  time.Now().Add(ttl),
		accessTime: time.Now(),
	}
}

func (c *LocalCache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, key)
}

func (c *LocalCache) evictLRU() {
	var oldestKey string
	var oldestTime time.Time
	first := true

	for k, v := range c.items {
		if first || v.accessTime.Before(oldestTime) {
			oldestKey = k
			oldestTime = v.accessTime
			first = false
		}
	}

	if oldestKey != "" {
		if c.onEvict != nil {
			c.onEvict(oldestKey, c.items[oldestKey].value)
		}
		delete(c.items, oldestKey)
	}
}

func (c *LocalCache) cleanupLoop() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		for k, v := range c.items {
			if now.After(v.expiresAt) {
				if c.onEvict != nil {
					c.onEvict(k, v.value)
				}
				delete(c.items, k)
			}
		}
		c.mu.Unlock()
	}
}

// RedisCircuitBreaker wraps Redis with circuit breaker pattern
type RedisCircuitBreaker struct {
	redis        redis.UniversalClient
	fallback     *LocalCache
	failureCount int32
	threshold    int32
	timeout      time.Duration
	mu           sync.RWMutex
	state        int32 // 0=closed, 1=open, 2=half-open
}

func NewRedisCircuitBreaker(redis redis.UniversalClient, fallback *LocalCache) *RedisCircuitBreaker {
	return &RedisCircuitBreaker{
		redis:     redis,
		fallback:  fallback,
		threshold: 10,
		timeout:   30 * time.Second,
	}
}

// IsOpen reports whether the circuit is currently open (Redis considered down).
func (cb *RedisCircuitBreaker) IsOpen() bool {
	if cb == nil {
		return false
	}
	return atomic.LoadInt32(&cb.state) == 1
}

func (cb *RedisCircuitBreaker) Get(ctx context.Context, key string) (string, error) {
	if atomic.LoadInt32(&cb.state) == 1 {
		if val, ok := cb.fallback.Get(key); ok {
			return val.(string), nil
		}
		return "", fmt.Errorf("cache miss (circuit open)")
	}

	val, err := cb.redis.Get(ctx, key).Result()
	if err != nil {
		if atomic.AddInt32(&cb.failureCount, 1) >= cb.threshold {
			atomic.StoreInt32(&cb.state, 1)
			go cb.resetAfterTimeout()
		}
		return cb.fallbackGet(key)
	}

	atomic.StoreInt32(&cb.failureCount, 0)
	return val, nil
}

func (cb *RedisCircuitBreaker) fallbackGet(key string) (string, error) {
	if val, ok := cb.fallback.Get(key); ok {
		return val.(string), nil
	}
	return "", fmt.Errorf("cache miss (fallback)")
}

func (cb *RedisCircuitBreaker) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if atomic.LoadInt32(&cb.state) == 1 {
		return cb.fallbackSet(key, value, ttl)
	}

	data, _ := json.Marshal(value)
	err := cb.redis.Set(ctx, key, data, ttl).Err()
	if err != nil {
		atomic.AddInt32(&cb.failureCount, 1)
		return cb.fallbackSet(key, value, ttl)
	}
	return nil
}

func (cb *RedisCircuitBreaker) fallbackSet(key string, value interface{}, ttl time.Duration) error {
	if ttl <= 0 {
		ttl = DefaultTTL
	}
	cb.fallback.Set(key, value, ttl)
	return nil
}

func (cb *RedisCircuitBreaker) resetAfterTimeout() {
	time.Sleep(cb.timeout)
	atomic.StoreInt32(&cb.state, 2) // Half-open

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := cb.redis.Ping(ctx).Err(); err == nil {
		atomic.StoreInt32(&cb.state, 0)
	} else {
		atomic.StoreInt32(&cb.state, 1)
		go cb.resetAfterTimeout()
	}
}

// EarlyRefreshCache refreshes cache entries before they expire
type EarlyRefreshCache struct {
	client     redis.UniversalClient
	prefix     string
	defaultTTL time.Duration
	refreshAt  float64
}

func NewEarlyRefreshCache(client redis.UniversalClient, prefix string, defaultTTL time.Duration, refreshAt float64) *EarlyRefreshCache {
	if refreshAt <= 0 || refreshAt >= 1 {
		refreshAt = RefreshThreshold
	}
	if defaultTTL <= 0 {
		defaultTTL = DefaultTTL
	}
	if prefix == "" {
		prefix = "cache"
	}

	return &EarlyRefreshCache{
		client:     client,
		prefix:     prefix,
		defaultTTL: defaultTTL,
		refreshAt:  refreshAt,
	}
}

func (c *EarlyRefreshCache) Get(ctx context.Context, key string) (string, error) {
	fullKey := c.prefix + ":" + key

	val, err := c.client.Get(ctx, fullKey).Result()
	if err == redis.Nil {
		return "", ErrCacheMiss
	}
	if err != nil {
		return "", err
	}

	// Need to use a concrete *redis.Client for TTL
	var ttl time.Duration
	if client, ok := c.client.(*redis.Client); ok {
		ttl, _ = client.TTL(ctx, fullKey).Result()
	} else {
		// Fallback: assume TTL is valid if we can't check
		ttl = c.defaultTTL
	}

	if ttl > 0 && ttl < time.Duration(float64(c.defaultTTL)*c.refreshAt) {
		go c.refreshAsync(ctx, fullKey)
	}

	return val, nil
}

func (c *EarlyRefreshCache) refreshAsync(ctx context.Context, key string) {
	// Extend TTL to prevent stampede while recomputing
	c.client.Expire(ctx, key, c.defaultTTL)
}

// InvalidationMessage represents a cache invalidation message
type InvalidationMessage struct {
	Pattern   string    `json:"pattern"`
	Keys      []string  `json:"keys,omitempty"`
	Timestamp time.Time `json:"timestamp"`
	Source    string    `json:"source"`
}

const InvalidationChannel = "cache:invalidation"

// PublishInvalidation publishes an invalidation message to Redis channel
func PublishInvalidation(ctx context.Context, client *redis.Client, channel, pattern string, keys []string, source string) error {
	msg := InvalidationMessage{
		Pattern:   pattern,
		Keys:      keys,
		Timestamp: time.Now(),
		Source:    source,
	}

	payload := fmt.Sprintf("%s:%s|%s|%s",
		msg.Pattern,
		strings.Join(msg.Keys, ","),
		msg.Timestamp.Format(time.RFC3339),
		msg.Source,
	)

	return client.Publish(ctx, channel, payload).Err()
}
