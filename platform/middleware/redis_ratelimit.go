package middleware

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

// RedisSlidingWindowRateLimiter implements a Redis-backed sliding window rate limiter
type RedisSlidingWindowRateLimiter struct {
	client            redis.UniversalClient
	requestsPerWindow int
	windowSize        time.Duration
	keyPrefix         string
}

// NewRedisSlidingWindowRateLimiter creates a new rate limiter
func NewRedisSlidingWindowRateLimiter(client redis.UniversalClient, requestsPerWindow int, windowSize time.Duration, keyPrefix string) *RedisSlidingWindowRateLimiter {
	return &RedisSlidingWindowRateLimiter{
		client:            client,
		requestsPerWindow: requestsPerWindow,
		windowSize:        windowSize,
		keyPrefix:         keyPrefix,
	}
}

// Allow checks if a request is allowed under the rate limit
func (r *RedisSlidingWindowRateLimiter) Allow(ctx context.Context, key string) (*RateLimitResult, error) {
	// Bounded budget: a frozen/sick Redis must fail open fast, never stall requests.
	ctx, cancel := context.WithTimeout(ctx, 250*time.Millisecond)
	defer cancel()
	fullKey := r.keyPrefix + ":" + key
	now := time.Now()
	windowStart := now.Add(-r.windowSize)

	pipe := r.client.Pipeline()
	pipe.ZRemRangeByScore(ctx, fullKey, "0", strconv.FormatInt(windowStart.UnixMilli(), 10))
	pipe.ZAdd(ctx, fullKey, redis.Z{Score: float64(now.UnixMilli()), Member: fmt.Sprintf("%d-%d", now.UnixNano(), now.Unix())})
	pipe.ZCard(ctx, fullKey)
	pipe.Expire(ctx, fullKey, r.windowSize+time.Second)

	results, err := pipe.Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to execute rate limit pipeline: %w", err)
	}

	count := results[2].(*redis.IntCmd).Val()
	allowed := count < int64(r.requestsPerWindow)

	var retryAfter time.Duration
	if !allowed {
		oldest := results[2].(*redis.IntCmd).Val()
		if oldest > 0 {
			// This is a simplified calculation
			retryAfter = r.windowSize - time.Since(time.UnixMilli(oldest))
			if retryAfter < 0 {
				retryAfter = 0
			}
		}
	}

	return &RateLimitResult{
		Allowed:    allowed,
		Remaining:  int(r.requestsPerWindow) - int(count),
		ResetTime:  now.Add(r.windowSize),
		RetryAfter: retryAfter,
	}, nil
}

// Middleware returns a Fiber middleware handler
func (r *RedisSlidingWindowRateLimiter) Middleware() func(*fiber.Ctx) error {
	return func(c *fiber.Ctx) error {
		// Skip health checks
		path := c.Path()
		if path == "/health/live" || path == "/health/ready" || path == "/metrics" {
			return c.Next()
		}

		key := c.IP()
		if key == "" {
			key = "unknown"
		}

		result, err := r.Allow(c.UserContext(), key)
		if err != nil {
			return c.Next()
		}

		c.Set("X-RateLimit-Limit", strconv.Itoa(100))
		c.Set("X-RateLimit-Remaining", strconv.Itoa(result.Remaining))
		c.Set("X-RateLimit-Reset", strconv.FormatInt(result.ResetTime.Unix(), 10))

		if !result.Allowed {
			retryAfter := int(result.RetryAfter.Seconds())
			if retryAfter < 1 {
				retryAfter = 1
			}

			c.Set("Retry-After", strconv.Itoa(retryAfter))
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error":       "rate limit exceeded",
				"retry_after": retryAfter,
				"reset_time":  result.ResetTime.Format(time.RFC3339),
			})
		}

		return c.Next()
	}
}
