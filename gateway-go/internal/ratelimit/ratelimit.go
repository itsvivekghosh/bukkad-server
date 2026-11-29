package ratelimit

import (
	"context"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// Config holds rate limiter configuration
type Config struct {
	Enabled           bool
	RequestsPerSecond int
	Burst             int
	Window            time.Duration
	KeyGenerator      string
}

// RateLimiter implements a token bucket rate limiter using Redis
type RateLimiter struct {
	client           redis.Cmdable
	requestsPerSecond int
	burst            int
	window           time.Duration
	keyPrefix        string
	mu               sync.Mutex
	localCache       map[string]*tokenBucket
}

// tokenBucket represents a token bucket for rate limiting
type tokenBucket struct {
	tokens     float64
	lastRefill time.Time
	mu         sync.Mutex
}

// New creates a new rate limiter
func New(client *redis.Client, config Config) *RateLimiter {
	rl := &RateLimiter{
		client:           client,
		requestsPerSecond: config.RequestsPerSecond,
		burst:             config.Burst,
		window:            config.Window,
		keyPrefix:         "ratelimit:",
		localCache:        make(map[string]*tokenBucket),
	}

	// Start cleanup goroutine
	go rl.cleanup()

	return rl
}

// Allow checks if a request is allowed
func (rl *RateLimiter) Allow(ctx context.Context, key string) bool {
	if !rl.enabled() {
		return true
	}

	// Try local cache first
	rl.mu.Lock()
	bucket, exists := rl.localCache[key]
	if !exists {
		bucket = &tokenBucket{
			tokens:     float64(rl.burst),
			lastRefill: time.Now(),
		}
		rl.localCache[key] = bucket
	}
	rl.mu.Unlock()

	// Try to consume token
	return bucket.consume(1, rl.requestsPerSecond, rl.burst)
}

// consume tries to consume tokens from the bucket
func (tb *tokenBucket) consume(tokens int, requestsPerSecond, burst int) bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(tb.lastRefill)
	
	// Refill tokens based on elapsed time
	tb.tokens += elapsed.Seconds() * float64(requestsPerSecond)
	if tb.tokens > float64(burst) {
		tb.tokens = float64(burst)
	}
	tb.lastRefill = now

	if tb.tokens >= float64(tokens) {
		tb.tokens -= float64(tokens)
		return true
	}

	return false
}

// enabled returns whether rate limiting is enabled
func (rl *RateLimiter) enabled() bool {
	return rl.requestsPerSecond > 0
}

// cleanup periodically cleans up old entries from local cache
func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		rl.mu.Lock()
		now := time.Now()
		for key, bucket := range rl.localCache {
			bucket.mu.Lock()
			if now.Sub(bucket.lastRefill) > 10*time.Minute {
				delete(rl.localCache, key)
			}
			bucket.mu.Unlock()
		}
		rl.mu.Unlock()
	}
}

// GetStats returns rate limiter statistics
func (rl *RateLimiter) GetStats() map[string]interface{} {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	return map[string]interface{}{
		"local_cache_size": len(rl.localCache),
		"requests_per_second": rl.requestsPerSecond,
		"burst":              rl.burst,
		"window_seconds":     rl.window.Seconds(),
	}
}

// Reset resets rate limit for a key
func (rl *RateLimiter) Reset(key string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	delete(rl.localCache, key)
}