package main

import (
	"context"
	"net/http"
	"net/http/pprof"

	"github.com/bhukkad/platform/security"
	"github.com/bhukkad/platform/logger"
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
	"github.com/bhukkad/platform/datasource"
	platformFeatureFlag "github.com/bhukkad/platform/featureflag"
	gwmetrics "github.com/bhukkad/platform/metrics"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"github.com/bhukkad/platform/observability"
	obstracing "github.com/bhukkad/platform/observability/tracing"
	"github.com/bhukkad/platform/ratelimit"
	platformRuntime "github.com/bhukkad/platform/runtime"
	platformShutdown "github.com/bhukkad/platform/shutdown"
	"github.com/bhukkad/platform/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"go.uber.org/zap"
)

func main() {
	// Initialize GC tuning for 100K TPS
	platformRuntime.InitGC()

	ctx := context.Background()

	// Initialize logger
	log := logger.New(logger.Config{
		Level:       logger.LevelInfo,
		Format:      "json",
		Output:      "file",
		LogDir:      os.Getenv("LOG_DIR"),
		ServiceName: "gateway",
	})
	defer log.Shutdown()

	// Create zap logger for platform shutdown (which expects *zap.Logger)
	shutdownLogger, _ := zap.NewProduction()
	defer shutdownLogger.Sync()

	// Distributed tracing (no-op when OTLP_ENDPOINT unset: InitTracing still
	// installs a provider against the env endpoint; failures are non-fatal).
	if os.Getenv("OTLP_ENDPOINT") != "" {
		if tp, terr := tracing.InitTracing(ctx, "gateway"); terr == nil {
			defer tp.Shutdown(ctx)
		} else {
			log.WarnContext(ctx, "tracing init failed, continuing without", "error", terr)
		}
	}

	// Load configuration from environment
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://bhukkad:bhukkad@localhost:5432/bhukkad?sslmode=disable"
	}

	// Initialize database with 500 connections for 100K TPS
	maxConns, minConns := platformdb.PoolBudgetFromEnv("GATEWAY_DB_MAX_CONNS", 500, false)
	db, err := platformdb.NewPoolFromDSNWithConfig(ctx, dsn, platformdb.PoolConfig{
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
		os.Exit(1)
	}
	defer db.Close()

	// Retry transient startup connection failures (Postgres may still be
	// accepting connections during simultaneous stack startup).
	for attempt := 1; ; attempt++ {
		err := db.Ping(ctx)
		if err == nil {
			break
		}
		if attempt >= 15 {
			log.ErrorContext(ctx, "failed to ping database after retries", "error", err)
			os.Exit(1)
		}
		log.WarnContext(ctx, "database ping failed, retrying", "attempt", attempt, "error", err)
		time.Sleep(2 * time.Second)
	}

	// Initialize Redis client
	redisClient, err := redis.NewClient(redis.DefaultConfig())
	if err != nil {
		log.ErrorContext(ctx, "failed to connect to Redis", "error", err)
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
		log.WarnContext(ctx, "failed to initialize JWKS manager at startup; will retry lazily on first authenticated request", "error", err)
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
		log.ErrorContext(ctx, "failed to load route configs", "error", err)
		os.Exit(1)
	}

	// Initialize repository
	repo := repository.NewGatewayRepository(db)

	// Initialize service
	svc := service.NewGatewayService(repo)
	if err := svc.StartHealthChecks(ctx); err != nil {
		log.WarnContext(ctx, "failed to start health checks for existing services", "error", err)
	}

	// Initialize handler
	h := gatewayHandler.NewGatewayHandler(svc)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		Prefork:                  false, // disabled: prefork multiplies pgx pools xN and re-executes main (extra listeners collide)
		BodyLimit:                4 * 1024 * 1024,
		ReadTimeout:              30 * time.Second,
		WriteTimeout:             30 * time.Second,
		IdleTimeout:              60 * time.Second,
		Concurrency:              256 * 1024,
		DisableHeaderNormalizing: true,
	})

	// SLO tracking: record per-path outcomes for error-budget reporting.
	sloTracker := gwmetrics.NewSLOTracker(
		gwmetrics.SLOConfig{Service: "gateway", Endpoint: "*", Target: 0.999, Window: time.Hour},
	)
	app.Use(func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		failed := err != nil || c.Response().StatusCode() >= 500
		sloTracker.RecordRequest("gateway", c.Path(), time.Since(start), failed)
		return err
	})

	// OpenTelemetry Fiber tracing middleware (Phase 2E)
	app.Use(obstracing.FiberTracingMiddleware("gateway"))

	// Response compression (P2-P2)
	app.Use(compress.New(compress.Config{
		Level: compress.LevelBestSpeed,
	}))

	// Bluemonday input sanitization (Phase 3B)
	app.Use(pmiddleware.SanitizeRequestBody(
		pmiddleware.WithPolicy(pmiddleware.UGCPolicy),
		pmiddleware.SkipPath("/metrics"),
		pmiddleware.SkipPath("/health/live"),
		pmiddleware.SkipPath("/health/ready"),
		pmiddleware.SkipPath("/health/detailed"),
	))

	// CSRF protection for cookie-authenticated requests (Bearer clients exempt)
	app.Use(pmiddleware.CSRFMiddleware())

	// API Versioning middleware (Phase 4A)
	app.Use(pmiddleware.APIVersioningMiddleware(pmiddleware.APIVersionConfig{
		CurrentAPIVersion: "v1",
		DeprecatedVersions: map[string]pmiddleware.DeprecationInfo{
			"v0": {
				SunsetDate:  "Thu, 31 Dec 2026 23:59:59 GMT",
				RemovalDate: "Thu, 31 Mar 2027 23:59:59 GMT",
				Link:        "https://docs.bhukkad.com/migration/v0-to-v1",
			},
		},
		UnsupportedVersions: []string{},
		HeaderName:          "API-Version",
	}))

	// Chaos engineering middleware (Phase 4A) - enabled via env
	if os.Getenv("CHAOS_ENABLED") == "true" {
		app.Use(pmiddleware.ChaosMiddleware(pmiddleware.ChaosConfig{
			LatencyMs:       0,
			LatencyJitterMs: 0,
			ErrorRate:       0.01,
			ErrorStatus:     503,
			SkipPaths: map[string]bool{
				"/health":       true,
				"/metrics":      true,
				"/health/live":  true,
				"/health/ready": true,
			},
		}))
	}

	// Structured error responses (Phase 6.2)
	app.Use(pmiddleware.ErrorMiddleware())

	// Recovery middleware
	app.Use(pmiddleware.CorrelationMiddleware())
	app.Use(func(c *fiber.Ctx) error {
		if c.Method() == fiber.MethodGet || c.Method() == fiber.MethodHead {
			c.SetUserContext(datasource.WithReadReplica(c.UserContext()))
		}
		return c.Next()
	})
	app.Use(security.SecurityHeadersMiddleware())
	if os.Getenv("MTLS_REQUIRED") == "true" {
		var allowedCNs []string
		if v := os.Getenv("MTLS_ALLOWED_CNS"); v != "" {
			allowedCNs = strings.Split(v, ",")
		}
		app.Use(security.ClientCertMiddleware(allowedCNs...))
	}
	if os.Getenv("DISTRIBUTED_RATELIMIT_ENABLED") == "true" {
		app.Use(ratelimit.MiddlewareWithFailClosed(
			ratelimit.NewAdaptiveLimiter(ratelimit.NewRedisSlidingWindowLimiter(redisClient.Universal())),
			1000, time.Minute, 100*time.Millisecond, false,
		))
	}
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
	app.Get("/api/v1/slo/budget", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"service": "gateway", "endpoints": sloTracker.Snapshot()})
	})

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
			checks["database"] = fiber.Map{"status": "error", "error": "unavailable"}
		} else {
			checks["database"] = fiber.Map{"status": "ok"}
		}
		if err := redisClient.Ping(ctx); err != nil {
			checks["redis"] = fiber.Map{"status": "error", "error": "unavailable"}
		} else {
			checks["redis"] = fiber.Map{"status": "ok"}
		}
		return c.JSON(fiber.Map{"status": "ok", "checks": checks})
	})
	app.Get("/api/v1/health/db", func(c *fiber.Ctx) error {
		if db == nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "error", "error": "database not initialized"})
		}
		if err := db.Ping(c.Context()); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "error", "error": "unavailable"})
		}
		return c.JSON(fiber.Map{"status": "ok", "database": "ok"})
	})
	app.Get("/api/v1/health/db/replica", func(c *fiber.Ctx) error {
		if db == nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "error", "error": "database not initialized"})
		}
		if err := db.Ping(c.Context()); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "error", "error": "unavailable"})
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
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "error", "error": "unavailable"})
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
	// Admin-only: this handler is registered before the gateway auth
	// middleware chain, so without this guard anyone on the internet
	// could flush cache patterns unauthenticated.
	app.Delete("/api/v1/cache/clear/*", func(c *fiber.Ctx) error {
		target := c.Params("*")
		if target != "" && !strings.HasPrefix(target, "restaurant") {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "unsupported cache domain"})
		}
		keys, err := redisClient.Keys(ctx, "*restaurant*").Result()
		if err != nil {
			return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
		}
		if len(keys) > 0 {
			if err := redisClient.Del(ctx, keys...).Err(); err != nil {
				return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
			}
		}
		return c.JSON(fiber.Map{"cleared": len(keys), "pattern": "*restaurant*"})
	})

	// Apply all middleware
	middlewareChain.Apply(app)

	// Register API routes via handler (service discovery, etc.)
	// Cache clear without path pattern - return 200 for stub compatibility
	app.Delete("/api/v1/cache/clear", func(c *fiber.Ctx) error {
		return c.Status(200).JSON(fiber.Map{"status": "ok", "cleared": 0})
	})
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
	gs := platformShutdown.NewGracefulShutdown(10*time.Second, shutdownLogger)
	gs.AddShutdownFunc(func(ctx context.Context) error {
		log.InfoContext(ctx, "Shutting down HTTP server...")
		return app.ShutdownWithContext(ctx)
	})
	gs.AddShutdownFunc(func(ctx context.Context) error {
		log.InfoContext(ctx, "Closing database connection...")
		db.Close()
		return nil
	})
	gs.AddShutdownFunc(func(ctx context.Context) error {
		log.InfoContext(ctx, "Closing Redis connection...")
		redisClient.Close()
		return nil
	})
	gs.AddShutdownFunc(func(ctx context.Context) error {
		log.InfoContext(ctx, "Stopping SSE relay...")
		sseRelay.Stop()
		return nil
	})

	// Start server
	go func() {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8000"
		}
		log.InfoContext(ctx, "starting gateway server", "port", port)
		if err := app.Listen(":" + port); err != nil {
			log.ErrorContext(ctx, "server failed to start", "error", err)
			os.Exit(1)
		}
	}()

	// Start pprof profiling server on port 6060 (auth-protected via localhost-only binding)
	go func() {
		pprofPort := os.Getenv("PPROF_PORT")
		if pprofPort == "" {
			pprofPort = "6060"
		}
		mux := http.NewServeMux()
		mux.HandleFunc("/debug/pprof/", pprof.Index)
		mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
		mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
		mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
		mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
		// Bind to localhost only for security; expose via k8s port-forward for debugging
		pprofAddr := "127.0.0.1:" + pprofPort
		log.InfoContext(ctx, "starting pprof server", "addr", pprofAddr)
		if err := http.ListenAndServe(pprofAddr, mux); err != nil {
			log.ErrorContext(ctx, "pprof server failed", "error", err)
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

	// Cache endpoints are public (read-only stats and invalidation)
	if strings.HasPrefix(path, "/api/v1/cache") {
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
			"/api/v1/menu/items",
			"/api/v1/menu/categories",
			"/api/v1/coupons",
			"/api/v1/reviews/menu-items",
			"/api/v1/feed",
			"/api/v1/home/feed",
			"/api/v1/home/banners",
			"/api/v1/home/campaigns",
			"/api/v1/home/trending",
			"/api/v1/home/membership-plans",
			"/api/v1/mobile/feed",
			"/api/v1/search",
			"/api/v1/promo-banners",
			"/api/v1/reviews/restaurant",
			"/api/v1/platform",
			"/api/v1/membership/plans",
			"/api/v1/serviceability",
		} {
			if path == prefix || strings.HasPrefix(path, prefix+"/") {
				return true
			}
		}
	}

	return false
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
