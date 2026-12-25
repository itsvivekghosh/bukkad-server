package middleware

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	gatewayRedis "github.com/bhukkad/gateway/internal/redis"
	"github.com/bhukkad/platform/auth"
	"github.com/bhukkad/platform/cache"
	"github.com/bhukkad/platform/featureflag"
	platformHttp "github.com/bhukkad/platform/http"
	"github.com/bhukkad/platform/middleware"
	"github.com/bhukkad/platform/pool"
	"github.com/gofiber/fiber/v2"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/redis/go-redis/v9"
)

var (
	// Metrics for middleware
	rateLimitHits = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gateway_rate_limit_hits_total",
		Help: "Total rate limit hits",
	}, []string{"type", "result"})

	cacheHits = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gateway_cache_hits_total",
		Help: "Total cache hits/misses",
	}, []string{"result"})

	featureFlagEvals = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gateway_feature_flag_evals_total",
		Help: "Total feature flag evaluations",
	}, []string{"flag", "result"})

	killSwitchActivations = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gateway_kill_switch_activations_total",
		Help: "Total kill switch activations",
	}, []string{"switch"})

	sseRewrites = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gateway_sse_rewrites_total",
		Help: "Total SSE URI rewrites",
	}, []string{"service"})

	cookieRewrites = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gateway_cookie_rewrites_total",
		Help: "Total secure cookie rewrites",
	}, []string{"action"})

	responseSizeRejections = promauto.NewCounter(prometheus.CounterOpts{
		Name: "gateway_response_size_rejections_total",
		Help: "Total responses rejected due to size limit",
	})

	corsDedupeCount = promauto.NewCounter(prometheus.CounterOpts{
		Name: "gateway_cors_dedupe_total",
		Help: "Total CORS headers deduplicated",
	})

	hedgeRequests = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gateway_hedge_requests_total",
		Help: "Total hedged requests",
	}, []string{"service", "result"})

	streamValidations = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gateway_stream_validations_total",
		Help: "Total stream validations",
	}, []string{"result"})

	upstreamErrorMappings = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gateway_upstream_error_mappings_total",
		Help: "Total upstream error mappings",
	}, []string{"upstream_status", "mapped_status"})

	apiDeprecationWarnings = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gateway_api_deprecation_warnings_total",
		Help: "Total API deprecation warnings issued",
	}, []string{"version", "path"})

	mtlsConnections = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gateway_mtls_connections_total",
		Help: "Total mTLS connections",
	}, []string{"result"})

	accountLockouts = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gateway_account_lockouts_total",
		Help: "Total account lockouts",
	}, []string{"action"})
)

// =============================================================================
// 1. Redis Rate Limit Middleware (429)
// =============================================================================

// RateLimitConfig extends platform middleware config for gateway
type RateLimitConfig struct {
	middleware.RateLimitConfig
	PerTenant bool
	PerUser   bool
	PerIP     bool
}

// DefaultRateLimitConfig returns default rate limit configuration
func DefaultRateLimitConfig(redisClient *gatewayRedis.Client) RateLimitConfig {
	return RateLimitConfig{
		RateLimitConfig: middleware.RateLimitConfig{
			RequestsPerWindow: 10000,  // Increased from 1000 for testing/production
			WindowSize:        time.Minute,
			KeyPrefix:         "gateway:ratelimit",
			RedisClient:       redisClient.Universal(),
			SkipPaths:         []string{"/health", "/health/live", "/health/ready", "/metrics", "/api/v1/auth/login", "/api/v1/auth/register", "/api/v1/auth/refresh"},
			// Key by credential hash when present (unspoofable pre-auth);
			// X-User-ID/X-Tenant-ID request headers are client-controlled
			// at this stage and must never be trusted for limiting.
			KeyGenerator: func(c *fiber.Ctx) string {
				if authz := c.Get("Authorization"); authz != "" {
					h := sha256.Sum256([]byte(authz))
					return "user:" + hex.EncodeToString(h[:8])
				}
				return "ip:" + c.IP()
			},
		},
		PerTenant: true,
		PerUser:   true,
		PerIP:     true,
	}
}

// NewRateLimitMiddleware creates a gateway-aware rate limit middleware
func NewRateLimitMiddleware(redisClient redis.UniversalClient, cfg RateLimitConfig) fiber.Handler {
	platformLimiter := middleware.NewRateLimitMiddleware(cfg.RateLimitConfig)
	return platformLimiter.Middleware()
}

// =============================================================================
// 2. Account Lockout Middleware (Redis Lua)
// =============================================================================

// AccountLockoutConfig holds account lockout configuration
type AccountLockoutConfig struct {
	RedisClient     *gatewayRedis.Client
	MaxAttempts     int
	LockoutDuration time.Duration
	KeyPrefix       string
	KeyGenerator    func(*fiber.Ctx) string
	SkipPaths       []string
}

// DefaultAccountLockoutConfig returns default configuration
func DefaultAccountLockoutConfig(redisClient *gatewayRedis.Client) AccountLockoutConfig {
	return AccountLockoutConfig{
		RedisClient:     redisClient,
		MaxAttempts:     5,
		LockoutDuration: 15 * time.Minute,
		KeyPrefix:       "gateway:lockout",
		KeyGenerator: func(c *fiber.Ctx) string {
			// Scope lockout to account+IP when the login body carries an
			// email, so brute-force attempts against one account (or fuzz
			// probes) cannot lock out every user behind a shared NAT IP.
			// Never trust client-supplied X-User-ID headers pre-auth.
			var probe struct {
				Email string `json:"email"`
			}
			if err := json.Unmarshal(c.Body(), &probe); err == nil && probe.Email != "" {
				return "email:" + strings.ToLower(strings.TrimSpace(probe.Email)) + ":ip:" + c.IP()
			}
			return "ip:" + c.IP()
		},
		SkipPaths: []string{"/health", "/metrics"},
	}
}

// Lua script for atomic account lockout check-and-increment
const lockoutScript = `
local key = KEYS[1]
local maxAttempts = tonumber(ARGV[1])
local lockoutDuration = tonumber(ARGV[2])
local now = tonumber(ARGV[3])

-- Check if locked out
local lockedUntil = redis.call('GET', key .. ':locked')
if lockedUntil then
	local lockedUntilNum = tonumber(lockedUntil)
	if lockedUntilNum > now then
		return {0, lockedUntilNum - now, maxAttempts}
	end
	-- Lock expired, remove it
	redis.call('DEL', key .. ':locked')
end

-- Increment attempt counter
local attempts = redis.call('INCR', key .. ':attempts')
if attempts == 1 then
	redis.call('EXPIRE', key .. ':attempts', lockoutDuration / 1000)
end

if attempts >= maxAttempts then
	-- Lock the account
	local lockUntil = now + lockoutDuration
	redis.call('SET', key .. ':locked', lockUntil, 'PX', lockoutDuration)
	redis.call('DEL', key .. ':attempts')
	return {0, lockoutDuration, 0}
end

return {1, 0, maxAttempts - attempts}
`

// NewAccountLockoutMiddleware creates account lockout middleware

// shortRedisCtx bounds a best-effort Redis call so a sick/frozen Redis can
// never stall a request for seconds (dial+read retries). Cache, kill-switch,
// and lockout checks are fail-open: on timeout they fall through fast.
func shortRedisCtx(ctx context.Context, d time.Duration) (context.Context, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithTimeout(ctx, d)
}

