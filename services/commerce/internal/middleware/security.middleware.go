package middleware

import (
	"context"
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	goredis "github.com/redis/go-redis/v9"
)

// SecurityHeadersCfg configures the security response headers.
type SecurityHeadersCfg struct {
	Enabled          bool
	AllowedOrigins   []string
	AllowCredentials bool
	EnableHSTS       bool
	HSTSMaxAge       int
	CSP              string
}

// SecurityHeaders sets standard security response headers on every response.
func SecurityHeaders(cfg SecurityHeadersCfg) fiber.Handler {
	if !cfg.Enabled {
		return func(c *fiber.Ctx) error { return c.Next() }
	}
	csp := cfg.CSP
	if csp == "" {
		csp = "default-src 'self'; base-uri 'self'; block-all-mixed-content"
	}
	return func(c *fiber.Ctx) error {
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-Frame-Options", "DENY")
		c.Set("X-XSS-Protection", "1; mode=block")
		c.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Set("Content-Security-Policy", csp)
		if cfg.EnableHSTS && cfg.HSTSMaxAge > 0 {
			c.Set("Strict-Transport-Security", "max-age="+strconv.Itoa(cfg.HSTSMaxAge)+"; includeSubDomains")
		}
		return c.Next()
	}
}

// RequestSizeLimit enforces body size limits for mutating methods and query
// size limits for GET requests. Returns 413 Payload Too Large on violation.
func RequestSizeLimit(maxBody int64, maxQuery int64) fiber.Handler {
	return func(c *fiber.Ctx) error {
		switch c.Method() {
		case "POST", "PUT", "PATCH", "DELETE":
			if int64(c.Request().Header.ContentLength()) > maxBody {
				return c.Status(fiber.StatusRequestEntityTooLarge).JSON(fiber.Map{
					"error": "request body too large",
					"limit": maxBody,
				})
			}
		case "GET":
			if len(c.Request().URI().QueryString()) > int(maxQuery) {
				return c.Status(fiber.StatusRequestEntityTooLarge).JSON(fiber.Map{
					"error": "query string too large",
					"limit": maxQuery,
				})
			}
		}
		return c.Next()
	}
}

// sqlInjectionPatterns detects common SQL injection payloads.
var sqlInjectionPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(\bUNION\s+(ALL\s+)?SELECT\b)`),
	regexp.MustCompile(`(?i)(\bOR\b\s+['"]?\d+['"]?\s*=\s*['"]?\d+['"]?)`),
	regexp.MustCompile(`(?i)(\bAND\b\s+['"]?\d+['"]?\s*=\s*['"]?\d+['"]?)`),
	regexp.MustCompile(`(--|;|/\*|\*/|xp_|@@version|@@servername)`),
	regexp.MustCompile(`(?i)(\b(EXEC|EXECUTE)\s+\w+\s*\()`),
}

// xssPatterns detects common cross-site scripting payloads.
var xssPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)<\s*script[^>]*>`),
	regexp.MustCompile(`(?i)javascript\s*:`),
	regexp.MustCompile(`(?i)\b(on(click|error|load|mouseover|mouseout|focus|blur|submit|change|input|keydown|keyup|animationstart))\s*=\s*["'][^"']*["']`),
	regexp.MustCompile(`(?i)<\s*(iframe|img|svg|body)[^>]*(\son\w+\s*=|javascript:)`),
}

// InputValidation inspects incoming requests for SQL injection and XSS
// payloads. Primary defence remains parameterized queries (already used by
// all data access code); this middleware acts as a WAF-like second layer.
func InputValidation() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if malicious(c.Request().URI().QueryString()) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "invalid request: malicious query content detected",
			})
		}
		if c.Method() == "POST" || c.Method() == "PUT" || c.Method() == "PATCH" || c.Method() == "DELETE" {
			body := c.Request().Body()
			if len(body) > 0 && malicious(body) {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"error": "invalid request: malicious body content detected",
				})
			}
		}
		return c.Next()
	}
}

func malicious(data []byte) bool {
	s := string(data)
	for _, p := range sqlInjectionPatterns {
		if p.MatchString(s) {
			return true
		}
	}
	for _, p := range xssPatterns {
		if p.MatchString(s) {
			return true
		}
	}
	return false
}

// HardenedCORS replaces wildcard CORS with origin reflection and restricted
// methods/headers. Credentials are only sent when explicitly enabled.
func HardenedCORS(cfg SecurityHeadersCfg) fiber.Handler {
	allowMethods := "GET,POST,PUT,PATCH,DELETE,OPTIONS"
	allowHeaders := "Origin,Content-Type,Accept,Authorization,X-Request-ID,X-API-Key"
	return func(c *fiber.Ctx) error {
		origin := c.Get("Origin")
		allowed := isAllowedOrigin(origin, cfg.AllowedOrigins)
		if allowed && origin != "" {
			c.Set("Access-Control-Allow-Origin", origin)
		} else if len(cfg.AllowedOrigins) > 0 {
			c.Set("Access-Control-Allow-Origin", cfg.AllowedOrigins[0])
		}
		c.Set("Access-Control-Allow-Methods", allowMethods)
		c.Set("Access-Control-Allow-Headers", allowHeaders)
		c.Set("Access-Control-Max-Age", "86400")
		if cfg.AllowCredentials {
			c.Set("Access-Control-Allow-Credentials", "true")
		}
		if c.Method() == "OPTIONS" {
			return c.SendStatus(fiber.StatusNoContent)
		}
		return c.Next()
	}
}

func isAllowedOrigin(origin string, allowed []string) bool {
	if origin == "" {
		return false
	}
	for _, a := range allowed {
		if a == "*" || a == origin {
			return true
		}
	}
	return false
}

// slidingWindowScript is a Redis Lua script implementing an atomic sliding
// window rate counter. Returns [allowed(0|1), currentCount].
const slidingWindowScript = `
local key = KEYS[1]
local now = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local limit = tonumber(ARGV[3])
local member = ARGV[4]
redis.call('ZREMRANGEBYSCORE', key, 0, now - window)
local count = redis.call('ZCARD', key)
if count >= limit then
	return {0, count}
