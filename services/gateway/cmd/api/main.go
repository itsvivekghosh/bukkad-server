package main

import (
	"context"
	"log/slog"
	"os"
	"runtime"
	"strings"
	"time"

	gatewayHandler "github.com/bhukkad/gateway/internal/handler"
	"github.com/bhukkad/gateway/internal/middleware"
	"github.com/bhukkad/gateway/internal/redis"
	"github.com/bhukkad/gateway/internal/repository"
	"github.com/bhukkad/gateway/internal/routes"
	"github.com/bhukkad/gateway/internal/service"
	"github.com/bhukkad/gateway/internal/sse"
	"github.com/bhukkad/platform/auth"
	platformdb "github.com/bhukkad/platform/database"
	platformFeatureFlag "github.com/bhukkad/platform/featureflag"
	"github.com/bhukkad/platform/observability"
	platformShutdown "github.com/bhukkad/platform/shutdown"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"go.uber.org/zap"
)

func main() {
	ctx := context.Background()

	// Initialize logger
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// Load configuration from environment
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://bhukkad:bhukkad@localhost:5432/bhukkad?sslmode=disable"
	}

	// Initialize database
	maxConns, minConns := platformdb.PoolBudgetFromEnv("GATEWAY_DB_MAX_CONNS", 32, false)
	db, err := platformdb.NewPoolFromDSN(ctx, dsn, maxConns, minConns)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := db.Ping(ctx); err != nil {
		slog.Error("failed to ping database", "error", err)
		os.Exit(1)
	}

	// Initialize Redis client
	redisClient, err := redis.NewClient(redis.DefaultConfig())
	if err != nil {
		slog.Error("failed to connect to Redis", "error", err)
		os.Exit(1)
	}
	defer redisClient.Close()

	// Initialize JWKS manager for JWT validation
	jwksURL := os.Getenv("JWKS_URL")
	if jwksURL == "" {
		jwksURL = "http://localhost:8080/.well-known/jwks.json"
	}
	issuer := os.Getenv("JWT_ISSUER")
	if issuer == "" {
		issuer = "bhukkad-auth"
	}
	audience := os.Getenv("JWT_AUDIENCE")
	if audience == "" {
		audience = "bhukkad-api"
	}
	if err := auth.InitJWKSManager(jwksURL, issuer, audience); err != nil {
		slog.Warn("failed to initialize JWKS manager at startup; will retry lazily on first authenticated request", "error", err)
	}

	// Initialize feature flag store
	featureStore := platformFeatureFlag.NewRedisStore(redisClient.Client)

	// Initialize SSE relay
	sseRelay := sse.NewDualPoolRelay(redisClient, nil, sse.DefaultDualPoolConfig())
	sseRelay.Start()
	defer sseRelay.Stop()

	// Initialize route table
	routeTable := routes.NewRouteTable(sseRelay)
	if err := routeTable.LoadConfigs(routes.DefaultRouteConfigs()); err != nil {
		slog.Error("failed to load route configs", "error", err)
		os.Exit(1)
	}

	// Initialize repository
	repo := repository.NewGatewayRepository(db)

	// Initialize service
	svc := service.NewGatewayService(repo)

	// Initialize handler
	h := gatewayHandler.NewGatewayHandler(svc)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		Prefork:                  false, // disabled: prefork multiplies pgx pools xN and re-executes main (extra listeners collide)
		BodyLimit:                4 * 1024 * 1024,
		ReadTimeout:              30 * time.Second,
		WriteTimeout:             30 * time.Second,
		DisableHeaderNormalizing: true,
	})

	// Recovery middleware
	app.Use(recover.New(recover.Config{
		EnableStackTrace: true,
	}))

	// CORS middleware (will be deduplicated by middleware chain)
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "https://app.bhukkad.com,https://admin.bhukkad.com",
		AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders:     "Authorization,Content-Type,X-Request-ID,X-Tenant-ID,X-User-ID",
		ExposeHeaders:    "X-Request-ID,X-RateLimit-Limit,X-RateLimit-Remaining,X-RateLimit-Reset",
		AllowCredentials: true,
		MaxAge:           86400,
	}))

	// Create middleware chain
	middlewareChain := middleware.NewMiddlewareChain(redisClient, featureStore)

	// Health check (before route table)
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":    "ok",
			"service":   "gateway",
			"timestamp": time.Now().Unix(),
		})
	})

	app.Get("/health/live", func(c *fiber.Ctx) error {
		// Liveness probe - just check if process is alive
		return c.JSON(fiber.Map{"status": "alive"})
	})

	app.Get("/health/ready", func(c *fiber.Ctx) error {
		// Readiness probe - check dependencies
		redisHealthy := true
		if err := redisClient.HealthCheck(ctx); err != nil {
			redisHealthy = false
		}

		dbHealthy := true
		if err := db.Ping(ctx); err != nil {
			dbHealthy = false
		}

		if redisHealthy && dbHealthy {
			return c.JSON(fiber.Map{
				"status":   "ready",
				"redis":    redisHealthy,
				"database": dbHealthy,
			})
		}
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"status":   "not ready",
			"redis":    redisHealthy,
			"database": dbHealthy,
		})
	})

	app.Get("/health/detailed", func(c *fiber.Ctx) error {
		redisHealthy := true
		if err := redisClient.HealthCheck(ctx); err != nil {
			redisHealthy = false
		}
		dbHealthy := true
		if err := db.Ping(ctx); err != nil {
			dbHealthy = false
		}
		status := "ok"
		code := fiber.StatusOK
		if !redisHealthy || !dbHealthy {
			status = "degraded"
			code = fiber.StatusServiceUnavailable
		}
		return c.Status(code).JSON(fiber.Map{
			"status":    status,
			"service":   "gateway",
			"redis":     redisHealthy,
			"database":  dbHealthy,
			"routes":    len(routeTable.GetRouteInfo()),
			"timestamp": time.Now().Unix(),
		})
	})

	// Metrics endpoint
	app.Get("/metrics", observability.FiberMetricsHandler())

	// Health/cache aliases under /api/v1 (Postman contract paths)
	healthPing := func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "service": "gateway"})
	}
	app.Get("/api/v1/health/ping", healthPing)
	app.Get("/actuator/health", healthPing)
	app.Get("/api/v1/health", healthPing)
	app.Get("/api/v1/health/detailed", func(c *fiber.Ctx) error {
		checks := fiber.Map{}
		if err := db.Ping(ctx); err != nil {
			checks["database"] = fiber.Map{"status": "error", "error": err.Error()}
		} else {
			checks["database"] = fiber.Map{"status": "ok"}
		}
		if err := redisClient.Ping(ctx); err != nil {
			checks["redis"] = fiber.Map{"status": "error", "error": err.Error()}
		} else {
			checks["redis"] = fiber.Map{"status": "ok"}
		}
		return c.JSON(fiber.Map{"status": "ok", "checks": checks})
	})
	app.Get("/api/v1/health/db", func(c *fiber.Ctx) error {
		if err := db.Ping(ctx); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "error", "error": err.Error()})
		}
		return c.JSON(fiber.Map{"status": "ok", "database": "ok"})
	})
	app.Get("/api/v1/health/db/replica", func(c *fiber.Ctx) error {
		if err := db.Ping(ctx); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "error", "error": err.Error()})
		}
		return c.JSON(fiber.Map{"status": "ok", "database": "ok", "replica": true})
	})
	app.Get("/api/v1/health/memory", func(c *fiber.Ctx) error {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return c.JSON(fiber.Map{
			"status":      "ok",
			"alloc_bytes": m.Alloc,
			"total_alloc": m.TotalAlloc,
			"sys_bytes":   m.Sys,
			"goroutines":  runtime.NumGoroutine(),
			"num_gc":      m.NumGC,
		})
	})
	app.Get("/api/v1/health/env", func(c *fiber.Ctx) error {
		env := os.Getenv("ENVIRONMENT")
		if env == "" {
			env = os.Getenv("APP_ENV")
		}
		if env == "" {
			env = "development"
		}
		return c.JSON(fiber.Map{"status": "ok", "service": "gateway", "environment": env})
	})
	app.Get("/api/v1/cache/health", func(c *fiber.Ctx) error {
		if err := redisClient.Ping(ctx); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "error", "error": err.Error()})
		}
		return c.JSON(fiber.Map{"status": "ok", "cache": "ok"})
	})
	app.Get("/api/v1/cache/stats", func(c *fiber.Ctx) error {
		stats := fiber.Map{"status": "ok"}
		if cmd := redisClient.DBSize(ctx); cmd != nil {
			if keys, err := cmd.Result(); err == nil {
				stats["keys"] = keys
			}
		}
		if err := redisClient.Ping(ctx); err != nil {
			stats["status"] = "error"
			stats["error"] = err.Error()
			return c.Status(fiber.StatusServiceUnavailable).JSON(stats)
		}
		return c.JSON(stats)
	})

	// Route info endpoint
	app.Get("/api/v1/gateway/routes/info", func(c *fiber.Ctx) error {
		return c.JSON(routeTable.GetRouteInfo())
	})

	// Cache clear (Postman parity: DELETE /api/v1/cache/clear/restaurants*)
	app.Delete("/api/v1/cache/clear/*", func(c *fiber.Ctx) error {
		target := c.Params("*")
		if !strings.HasPrefix(target, "restaurant") {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "unsupported cache domain"})
		}
		keys, err := redisClient.Keys(ctx, "*restaurant*").Result()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		if len(keys) > 0 {
			if err := redisClient.Del(ctx, keys...).Err(); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
			}
		}
		return c.JSON(fiber.Map{"cleared": len(keys), "pattern": "*restaurant*"})
	})

	// Apply all middleware
	middlewareChain.Apply(app)

	// Register API routes via handler (service discovery, etc.)
	h.RegisterRoutes(app)

	// Main proxy handler - catch all for route table.
	// JWT validation runs at the edge: public entry points (login/register and
	// public browsing) pass through with optional auth, everything else
	// requires a valid bearer token before proxying. Authorization (role
	// checks) remains enforced by the downstream services.
	app.Use(gatewayAuthMiddleware(), func(c *fiber.Ctx) error {
		// Skip already handled routes
		if c.Path() == "/health" || c.Path() == "/health/live" ||
			c.Path() == "/health/ready" || c.Path() == "/health/detailed" || c.Path() == "/metrics" ||
			strings.HasPrefix(c.Path(), "/api/v1/gateway") {
			return c.Next()
		}

		return routeTable.Handle(c)
	})

	// Initialize graceful shutdown
	gs := platformShutdown.NewGracefulShutdown(10*time.Second, logger)
	gs.AddShutdownFunc(func(ctx context.Context) error {
		slog.Info("Shutting down HTTP server...")
		return app.ShutdownWithContext(ctx)
	})
	gs.AddShutdownFunc(func(ctx context.Context) error {
		slog.Info("Closing database connection...")
		db.Close()
		return nil
	})
	gs.AddShutdownFunc(func(ctx context.Context) error {
		slog.Info("Closing Redis connection...")
		redisClient.Close()
		return nil
	})
	gs.AddShutdownFunc(func(ctx context.Context) error {
		slog.Info("Stopping SSE relay...")
		sseRelay.Stop()
		return nil
	})

	// Start server
	go func() {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8000"
		}
		slog.Info("starting gateway server", "port", port)
		if err := app.Listen(":" + port); err != nil {
			slog.Error("server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for shutdown signal
	gs.WaitForSignal()
}

// gatewayAuthMiddleware validates JWTs at the edge before proxying.
// Public paths use optional auth (valid tokens are propagated, missing or
// invalid tokens fall through to downstream public handlers); all other
// paths require a valid bearer token.
func gatewayAuthMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if isPublicGatewayPath(c) {
			return auth.OptionalAuthMiddleware()(c)
		}
		return auth.AuthMiddleware()(c)
	}
}