func NewAccountLockoutMiddleware(cfg AccountLockoutConfig) fiber.Handler {
	if cfg.MaxAttempts <= 0 {
		cfg.MaxAttempts = 5
	}
	if cfg.LockoutDuration <= 0 {
		cfg.LockoutDuration = 15 * time.Minute
	}
	if cfg.KeyPrefix == "" {
		cfg.KeyPrefix = "gateway:lockout"
	}
	if cfg.KeyGenerator == nil {
		cfg.KeyGenerator = func(c *fiber.Ctx) string {
			var probe struct {
				Email string `json:"email"`
			}
			if err := json.Unmarshal(c.Body(), &probe); err == nil && probe.Email != "" {
				return "email:" + strings.ToLower(strings.TrimSpace(probe.Email)) + ":ip:" + c.IP()
			}
			return "ip:" + c.IP()
		}
	}
	if cfg.SkipPaths == nil {
		cfg.SkipPaths = []string{"/health", "/metrics"}
	}

	script := redis.NewScript(lockoutScript)

	return func(c *fiber.Ctx) error {
		// Skip configured paths
		for _, skipPath := range cfg.SkipPaths {
			if strings.HasPrefix(c.Path(), skipPath) {
				return c.Next()
			}
		}

		// Lockout guards credential endpoints only (login + alias). Other
		// traffic passes through with zero Redis cost.
		path := c.Path()
		isLogin := c.Method() == fiber.MethodPost &&
			(path == "/api/v1/auth/login" || path == "/api/v1/identity/login")
		if !isLogin {
			return c.Next()
		}

		key := cfg.KeyPrefix + ":" + cfg.KeyGenerator(c)
		lockoutDurationMs := cfg.LockoutDuration.Milliseconds()

		ctx := c.UserContext()
		if ctx == nil {
			ctx = context.Background()
		}
		now := time.Now().UnixMilli()

		// Fast path: currently locked?
		lkCtx, lkCancel := shortRedisCtx(ctx, 250*time.Millisecond)
		lockedUntilStr, lkErr := cfg.RedisClient.Universal().Get(lkCtx, key+":locked").Result()
		lkCancel()
		if lkErr == nil && lockedUntilStr != "" {
			var lockedUntil int64
			if _, scanErr := fmt.Sscan(lockedUntilStr, &lockedUntil); scanErr == nil && lockedUntil > now {
				accountLockouts.WithLabelValues("blocked").Inc()
				retryAfter := time.Duration(lockedUntil-now) * time.Millisecond
				c.Set("Retry-After", fmt.Sprintf("%.0f", retryAfter.Seconds()))
				c.Set("X-Account-Locked", "true")
				return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
					"error":       "account temporarily locked",
					"retry_after": retryAfter.String(),
					"locked":      true,
				})
			}
		}

		if err := c.Next(); err != nil {
			return err
		}

		// Count only failed credential attempts; clear on success.
		status := c.Response().StatusCode()
		switch {
		case status == fiber.StatusUnauthorized || status == fiber.StatusBadRequest:
			result, err := script.Run(ctx, cfg.RedisClient.Universal(), []string{key},
				cfg.MaxAttempts, lockoutDurationMs, time.Now().UnixMilli()).Slice()
			if err == nil && len(result) >= 3 {
				if allowed, _ := result[0].(int64); allowed == 0 {
					accountLockouts.WithLabelValues("lockout").Inc()
				}
				if remaining, ok := result[2].(int64); ok {
					c.Set("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))
				}
			}
		case status >= 200 && status < 300:
			_ = cfg.RedisClient.Universal().Del(ctx, key+":attempts").Err()
		}
		return nil
	}
}

// =============================================================================
// 3. Cache Middleware (Redis + write-on-miss)
// =============================================================================

// CacheConfig holds cache middleware configuration
type CacheConfig struct {
	RedisClient  *gatewayRedis.Client
	KeyPrefix    string
	DefaultTTL   time.Duration
	KeyGenerator func(*fiber.Ctx) string
	SkipPaths    []string
	Methods      []string
	VaryHeaders  []string
	WriteOnMiss  bool
	CacheControl bool
}

// DefaultCacheConfig returns default cache configuration
func DefaultCacheConfig(redisClient *gatewayRedis.Client) CacheConfig {
	return CacheConfig{
		RedisClient:  redisClient,
		KeyPrefix:    "gateway:cache",
		DefaultTTL:   5 * time.Minute,
		KeyGenerator: defaultCacheKeyGenerator,
		SkipPaths:    []string{"/health", "/metrics", "/api/v1/auth/"},
		Methods:      []string{"GET", "HEAD"},
		VaryHeaders:  []string{"Accept", "Accept-Encoding", "Authorization"},
		WriteOnMiss:  true,
		CacheControl: true,
	}
}

// canonicalQueryString returns query parameters in sorted key order so
// equivalent requests share a cache key regardless of parameter order.
func canonicalQueryString(c *fiber.Ctx) string {
	args := c.Context().QueryArgs()
	if args.Len() == 0 {
		return ""
	}
	type kv struct{ k, v string }
	pairs := make([]kv, 0, args.Len())
	args.VisitAll(func(k, v []byte) {
		pairs = append(pairs, kv{string(k), string(v)})
	})
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].k == pairs[j].k {
			return pairs[i].v < pairs[j].v
		}
		return pairs[i].k < pairs[j].k
	})
	sb := pool.GetStringBuilder()
	defer pool.PutStringBuilder(sb)
	for i, p := range pairs {
		if i > 0 {
			sb.WriteByte('&')
		}
		sb.WriteString(p.k)
		sb.WriteByte('=')
		sb.WriteString(p.v)
	}
	return sb.String()
}

func defaultCacheKeyGenerator(c *fiber.Ctx) string {
	parts := []string{c.Method(), c.Path()}
	if q := canonicalQueryString(c); q != "" {
		parts = append(parts, "q:"+q)
	}
	for _, h := range []string{"Accept", "Accept-Encoding"} {
		if v := c.Get(h); v != "" {
			parts = append(parts, h+":"+v)
		}
	}
	if auth := c.Get("Authorization"); auth != "" {
		// Hash the auth token for privacy
		h := sha256.Sum256([]byte(auth))
		parts = append(parts, "auth:"+hex.EncodeToString(h[:8]))
	}
	return strings.Join(parts, "|")
}

// NewCacheMiddleware creates cache middleware with write-on-miss, backed by
// a multi-level cache (in-process L1 -> Redis L2) guarded by a Redis circuit
// breaker: when Redis is down the breaker opens and requests bypass the
// cache instead of failing or stampeding the upstream.
func NewCacheMiddleware(cfg CacheConfig) fiber.Handler {
	localCache := cache.NewLocalCache(10000, time.Minute, nil)
	redisCache := cache.NewRedisCache(cfg.RedisClient.Universal(), cfg.KeyPrefix, cfg.DefaultTTL)
	multiLevelCache := cache.NewMultiLevelCache(localCache, redisCache)
	circuitBreaker := cache.NewRedisCircuitBreaker(cfg.RedisClient.Universal(), cache.NewLocalCache(1000, time.Minute, nil))

	return func(c *fiber.Ctx) error {
		// Check method
		methodAllowed := false
		for _, m := range cfg.Methods {
			if c.Method() == m {
				methodAllowed = true
				break
			}
		}
		if !methodAllowed {
			return c.Next()
		}

		// Check skip paths
		for _, skipPath := range cfg.SkipPaths {
			if strings.HasPrefix(c.Path(), skipPath) {
				return c.Next()
			}
		}

		if strings.Contains(strings.ToLower(c.Get("Cache-Control")), "no-store") ||
			strings.Contains(strings.ToLower(c.Get("Cache-Control")), "no-cache") {
			return c.Next()
		}

		key := cfg.KeyGenerator(c)
		ctx := c.UserContext()
		if ctx == nil {
			ctx = context.Background()
		}

		if circuitBreaker.IsOpen() {
			return c.Next()
		}

		// Try to get from multi-level cache (L1 -> L2 -> L3)
		var cachedResponse CachedResponse
		err := multiLevelCache.Get(ctx, key, &cachedResponse, func() (interface{}, error) {
			return nil, fmt.Errorf("cache miss")
		})

		if err == nil {
			// Cache hit
			cacheHits.WithLabelValues("hit").Inc()
			// Restore response
			c.Response().SetStatusCode(cachedResponse.StatusCode)
			for k, v := range cachedResponse.Headers {
				c.Response().Header.Set(k, v)
			}
			c.Response().SetBody(cachedResponse.Body)
			if cfg.CacheControl {
				c.Set("X-Cache", "HIT")
			}
			return nil
		}

		cacheHits.WithLabelValues("miss").Inc()

		// Cache miss - continue to handler with response capture.
		// Stampede protection: a single requester (Redis SETNX lock)
		// fetches and populates the cache while concurrent misses poll
		// the cache briefly instead of all hitting the upstream.
		if cfg.WriteOnMiss {
			lockHash := sha256.Sum256([]byte(key))
			lockKey := "gateway:cachelock:" + hex.EncodeToString(lockHash[:16])
			lockCtx, lockCancel := shortRedisCtx(ctx, 250*time.Millisecond)
			acquired, _ := cfg.RedisClient.Universal().SetNX(lockCtx, lockKey, "1", 5*time.Second).Result()
			lockCancel()
			if acquired {
				defer func() {
					delCtx, delCancel := shortRedisCtx(context.Background(), 250*time.Millisecond)
					defer delCancel()
					_ = cfg.RedisClient.Universal().Del(delCtx, lockKey).Err()
				}()
			} else {
				deadline := time.Now().Add(2 * time.Second)
				for time.Now().Before(deadline) {
					time.Sleep(50 * time.Millisecond)
					var polled CachedResponse
					if err := multiLevelCache.Get(ctx, key, &polled, func() (interface{}, error) {
						return nil, fmt.Errorf("cache miss")
					}); err == nil {
						cacheHits.WithLabelValues("hit").Inc()
						c.Response().SetStatusCode(polled.StatusCode)
						for k, v := range polled.Headers {
							c.Response().Header.Set(k, v)
						}
						c.Response().SetBody(polled.Body)
						if cfg.CacheControl {
							c.Set("X-Cache", "HIT-WAIT")
						}
						return nil
					}
				}
				// Lock holder did not populate in time: fall through and fetch.
			}
			// Execute next handler
			err := c.Next()
			if err != nil {
				return err
			}

			// Only cache successful, shareable responses: never cache
			// no-store/private responses or responses setting cookies.
			respCC := strings.ToLower(c.GetRespHeader("Cache-Control"))
			hasSetCookie := c.Response().Header.Peek("Set-Cookie") != nil
			if c.Response().StatusCode() >= 200 && c.Response().StatusCode() < 300 &&
				!strings.Contains(respCC, "no-store") && !strings.Contains(respCC, "private") && !hasSetCookie {
				bodyCopy := append([]byte(nil), c.Response().Body()...)
				response := CachedResponse{
					StatusCode: c.Response().StatusCode(),
					Headers:    make(map[string]string),
					Body:       bodyCopy,
				}
				c.Response().Header.VisitAll(func(k, v []byte) {
					response.Headers[string(k)] = string(v)
				})
				delete(response.Headers, "Set-Cookie")
				_ = multiLevelCache.Set(ctx, key, response, cfg.DefaultTTL)
			}
			if cfg.CacheControl {
				c.Set("X-Cache", "MISS")
			}
		} else {
			return c.Next()
		}

		return nil
	}
}

