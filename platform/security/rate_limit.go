package security

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// SlidingWindowRateLimiter implements rate limiting using Redis sorted sets
type SlidingWindowRateLimiter struct {
	client     *redis.Client
	keyPrefix  string
	mu         sync.Mutex
	luaScripts map[string]*redis.Script
}

func NewSlidingWindowRateLimiter(client *redis.Client) *SlidingWindowRateLimiter {
	r := &SlidingWindowRateLimiter{
		client:    client,
		keyPrefix: "ratelimit:",
		luaScripts: make(map[string]*redis.Script),
	}
	r.registerScripts()
	return r
}

func (r *SlidingWindowRateLimiter) registerScripts() {
	// Atomic check and increment
	r.luaScripts["check_and_increment"] = redis.NewScript(`
		local key = KEYS[1]
		local limit = tonumber(ARGV[1])
		local window = tonumber(ARGV[2])
		local now = tonumber(ARGV[3])
		local windowStart = now - window
		
		redis.call('ZREMRANGEBYSCORE', key, '-inf', windowStart)
		local count = redis.call('ZCARD', key)
		
		if count >= limit then
			return {0, count}
		end
		
		redis.call('ZADD', key, now, tostring(now))
		redis.call('EXPIRE', key, math.ceil(window / 1000) + 1)
		return {1, count + 1}
	`)
}

func (r *SlidingWindowRateLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (allowed bool, current int, err error) {
	fullKey := r.keyPrefix + key
	now := time.Now().UnixMilli()

	result, err := r.luaScripts["check_and_increment"].Run(ctx, r.client, []string{fullKey}, limit, window.Milliseconds(), now).Slice()
	if err != nil {
		return false, 0, fmt.Errorf("rate limit check failed: %w", err)
	}

	allowed = result[0].(int64) == 1
	current = int(result[1].(int64))
	return allowed, current, nil
}

// FixedWindowRateLimiter implements fixed window rate limiting
type FixedWindowRateLimiter struct {
	client    *redis.Client
	keyPrefix string
}

func NewFixedWindowRateLimiter(client *redis.Client) *FixedWindowRateLimiter {
	return &FixedWindowRateLimiter{
		client:    client,
		keyPrefix: "ratelimit:fixed:",
	}
}

func (r *FixedWindowRateLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (allowed bool, current int, resetTime time.Time, err error) {
	fullKey := r.keyPrefix + key
	now := time.Now()
	windowStart := now.Truncate(window)
	
	redisKey := fmt.Sprintf("%s:%d", fullKey, windowStart.Unix())
	
	count, err := r.client.Incr(ctx, redisKey).Result()
	if err != nil {
		return false, 0, time.Time{}, err
	}
	
	if int(count) == 1 {
		r.client.Expire(ctx, redisKey, window+time.Second)
	}
	
	resetTime = windowStart.Add(window)
	
	if int(count) > limit {
		return false, int(count), resetTime, nil
	}
	
	return true, int(count), resetTime, nil
}

// TokenBucketRateLimiter implements token bucket rate limiting
type TokenBucketRateLimiter struct {
	client    *redis.Client
	keyPrefix string
	capacity  int
	refillRate float64 // tokens per second
}

func NewTokenBucketRateLimiter(client *redis.Client, capacity int, refillRate float64) *TokenBucketRateLimiter {
	return &TokenBucketRateLimiter{
		client:     client,
		keyPrefix:  "ratelimit:tokenbucket:",
		capacity:   capacity,
		refillRate: refillRate,
	}
}

func (r *TokenBucketRateLimiter) Allow(ctx context.Context, key string, tokens int) (allowed bool, remaining int, err error) {
	fullKey := r.keyPrefix + key
	now := time.Now().Unix()
	
	// Lua script for atomic token bucket operations
	script := redis.NewScript(`
		local key = KEYS[1]
		local capacity = tonumber(ARGV[1])
		local refillRate = tonumber(ARGV[2])
		local tokens = tonumber(ARGV[3])
		local now = tonumber(ARGV[4])
		
		local bucket = redis.call('HMGET', key, 'tokens', 'last_refill')
		local tokens_available = tonumber(bucket[1]) or capacity
		local last_refill = tonumber(bucket[2]) or now
		
		-- Refill tokens
		local elapsed = now - last_refill
		local new_tokens = math.min(capacity, tokens_available + elapsed * refillRate)
		
		if new_tokens >= tokens then
			new_tokens = new_tokens - tokens
			redis.call('HMSET', key, 'tokens', new_tokens, 'last_refill', now)
			redis.call('EXPIRE', key, 3600)
			return {1, new_tokens}
		else
			redis.call('HMSET', key, 'tokens', new_tokens, 'last_refill', now)
			redis.call('EXPIRE', key, 3600)
			return {0, new_tokens}
		end
	`)
	
	// fullKey and now are passed to the Lua script as arguments
	_ = fullKey
	_ = now
	
	script = redis.NewScript(`
		local key = KEYS[1]
		local capacity = tonumber(ARGV[1])
		local refillRate = tonumber(ARGV[2])
		local tokens = tonumber(ARGV[3])
		local now = tonumber(ARGV[4])
		
		local bucket = redis.call('HMGET', key, 'tokens', 'last_refill')
		local tokens_available = tonumber(bucket[1]) or capacity
		local last_refill = tonumber(bucket[2]) or now
		
		-- Refill tokens
		local elapsed = now - last_refill
		local new_tokens = math.min(capacity, tokens_available + elapsed * refillRate)
		
		if new_tokens >= tokens then
			new_tokens = new_tokens - tokens
			redis.call('HMSET', key, 'tokens', new_tokens, 'last_refill', now)
			redis.call('EXPIRE', key, 3600)
			return {1, new_tokens}
		else
			redis.call('HMSET', key, 'tokens', new_tokens, 'last_refill', now)
			redis.call('EXPIRE', key, 3600)
			return {0, new_tokens}
		end
	`)
	
	result, err := script.Run(ctx, r.client, []string{r.keyPrefix + key}, r.capacity, r.refillRate, tokens, time.Now().Unix()).Slice()
	if err != nil {
		return false, 0, fmt.Errorf("token bucket check failed: %w", err)
	}
	
	allowed = result[0].(int64) == 1
	remaining = int(result[1].(int64))
	return allowed, remaining, nil
}