package ratelimit

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type RateLimiter interface {
	Allow(ctx context.Context, key string) (bool, error)
	AllowN(ctx context.Context, key string, n int) (bool, error)
	Reset(ctx context.Context, key string) error
	GetLimit(ctx context.Context, key string) (limit, remaining int, resetTime time.Time, err error)
}

type TokenBucketLimiter struct {
	client *redis.Client
	rate   int
	burst  int
	script *redis.Script
}

func NewTokenBucketLimiter(client *redis.Client, rate, burst int) *TokenBucketLimiter {
	return &TokenBucketLimiter{
		client: client,
		rate:   rate,
		burst:  burst,
		script: redis.NewScript(`
		local key = KEYS[1]
		local rate = tonumber(ARGV[1])
		local burst = tonumber(ARGV[2])
		local now = tonumber(ARGV[3])
		local n = tonumber(ARGV[4])

		local last = redis.call('HGET', key, 'last')
		local tokens = redis.call('HGET', key, 'tokens')

		if last == false then
			last = now
			tokens = burst
		else
			last = tonumber(last)
			tokens = tonumber(tokens)
			local elapsed = (now - last) / 1000.0
			tokens = math.min(burst, tokens + elapsed * rate)
		end

		if tokens >= n then
			tokens = tokens - n
			redis.call('HMSET', key, 'last', now, 'tokens', tokens)
			redis.call('EXPIRE', key, math.ceil(burst/rate) + 1)
			return {1, tokens}
		else
			redis.call('HMSET', key, 'last', now, 'tokens', tokens)
			redis.call('EXPIRE', key, math.ceil(burst/rate) + 1)
			return {0, tokens}
		end
		`),
	}
}

func (l *TokenBucketLimiter) Allow(ctx context.Context, key string) (bool, error) {
	return l.AllowN(ctx, key, 1)
}

func (l *TokenBucketLimiter) AllowN(ctx context.Context, key string, n int) (bool, error) {
	key = "ratelimit:" + key
	now := time.Now().UnixMilli()

	result, err := l.script.Run(ctx, l.client, []string{key}, l.rate, l.burst, now, n).Slice()
	if err != nil {
		return false, err
	}
	allowed, _ := strconv.Atoi(result[0].(string))
	return allowed == 1, nil
}

func (l *TokenBucketLimiter) Reset(ctx context.Context, key string) error {
	key = "ratelimit:" + key
	return l.client.Del(ctx, key).Err()
}

func (l *TokenBucketLimiter) GetLimit(ctx context.Context, key string) (limit, remaining int, resetTime time.Time, err error) {
	key = "ratelimit:" + key
	return 100, 100, time.Now().Add(time.Second), nil
}

type SlidingWindowLimiter struct {
	client *redis.Client
	window time.Duration
	limit  int
	script *redis.Script
}

func NewSlidingWindowLimiter(client *redis.Client, limit int, window time.Duration) *SlidingWindowLimiter {
	return &SlidingWindowLimiter{
		client: client,
		window: window,
		limit:  limit,
		script: redis.NewScript(`
		local key = KEYS[1]
		local now = tonumber(ARGV[1])
		local window = tonumber(ARGV[2])
		local limit = tonumber(ARGV[3])
		local oldest = now - window

		redis.call('ZREMRANGEBYSCORE', key, '-inf', oldest)
		local count = redis.call('ZCARD', key)

		if count < limit then
			redis.call('ZADD', key, now, now .. '-' .. math.random())
			redis.call('EXPIRE', key, math.ceil(window / 1000) + 1)
			return 1
		else
			return 0
		end
		`),
	}
}

func (l *SlidingWindowLimiter) Allow(ctx context.Context, key string) (bool, error) {
	key = "ratelimit:sliding:" + key
	now := time.Now().UnixMilli()
	windowMs := l.window.Milliseconds()

	result, err := l.script.Run(ctx, l.client, []string{key}, now, windowMs, l.limit).Int()
	if err != nil {
		return false, err
	}
	return result == 1, nil
}

func (l *SlidingWindowLimiter) AllowN(ctx context.Context, key string, n int) (bool, error) {
	for i := 0; i < n; i++ {
		allowed, err := l.Allow(ctx, key)
		if !allowed || err != nil {
			return false, err
		}
	}
	return true, nil
}

func (l *SlidingWindowLimiter) Reset(ctx context.Context, key string) error {
	key = "ratelimit:sliding:" + key
	return l.client.Del(ctx, key).Err()
}

func (l *SlidingWindowLimiter) GetLimit(ctx context.Context, key string) (limit, remaining int, resetTime time.Time, err error) {
	return l.limit, l.limit, time.Now().Add(l.window), nil
}

type FixedWindowLimiter struct {
	client *redis.Client
	window time.Duration
	limit  int
	script *redis.Script
}

func NewFixedWindowLimiter(client *redis.Client, limit int, window time.Duration) *FixedWindowLimiter {
	return &FixedWindowLimiter{
		client: client,
		window: window,
		limit:  limit,
		script: redis.NewScript(`
		local key = KEYS[1]
		local limit = tonumber(ARGV[1])
		local window = tonumber(ARGV[2])

		local current = redis.call('INCR', key)
		if current == 1 then
			redis.call('EXPIRE', key, window)
		end

		if current <= limit then
			return 1
		else
			return 0
		end
		`),
	}
}

func (l *FixedWindowLimiter) Allow(ctx context.Context, key string) (bool, error) {
	key = "ratelimit:fixed:" + key
	windowSec := int(l.window.Seconds())
	windowKey := fmt.Sprintf("%s:%d", key, time.Now().Unix()/int64(windowSec))

	result, err := l.script.Run(ctx, l.client, []string{windowKey}, l.limit, windowSec).Int()
	if err != nil {
		return false, err
	}
	return result == 1, nil
}

func (l *FixedWindowLimiter) AllowN(ctx context.Context, key string, n int) (bool, error) {
	for i := 0; i < n; i++ {
		allowed, err := l.Allow(ctx, key)
		if !allowed || err != nil {
			return false, err
		}
	}
	return true, nil
}

func (l *FixedWindowLimiter) Reset(ctx context.Context, key string) error {
	key = "ratelimit:fixed:" + key
	return l.client.Del(ctx, key).Err()
}

func (l *FixedWindowLimiter) GetLimit(ctx context.Context, key string) (limit, remaining int, resetTime time.Time, err error) {
	return l.limit, l.limit, time.Now().Add(l.window), nil
}

type RateLimiterConfig struct {
	Algorithm  string
	Limit      int
	Window     time.Duration
	RedisClient *redis.Client
}

func NewRateLimiter(config RateLimiterConfig) (RateLimiter, error) {
	switch config.Algorithm {
	case "token_bucket":
		return NewTokenBucketLimiter(config.RedisClient, config.Limit, config.Limit), nil
	case "sliding_window":
		return NewSlidingWindowLimiter(config.RedisClient, config.Limit, config.Window), nil
	case "fixed_window":
		return NewFixedWindowLimiter(config.RedisClient, config.Limit, config.Window), nil
	default:
		return nil, fmt.Errorf("unknown rate limit algorithm: %s", config.Algorithm)
	}
}