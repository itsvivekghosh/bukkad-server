package middleware

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"

	"com.bhukkad/identity/internal/ratelimit"
)

// RateLimiterConfig holds configuration for rate limiting.
type RateLimiterConfig struct {
	Limit      int
	Window     time.Duration
	KeyPrefix  string
	SkipPaths  []string
	SkipIPs    []string
	Message    string
	StatusCode int
}

// DefaultRateLimiterConfig returns a default configuration.
func DefaultRateLimiterConfig() RateLimiterConfig {
	return RateLimiterConfig{
		Limit:      100,
		Window:     time.Minute,
		KeyPrefix:  "ratelimit",
		StatusCode: fiber.StatusTooManyRequests,
		Message:    "Rate limit exceeded. Please try again later.",
	}
}

// RateLimiterStore defines the interface for rate limit storage.
type RateLimiterStore interface {
	Increment(ctx context.Context, key string, window time.Duration) (int64, error)
	Get(ctx context.Context, key string) (int64, error)
	Reset(ctx context.Context, key string) error
}

// InMemoryRateLimiterStore is an in-memory rate limiter store.
type InMemoryRateLimiterStore struct {
	mu       sync.RWMutex
	counters map[string]*counterEntry
}

type counterEntry struct {
	count     int64
	expiresAt time.Time
}

func NewInMemoryRateLimiterStore() *InMemoryRateLimiterStore {
	store := &InMemoryRateLimiterStore{
		counters: make(map[string]*counterEntry),
	}
	// Start cleanup goroutine
	go store.cleanup()
	return store
}

func (s *InMemoryRateLimiterStore) Increment(ctx context.Context, key string, window time.Duration) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	entry, exists := s.counters[key]
	if !exists || now.After(entry.expiresAt) {
		entry = &counterEntry{
			count:     0,
			expiresAt: now.Add(window),
		}
		s.counters[key] = entry
	}

	entry.count++
	return entry.count, nil
}

func (s *InMemoryRateLimiterStore) Get(ctx context.Context, key string) (int64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	entry, exists := s.counters[key]
	if !exists || time.Now().After(entry.expiresAt) {
		return 0, nil
	}
	return entry.count, nil
}

func (s *InMemoryRateLimiterStore) Reset(ctx context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.counters, key)
	return nil
}

func (s *InMemoryRateLimiterStore) cleanup() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		s.mu.Lock()
		now := time.Now()
		for key, entry := range s.counters {
			if now.After(entry.expiresAt) {
				delete(s.counters, key)
			}
		}
		s.mu.Unlock()
	}
}

// RateLimiterMiddleware creates a rate limiting middleware.
func RateLimiterMiddleware(store RateLimiterStore, config RateLimiterConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Check if path should be skipped
		for _, path := range config.SkipPaths {
			if c.Path() == path {
				return c.Next()
			}
		}

		// Check if IP should be skipped
		clientIP := c.IP()
		for _, ip := range config.SkipIPs {
			if clientIP == ip {
				return c.Next()
			}
		}

		// Build rate limit key
		key := config.KeyPrefix + ":" + clientIP + ":" + c.Path()

		ctx := c.Context()
		count, err := store.Increment(ctx, key, config.Window)
		if err != nil {
			// On error, allow request but log
			return c.Next()
		}

		// Set rate limit headers
		c.Set("X-RateLimit-Limit", fmt.Sprintf("%d", config.Limit))
		c.Set("X-RateLimit-Remaining", fmt.Sprintf("%d", max(0, config.Limit-int(count))))
		c.Set("X-RateLimit-Reset", fmt.Sprintf("%d", time.Now().Add(config.Window).Unix()))

		if count > int64(config.Limit) {
			c.Set("Retry-After", fmt.Sprintf("%d", int(config.Window.Seconds())))
			return c.Status(config.StatusCode).JSON(fiber.Map{
				"code":    "RATE_LIMIT_EXCEEDED",
				"message": config.Message,
			})
		}

		return c.Next()
	}
}

// RateLimiterByKey creates a rate limiter with custom key function.
func RateLimiterByKey(store RateLimiterStore, config RateLimiterConfig, keyFunc func(*fiber.Ctx) string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		for _, path := range config.SkipPaths {
			if c.Path() == path {
				return c.Next()
			}
		}

		key := config.KeyPrefix + ":" + keyFunc(c)

		ctx := c.Context()
		count, err := store.Increment(ctx, key, config.Window)
		if err != nil {
			return c.Next()
		}

		c.Set("X-RateLimit-Limit", fmt.Sprintf("%d", config.Limit))
		c.Set("X-RateLimit-Remaining", fmt.Sprintf("%d", max(0, config.Limit-int(count))))
		c.Set("X-RateLimit-Reset", fmt.Sprintf("%d", time.Now().Add(config.Window).Unix()))

		if count > int64(config.Limit) {
			c.Set("Retry-After", fmt.Sprintf("%d", int(config.Window.Seconds())))
			return c.Status(config.StatusCode).JSON(fiber.Map{
				"code":    "RATE_LIMIT_EXCEEDED",
				"message": config.Message,
			})
		}

		return c.Next()
	}
}

// PerEmailRateLimiter creates a rate limiter based on email (for auth endpoints).
func PerEmailRateLimiter(store RateLimiterStore, limit int, window time.Duration) fiber.Handler {
	return RateLimiterByKey(store, RateLimiterConfig{
		Limit:      limit,
		Window:     window,
		KeyPrefix:  "ratelimit:email",
		StatusCode: fiber.StatusTooManyRequests,
		Message:    "Too many requests for this email. Please try again later.",
	}, func(c *fiber.Ctx) string {
		// Try to get email from body
		var body map[string]interface{}
		if err := c.BodyParser(&body); err == nil {
			if email, ok := body["email"].(string); ok && email != "" {
				return "email:" + email
			}
		}
		return "ip:" + c.IP()
	})
}

// LoginLockoutMiddleware integrates LoginLockoutService into the Fiber middleware chain.
// It checks lockout status before allowing auth endpoints to proceed and records
// failures on 401 responses.
type LoginLockoutMiddleware struct {
	lockoutService *ratelimit.LoginLockoutService
}

// NewLoginLockoutMiddleware creates a new LoginLockoutMiddleware.
func NewLoginLockoutMiddleware(lockoutService *ratelimit.LoginLockoutService) *LoginLockoutMiddleware {
	return &LoginLockoutMiddleware{lockoutService: lockoutService}
}

// Middleware returns a Fiber handler that enforces login lockout.
func (m *LoginLockoutMiddleware) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Extract email and IP from request
		email := c.Get("X-User-Email")
		ip := c.IP()

		// Check if locked out
		if err := m.lockoutService.AssertAllowed(email, ip); err != nil {
			if rateLimitErr, ok := err.(*ratelimit.RateLimitExceededException); ok {
				c.Set("Retry-After", fmt.Sprintf("%d", rateLimitErr.RetryAfter))
				return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
					"code":    "ACCOUNT_LOCKED",
					"message": rateLimitErr.Message,
				})
			}
			return c.Next()
		}

		// Proceed with the request
		err := c.Next()

		// If the response is 401, record a failure
		if err == nil && c.Response().StatusCode() == fiber.StatusUnauthorized {
			m.lockoutService.RecordFailure(email, ip)
		}

		return nil
	}
}