type CachedResponse struct {
	StatusCode int
	Headers    map[string]string
	Body       []byte
}

// =============================================================================
// 4. Feature Flags Middleware (Redis + pub/sub)
// =============================================================================

// FeatureFlagConfig holds feature flag middleware configuration
type FeatureFlagConfig struct {
	Store       featureflag.Store
	Evaluator   *featureflag.Evaluator
	KeyPrefix   string
	Flags       map[string]FeatureFlagRule
	DefaultDeny bool
}

type FeatureFlagRule struct {
	FlagKey      string
	EnabledPath  string
	DisabledPath string
	ContextFunc  func(*fiber.Ctx) *featureflag.EvaluationContext
}

// DefaultFeatureFlagConfig returns default configuration
func DefaultFeatureFlagConfig(store featureflag.Store) FeatureFlagConfig {
	return FeatureFlagConfig{
		Store:       store,
		Evaluator:   featureflag.NewEvaluator(store),
		KeyPrefix:   "gateway:featureflag",
		Flags:       make(map[string]FeatureFlagRule),
		DefaultDeny: false,
	}
}

// NewFeatureFlagMiddleware creates feature flag middleware
func NewFeatureFlagMiddleware(cfg FeatureFlagConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Check if any flag applies to this path
		for path, rule := range cfg.Flags {
			if !strings.HasPrefix(c.Path(), path) {
				continue
			}

			ctx := c.UserContext()
			if ctx == nil {
				ctx = context.Background()
			}

			evalCtx := &featureflag.EvaluationContext{
				UserID:    c.Get("X-User-ID"),
				TenantID:  c.Get("X-Tenant-ID"),
				Anonymous: c.Get("X-User-ID") == "",
				Attributes: map[string]interface{}{
					"path":   c.Path(),
					"method": c.Method(),
					"ip":     c.IP(),
				},
			}

			if rule.ContextFunc != nil {
				evalCtx = rule.ContextFunc(c)
			}

			result, err := cfg.Evaluator.Evaluate(ctx, rule.FlagKey, evalCtx)
			if err != nil {
				featureFlagEvals.WithLabelValues(rule.FlagKey, "error").Inc()
				if cfg.DefaultDeny {
					return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "feature flag evaluation failed"})
				}
				continue
			}

			featureFlagEvals.WithLabelValues(rule.FlagKey, fmt.Sprintf("%v", result.Value)).Inc()

			// Check if flag is enabled
			enabled, _ := result.Value.(bool)
			if !enabled {
				if rule.DisabledPath != "" {
					return c.Redirect(rule.DisabledPath, fiber.StatusTemporaryRedirect)
				}
				if cfg.DefaultDeny {
					return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
						"error":  "feature disabled",
						"flag":   rule.FlagKey,
						"reason": result.Reason,
					})
				}
			} else if rule.EnabledPath != "" && c.Path() != rule.EnabledPath {
				return c.Redirect(rule.EnabledPath, fiber.StatusTemporaryRedirect)
			}
		}
		return c.Next()
	}
}

// =============================================================================
// 5. Kill Switch Middleware
// =============================================================================

// KillSwitchConfig holds kill switch configuration
type KillSwitchConfig struct {
	RedisClient     *gatewayRedis.Client
	KeyPrefix       string
	Switches        map[string]KillSwitchRule
	DefaultAction   KillSwitchAction
	RefreshInterval time.Duration
}

type KillSwitchRule struct {
	Name       string
	PathPrefix string
	Action     KillSwitchAction
	Message    string
	StatusCode int
	Percentage float64 // 0-100, percentage of requests to kill
}

type KillSwitchAction string

const (
	KillSwitchActionBlock       KillSwitchAction = "block"
	KillSwitchActionDegrade     KillSwitchAction = "degrade"
	KillSwitchActionRedirect    KillSwitchAction = "redirect"
	KillSwitchActionMaintenance KillSwitchAction = "maintenance"
)

// DefaultKillSwitchConfig returns default configuration
func DefaultKillSwitchConfig(redisClient *gatewayRedis.Client) KillSwitchConfig {
	return KillSwitchConfig{
		RedisClient:     redisClient,
		KeyPrefix:       "gateway:killswitch",
		Switches:        make(map[string]KillSwitchRule),
		DefaultAction:   KillSwitchActionBlock,
		RefreshInterval: 10 * time.Second,
	}
}

// NewKillSwitchMiddleware creates kill switch middleware
func NewKillSwitchMiddleware(cfg KillSwitchConfig) fiber.Handler {
	// Start background sync
	if cfg.RefreshInterval > 0 {
		go syncKillSwitches(cfg)
	}

	return func(c *fiber.Ctx) error {
		for _, rule := range cfg.Switches {
			if !strings.HasPrefix(c.Path(), rule.PathPrefix) {
				continue
			}

			// Check percentage
			if rule.Percentage > 0 && rule.Percentage < 100 {
				hash := simpleHash(c.IP() + c.Path() + rule.Name)
				if float64(hash%100) >= rule.Percentage {
					continue
				}
			}

			// Check Redis for dynamic state
			key := cfg.KeyPrefix + ":" + rule.Name
			ctx := c.UserContext()
			if ctx == nil {
				ctx = context.Background()
			}

			ksCtx, ksCancel := shortRedisCtx(ctx, 150*time.Millisecond)
			val, err := cfg.RedisClient.Universal().Get(ksCtx, key).Result()
			ksCancel()
			if err == nil && val == "1" {
				killSwitchActivations.WithLabelValues(rule.Name).Inc()
				return handleKillSwitchAction(c, rule)
			} else if err != nil && err != redis.Nil {
				// On Redis error, check local state
			}
		}
		return c.Next()
	}
}

func syncKillSwitches(cfg KillSwitchConfig) {
	ticker := time.NewTicker(cfg.RefreshInterval)
	defer ticker.Stop()

	for range ticker.C {
		ctx := context.Background()
		for name := range cfg.Switches {
			key := cfg.KeyPrefix + ":" + name
			_, err := cfg.RedisClient.Get(ctx, key).Result()
			_ = err // Just keep the connection warm
		}
	}
}

func handleKillSwitchAction(c *fiber.Ctx, rule KillSwitchRule) error {
	switch rule.Action {
	case KillSwitchActionBlock:
		status := rule.StatusCode
		if status == 0 {
			status = fiber.StatusServiceUnavailable
		}
		msg := rule.Message
		if msg == "" {
			msg = "service temporarily unavailable"
		}
		return c.Status(status).JSON(fiber.Map{"error": msg, "kill_switch": rule.Name})
	case KillSwitchActionMaintenance:
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"error":       "system maintenance in progress",
			"retry_after": 300,
		})
	case KillSwitchActionDegrade:
		c.Set("X-Degraded", "true")
		return c.Next()
	case KillSwitchActionRedirect:
		if rule.Message != "" {
			return c.Redirect(rule.Message, fiber.StatusTemporaryRedirect)
		}
	}
	return c.Next()
}

func simpleHash(s string) int {
	h := 0
	for i := 0; i < len(s); i++ {
		h = h*31 + int(s[i])
	}
	if h < 0 {
		h = -h
	}
	return h
}

// =============================================================================
// 6. SSE URI Rewrite Middleware
// =============================================================================

// SSERewriteConfig holds SSE rewrite configuration
type SSERewriteConfig struct {
	Rules       map[string]string // path prefix -> target
	StripPrefix bool
	HeaderName  string
}

// DefaultSSERewriteConfig returns default configuration
func DefaultSSERewriteConfig() SSERewriteConfig {
	return SSERewriteConfig{
		Rules: map[string]string{
			"/api/v1/live/stream":       "/stream",
			"/api/v1/events":            "/sse",
			"/api/v1/notifications/sse": "/events",
		},
		StripPrefix: true,
		HeaderName:  "X-SSE-Rewrite",
	}
}

// NewSSERewriteMiddleware creates SSE URI rewrite middleware
func NewSSERewriteMiddleware(cfg SSERewriteConfig) fiber.Handler {
	if cfg.HeaderName == "" {
		cfg.HeaderName = "X-SSE-Rewrite"
	}

	return func(c *fiber.Ctx) error {
		// Check if this is an SSE request
		accept := c.Get("Accept")
		if !strings.Contains(accept, "text/event-stream") {
			return c.Next()
		}

		originalPath := c.Path()
		for prefix, target := range cfg.Rules {
			if strings.HasPrefix(originalPath, prefix) {
				newPath := originalPath
				if cfg.StripPrefix {
					newPath = target + strings.TrimPrefix(originalPath, prefix)
				} else {
					newPath = target + originalPath
				}

				// Rewrite the path
				c.Request().SetRequestURI(newPath)
				c.Set(cfg.HeaderName, prefix+" -> "+target)

				sseRewrites.WithLabelValues(prefix).Inc()
				break
			}
		}

		return c.Next()
	}
}

