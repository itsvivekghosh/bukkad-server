package redis

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// RateLimitResult holds the result of a rate limit check
type RateLimitResult struct {
	Allowed     bool
	Remaining   int
	RetryAfter  time.Duration
	ResetTime   time.Time
}

// RateLimiterConfig holds rate limiter configuration
type RateLimiterConfig struct {
	RequestsPerWindow int
	WindowSize        time.Duration
	KeyPrefix         string
}

// SlidingWindowRateLimiter implements a distributed sliding window rate limiter using Redis sorted sets
type SlidingWindowRateLimiter struct {
	client *redis.Client
	config RateLimiterConfig
	script *redis.Script
}

// NewSlidingWindowRateLimiter creates a new Redis-backed sliding window rate limiter
func NewSlidingWindowRateLimiter(client *redis.Client, config RateLimiterConfig) *SlidingWindowRateLimiter {
	if config.RequestsPerWindow <= 0 {
		config.RequestsPerWindow = 100
	}
	if config.WindowSize <= 0 {
		config.WindowSize = 60 * time.Second
	}
	if config.KeyPrefix == "" {
		config.KeyPrefix = "ratelimit"
	}

	// Lua script for atomic check-and-increment
	// KEYS[1] = rate limit key
	// ARGV[1] = current timestamp (milliseconds)
	// ARGV[2] = window size (milliseconds)
	// ARGV[3] = limit
	// ARGV[4] = unique member (request ID)
	luaScript := `
local key = KEYS[1]
local now = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local limit = tonumber(ARGV[3])
local member = ARGV[4]

-- Remove expired entries
redis.call('ZREMRANGEBYSCORE', key, 0, now - window)

-- Count current requests in window
local count = redis.call('ZCARD', key)

-- Check if limit exceeded
if count >= limit then
	local ttl = redis.call('PTTL', key)
	if ttl < 0 then ttl = window end
	return {0, count, ttl}
end

-- Add new request
redis.call('ZADD', key, now, member)
redis.call('PEXPIRE', key, window)

return {1, count + 1, window}
`

	return &SlidingWindowRateLimiter{
		client: client,
		config: config,
		script: redis.NewScript(luaScript),
	}
}

// Allow checks if a request is allowed and returns the rate limit result
func (r *SlidingWindowRateLimiter) Allow(ctx context.Context, key string) (*RateLimitResult, error) {
	now := time.Now().UnixMilli()
	windowMs := r.config.WindowSize.Milliseconds()
	member := fmt.Sprintf("%d-%s", now, key)

	fullKey := fmt.Sprintf("%s:%s", r.config.KeyPrefix, key)

	result, err := r.script.Run(ctx, r.client, []string{fullKey}, now, windowMs, r.config.RequestsPerWindow, member).Slice()
	if err != nil {
		return nil, fmt.Errorf("rate limiter script failed: %w", err)
	}

	if len(result) < 3 {
		return nil, fmt.Errorf("unexpected script result: %v", result)
	}

	allowed, _ := strconv.ParseInt(fmt.Sprintf("%v", result[0]), 10, 64)
	count, _ := strconv.ParseInt(fmt.Sprintf("%v", result[1]), 10, 64)
	retryAfterMs, _ := strconv.ParseInt(fmt.Sprintf("%v", result[2]), 10, 64)

	remaining := r.config.RequestsPerWindow - int(count)
	if remaining < 0 {
		remaining = 0
	}

	var retryAfter time.Duration
	var resetTime time.Time
	if allowed == 0 {
		retryAfter = time.Duration(retryAfterMs) * time.Millisecond
		resetTime = time.Now().Add(retryAfter)
	} else {
		resetTime = time.Now().Add(r.config.WindowSize)
	}

	return &RateLimitResult{
		Allowed:    allowed == 1,
		Remaining:  remaining,
		RetryAfter: retryAfter,
		ResetTime:  resetTime,
	}, nil
}

// AllowN checks if n requests are allowed (for batch operations)
func (r *SlidingWindowRateLimiter) AllowN(ctx context.Context, key string, n int) (*RateLimitResult, error) {
	if n <= 1 {
		return r.Allow(ctx, key)
	}

	now := time.Now().UnixMilli()
	windowMs := r.config.WindowSize.Milliseconds()
	fullKey := fmt.Sprintf("%s:%s", r.config.KeyPrefix, key)

	// For batch, we need to check current count first
	minScore := strconv.FormatInt(now-windowMs, 10)
	maxScore := strconv.FormatInt(now, 10)
	count, err := r.client.ZCount(ctx, fullKey, minScore, maxScore).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to count requests: %w", err)
	}

	if int(count)+n > r.config.RequestsPerWindow {
		ttl, _ := r.client.PTTL(ctx, fullKey).Result()
		if ttl < 0 {
			ttl = r.config.WindowSize
		}
		return &RateLimitResult{
			Allowed:    false,
			Remaining:  0,
			RetryAfter: ttl,
			ResetTime:  time.Now().Add(ttl),
		}, nil
	}

	// Add all requests atomically
	pipe := r.client.Pipeline()
	for i := 0; i < n; i++ {
		member := fmt.Sprintf("%d-%d-%s", now, i, key)
		pipe.ZAdd(ctx, fullKey, redis.Z{Score: float64(now), Member: member})
	}
	pipe.PExpire(ctx, fullKey, r.config.WindowSize)
	_, err = pipe.Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to add requests: %w", err)
	}

	return &RateLimitResult{
		Allowed:    true,
		Remaining:  r.config.RequestsPerWindow - int(count) - n,
		RetryAfter: 0,
		ResetTime:  time.Now().Add(r.config.WindowSize),
	}, nil
}

// GetCurrentUsage returns the current request count for a key
func (r *SlidingWindowRateLimiter) GetCurrentUsage(ctx context.Context, key string) (int, error) {
	fullKey := fmt.Sprintf("%s:%s", r.config.KeyPrefix, key)
	now := time.Now().UnixMilli()
	windowMs := r.config.WindowSize.Milliseconds()

	minScore := strconv.FormatInt(now-windowMs, 10)
	maxScore := strconv.FormatInt(now, 10)
	count, err := r.client.ZCount(ctx, fullKey, minScore, maxScore).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to get current usage: %w", err)
	}

	return int(count), nil
}

// Reset resets the rate limit for a key
func (r *SlidingWindowRateLimiter) Reset(ctx context.Context, key string) error {
	fullKey := fmt.Sprintf("%s:%s", r.config.KeyPrefix, key)
	return r.client.Del(ctx, fullKey).Err()
}