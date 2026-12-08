package main

import (
	"context"
	"log/slog"
	"os"
	"strings"
	"time"

	gatewayHandler "github.com/bhukkad/gateway/internal/handler"
	"github.com/bhukkad/gateway/internal/middleware"
	"github.com/bhukkad/gateway/internal/redis"
	"github.com/bhukkad/gateway/internal/repository"
	"github.com/bhukkad/gateway/internal/routes"
	"github.com/bhukkad/gateway/internal/service"
	"github.com/bhukkad/gateway/internal/sse"
	platformFeatureFlag "github.com/bhukkad/platform/featureflag"
	platformShutdown "github.com/bhukkad/platform/shutdown"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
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
	db, err := pgxpool.New(ctx, dsn)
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
		Prefork:                    true,
		BodyLimit:                  4 * 1024 * 1024,
		ReadTimeout:                30 * time.Second,
		WriteTimeout:               30 * time.Second,
		DisableHeaderNormalizing:   true,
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

	// Apply all middleware
	middlewareChain.Apply(app)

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

	// Metrics endpoint
	app.Get("/metrics", func(c *fiber.Ctx) error {
		return c.SendString("metrics endpoint - use prometheus client")
	})

	// Route info endpoint
	app.Get("/api/v1/gateway/routes/info", func(c *fiber.Ctx) error {
		return c.JSON(routeTable.GetRouteInfo())
	})

	// Register API routes via handler (service discovery, etc.)
	h.RegisterRoutes(app)

	// Main proxy handler - catch all for route table
	app.Use(func(c *fiber.Ctx) error {
		// Skip already handled routes
		if c.Path() == "/health" || c.Path() == "/health/live" ||
			c.Path() == "/health/ready" || c.Path() == "/metrics" ||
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