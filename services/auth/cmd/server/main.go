package main

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bhukkad/auth/internal/config"
	"github.com/bhukkad/auth/internal/domain/repository"
	"github.com/bhukkad/auth/internal/domain/service"
	"github.com/bhukkad/auth/internal/handler/grpc"
	"github.com/bhukkad/auth/internal/handler/http"
	"github.com/bhukkad/auth/internal/infrastructure/cache"
	"github.com/bhukkad/auth/internal/infrastructure/database"
	"github.com/bhukkad/auth/internal/infrastructure/messaging"
	"github.com/bhukkad/platform/auth/session"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"github.com/bhukkad/platform/observability"
	obstracing "github.com/bhukkad/platform/observability/tracing"
	platformRuntime "github.com/bhukkad/platform/runtime"
	"github.com/bhukkad/platform/security"
	"go.uber.org/zap"
	grpcgo "google.golang.org/grpc"

	authv1 "github.com/bhukkad/api/gen/go/auth/v1"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	// Initialize GC tuning for 100K TPS
	platformRuntime.InitGC()

	// Initialize logger
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logger.Fatal("Failed to load config", zap.Error(err))
	}

	// Initialize database
	db, err := database.NewPostgresDB(cfg.Database)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}

	// Run migrations
	if err := database.RunMigrations(db); err != nil {
		logger.Fatal("Failed to run migrations", zap.Error(err))
	}

	// Initialize Redis
	redisClient, err := cache.NewRedisClient(cfg.Redis)
	if err != nil {
		logger.Fatal("Failed to connect to Redis", zap.Error(err))
	}
	defer redisClient.Close()

	// Initialize Kafka
	kafkaProducer, err := messaging.NewKafkaProducer(cfg.Kafka)
	if err != nil {
		logger.Fatal("Failed to create Kafka producer", zap.Error(err))
	}
	defer kafkaProducer.Close()

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	mfaRepo := repository.NewMFARepository(db)

	// Initialize session manager
	sessionManager := session.NewSessionManager(db, 15*time.Minute, 7*24*time.Hour)

	// Initialize services
	tokenService := service.NewTokenService(&service.Config{
		AccessTokenTTL:  cfg.JWT.AccessTokenTTL,
		RefreshTokenTTL: cfg.JWT.RefreshTokenTTL,
		SigningKey:      cfg.JWT.SigningKey,
		Issuer:          cfg.JWT.Issuer,
		Audience:        cfg.JWT.Audience,
	})

	authService := service.NewAuthService(
		userRepo,
		sessionRepo,
		mfaRepo,
		tokenService,
		sessionManager,
		nil, // emailSvc
		&service.Config{},
	)

	// Initialize gRPC server
	grpcServer := grpcgo.NewServer()
	authv1.RegisterAuthServiceServer(grpcServer, grpc.NewAuthServer(authService))

	// Start gRPC server
	go func() {
		grpcPort := os.Getenv("AUTH_GRPC_PORT")
		if grpcPort == "" {
			grpcPort = "9090"
		}
		listener, err := net.Listen("tcp", ":"+grpcPort)
		if err != nil {
			logger.Fatal("Failed to listen", zap.Error(err))
		}
		if err := grpcServer.Serve(listener); err != nil {
			logger.Fatal("Failed to start gRPC server", zap.Error(err))
		}
	}()

	// Initialize HTTP server (Fiber)
	// NOTE: Prefork must stay disabled here — Fiber prefork re-executes main()
	// in child processes, and every child would try to bind the gRPC port
	// above, fatalling with "address already in use".
	httpApp := fiber.New(fiber.Config{
		Prefork:      false,
		BodyLimit:    4 * 1024 * 1024,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	})

	httpApp.Use(pmiddleware.CorrelationMiddleware())
	httpApp.Use(security.SecurityHeadersMiddleware())
	httpApp.Use(obstracing.FiberTracingMiddleware("auth-service"))
	// Sanitize only profile/name fields — never passwords or tokens.
	httpApp.Use(pmiddleware.SanitizeRequestBody(
		pmiddleware.WithPolicy(pmiddleware.UGCPolicy),
		pmiddleware.SanitizeKeys("first_name", "last_name", "tenant_name", "full_name"),
		pmiddleware.SkipPath("/metrics"),
		pmiddleware.SkipPath("/health/live"),
		pmiddleware.SkipPath("/health/ready"),
	))
	httpApp.Use(recover.New())
	httpApp.Use(limiter.New(limiter.Config{
		Max:        1000,
		Expiration: 1 * time.Minute,
	}))
	httpApp.Use(cors.New())

	// Observability
	_, obsShutdown, err := observability.SetupObservability("auth-service", os.Getenv("OTLP_ENDPOINT"))
	if err != nil {
		logger.Fatal("Failed to setup observability", zap.Error(err))
	}
	defer obsShutdown()

	httpApp.Get("/metrics", observability.FiberMetricsHandler())
	httpApp.Get("/health/live", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
	httpApp.Get("/health/ready", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ready"})
	})

	// Initialize HTTP handler
	authHandler := http.NewAuthHandler(authService, nil)
	authHandler.RegisterRoutes(httpApp)

	// Start HTTP server
	go func() {
		logger.Info("starting auth HTTP server", zap.String("port", "8080"))
		if err := httpApp.Listen(":8080"); err != nil {
			logger.Fatal("Failed to start HTTP server", zap.Error(err))
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// Graceful shutdown with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Shut down HTTP server (drains in-flight requests)
	if err := httpApp.ShutdownWithContext(shutdownCtx); err != nil {
		logger.Error("HTTP server shutdown error", zap.Error(err))
	}

	// Stop gRPC server
	grpcServer.GracefulStop()

	// Close database connection
	sqlDB, err := db.DB()
	if err != nil {
		logger.Error("Failed to get sql.DB", zap.Error(err))
	} else {
		if err := sqlDB.Close(); err != nil {
			logger.Error("Failed to close database", zap.Error(err))
		}
	}

	logger.Info("Server exited")
}