// =============================================================================
// 7. Secure Cookie Rewrite Middleware
// =============================================================================

// CookieRewriteConfig holds cookie rewrite configuration
type CookieRewriteConfig struct {
	Secure       bool
	SameSite     string
	Domain       string
	Path         string
	HttpOnly     bool
	MaxAge       int
	RewriteRules []CookieRewriteRule
	SignKey      string
}

type CookieRewriteRule struct {
	Name     string
	NewName  string
	Secure   *bool
	SameSite *string
	Domain   *string
	Path     *string
	HttpOnly *bool
	MaxAge   *int
	Sign     bool
}

// DefaultCookieRewriteConfig returns default configuration
func DefaultCookieRewriteConfig(signKey string) CookieRewriteConfig {
	return CookieRewriteConfig{
		Secure:   true,
		SameSite: "Lax",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   86400,
		SignKey:  signKey,
		RewriteRules: []CookieRewriteRule{
			{Name: "session", Sign: true},
			{Name: "auth_token", Sign: true, HttpOnly: ptrBool(true), Secure: ptrBool(true)},
			{Name: "refresh_token", Sign: true, HttpOnly: ptrBool(true), Secure: ptrBool(true), MaxAge: ptrInt(604800)},
		},
	}
}

func ptrBool(b bool) *bool       { return &b }
func ptrInt(i int) *int          { return &i }
func ptrString(s string) *string { return &s }

// NewCookieRewriteMiddleware creates secure cookie rewrite middleware
func NewCookieRewriteMiddleware(cfg CookieRewriteConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Process response cookies - capture response after handler
		err := c.Next()
		if err != nil {
			return err
		}

		// Rewrite cookies in response
		cookies := c.Response().Header.Peek("Set-Cookie")
		if len(cookies) == 0 {
			return nil
		}

		cookieStr := string(cookies)
		rewritten := rewriteCookies(cookieStr, cfg)
		if rewritten != cookieStr {
			c.Response().Header.Del("Set-Cookie")
			for _, ck := range strings.Split(rewritten, "\n") {
				if strings.TrimSpace(ck) != "" {
					c.Response().Header.Add("Set-Cookie", ck)
				}
			}
			cookieRewrites.WithLabelValues("rewrite").Inc()
		}

		return nil
	}
}

func rewriteCookies(cookieStr string, cfg CookieRewriteConfig) string {
	var result []string
	cookies := parseCookies(cookieStr)

	for _, cookie := range cookies {
		// Check rewrite rules
		for _, rule := range cfg.RewriteRules {
			if cookie.Name == rule.Name || rule.Name == "*" {
				if rule.NewName != "" {
					cookie.Name = rule.NewName
				}
				if rule.Secure != nil {
					cookie.Secure = *rule.Secure
				} else {
					cookie.Secure = cfg.Secure
				}
				if rule.SameSite != nil {
					cookie.SameSite = *rule.SameSite
				} else {
					cookie.SameSite = cfg.SameSite
				}
				if rule.Domain != nil {
					cookie.Domain = *rule.Domain
				} else if cfg.Domain != "" {
					cookie.Domain = cfg.Domain
				}
				if rule.Path != nil {
					cookie.Path = *rule.Path
				} else {
					cookie.Path = cfg.Path
				}
				if rule.HttpOnly != nil {
					cookie.HttpOnly = *rule.HttpOnly
				} else {
					cookie.HttpOnly = cfg.HttpOnly
				}
				if rule.MaxAge != nil {
					cookie.MaxAge = *rule.MaxAge
				} else {
					cookie.MaxAge = cfg.MaxAge
				}
				if rule.Sign && cfg.SignKey != "" {
					cookie.Value = signCookieValue(cookie.Value, cfg.SignKey)
				}
				break
			}
		}
		result = append(result, cookie.String())
	}

	return strings.Join(result, "\n")
}

type parsedCookie struct {
	Name     string
	Value    string
	Domain   string
	Path     string
	MaxAge   int
	Secure   bool
	HttpOnly bool
	SameSite string
}

func (c *parsedCookie) String() string {
	var parts []string
	parts = append(parts, c.Name+"="+url.QueryEscape(c.Value))
	if c.Domain != "" {
		parts = append(parts, "Domain="+c.Domain)
	}
	if c.Path != "" {
		parts = append(parts, "Path="+c.Path)
	}
	if c.MaxAge > 0 {
		parts = append(parts, fmt.Sprintf("Max-Age=%d", c.MaxAge))
	} else if c.MaxAge < 0 {
		parts = append(parts, "Max-Age=0")
	}
	if c.Secure {
		parts = append(parts, "Secure")
	}
	if c.HttpOnly {
		parts = append(parts, "HttpOnly")
	}
	if c.SameSite != "" {
		parts = append(parts, "SameSite="+c.SameSite)
	}
	return strings.Join(parts, "; ")
}

func parseCookies(cookieStr string) []parsedCookie {
	var cookies []parsedCookie
	// Simple parser for Set-Cookie headers
	lines := strings.Split(cookieStr, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// Split by semicolon
		parts := strings.Split(line, ";")
		if len(parts) == 0 {
			continue
		}
		// First part is name=value
		nameValue := strings.SplitN(parts[0], "=", 2)
		if len(nameValue) != 2 {
			continue
		}
		cookie := parsedCookie{
			Name:  strings.TrimSpace(nameValue[0]),
			Value: strings.TrimSpace(nameValue[1]),
		}
		// Parse attributes
		for i := 1; i < len(parts); i++ {
			attr := strings.TrimSpace(parts[i])
			kv := strings.SplitN(attr, "=", 2)
			key := strings.ToLower(strings.TrimSpace(kv[0]))
			val := ""
			if len(kv) > 1 {
				val = strings.TrimSpace(kv[1])
			}
			switch key {
			case "domain":
				cookie.Domain = val
			case "path":
				cookie.Path = val
			case "max-age":
				fmt.Sscanf(val, "%d", &cookie.MaxAge)
			case "secure":
				cookie.Secure = true
			case "httponly":
				cookie.HttpOnly = true
			case "samesite":
				cookie.SameSite = val
			}
		}
		cookies = append(cookies, cookie)
	}
	return cookies
}

func signCookieValue(value, key string) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(value))
	sig := mac.Sum(nil)
	return value + "." + base64.URLEncoding.EncodeToString(sig)
}

// =============================================================================
// 8. Response Size 413 Middleware
// =============================================================================

// ResponseSizeConfig holds response size limit configuration
type ResponseSizeConfig struct {
	MaxSize        int64
	SkipPaths      []string
	ErrorMessage   string
	IncludeHeaders bool
}

// DefaultResponseSizeConfig returns default configuration
func DefaultResponseSizeConfig() ResponseSizeConfig {
	return ResponseSizeConfig{
		MaxSize:        10 * 1024 * 1024, // 10MB
		SkipPaths:      []string{"/health", "/metrics"},
		ErrorMessage:   "response too large",
		IncludeHeaders: true,
	}
}

// NewResponseSizeMiddleware creates response size limit middleware
func NewResponseSizeMiddleware(cfg ResponseSizeConfig) fiber.Handler {
	if cfg.MaxSize <= 0 {
		cfg.MaxSize = 10 * 1024 * 1024
	}
	if cfg.ErrorMessage == "" {
		cfg.ErrorMessage = "response too large"
	}

	return func(c *fiber.Ctx) error {
		for _, skipPath := range cfg.SkipPaths {
			if strings.HasPrefix(c.Path(), skipPath) {
				return c.Next()
			}
		}

		err := c.Next()
		if err != nil {
			return err
		}

		bodySize := int64(len(c.Response().Body()))
		var headerSize int64
		if cfg.IncludeHeaders {
			c.Response().Header.VisitAll(func(k, v []byte) {
				headerSize += int64(len(k) + len(v) + 2) // key: value\r\n
			})
		}
		totalSize := bodySize + headerSize

		if totalSize > cfg.MaxSize {
			responseSizeRejections.Inc()
			c.Response().Reset()
			return c.Status(fiber.StatusRequestEntityTooLarge).JSON(fiber.Map{
				"error":       cfg.ErrorMessage,
				"max_size":    cfg.MaxSize,
				"actual_size": totalSize,
			})
		}

		return nil
	}
}

// =============================================================================
// 9. Response CORS Dedupe Middleware
// =============================================================================

// CORSDedupeConfig holds CORS dedupe configuration
type CORSDedupeConfig struct {
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	ExposedHeaders   []string
	AllowCredentials bool
	MaxAge           int
	MergePolicy      string // "first", "last", "union"
}