// isPublicGatewayPath reports whether a request targets a public entry
// point that must be reachable without credentials: authentication entry
// points (register/login/token refresh/password recovery/email & MFA
// verification), the JWKS document, CORS preflight, and public catalog
// browsing (restaurants, cuisines, feed, search, promo banners, public
// reviews, platform/membership info). Mirrors the public route groups in
// the identity and catalog services.
func isPublicGatewayPath(c *fiber.Ctx) bool {
	path := c.Path()
	method := c.Method()

	if strings.Contains(path, "jwks.json") {
		return true
	}
	if method == fiber.MethodOptions || method == fiber.MethodHead {
		return true
	}

	// Authentication entry points (POST only)
	if method == fiber.MethodPost {
		switch path {
		case "/api/v1/auth/register",
			"/api/v1/auth/login",
			"/api/v1/auth/refresh",
			"/api/v1/auth/refresh-token",
			"/api/v1/auth/forgot-password",
			"/api/v1/auth/reset-password",
			"/api/v1/auth/verify-email",
			"/api/v1/auth/mfa/verify",
			"/api/v1/identity/register",
			"/api/v1/identity/login",
			"/api/v1/internal/verify":
			return true
		}
	}

	// Public browsing (GET only)
	if method == fiber.MethodGet {
		for _, prefix := range []string{
			"/api/v1/restaurants",
			"/api/v1/cuisines",
			"/api/v1/feed",
			"/api/v1/home/feed",
			"/api/v1/mobile/feed",
			"/api/v1/search",
			"/api/v1/promo-banners",
			"/api/v1/reviews/restaurant",
			"/api/v1/platform",
			"/api/v1/membership/plans",
			"/api/v1/home/membership-plans",
		} {
			if path == prefix || strings.HasPrefix(path, prefix+"/") {
				return true
			}
		}
	}

	return false
}
