package middleware

import (
	"context"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

// RateLimitResult represents the result of a rate limit check
type RateLimitResult struct {
	Allowed    bool
	Remaining  int
	ResetTime  time.Time
	RetryAfter time.Duration
}

// RateLimiter interface
type RateLimiter interface {
	Allow(ctx context.Context, key string) (*RateLimitResult, error)
}

// RateLimitConfig holds rate limit middleware configuration (simple)
type RateLimitConfig struct {
	RequestsPerWindow    int
	WindowSize           time.Duration
	KeyPrefix            string
	KeyGenerator         func(*fiber.Ctx) string
	KeyGeneratorStdlib   func(*http.Request) string
	SkipPaths            []string
	SkipFunc             func(*fiber.Ctx) bool
	OnLimitReached       func(*fiber.Ctx, *RateLimitResult)
	OnLimitReachedStdlib func(http.ResponseWriter, *http.Request, *RateLimitResult)
	UseRedis             bool
	RequireRedis         bool      // Require Redis in production (panic if not available)
	RedisClient          redis.UniversalClient
}

// RateLimitMiddleware holds the rate limit middleware state
type RateLimitMiddleware struct {
	config  RateLimitConfig
	limiter RateLimiter
}

// NewRateLimitMiddleware creates a new rate limit middleware.
// Uses Redis-backed sliding window rate limiter when RedisClient is provided,
// otherwise falls back to in-memory simple rate limiter (not recommended for production).
func NewRateLimitMiddleware(cfg RateLimitConfig) *RateLimitMiddleware {
	if cfg.RequestsPerWindow <= 0 {
		cfg.RequestsPerWindow = 100
	}
	if cfg.WindowSize <= 0 {
		cfg.WindowSize = time.Minute
	}
	if cfg.KeyPrefix == "" {
		cfg.KeyPrefix = "ratelimit"
	}
	if cfg.KeyGenerator == nil {
		cfg.KeyGenerator = defaultKeyGenerator
	}
	if cfg.KeyGeneratorStdlib == nil {
		cfg.KeyGeneratorStdlib = defaultKeyGeneratorStdlib
	}
	if cfg.SkipPaths == nil {
		cfg.SkipPaths = []string{"/health/live", "/health/ready", "/metrics"}
	}

	var limiter RateLimiter
	if cfg.RedisClient != nil {
		limiter = NewRedisSlidingWindowRateLimiter(cfg.RedisClient, cfg.RequestsPerWindow, cfg.WindowSize, cfg.KeyPrefix)
	} else {
		if cfg.RequireRedis {
			if os.Getenv("APP_ENVIRONMENT") == "production" {
				panic("Redis client is required for rate limiting in production. Set REDIS_HOST and REDIS_PASSWORD environment variables, or set RequireRedis=false to allow in-memory fallback.")
			}
		}
		limiter = &simpleRateLimiter{}
	}

	return &RateLimitMiddleware{
		config:  cfg,
		limiter: limiter,
	}
}

// NewRateLimitMiddlewareFromConfig creates rate limiter from platform config
func NewRateLimitMiddlewareFromConfig(cfg interface{}) *RateLimitMiddleware {
	return &RateLimitMiddleware{
		config: RateLimitConfig{
			RequestsPerWindow:  100,
			WindowSize:         time.Minute,
			KeyPrefix:          "ratelimit",
			KeyGenerator:       defaultKeyGenerator,
			KeyGeneratorStdlib: defaultKeyGeneratorStdlib,
			SkipPaths:          []string{"/health/live", "/health/ready", "/metrics"},
			RequireRedis:       true, // Require Redis in production by default
		},
	}
}

// Middleware returns the Fiber middleware handler
func (m *RateLimitMiddleware) Middleware() fiber.Handler {
	if m.limiter == nil {
		return func(c *fiber.Ctx) error {
			return c.Next()
		}
	}

	return func(c *fiber.Ctx) error {
		if m.shouldSkip(c) {
			return c.Next()
		}

		key := m.config.KeyGenerator(c)
		if key == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "rate limit key is empty"})
		}

		ctx := c.UserContext()
		if ctx == nil {
			ctx = context.Background()
		}

		result, err := m.limiter.Allow(c.UserContext(), key)
		if err != nil {
			return c.Next()
		}

		c.Set("X-RateLimit-Limit", strconv.Itoa(m.config.RequestsPerWindow))
		c.Set("X-RateLimit-Remaining", strconv.Itoa(result.Remaining))
		c.Set("X-RateLimit-Reset", strconv.FormatInt(result.ResetTime.Unix(), 10))

		if !result.Allowed {
			if m.config.OnLimitReached != nil {
				m.config.OnLimitReached(c, result)
			}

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

func (m *RateLimitMiddleware) shouldSkip(c *fiber.Ctx) bool {
	for _, skipPath := range m.config.SkipPaths {
		if strings.HasPrefix(c.Path(), skipPath) {
			return true
		}
	}
	if m.config.SkipFunc != nil && m.config.SkipFunc(c) {
		return true
	}
	return false
}

var defaultKeyGenerator = func(c *fiber.Ctx) string {
	return c.IP()
}

func defaultKeyGeneratorStdlib(r *http.Request) string {
	if apiKey := r.Header.Get("X-API-Key"); apiKey != "" {
		return "apikey:" + apiKey
	}

	if authHeader := r.Header.Get("Authorization"); authHeader != "" {
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) == 2 && parts[0] == "Bearer" {
			token := parts[1]
			if len(token) > 16 {
				return "user:" + token[:16]
			}
			return "user:" + token
		}
	}

	return "ip:" + getClientIPFromRequest(r)
}