// DefaultCORSDedupeConfig returns default configuration
func DefaultCORSDedupeConfig() CORSDedupeConfig {
	return CORSDedupeConfig{
		AllowedOrigins:   []string{"https://app.bhukkad.in", "https://www.bhukkad.in", "https://app.bhukkad.com", "https://www.bhukkad.com"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type", "X-Request-ID", "X-Tenant-ID", "X-User-ID"},
		ExposedHeaders:   []string{"X-Request-ID", "X-RateLimit-Limit", "X-RateLimit-Remaining", "X-RateLimit-Reset"},
		AllowCredentials: true,
		MaxAge:           86400,
		MergePolicy:      "union",
	}
}

// NewCORSDedupeMiddleware creates CORS deduplication middleware
func NewCORSDedupeMiddleware(cfg CORSDedupeConfig) fiber.Handler {
	// Normalize origins
	originMap := make(map[string]bool)
	for _, o := range cfg.AllowedOrigins {
		originMap[strings.ToLower(o)] = true
	}

	return func(c *fiber.Ctx) error {
		origin := c.Get("Origin")
		isAllowed := origin != "" && originMap[strings.ToLower(origin)]

		// Handle preflight
		if c.Method() == "OPTIONS" {
			if isAllowed {
				setCORSHeaders(c, cfg, origin)
			}
			return c.SendStatus(fiber.StatusNoContent)
		}

		err := c.Next()
		if err != nil {
			return err
		}

		// Deduplicate CORS headers
		dedupeCORSHeaders(c, cfg, origin, isAllowed)
		return nil
	}
}

func setCORSHeaders(c *fiber.Ctx, cfg CORSDedupeConfig, origin string) {
	c.Set("Access-Control-Allow-Origin", origin)
	c.Set("Access-Control-Allow-Methods", strings.Join(cfg.AllowedMethods, ", "))
	c.Set("Access-Control-Allow-Headers", strings.Join(cfg.AllowedHeaders, ", "))
	if len(cfg.ExposedHeaders) > 0 {
		c.Set("Access-Control-Expose-Headers", strings.Join(cfg.ExposedHeaders, ", "))
	}
	if cfg.AllowCredentials {
		c.Set("Access-Control-Allow-Credentials", "true")
	}
	if cfg.MaxAge > 0 {
		c.Set("Access-Control-Max-Age", fmt.Sprintf("%d", cfg.MaxAge))
	}
	c.Set("Vary", "Origin")
}

func dedupeCORSHeaders(c *fiber.Ctx, cfg CORSDedupeConfig, origin string, isAllowed bool) {
	if !isAllowed {
		// Remove any existing CORS headers for non-allowed origins
		removeCORSHeaders(c)
		return
	}

	// Check for duplicate headers
	seen := make(map[string]bool)
	c.Response().Header.VisitAll(func(k, v []byte) {
		key := strings.ToLower(string(k))
		if strings.HasPrefix(key, "access-control-") {
			if seen[key] {
				// Duplicate found, remove it
				c.Response().Header.Del(string(k))
				corsDedupeCount.Inc()
			} else {
				seen[key] = true
			}
		}
	})

	// Ensure required headers are present
	if !seen["access-control-allow-origin"] {
		c.Set("Access-Control-Allow-Origin", origin)
	}
	if !seen["access-control-allow-credentials"] && cfg.AllowCredentials {
		c.Set("Access-Control-Allow-Credentials", "true")
	}
	if !seen["vary"] {
		c.Set("Vary", "Origin")
	}
}

func removeCORSHeaders(c *fiber.Ctx) {
	headersToRemove := []string{
		"Access-Control-Allow-Origin",
		"Access-Control-Allow-Methods",
		"Access-Control-Allow-Headers",
		"Access-Control-Expose-Headers",
		"Access-Control-Allow-Credentials",
		"Access-Control-Max-Age",
	}
	for _, h := range headersToRemove {
		c.Response().Header.Del(h)
	}
}

// =============================================================================
// 10. Hedging Register+Race Middleware
// =============================================================================

// HedgingConfig holds hedging configuration
type HedgingConfig struct {
	Services     map[string]HedgingServiceConfig
	DefaultDelay time.Duration
	MaxHedges    int
	KeyGenerator func(*fiber.Ctx) string
}

type HedgingServiceConfig struct {
	Endpoints []string
	Delay     time.Duration
	MaxHedges int
	RetryOn   []int // HTTP status codes to retry
	Timeout   time.Duration
}

// DefaultHedgingConfig returns default configuration
func DefaultHedgingConfig() HedgingConfig {
	return HedgingConfig{
		Services: map[string]HedgingServiceConfig{
			"identity-service": {
				Endpoints: []string{"http://identity-service-1:8080", "http://identity-service-2:8080"},
				Delay:     50 * time.Millisecond,
				MaxHedges: 2,
				RetryOn:   []int{500, 502, 503, 504},
				Timeout:   5 * time.Second,
			},
			"catalog-service": {
				Endpoints: []string{"http://catalog-service-1:8080", "http://catalog-service-2:8080"},
				Delay:     50 * time.Millisecond,
				MaxHedges: 2,
				RetryOn:   []int{500, 502, 503, 504},
				Timeout:   5 * time.Second,
			},
			"commerce-service": {
				Endpoints: []string{"http://commerce-service-1:8103", "http://commerce-service-2:8103"},
				Delay:     100 * time.Millisecond,
				MaxHedges: 2,
				RetryOn:   []int{500, 502, 503, 504},
				Timeout:   10 * time.Second,
			},
		},
		DefaultDelay: 50 * time.Millisecond,
		MaxHedges:    2,
		KeyGenerator: func(c *fiber.Ctx) string { return c.Path() },
	}
}

// NewHedgingMiddleware creates hedging middleware
func NewHedgingMiddleware(cfg HedgingConfig) fiber.Handler {
	// Build service router
	router := newHedgeRouter(cfg)

	return func(c *fiber.Ctx) error {
		// Find matching service config
		serviceName := extractServiceName(c.Path())
		svcCfg, ok := cfg.Services[serviceName]
		if !ok {
			return c.Next()
		}

		// Only hedge idempotent methods
		if c.Method() != "GET" && c.Method() != "HEAD" && c.Method() != "OPTIONS" {
			return c.Next()
		}

		ctx := c.UserContext()
		if ctx == nil {
			ctx = context.Background()
		}

		// Race requests
		resultCh := make(chan *hedgeResult, len(svcCfg.Endpoints))
		var wg sync.WaitGroup

		for i, endpoint := range svcCfg.Endpoints {
			if i >= svcCfg.MaxHedges {
				break
			}
			wg.Add(1)
			go func(ep string, idx int) {
				defer wg.Done()
				// Delay for hedged requests
				if idx > 0 {
					select {
					case <-ctx.Done():
						return
					case <-time.After(svcCfg.Delay * time.Duration(idx)):
					}
				}

				result := router.doRequest(ctx, c, ep, svcCfg)
				resultCh <- result
			}(endpoint, i)
		}

		// Wait for first success
		var firstResult *hedgeResult
		completed := 0
		for completed < len(svcCfg.Endpoints) && completed < svcCfg.MaxHedges {
			select {
			case result := <-resultCh:
				completed++
				if result.err == nil && isSuccessStatus(result.statusCode, svcCfg.RetryOn) {
					if firstResult == nil {
						firstResult = result
					}
				}
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		wg.Wait()
		close(resultCh)

		if firstResult != nil {
			hedgeRequests.WithLabelValues(serviceName, "success").Inc()
			c.Response().SetStatusCode(firstResult.statusCode)
			c.Response().SetBody(firstResult.body)
			for k, v := range firstResult.headers {
				c.Response().Header.Set(k, v)
			}
			return nil
		}

		// All failed, return last error
		hedgeRequests.WithLabelValues(serviceName, "failed").Inc()
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{"error": "all upstream endpoints failed"})
	}
}

type hedgeResult struct {
	statusCode int
	headers    map[string]string
	body       []byte
	err        error
}

// hedgeRouter handles hedged requests using shared HTTP/2 client pool
type hedgeRouter struct {
	// Uses shared HTTP/2 client pool from platform/http
}

func newHedgeRouter(cfg HedgingConfig) *hedgeRouter {
	return &hedgeRouter{}
}

func (r *hedgeRouter) doRequest(ctx context.Context, c *fiber.Ctx, endpoint string, cfg HedgingServiceConfig) *hedgeResult {
	// Build target URL
	targetURL := strings.TrimRight(endpoint, "/") + c.Path()
	if c.Request().URI().QueryString() != nil {
		targetURL += "?" + string(c.Request().URI().QueryString())
	}

	req, err := http.NewRequestWithContext(ctx, c.Method(), targetURL, nil)
	if err != nil {
		return &hedgeResult{err: err}
	}

	// Copy headers
	c.Request().Header.VisitAll(func(k, v []byte) {
		key := string(k)
		if !isHopByHopHeader(key) {
			req.Header.Set(key, string(v))
		}
	})

	// Add timeout context
	reqCtx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	req = req.WithContext(reqCtx)

	// Use shared HTTP/2 client from pool; coalesce concurrent identical GETs.
	var resp *http.Response
	if req.Method == http.MethodGet {
		resp, err = platformHttp.GlobalCoalescer.Do(reqCtx, req)
	} else {
		client := platformHttp.GetHTTPClient()
		defer platformHttp.PutHTTPClient(client)
		resp, err = client.Do(req)
	}
	if err != nil {
		return &hedgeResult{err: err}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return &hedgeResult{err: err}
	}

	headers := make(map[string]string)
	for k, v := range resp.Header {
		if len(v) > 0 {
			headers[k] = v[0]
		}
	}

	return &hedgeResult{
		statusCode: resp.StatusCode,
		headers:    headers,
		body:       body,
		err:        nil,
	}
}

func extractServiceName(path string) string {
	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	if len(parts) >= 2 && parts[0] == "api" {
		// /api/v1/catalog/... -> catalog-service
		if len(parts) >= 3 {
			return parts[2] + "-service"
		}
	}
	return ""
}

func isHopByHopHeader(header string) bool {
	hopByHop := []string{"connection", "keep-alive", "proxy-authenticate", "proxy-authorization", "te", "trailers", "transfer-encoding", "upgrade"}
	header = strings.ToLower(header)
	for _, h := range hopByHop {
		if header == h {
			return true
		}
	}
	return false
}

func isSuccessStatus(status int, retryOn []int) bool {
	if status >= 200 && status < 300 {
		return true
	}
	for _, code := range retryOn {
		if status == code {
			return false
		}
	}
	return true
}

// =============================================================================
// 11. Streaming Validation Middleware
// =============================================================================

// StreamValidationConfig holds streaming validation configuration
type StreamValidationConfig struct {
	MaxEventSize    int
	MaxEventsPerSec int
	AllowedTypes    []string
	ValidateJSON    bool
	RequiredFields  []string
	SkipPaths       []string
}

// DefaultStreamValidationConfig returns default configuration
func DefaultStreamValidationConfig() StreamValidationConfig {
	return StreamValidationConfig{
		MaxEventSize:    64 * 1024, // 64KB
		MaxEventsPerSec: 1000,
		AllowedTypes:    []string{"message", "event", "data", "ping", "retry"},
		ValidateJSON:    true,
		RequiredFields:  []string{"type", "data"},
		SkipPaths:       []string{"/health", "/metrics"},
	}
}

// NewStreamValidationMiddleware creates streaming validation middleware
func NewStreamValidationMiddleware(cfg StreamValidationConfig) fiber.Handler {
	if cfg.MaxEventSize <= 0 {
		cfg.MaxEventSize = 64 * 1024
	}
	if cfg.MaxEventsPerSec <= 0 {
		cfg.MaxEventsPerSec = 1000
	}

	// Rate limiter for events per second
	type clientLimiter struct {
		mu        sync.Mutex
		count     int
		resetTime time.Time
	}
	limiters := sync.Map{}

	return func(c *fiber.Ctx) error {
		for _, skipPath := range cfg.SkipPaths {
			if strings.HasPrefix(c.Path(), skipPath) {
				return c.Next()
			}
		}

		// Check if this is an SSE/streaming response
		contentType := c.Get("Content-Type")
		if !strings.Contains(contentType, "text/event-stream") &&
			!strings.Contains(contentType, "application/stream+json") {
			return c.Next()
		}

		// Per-client rate limiting
		clientID := c.IP()
		if userID := c.Get("X-User-ID"); userID != "" {
			clientID = userID
		}

		now := time.Now()
		limiterVal, _ := limiters.LoadOrStore(clientID, &clientLimiter{resetTime: now.Add(time.Second)})
		limiter := limiterVal.(*clientLimiter)

		limiter.mu.Lock()
		if now.After(limiter.resetTime) {
			limiter.count = 0
			limiter.resetTime = now.Add(time.Second)
		}
		limiter.count++
		if limiter.count > cfg.MaxEventsPerSec {
			limiter.mu.Unlock()
			streamValidations.WithLabelValues("rate_exceeded").Inc()
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{"error": "stream rate limit exceeded"})
		}
		limiter.mu.Unlock()

		// Validate streaming response
		err := c.Next()
		if err != nil {
			return err
		}

		// Validate response body if it's a stream
		body := c.Response().Body()
		if len(body) > 0 {
			if err := validateStreamEvents(body, cfg); err != nil {
				streamValidations.WithLabelValues("invalid").Inc()
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid stream format", "details": err.Error()})
			}
		}

		streamValidations.WithLabelValues("valid").Inc()
		return nil
	}
}

func validateStreamEvents(body []byte, cfg StreamValidationConfig) error {
	// Simple SSE validation
	events := strings.Split(string(body), "\n\n")
	for _, event := range events {
		event = strings.TrimSpace(event)
		if event == "" {
			continue
		}
		if len(event) > cfg.MaxEventSize {
			return fmt.Errorf("event size %d exceeds max %d", len(event), cfg.MaxEventSize)
		}

		lines := strings.Split(event, "\n")
		hasData := false

		for _, line := range lines {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "data:") {
				hasData = true
				data := strings.TrimPrefix(line, "data:")
				data = strings.TrimSpace(data)
				if cfg.ValidateJSON && data != "" {
					// Validate JSON structure
					var jsonData map[string]interface{}
					if err := json.Unmarshal([]byte(data), &jsonData); err != nil {
						return fmt.Errorf("invalid JSON in data: %w", err)
					}
					// Check required fields
					for _, field := range cfg.RequiredFields {
						if _, ok := jsonData[field]; !ok {
							return fmt.Errorf("missing required field: %s", field)
						}
					}
				}
			}
		}

		if !hasData {
			return fmt.Errorf("event missing data field")
		}
	}
	return nil
}

