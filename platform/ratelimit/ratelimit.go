package ratelimit

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

// Limiter is the common interface for rate limiters.
type Limiter interface {
	Allow(ctx context.Context, key string, limit int, window time.Duration) (allowed bool, remaining int64, err error)
}

const slidingWindowScript = `
local key = KEYS[1]
local limit = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local now = tonumber(ARGV[3])

redis.call('ZREMRANGEBYSCORE', key, 0, now - window)
local count = redis.call('ZCARD', key)
if count >= limit then
  return {0, 0}
end
redis.call('ZADD', key, now, now .. '-' .. math.random())
redis.call('EXPIRE', key, math.ceil(window / 1000) + 1)
return {1, limit - count - 1}
`

// RedisSlidingWindowLimiter is a distributed sliding-window limiter backed by Redis.
type RedisSlidingWindowLimiter struct {
	redis  redis.UniversalClient
	prefix string
	script *redis.Script
}

func NewRedisSlidingWindowLimiter(client redis.UniversalClient) *RedisSlidingWindowLimiter {
	return &RedisSlidingWindowLimiter{
		redis:  client,
		prefix: "ratelimit",
		script: redis.NewScript(slidingWindowScript),
	}
}

func (l *RedisSlidingWindowLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, int64, error) {
	if limit <= 0 {
		return true, 0, nil
	}
	// Bounded budget: fail open fast on a sick Redis (callers decide policy).
	ctx, cancel := context.WithTimeout(ctx, 250*time.Millisecond)
	defer cancel()
	res, err := l.script.Run(ctx, l.redis, []string{l.prefix + ":" + key},
		limit, window.Milliseconds(), time.Now().UnixMilli()).Slice()
	if err != nil {
		return false, 0, fmt.Errorf("ratelimit lua: %w", err)
	}
	allowed, _ := res[0].(int64)
	remaining, _ := res[1].(int64)
	return allowed == 1, remaining, nil
}

// MemoryLimiter is a process-local sliding-window limiter (tests / single-instance).
type MemoryLimiter struct {
	now     func() time.Time
	entries map[string][]int64 // key -> sorted timestamps (ms)
}

func NewMemoryLimiter() *MemoryLimiter {
	return &MemoryLimiter{now: time.Now, entries: make(map[string][]int64)}
}

func (m *MemoryLimiter) Allow(_ context.Context, key string, limit int, window time.Duration) (bool, int64, error) {
	if limit <= 0 {
		return true, 0, nil
	}
	now := m.now().UnixMilli()
	cutoff := now - window.Milliseconds()
	ts := m.entries[key]
	// Drop expired (prefix is sorted because appends are monotonic enough for tests)
	kept := ts[:0]
	for _, t := range ts {
		if t > cutoff {
			kept = append(kept, t)
		}
	}
	if len(kept) >= limit {
		m.entries[key] = kept
		return false, 0, nil
	}
	m.entries[key] = append(kept, now)
	return true, int64(limit - len(kept) - 1), nil
}

// AdaptiveLimiter wraps a Limiter and scales the effective limit per key
// based on observed latency/error feedback (AIMD-style).
type AdaptiveLimiter struct {
	base    Limiter
	factors map[string]float64
}

func NewAdaptiveLimiter(base Limiter) *AdaptiveLimiter {
	return &AdaptiveLimiter{base: base, factors: make(map[string]float64)}
}

func (a *AdaptiveLimiter) factor(key string) float64 {
	if f, ok := a.factors[key]; ok && f > 0 {
		return f
	}
	return 1.0
}

// Observe adjusts the per-key factor: bad latency/errors shrink it, healthy
// traffic slowly grows it (bounded [0.1, 2.0]).
func (a *AdaptiveLimiter) Observe(key string, latency time.Duration, failed bool, targetLatency time.Duration) {
	f := a.factor(key)
	switch {
	case failed || latency > 2*targetLatency:
		f *= 0.8
	case latency < targetLatency/2:
		f *= 1.1
	}
	if f < 0.1 {
		f = 0.1
	}
	if f > 2.0 {
		f = 2.0
	}
	a.factors[key] = f
}

func (a *AdaptiveLimiter) Factor(key string) float64 { return a.factor(key) }

func (a *AdaptiveLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, int64, error) {
	effective := int(float64(limit) * a.factor(key))
	if effective < 1 {
		effective = 1
	}
	return a.base.Allow(ctx, key, effective, window)
}

// Middleware returns a Fiber middleware enforcing limit per key.
// Key defaults to client IP; X-Tenant-Id is included when present.
// On limiter backend error it fails open (availability) — set
// FAIL_CLOSED via WithFailClosed(false) semantics by env at construction:
// use MiddlewareWithOptions for explicit control.
func Middleware(l Limiter, limit int, window time.Duration) fiber.Handler {
	return MiddlewareWithFailClosed(l, limit, window, adaptiveTarget(window), false)
}

func adaptiveTarget(window time.Duration) time.Duration {
	// Conservative default target when caller uses the simple Middleware ctor.
	_ = window
	return 100 * time.Millisecond
}

func MiddlewareWithFailClosed(l Limiter, limit int, window, targetLatency time.Duration, failClosed bool) fiber.Handler {
	return func(c *fiber.Ctx) error {
		key := c.IP()
		if tenant := c.Get("X-Tenant-Id"); tenant != "" {
			key = tenant + ":" + key
		}
		start := time.Now()
		allowed, _, err := l.Allow(c.UserContext(), key, limit, window)
		latency := time.Since(start)
		if adaptive, ok := l.(*AdaptiveLimiter); ok {
			adaptive.Observe(key, latency, err != nil, targetLatency)
		}
		if err != nil {
			if failClosed {
				return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "RATE_LIMITER_UNAVAILABLE"})
			}
			return c.Next()
		}
		if !allowed {
			c.Set("Retry-After", fmt.Sprintf("%d", int(window.Seconds())))
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error":   "RATE_LIMITED",
				"message": "too many requests, retry after " + strings.TrimSpace(window.String()),
			})
		}
		return c.Next()
	}
}