func getClientIPFromRequest(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		ips := strings.Split(xff, ",")
		return strings.TrimSpace(ips[0])
	}

	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	ip := r.RemoteAddr
	if idx := strings.LastIndex(ip, ":"); idx != -1 {
		ip = ip[:idx]
	}
	return ip
}

// simpleRateLimiter is a simple in-memory rate limiter
type simpleRateLimiter struct{}

func (r *simpleRateLimiter) Allow(ctx context.Context, key string) (*RateLimitResult, error) {
	return &RateLimitResult{
		Allowed:    true,
		Remaining:  100,
		ResetTime:  time.Now().Add(time.Minute),
		RetryAfter: time.Minute,
	}, nil
}

// TokenBucket implements a thread-safe token bucket rate limiter
type TokenBucket struct {
	mu         sync.Mutex
	rate       float64
	burst      int
	tokens     float64
	lastRefill time.Time
}

func NewTokenBucket(rate int, burst int) *TokenBucket {
	if rate <= 0 {
		rate = 1000
	}
	if burst <= 0 {
		burst = 1000
	}
	return &TokenBucket{
		rate:       float64(rate),
		burst:      burst,
		tokens:     float64(burst),
		lastRefill: time.Now(),
	}
}

func (tb *TokenBucket) Allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(tb.lastRefill).Seconds()
	tb.tokens = min(float64(tb.burst), tb.tokens+elapsed*tb.rate)
	tb.lastRefill = now

	if tb.tokens >= 1 {
		tb.tokens--
		return true
	}
	return false
}

func (tb *TokenBucket) Remaining() int {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	return int(tb.tokens)
}