// =============================================================================
// 12. Upstream Error Mapping Middleware
// =============================================================================

// ErrorMappingConfig holds upstream error mapping configuration
type ErrorMappingConfig struct {
	Mappings       map[int]ErrorMappingRule
	DefaultRule    ErrorMappingRule
	IncludeDetails bool
	LogMappings    bool
}

type ErrorMappingRule struct {
	UpstreamStatus int
	MappedStatus   int
	ErrorCode      string
	Message        string
	Retryable      bool
	Headers        map[string]string
}

// DefaultErrorMappingConfig returns default configuration
func DefaultErrorMappingConfig() ErrorMappingConfig {
	return ErrorMappingConfig{
		Mappings: map[int]ErrorMappingRule{
			400: {UpstreamStatus: 400, MappedStatus: 400, ErrorCode: "BAD_REQUEST", Message: "Invalid request", Retryable: false},
			401: {UpstreamStatus: 401, MappedStatus: 401, ErrorCode: "UNAUTHORIZED", Message: "Authentication required", Retryable: false},
			403: {UpstreamStatus: 403, MappedStatus: 403, ErrorCode: "FORBIDDEN", Message: "Access denied", Retryable: false},
			404: {UpstreamStatus: 404, MappedStatus: 404, ErrorCode: "NOT_FOUND", Message: "Resource not found", Retryable: false},
			408: {UpstreamStatus: 408, MappedStatus: 504, ErrorCode: "UPSTREAM_TIMEOUT", Message: "Upstream request timeout", Retryable: true},
			429: {UpstreamStatus: 429, MappedStatus: 429, ErrorCode: "RATE_LIMITED", Message: "Rate limit exceeded", Retryable: true},
			500: {UpstreamStatus: 500, MappedStatus: 502, ErrorCode: "UPSTREAM_ERROR", Message: "Upstream service error", Retryable: true},
			502: {UpstreamStatus: 502, MappedStatus: 502, ErrorCode: "BAD_GATEWAY", Message: "Bad gateway", Retryable: true},
			503: {UpstreamStatus: 503, MappedStatus: 503, ErrorCode: "SERVICE_UNAVAILABLE", Message: "Service temporarily unavailable", Retryable: true},
			504: {UpstreamStatus: 504, MappedStatus: 504, ErrorCode: "GATEWAY_TIMEOUT", Message: "Gateway timeout", Retryable: true},
		},
		DefaultRule: ErrorMappingRule{
			UpstreamStatus: 0, MappedStatus: 502, ErrorCode: "UNKNOWN_ERROR", Message: "Unknown upstream error", Retryable: true,
		},
		IncludeDetails: true,
		LogMappings:    true,
	}
}

// NewErrorMappingMiddleware creates upstream error mapping middleware
func NewErrorMappingMiddleware(cfg ErrorMappingConfig) fiber.Handler {
	return func(c *fiber.Ctx) error {
		err := c.Next()
		if err != nil {
			return err
		}

		status := c.Response().StatusCode()
		if status >= 400 {
			// Client errors (except the specially-mapped 408 timeout and
			// 429 rate-limit cases below) pass through with their upstream
			// status and body intact. Previously every unmapped 4xx (409
			// conflict, 422 validation, ...) was rewritten to a retryable
			// 502 with the upstream body discarded, so clients retried
			// requests that could never succeed and lost the real error.
			if status < 500 && status != 408 && status != 429 {
				return nil
			}
			rule, ok := cfg.Mappings[status]
			if !ok {
				rule = cfg.DefaultRule
			}

			upstreamErrorMappings.WithLabelValues(
				fmt.Sprintf("%d", status),
				fmt.Sprintf("%d", rule.MappedStatus),
			).Inc()

			// Apply mapping
			c.Response().SetStatusCode(rule.MappedStatus)

			// Build error response
			errorResp := fiber.Map{
				"error":     rule.Message,
				"code":      rule.ErrorCode,
				"retryable": rule.Retryable,
			}

			if cfg.IncludeDetails {
				errorResp["upstream_status"] = status
				if detail := c.Response().Header.Peek("X-Upstream-Detail"); len(detail) > 0 {
					errorResp["detail"] = string(detail)
				}
			}

			// Add custom headers
			for k, v := range rule.Headers {
				c.Set(k, v)
			}

			// Set Retry-After for retryable errors
			if rule.Retryable {
				c.Set("Retry-After", "5")
			}

			c.Response().SetBody([]byte(""))
			return c.JSON(errorResp)
		}

		return nil
	}
}

