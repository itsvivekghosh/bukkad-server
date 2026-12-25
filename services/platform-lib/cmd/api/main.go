package main

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/bhukkad/platform/logger"
	platformmetrics "github.com/bhukkad/platform/metrics"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/bhukkad/platform/auth/jwt"
	"github.com/bhukkad/platform/cache"
	platformdb "github.com/bhukkad/platform/database"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"github.com/bhukkad/platform/observability"
	obstracing "github.com/bhukkad/platform/observability/tracing"
	platformratelimit "github.com/bhukkad/platform/ratelimit"
	"github.com/bhukkad/platform/runtime"
	"github.com/bhukkad/platform/security"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
)

var (
	db           *pgxpool.Pool
	redisClient  *redis.Client
	cacheService *cache.MultiLevelCache
	tokenService *jwt.TokenService
	sqlDB        *sql.DB
)

// exitFunc is os.Exit in production and a test seam so main can be exercised
// in-process without terminating the test binary.
var exitFunc = os.Exit

// setupObservability is the OTel initializer; tests can force its error path.
var setupObservability = observability.SetupObservability

func run() int {
	// Initialize GC tuning for 100K TPS
	runtime.InitGC()

	ctx := context.Background()

	// Initialize logger
	log := logger.New(logger.Config{
		Level:       logger.LevelInfo,
		Format:      "json",
		Output:      "stdout",
		ServiceName: "platform-lib-service",
	})
	defer log.Shutdown()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.ErrorContext(ctx, "DATABASE_URL is required")
		exitFunc(1)
	}
	var err error
	maxConns, minConns := platformdb.PoolBudgetFromEnv("PLATFORM_LIB_DB_MAX_CONNS", 500, false)
	db, err = platformdb.NewPoolFromDSNWithConfig(ctx, dsn, platformdb.PoolConfig{
		MaxConns:          maxConns,
		MinConns:          minConns,
		MaxConnLifetime:   30 * time.Minute,
		MaxConnIdleTime:   5 * time.Minute,
		PrepareThreshold:  5,
		StmtCacheSize:     1000,
		ReadReplicaDSNs:   getReadReplicaDSNs(),
		ReadReplicaWeight: []int{1, 1, 1},
	})
	if err != nil {
		log.ErrorContext(ctx, "failed to connect to database", "error", err)
		exitFunc(1)
	}
	defer db.Close()

	// Create sql.DB wrapper for pgxpool (for outbox)
	sqlDB = stdlib.OpenDBFromPool(db)
	defer sqlDB.Close()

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
		PoolSize:     envIntOr("REDIS_POOL_SIZE", 200),
	})

	// Test Redis connection
	if err := redisClient.Ping(ctx).Err(); err != nil {
		log.WarnContext(ctx, "Redis connection failed, cache will be unavailable", "error", err)
	} else {
		log.InfoContext(ctx, "Redis connected successfully")
	}

	// Initialize multi-level cache (L1 local → L2 Redis)
	localCache := cache.NewLocalCache(10000, time.Minute, nil)
	redisCache := cache.NewRedisCache(redisClient, "platform-lib", 5*time.Minute)
	cacheService = cache.NewMultiLevelCache(localCache, redisCache)

	// Initialize JWT token service
	signingKey := os.Getenv("JWT_SIGNING_KEY")
	if signingKey == "" {
		signingKey = os.Getenv("JWT_PRIVATE_KEY")
	}
	if signingKey == "" {
		log.ErrorContext(ctx, "JWT_SIGNING_KEY environment variable is required")
		exitFunc(1)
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
		Prefork:      false, // disabled: prefork multiplies pgx pools xN and re-executes main (extra listeners collide)
		BodyLimit:    4 * 1024 * 1024,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
		Concurrency:  256 * 1024,
	})

	app.Use(pmiddleware.CorrelationMiddleware())
	app.Use(security.SecurityHeadersMiddleware())
	app.Use(recover.New())
	app.Use(limiter.New(limiter.Config{
		Max:        1000,
		Expiration: 1 * time.Minute,
	}))

	// Distributed Redis-backed rate limiting (Phase 1E)
	if redisClient != nil && os.Getenv("DISTRIBUTED_RATELIMIT_ENABLED") == "true" {
		app.Use(platformratelimit.MiddlewareWithFailClosed(
			platformratelimit.NewAdaptiveLimiter(platformratelimit.NewRedisSlidingWindowLimiter(redisClient)),
			1000, time.Minute, 100*time.Millisecond, false,
		))
	}

	// OpenTelemetry Fiber tracing middleware (Phase 2E)
	app.Use(obstracing.FiberTracingMiddleware("platform-lib-service"))
	platformSLO := platformmetrics.NewSLOTracker(platformmetrics.SLOConfig{Service: "platform-lib-service", Endpoint: "*", Target: 0.999, Window: time.Hour})
	app.Use(platformmetrics.MetricsMiddleware("platform-lib-service", 10000))
	app.Use(platformmetrics.SLOMiddleware(platformSLO, "platform-lib-service"))

	// Bluemonday input sanitization (Phase 3B)
	app.Use(pmiddleware.SanitizeRequestBody(
		pmiddleware.WithPolicy(pmiddleware.UGCPolicy),
		pmiddleware.SkipPath("/metrics"),
		pmiddleware.SkipPath("/health/live"),
		pmiddleware.SkipPath("/health/ready"),
	))

	app.Use(cors.New())

	// Observability: tracing and metrics
	_, obsShutdown, err := observability.SetupObservability("platform-lib-service", os.Getenv("OTLP_ENDPOINT"))
	if err != nil {
		log.ErrorContext(ctx, "failed to setup observability", "error", err)
		exitFunc(1)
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
		log.InfoContext(ctx, "starting platform-lib service", "port", "8106")
		if err := app.Listen(":8106"); err != nil {
			log.ErrorContext(ctx, "server failed to start", "error", err)
			exitFunc(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.InfoContext(ctx, "shutting down platform-lib service...")
	app.ShutdownWithTimeout(60 * time.Second)
	return 0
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
		"status":  "ok",
		"message": "Cache health",
		"method":  "GET",
		"path":    "/api/v1/tenants/api/v1/cache/health",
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
		"status":  "ok",
		"message": "Cache stats",
		"method":  "GET",
		"path":    "/api/v1/tenants/api/v1/cache/stats",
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
		"status":  "ok",
		"message": "Platform status",
		"method":  "GET",
		"path":    "/api/v1/tenants/api/v1/platform/status",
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
	cacheService.DeletePattern(ctx, "*")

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
	cacheService.DeletePattern(ctx, pattern)

	return c.JSON(fiber.Map{
		"message": "Cache pattern cleared successfully",
		"pattern": pattern,
	})
}

// getReadReplicaDSNs reads read replica DSNs from environment variables
func getReadReplicaDSNs() []string {
	var replicas []string
	for i := 1; i <= 3; i++ {
		envVar := "REPLICA_DSN" + string(rune('0'+i))
		if dsn := os.Getenv(envVar); dsn != "" {
			replicas = append(replicas, dsn)
		}
	}
	return replicas
}

func envIntOr(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil && n > 0 {
			return n
		}
	}
	return def
}

func main() {
	exitFunc(run())
}