end
redis.call('ZADD', key, now, member)
redis.call('EXPIRE', key, window)
return {1, count + 1}
`

// endpointLimit holds per-endpoint rate limits.
type endpointLimit struct {
	IPLimit  int
	KeyLimit int
}

// RateLimiter is a Redis-backed sliding window rate limiter shared across
// service replicas. It enforces per-IP and per-API-key limits.
type RateLimiter struct {
	rdb            *goredis.Client
	defaultIP      int
	defaultKey     int
	window         time.Duration
	endpointLimits map[string]endpointLimit
}

var defaultEndpointLimit = endpointLimit{IPLimit: 100, KeyLimit: 1000}

// NewRateLimiter creates a Redis-backed sliding window rate limiter.
func NewRateLimiter(rdb *goredis.Client, defaultIP, defaultKey int, window time.Duration, endpointLimits map[string]endpointLimit) *RateLimiter {
	return &RateLimiter{
		rdb:            rdb,
		defaultIP:      defaultIP,
		defaultKey:     defaultKey,
		window:         window,
		endpointLimits: endpointLimits,
	}
}

// Middleware returns the Fiber rate limiting handler.
func (rl *RateLimiter) Middleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Configured defaults (env RATE_LIMIT_RPS) must win; the hardcoded
		// fallback only applies when the limiter was built with zero values.
		limit := endpointLimit{IPLimit: rl.defaultIP, KeyLimit: rl.defaultKey}
		if limit.IPLimit <= 0 {
			limit.IPLimit = defaultEndpointLimit.IPLimit
		}
		if limit.KeyLimit <= 0 {
			limit.KeyLimit = defaultEndpointLimit.KeyLimit
		}
		if l, ok := rl.endpointLimits[c.Path()]; ok {
			limit = l
		}
		ip := c.IP()
		apiKey := c.Get("X-API-Key")
		if apiKey == "" {
			auth := c.Get("Authorization")
			if strings.HasPrefix(auth, "Bearer ") {
				apiKey = strings.TrimPrefix(auth, "Bearer ")
			}
		}
		now := time.Now().UnixNano()
		member := fmt.Sprintf("%d-%d", now, rand.Int63())

		allowed, _ := rl.check(c.Context(), "rl:ip:"+ip, limit.IPLimit, now, member)
		if !allowed {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error":   "rate limit exceeded",
				"limit":   limit.IPLimit,
				"window":  rl.window.String(),
				"scope":   "ip",
			})
		}
		if apiKey != "" {
			allowed, _ := rl.check(c.Context(), "rl:key:"+apiKey, limit.KeyLimit, now, member)
			if !allowed {
				return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
					"error":   "rate limit exceeded",
					"limit":   limit.KeyLimit,
					"window":  rl.window.String(),
					"scope":   "api_key",
				})
			}
		}
		return c.Next()
	}
}

func (rl *RateLimiter) check(ctx context.Context, key string, limit int, now int64, member string) (bool, error) {
	res, err := rl.rdb.Eval(ctx, slidingWindowScript, []string{key}, now, rl.window.Nanoseconds(), limit, member).Result()
	if err != nil {
		// Fail open: allow the request when Redis is unreachable.
		return true, nil
	}
	// The Lua script returns a 2-element table {allowed(0|1), count}.
	// Handle both single-value and table return types.
	switch v := res.(type) {
	case int64:
		return v == 1, nil
	case []interface{}:
		if len(v) > 0 {
			if allowed, ok := v[0].(int64); ok {
				return allowed == 1, nil
			}
		}
		return false, nil
	default:
		return false, nil
	}
}