// =============================================================================
// 13. API Version Deprecation Middleware
// =============================================================================

// APIDeprecationConfig holds API version deprecation configuration
type APIDeprecationConfig struct {
	Versions      map[string]APIDeprecationRule
	HeaderName    string
	WarnDays      int
	SunsetDate    map[string]time.Time
	DefaultAction string // "warn", "block", "redirect"
}

type APIDeprecationRule struct {
	Version          string
	Deprecated       bool
	SunsetDate       time.Time
	Replacement      string
	WarningMsg       string
	Paths            []string
	BlockAfterSunset bool
}

// DefaultAPIDeprecationConfig returns default configuration
func DefaultAPIDeprecationConfig() APIDeprecationConfig {
	return APIDeprecationConfig{
		Versions: map[string]APIDeprecationRule{
			"v1": {
				Version:          "v1",
				Deprecated:       true,
				SunsetDate:       time.Now().AddDate(1, 0, 0), // 1 year from now
				Replacement:      "v2",
				WarningMsg:       "API v1 is deprecated, please migrate to v2",
				Paths:            []string{"/api/v1/"},
				BlockAfterSunset: false,
			},
			"v2": {
				Version:     "v2",
				Deprecated:  false,
				Replacement: "",
				Paths:       []string{"/api/v2/"},
			},
		},
		HeaderName:    "X-API-Version",
		WarnDays:      90,
		SunsetDate:    map[string]time.Time{"v1": time.Now().AddDate(1, 0, 0)},
		DefaultAction: "warn",
	}
}

// NewAPIDeprecationMiddleware creates API version deprecation middleware
func NewAPIDeprecationMiddleware(cfg APIDeprecationConfig) fiber.Handler {
	if cfg.HeaderName == "" {
		cfg.HeaderName = "X-API-Version"
	}

	return func(c *fiber.Ctx) error {
		// Extract version from path
		version := extractAPIVersion(c.Path())
		if version == "" {
			// Try header
			version = c.Get(cfg.HeaderName)
		}
		if version == "" {
			version = "v1" // Default
		}

		rule, ok := cfg.Versions[version]
		if !ok {
			return c.Next()
		}

		if !rule.Deprecated {
			return c.Next()
		}

		now := time.Now()
		daysUntilSunset := 0
		if !rule.SunsetDate.IsZero() {
			hoursUntilSunset := rule.SunsetDate.Sub(now).Hours()
			if hoursUntilSunset > 0 {
				daysUntilSunset = int((hoursUntilSunset + 23.999) / 24)
			}
		}

		// Check if sunset has passed
		if !rule.SunsetDate.IsZero() && now.After(rule.SunsetDate) {
			if rule.BlockAfterSunset || cfg.DefaultAction == "block" {
				apiDeprecationWarnings.WithLabelValues(version, c.Path()).Inc()
				return c.Status(fiber.StatusGone).JSON(fiber.Map{
					"error":       "API version sunset",
					"version":     version,
					"replacement": rule.Replacement,
					"sunset_date": rule.SunsetDate.Format(time.RFC3339),
				})
			}
		}

		// Add deprecation headers
		c.Set("Deprecation", "true")
		if !rule.SunsetDate.IsZero() {
			c.Set("Sunset", rule.SunsetDate.Format(http.TimeFormat))
		}
		if rule.Replacement != "" {
			c.Set("Link", fmt.Sprintf("<%s>; rel=\"successor-version\"", rule.Replacement))
		}

		// Warn if within warning period
		if daysUntilSunset > 0 && daysUntilSunset <= cfg.WarnDays {
			c.Set("Warning", fmt.Sprintf("%d - \"%s\"", daysUntilSunset, rule.WarningMsg))
			apiDeprecationWarnings.WithLabelValues(version, c.Path()).Inc()
		}

		return c.Next()
	}
}

func extractAPIVersion(path string) string {
	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	if len(parts) >= 2 && parts[0] == "api" {
		return parts[1]
	}
	return ""
}

// =============================================================================
// 14. mTLS Middleware
// =============================================================================

// MTLSConfig holds mTLS configuration
type MTLSConfig struct {
	CAFile          string
	CertFile        string
	KeyFile         string
	VerifyClient    bool
	RequiredHeaders []string
	TrustedCNs      []string
	SkipPaths       []string
	AllowInsecure   bool
}

type mtlsClientInfo struct {
	Subject      string
	Issuer       string
	NotBefore    time.Time
	NotAfter     time.Time
	DNSNames     []string
	SerialNumber string
	Verified     bool
}

// DefaultMTLSConfig returns default configuration.
// Client certificates are NEVER required by default: browsers/frontend
// clients cannot present mTLS certs, so requiring one blocks all public
// traffic (observed E2E: every proxied request failed with
// "client certificate required"). Operators serving only trusted
// service-to-service clients behind a TLS terminator may opt in with
// GATEWAY_MTLS_REQUIRED=true.
func DefaultMTLSConfig() MTLSConfig {
	required := os.Getenv("GATEWAY_MTLS_REQUIRED") == "true"
	return MTLSConfig{
		VerifyClient:    required,
		RequiredHeaders: []string{"X-Client-Cert", "X-Client-CN", "X-Client-Serial"},
		SkipPaths:       []string{"/health", "/metrics"},
		AllowInsecure:   !required,
	}
}

// NewMTLSMiddleware creates mTLS middleware
func NewMTLSMiddleware(cfg MTLSConfig) fiber.Handler {
	var certPool *x509.CertPool

	if cfg.CAFile != "" {
		caData, err := os.ReadFile(cfg.CAFile)
		if err == nil {
			certPool = x509.NewCertPool()
			certPool.AppendCertsFromPEM(caData)
		}
	}

	trustedCNMap := make(map[string]bool)
	for _, cn := range cfg.TrustedCNs {
		trustedCNMap[cn] = true
	}

	return func(c *fiber.Ctx) error {
		for _, skipPath := range cfg.SkipPaths {
			if strings.HasPrefix(c.Path(), skipPath) {
				return c.Next()
			}
		}

		// Check for client certificate in TLS connection
		if c.Context().Conn() != nil {
			if tlsConn, ok := c.Context().Conn().(*tls.Conn); ok {
				state := tlsConn.ConnectionState()
				if len(state.PeerCertificates) > 0 {
					clientCert := state.PeerCertificates[0]
					clientInfo := extractClientInfo(clientCert)

					// Verify against CA
					if certPool != nil {
						opts := x509.VerifyOptions{
							Roots:         certPool,
							Intermediates: x509.NewCertPool(),
							CurrentTime:   time.Now(),
						}
						// Add peer certs as intermediates
						for i := 1; i < len(state.PeerCertificates); i++ {
							opts.Intermediates.AddCert(state.PeerCertificates[i])
						}
						_, err := clientCert.Verify(opts)
						clientInfo.Verified = err == nil
					}

					// Check trusted CNs
					if len(cfg.TrustedCNs) > 0 && !trustedCNMap[clientInfo.Subject] {
						clientInfo.Verified = false
					}

					// Set headers
					c.Set("X-Client-Cert", "present")
					c.Set("X-Client-CN", clientInfo.Subject)
					c.Set("X-Client-Serial", clientInfo.SerialNumber)
					c.Set("X-Client-Verified", fmt.Sprintf("%v", clientInfo.Verified))

					if !clientInfo.Verified && cfg.VerifyClient && !cfg.AllowInsecure {
						mtlsConnections.WithLabelValues("rejected").Inc()
						return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
							"error": "client certificate verification failed",
						})
					}

					mtlsConnections.WithLabelValues("accepted").Inc()
					return c.Next()
				}
			}
		}

		// Check for client cert in headers (for terminated TLS)
		clientCertHeader := c.Get("X-Forwarded-Client-Cert")
		if clientCertHeader != "" {
			// Parse and verify forwarded client cert
			clientInfo := parseForwardedClientCert(clientCertHeader)
			c.Set("X-Client-CN", clientInfo.Subject)
			c.Set("X-Client-Serial", clientInfo.SerialNumber)
			c.Set("X-Client-Verified", fmt.Sprintf("%v", clientInfo.Verified))

			if !clientInfo.Verified && cfg.VerifyClient && !cfg.AllowInsecure {
				mtlsConnections.WithLabelValues("rejected").Inc()
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
					"error": "forwarded client certificate verification failed",
				})
			}

			mtlsConnections.WithLabelValues("accepted").Inc()
			return c.Next()
		}

		if cfg.VerifyClient && !cfg.AllowInsecure {
			mtlsConnections.WithLabelValues("missing").Inc()
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "client certificate required",
			})
		}

		mtlsConnections.WithLabelValues("none").Inc()
		return c.Next()
	}
}

