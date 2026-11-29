package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/bhukkad/platform-go/v2/auth"
	"github.com/bhukkad/platform-go/v2/redis"
	"github.com/gin-gonic/gin"
)

// AccountLockoutConfig configures account lockout protection
type AccountLockoutConfig struct {
	// Redis client for storing lockout state
	RedisClient *redis.Client
	// Auth service for token validation
	AuthService *auth.AuthService
	// Maximum failed attempts before lockout
	MaxAttempts int
	// Lockout duration
	LockoutDuration time.Duration
	// Window for counting attempts
	AttemptWindow time.Duration
	// Header to extract user identifier from
	UserIDHeader string
	// Header to extract client IP from
	IPHeader string
	// Endpoints to protect (path prefixes)
	ProtectedPaths []string
}

// AccountLockoutMiddleware protects against brute force attacks
func AccountLockoutMiddleware(cfg AccountLockoutConfig) gin.HandlerFunc {
	if cfg.MaxAttempts <= 0 {
		cfg.MaxAttempts = 5
	}
	if cfg.LockoutDuration <= 0 {
		cfg.LockoutDuration = 15 * time.Minute
	}
	if cfg.AttemptWindow <= 0 {
		cfg.AttemptWindow = 15 * time.Minute
	}
	if cfg.UserIDHeader == "" {
		cfg.UserIDHeader = "Authorization"
	}
	if cfg.IPHeader == "" {
		cfg.IPHeader = "X-Forwarded-For"
	}
	if len(cfg.ProtectedPaths) == 0 {
		cfg.ProtectedPaths = []string{"/api/auth/login", "/api/auth/register"}
	}

	return func(c *gin.Context) {
		// Check if path is protected
		protected := false
		for _, path := range cfg.ProtectedPaths {
			if strings.HasPrefix(c.Request.URL.Path, path) {
				protected = true
				break
			}
		}
		if !protected {
			c.Next()
			return
		}

		// Only check on login/register attempts
		if c.Request.Method != http.MethodPost {
			c.Next()
			return
		}

		// Extract user identifier
		userID := c.GetHeader(cfg.UserIDHeader)
		if userID == "" {
			c.Next()
			return
		}

		// Extract IP
		ip := c.GetHeader(cfg.IPHeader)
		if ip == "" {
			ip = c.ClientIP()
		}

		// Build lockout key
		key := "lockout:" + userID + "|" + ip

		if cfg.RedisClient != nil {
			ctx := c.Request.Context()

			// Check if locked out
			locked, err := cfg.RedisClient.Get(ctx, key+"_locked")
			if err == nil && locked == "1" {
				c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
					"error":   "Account temporarily locked",
					"code":    "ACCOUNT_LOCKED",
					"message": "Too many failed attempts. Please try again later.",
				})
				return
			}

			// Store original response writer to intercept status
			originalWriter := c.Writer
			c.Writer = &lockoutResponseWriter{
				ResponseWriter: originalWriter,
				lockoutConfig:  cfg,
				key:            key,
				userID:         userID,
				ip:             ip,
			}
		}

		c.Next()
	}
}

// lockoutResponseWriter wraps the response writer to track login failures
type lockoutResponseWriter struct {
	gin.ResponseWriter
	lockoutConfig AccountLockoutConfig
	key           string
	userID        string
	ip            string
	lockoutDone   bool
}

func (w *lockoutResponseWriter) WriteHeader(statusCode int) {
	// Check if this is a failed login attempt (401/403)
	if !w.lockoutDone && (statusCode == http.StatusUnauthorized || statusCode == http.StatusForbidden) {
		w.lockoutDone = true
		go w.recordFailure()
	}
	w.ResponseWriter.WriteHeader(statusCode)
}

func (w *lockoutResponseWriter) recordFailure() {
	if w.lockoutConfig.RedisClient == nil {
		return
	}

	ctx := context.Background()
	underlyingClient := w.lockoutConfig.RedisClient.GetUnderlyingClient()

	// Increment failure counter
	failKey := w.key + "_failures"
	count, err := underlyingClient.Incr(ctx, failKey).Result()
	if err != nil {
		return
	}

	// Set expiry on first failure
	if count == 1 {
		underlyingClient.Expire(ctx, failKey, w.lockoutConfig.AttemptWindow)
	}

	// Check if lockout threshold reached
	if count >= int64(w.lockoutConfig.MaxAttempts) {
		// Lock the account
		underlyingClient.Set(ctx, w.key+"_locked", "1", w.lockoutConfig.LockoutDuration)
		// Clear failure counter
		underlyingClient.Del(ctx, failKey)
	}
}

// ResetAccountLockout resets the lockout for a user
func ResetAccountLockout(ctx context.Context, redisClient *redis.Client, userID, ip string) error {
	key := "lockout:" + userID + "|" + ip
	underlyingClient := redisClient.GetUnderlyingClient()
	pipe := underlyingClient.Pipeline()
	pipe.Del(ctx, key+"_locked", key+"_failures")
	_, err := pipe.Exec(ctx)
	return err
}