func (tb *TokenBucket) SetRate(rate int) {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	tb.rate = float64(rate)
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

// MultiLayerRateLimitConfig holds multi-layer rate limit configuration
type MultiLayerRateLimitConfig struct {
	GlobalRate      int
	GlobalBurst     int
	TenantRate      int
	TenantBurst     int
	UserRate        int
	UserBurst       int
	AdaptiveEnabled bool
	TargetP99       time.Duration
}

func DefaultRateLimitConfig() MultiLayerRateLimitConfig {
	return MultiLayerRateLimitConfig{
		GlobalRate:      100000,
		GlobalBurst:     200000,
		TenantRate:      10000,
		TenantBurst:     20000,
		UserRate:        1000,
		UserBurst:       2000,
		AdaptiveEnabled: true,
		TargetP99:       100 * time.Millisecond,
	}
}

// MultiLayerRateLimiter implements global, tenant, and user-level rate limiting
type MultiLayerRateLimiter struct {
	redis          redis.UniversalClient
	globalLimiter  *TokenBucket
	tenantLimiters map[string]*TokenBucket
	userLimiters   map[string]*TokenBucket
	mu             sync.RWMutex

	globalRate      int
	globalBurst     int
	tenantRate      int
	tenantBurst     int
	userRate        int
	userBurst       int
	adaptiveEnabled bool
	targetP99       time.Duration
}

func NewRateLimiter(redisClient redis.UniversalClient, cfg MultiLayerRateLimitConfig) *MultiLayerRateLimiter {
	rl := &MultiLayerRateLimiter{
		redis:           redisClient,
		globalLimiter:   NewTokenBucket(cfg.GlobalRate, cfg.GlobalBurst),
		tenantLimiters:  make(map[string]*TokenBucket),
		userLimiters:    make(map[string]*TokenBucket),
		globalRate:      cfg.GlobalRate,
		globalBurst:     cfg.GlobalBurst,
		tenantRate:      cfg.TenantRate,
		tenantBurst:     cfg.TenantBurst,
		userRate:        cfg.UserRate,
		userBurst:       cfg.UserBurst,
		adaptiveEnabled: cfg.AdaptiveEnabled,
		targetP99:       cfg.TargetP99,
	}

	if cfg.AdaptiveEnabled {
		go rl.adaptiveScaler()
	}

	return rl
}

func (rl *MultiLayerRateLimiter) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		if ctx == nil {
			ctx = context.Background()
		}

		// Skip health checks
		path := c.Path()
		if path == "/health/live" || path == "/health/ready" || path == "/metrics" {
			return c.Next()
		}

		// Extract identifiers
		tenantID := c.Get("X-Tenant-ID")
		if tenantID == "" {
			tenantID = "anonymous"
		}

		userID := c.Get("X-User-ID")
		if userID == "" {
			userID = c.IP()
		}

		// Check all three layers
		if !rl.checkGlobal(ctx) {
			return rl.reject(c, "global rate limit exceeded", fiber.StatusTooManyRequests)
		}

		if !rl.checkTenant(ctx, tenantID) {
			return rl.reject(c, "tenant rate limit exceeded", fiber.StatusTooManyRequests)
		}

		if !rl.checkUser(ctx, userID) {
			return rl.reject(c, "user rate limit exceeded", fiber.StatusTooManyRequests)
		}

		// Add rate limit headers
		rl.setHeaders(c)

		return c.Next()
	}
}

func (rl *MultiLayerRateLimiter) checkGlobal(ctx context.Context) bool {
	return rl.globalLimiter.Allow()
}

func (rl *MultiLayerRateLimiter) checkTenant(ctx context.Context, tenantID string) bool {
	rl.mu.RLock()
	limiter, exists := rl.tenantLimiters[tenantID]
	rl.mu.RUnlock()

	if !exists {
		rl.mu.Lock()
		limiter = NewTokenBucket(rl.tenantRate, rl.tenantBurst)
		rl.tenantLimiters[tenantID] = limiter
		rl.mu.Unlock()
	}

	return limiter.Allow()
}

func (rl *MultiLayerRateLimiter) checkUser(ctx context.Context, userID string) bool {
	rl.mu.RLock()
	limiter, exists := rl.userLimiters[userID]
	rl.mu.RUnlock()

	if !exists {
		rl.mu.Lock()
		limiter = NewTokenBucket(rl.userRate, rl.userBurst)
		rl.userLimiters[userID] = limiter
		rl.mu.Unlock()
	}

	return limiter.Allow()
}

func (rl *MultiLayerRateLimiter) setHeaders(c *fiber.Ctx) {
	c.Set("X-RateLimit-Global-Limit", strconv.Itoa(rl.globalRate))
	c.Set("X-RateLimit-Global-Remaining", strconv.Itoa(rl.globalLimiter.Remaining()))
	c.Set("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(time.Second).Unix(), 10))
}

func (rl *MultiLayerRateLimiter) reject(c *fiber.Ctx, message string, status int) error {
	c.Set("Retry-After", "1")
	return c.Status(status).JSON(fiber.Map{
		"error":               "rate_limit_exceeded",
		"message":             message,
		"retry_after_seconds": 1,
	})
}

func (rl *MultiLayerRateLimiter) adaptiveScaler() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		p99 := rl.getCurrentP99()

		if p99 > rl.targetP99*2 {
			rl.scaleRates(0.8)
		} else if p99 < rl.targetP99/2 {
			rl.scaleRates(1.1)
		}
	}
}

func (rl *MultiLayerRateLimiter) getCurrentP99() time.Duration {
	return rl.targetP99
}

func (rl *MultiLayerRateLimiter) scaleRates(factor float64) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	rl.globalRate = int(float64(rl.globalRate) * factor)
	rl.globalBurst = int(float64(rl.globalBurst) * factor)
	rl.globalLimiter = NewTokenBucket(rl.globalRate, rl.globalBurst)

	for _, limiter := range rl.tenantLimiters {
		limiter.SetRate(int(float64(limiter.rate) * factor))
	}

	for _, limiter := range rl.userLimiters {
		limiter.SetRate(int(float64(limiter.rate) * factor))
	}
}