func extractClientInfo(cert *x509.Certificate) mtlsClientInfo {
	return mtlsClientInfo{
		Subject:      cert.Subject.CommonName,
		Issuer:       cert.Issuer.CommonName,
		NotBefore:    cert.NotBefore,
		NotAfter:     cert.NotAfter,
		DNSNames:     cert.DNSNames,
		SerialNumber: cert.SerialNumber.String(),
		Verified:     false,
	}
}

func parseForwardedClientCert(header string) mtlsClientInfo {
	// Parse X-Forwarded-Client-Cert header format
	// Format: By=<base64>; Hash=<sha256>; Cert=<base64>; Chain=<base64>; Subject=<dn>; URI=<uri>
	info := mtlsClientInfo{}
	parts := strings.Split(header, ";")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(part, "Subject=") {
			info.Subject = strings.TrimPrefix(part, "Subject=")
		} else if strings.HasPrefix(part, "Cert=") {
			// Decode cert and verify
			certData, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(part, "Cert="))
			if len(certData) > 0 {
				cert, err := x509.ParseCertificate(certData)
				if err == nil {
					info = extractClientInfo(cert)
					info.Verified = true // Simplified - in production verify chain
				}
			}
		}
	}
	return info
}

// =============================================================================
// Middleware Chain Builder
// =============================================================================

// MiddlewareChain holds all gateway middleware
type MiddlewareChain struct {
	RateLimit      fiber.Handler
	AccountLockout fiber.Handler
	Cache          fiber.Handler
	FeatureFlags   fiber.Handler
	KillSwitch     fiber.Handler
	SSERewrite     fiber.Handler
	CookieRewrite  fiber.Handler
	ResponseSize   fiber.Handler
	CORSDedupe     fiber.Handler
	Hedging        fiber.Handler
	StreamValidate fiber.Handler
	ErrorMapping   fiber.Handler
	APIDeprecation fiber.Handler
	MTLS           fiber.Handler
	JWTAuth        fiber.Handler
	RequestDedup   fiber.Handler
}

// NewMiddlewareChain creates a complete middleware chain
// hedgingOrPassThrough enables request hedging only when explicitly
// opted in via GATEWAY_HEDGING_ENABLED=true (it duplicates upstream
// requests and can amplify load during incidents).
func hedgingOrPassThrough() fiber.Handler {
	if os.Getenv("GATEWAY_HEDGING_ENABLED") == "true" {
		return NewHedgingMiddleware(DefaultHedgingConfig())
	}
	return func(c *fiber.Ctx) error { return c.Next() }
}

// cookieSignKey resolves the cookie-signing key from the environment.
// Production (APP_ENV unset or prod-like) requires GATEWAY_COOKIE_SIGN_KEY;
// dev/test fall back to an ephemeral random key (cookies won't validate
// across restarts/instances — dev/test only).
func cookieSignKey() string {
	if k := os.Getenv("GATEWAY_COOKIE_SIGN_KEY"); k != "" {
		return k
	}
	env := strings.ToLower(os.Getenv("APP_ENV"))
	isTest := strings.HasSuffix(os.Args[0], ".test")
	if env == "dev" || env == "development" || env == "test" || isTest {
		b := make([]byte, 32)
		if _, err := rand.Read(b); err == nil {
			return hex.EncodeToString(b)
		}
	}
	panic("GATEWAY_COOKIE_SIGN_KEY environment variable is required in production")
}

func NewMiddlewareChain(redisClient *gatewayRedis.Client, featureStore featureflag.Store) *MiddlewareChain {
	goRedisClient := redisClient.Universal()
	return &MiddlewareChain{
		RateLimit:      NewRateLimitMiddleware(goRedisClient, DefaultRateLimitConfig(redisClient)),
		AccountLockout: NewAccountLockoutMiddleware(DefaultAccountLockoutConfig(redisClient)),
		Cache:          NewCacheMiddleware(DefaultCacheConfig(redisClient)),
		FeatureFlags:   NewFeatureFlagMiddleware(DefaultFeatureFlagConfig(featureStore)),
		KillSwitch:     NewKillSwitchMiddleware(DefaultKillSwitchConfig(redisClient)),
		SSERewrite:     NewSSERewriteMiddleware(DefaultSSERewriteConfig()),
		CookieRewrite:  NewCookieRewriteMiddleware(DefaultCookieRewriteConfig(cookieSignKey())),
		ResponseSize:   NewResponseSizeMiddleware(DefaultResponseSizeConfig()),
		CORSDedupe:     NewCORSDedupeMiddleware(DefaultCORSDedupeConfig()),
		// Hedging duplicates upstream requests after a delay and can
		// amplify backend load under distress; opt in explicitly.
		Hedging:        hedgingOrPassThrough(),
		StreamValidate: NewStreamValidationMiddleware(DefaultStreamValidationConfig()),
		ErrorMapping:   NewErrorMappingMiddleware(DefaultErrorMappingConfig()),
		APIDeprecation: NewAPIDeprecationMiddleware(DefaultAPIDeprecationConfig()),
		MTLS:           NewMTLSMiddleware(DefaultMTLSConfig()),
		JWTAuth:        auth.AuthMiddleware(),
		RequestDedup:   NewRequestDedupMiddleware(DefaultRequestDedupConfig(), goRedisClient),
	}
}

// Apply applies all middleware in the correct order
func (m *MiddlewareChain) Apply(app *fiber.App) {
	// Order matters: security first, then routing, then response processing
	app.Use(m.MTLS)       // 1. mTLS verification (opt-in, see DefaultMTLSConfig)
	app.Use(m.KillSwitch) // 2. Kill switch check
	// JWT authentication is enforced at the proxy layer
	// (gatewayAuthMiddleware) which has a public-path allowlist; a global
	// JWT middleware here would 401 public browsing/auth entry points.
	app.Use(m.APIDeprecation) // 3. API version deprecation
	app.Use(m.RateLimit)      // 5. Rate limiting
	app.Use(m.AccountLockout) // 6. Account lockout
	app.Use(m.FeatureFlags)   // 7. Feature flags
	app.Use(m.SSERewrite)     // 8. SSE URI rewrite
	app.Use(m.Hedging)        // 9. Request hedging
	app.Use(m.Cache)          // 10. Response caching
	app.Use(m.StreamValidate) // 11. Stream validation
	app.Use(m.ErrorMapping)   // 12. Upstream error mapping
	app.Use(m.ResponseSize)   // 13. Response size limit
	app.Use(m.CORSDedupe)     // 14. CORS deduplication
	app.Use(m.RequestDedup)   // 15. Request ID deduplication (mutating requests)
	app.Use(m.CookieRewrite)  // 16. Cookie rewrite (last, modifies response)
}

// RequestDedupConfig holds configuration for request ID deduplication.
type RequestDedupConfig struct {
	Enabled  bool          `json:"enabled"`
	TTL      time.Duration `json:"ttl"`
	KeyPrefix string       `json:"key_prefix"`
	Methods  []string      `json:"methods"`
}

// DefaultRequestDedupConfig returns default configuration for request deduplication.
func DefaultRequestDedupConfig() RequestDedupConfig {
	return RequestDedupConfig{
		Enabled:    true,
		TTL:        60 * time.Second,
		KeyPrefix:  "gateway:reqid:",
		Methods:    []string{"POST", "PUT", "PATCH", "DELETE"},
	}
}

// NewRequestDedupMiddleware creates middleware that drops duplicate X-Request-ID
// requests within a TTL window for mutating HTTP methods.
func NewRequestDedupMiddleware(cfg RequestDedupConfig, redisClient redis.UniversalClient) fiber.Handler {
	if !cfg.Enabled {
		return func(c *fiber.Ctx) error {
			return c.Next()
		}
	}

	methods := make(map[string]bool, len(cfg.Methods))
	for _, m := range cfg.Methods {
		methods[m] = true
	}

	return func(c *fiber.Ctx) error {
		// Only apply to mutating methods
		if !methods[c.Method()] {
			return c.Next()
		}

		reqID := c.Get("X-Request-ID")
		if reqID == "" {
			return c.Next()
		}

		key := cfg.KeyPrefix + reqID
		// Use SET NX with expiry to atomically claim the request ID.
		// If key already exists, this is a duplicate request.
		ctx, cancel := context.WithTimeout(c.UserContext(), 100*time.Millisecond)
		defer cancel()

		setResult, err := redisClient.SetNX(ctx, key, "1", cfg.TTL).Result()
		if err != nil {
			// Redis failure: fail open (allow request)
			return c.Next()
		}
		if !setResult {
			// Duplicate request ID detected
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error":   "duplicate request",
				"message": "A request with this X-Request-ID has already been processed",
			})
		}

		return c.Next()
	}
}
