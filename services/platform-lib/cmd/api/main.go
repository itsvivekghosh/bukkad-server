package main

import (
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"context"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/bhukkad/platform/auth/jwt"
	"github.com/bhukkad/platform/cache"
	"github.com/bhukkad/platform/observability"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

var (
	db         *pgxpool.Pool
	redisClient *redis.Client
	cacheService *cache.CacheAside
	tokenService *jwt.TokenService
)

func main() {
	ctx := context.Background()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		slog.Error("DATABASE_URL is required")
		os.Exit(1)
	}
	var err error
	db, err = pgxpool.New(ctx, dsn)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Initialize Redis client
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	redisClient = redis.NewClient(&redis.Options{
		Addr:         redisAddr,
		Password:     os.Getenv("REDIS_PASSWORD"),
		DB:           0,
		MaxRetries:   3,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     10,
	})

	// Test Redis connection
	if err := redisClient.Ping(ctx).Err(); err != nil {
		slog.Warn("Redis connection failed, cache will be unavailable", "error", err)
	} else {
		slog.Info("Redis connected successfully")
	}

	// Initialize cache service
	cacheService = cache.NewCacheAside(redisClient, "platform-lib", 5*time.Minute)

	// Initialize JWT token service
	signingKey := os.Getenv("JWT_SIGNING_KEY")
	if signingKey == "" {
		signingKey = "default-secret-change-in-production"
	}
	issuer := os.Getenv("JWT_ISSUER")
	if issuer == "" {
		issuer = "bhukkad-auth"
	}
	audience := os.Getenv("JWT_AUDIENCE")
	if audience == "" {
		audience = "bhukkad-platform"
	}
	accessTTL := 15 * time.Minute
	if ttl := os.Getenv("JWT_ACCESS_TTL"); ttl != "" {
		if d, err := time.ParseDuration(ttl); err == nil {
			accessTTL = d
		}
	}
	refreshTTL := 7 * 24 * time.Hour
	if ttl := os.Getenv("JWT_REFRESH_TTL"); ttl != "" {
		if d, err := time.ParseDuration(ttl); err == nil {
			refreshTTL = d
		}
	}

	ts := jwt.NewTokenService(signingKey, issuer, audience, accessTTL, refreshTTL)
	tokenService = &ts

	app := fiber.New(fiber.Config{
		Prefork:     false, // disabled: prefork multiplies pgx pools xN and re-executes main (extra listeners collide)
		BodyLimit:    4 * 1024 * 1024,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	})

	app.Use(recover.New())
	app.Use(limiter.New(limiter.Config{
		Max:        1000,
		Expiration: 1 * time.Minute,
	}))
	app.Use(cors.New())

	// Observability: tracing and metrics
	_, obsShutdown, err := observability.SetupObservability("platform-lib-service", os.Getenv("OTLP_ENDPOINT"))
	if err != nil {
		slog.Error("failed to setup observability", "error", err)
		os.Exit(1)
	}
	defer obsShutdown()

	app.Get("/metrics", observability.FiberMetricsHandler())

	app.Get("/health/live", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
	app.Get("/health/ready", func(c *fiber.Ctx) error {
		if err := db.Ping(ctx); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "not ready"})
		}
		// Also check Redis
		if redisClient != nil {
			if err := redisClient.Ping(ctx).Err(); err != nil {
				return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "not ready", "reason": "redis unavailable"})
			}
		}
		return c.JSON(fiber.Map{"status": "ready"})
	})

	// Public cache endpoints
	app.Get("/api/v1/tenants/api/v1/cache/health", GetCacheHealth)
	app.Get("/api/v1/tenants/api/v1/cache/stats", GetCacheStats)
	app.Get("/api/v1/tenants/api/v1/platform/status", GetPlatformStatus)

	// Admin cache endpoints (require ADMIN role)
	admin := app.Group("/api/v1/tenants/api/v1/cache", AdminAuthMiddleware())
	admin.Delete("/clear", ClearCache)
	admin.Delete("/clear/*", ClearCachePattern)

	go func() {
		slog.Info("starting platform-lib service", "port", "8106")
		if err := app.Listen(":8106"); err != nil {
			slog.Error("server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down platform-lib service...")
	app.ShutdownWithTimeout(60 * time.Second)
}

// AdminAuthMiddleware validates JWT tokens and checks for admin role
func AdminAuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Authorization header required",
			})
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid authorization header format",
			})
		}

		tokenString := parts[1]
		claims, err := (*tokenService).ValidateAccessToken(c.Context(), tokenString)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Invalid or expired token",
			})
		}

		// Check for admin role
		isAdmin := false
		for _, role := range claims.Roles {
			if role == "admin" || role == "super_admin" {
				isAdmin = true
				break
			}
		}
		if !isAdmin {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "Admin role required",
			})
		}

		// Set user context
		c.Locals("user_id", claims.UserID)
		c.Locals("tenant_id", claims.TenantID)
		c.Locals("roles", claims.Roles)
		c.Locals("permissions", claims.Permissions)

		return c.Next()
	}
}

func GetCacheHealth(c *fiber.Ctx) error {
	health := fiber.Map{
		"status": "ok",
		"message": "Cache health",
		"method": "GET",
		"path": "/api/v1/tenants/api/v1/cache/health",
	}
	if redisClient != nil {
		if err := redisClient.Ping(c.Context()).Err(); err != nil {
			health["status"] = "degraded"
			health["redis"] = "unavailable"
		} else {
			health["redis"] = "connected"
		}
	}
	return c.JSON(health)
}

func GetCacheStats(c *fiber.Ctx) error {
	stats := fiber.Map{
		"status": "ok",
		"message": "Cache stats",
		"method": "GET",
		"path": "/api/v1/tenants/api/v1/cache/stats",
	}
	if cacheService != nil && redisClient != nil {
		// Get Redis info
		info, err := redisClient.Info(c.Context(), "stats", "memory", "keyspace").Result()
		if err == nil {
			stats["redis_info"] = info
		}
	}
	return c.JSON(stats)
}

func GetPlatformStatus(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status": "ok",
		"message": "Platform status",
		"method": "GET",
		"path": "/api/v1/tenants/api/v1/platform/status",
	})
}

func ClearCache(c *fiber.Ctx) error {
	if cacheService == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"error": "Cache service unavailable",
		})
	}

	ctx := c.Context()
	// Clear all cache entries (using pattern *)
	err := cacheService.DeletePattern(ctx, "*")
	if err != nil {
		slog.Error("Failed to clear cache", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to clear cache",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Cache cleared successfully",
	})
}

func ClearCachePattern(c *fiber.Ctx) error {
	if cacheService == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"error": "Cache service unavailable",
		})
	}

	pattern := c.Params("*")
	if pattern == "" {
		pattern = "*"
	}

	ctx := c.Context()
	err := cacheService.DeletePattern(ctx, pattern)
	if err != nil {
		slog.Error("Failed to clear cache pattern", "pattern", pattern, "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to clear cache pattern",
		})
	}

	return c.JSON(fiber.Map{
		"message": "Cache pattern cleared successfully",
		"pattern": pattern,
	})
}