package main

import (
	"context"
	"fmt"
	platformmetrics "github.com/bhukkad/platform/metrics"
	pmiddleware "github.com/bhukkad/platform/middleware"
	platformRuntime "github.com/bhukkad/platform/runtime"
	"github.com/bhukkad/platform/security"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/bhukkad/notification/internal/channel"
	"github.com/bhukkad/notification/internal/domain"
	"github.com/bhukkad/notification/internal/handler/http"
	"github.com/bhukkad/notification/internal/repository"
	"github.com/bhukkad/notification/internal/service"
	"github.com/bhukkad/platform/auth"
	"github.com/bhukkad/platform/config"
	platformdb "github.com/bhukkad/platform/database"
	"github.com/bhukkad/platform/logger"
	"github.com/bhukkad/platform/observability"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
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
		ServiceName: "notification-service",
	})
	defer log.Shutdown()

	// Load platform configuration
	cfg, err := config.Load()
	if err != nil {
		log.ErrorContext(ctx, "failed to load config", "error", err)
		os.Exit(1)
	}

	// Initialize OpenTelemetry tracer
	tracerProvider, err := tracing.InitTracer(tracing.TracerConfig{
		ServiceName:          getServiceName(cfg, "notification-service"),
		ServiceVersion:       getServiceVersion(cfg),
		Environment:          getEnvironment(cfg),
		OTLPEndpoint:         cfg.Tracing.OTLPEndpoint,
		SampleRate:           cfg.Tracing.SampleRate,
		EnableStdoutExporter: cfg.Tracing.EnableStdoutExporter,
	})
	if err != nil {
		log.ErrorContext(ctx, "failed to initialize tracer", "error", err)
		os.Exit(1)
	}
	defer tracerProvider.Shutdown(ctx)

	// Initialize database
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.Database,
		cfg.Database.SSLMode,
	)
	maxConns, minConns := platformdb.PoolBudgetFromEnv("NOTIFICATION_DB_MAX_CONNS", 500, false)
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

	// Run migrations
	if err := runMigrations(db); err != nil {
		log.ErrorContext(ctx, "failed to run migrations", "error", err)
		os.Exit(1)
	}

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
		log.Warn("failed to initialize JWKS manager at startup; will retry lazily on first authenticated request", "error", err)
	}

	// Initialize repositories
	notificationRepo := repository.NewNotificationRepository(db)
	templateRepo := repository.NewTemplateRepository(db)

	// Initialize notification service
	notificationSvc := service.NewNotificationService(notificationRepo, templateRepo, db)

	// Register notification channels (configured via environment variables).
	// Channels are wrapped in ResilientChannel (circuit breaker + retry).
	registeredChannels := 0
	// Email channel
	if emailAPIKey := os.Getenv("SENDGRID_API_KEY"); emailAPIKey != "" {
		emailChannel := channel.NewResilientEmailChannel(
			emailAPIKey,
			os.Getenv("EMAIL_FROM"),
			os.Getenv("EMAIL_FROM_NAME"),
		)
		notificationSvc.RegisterChannel(emailChannel)
		registeredChannels++
	}

	// Push channel
	if fcmKey := os.Getenv("FCM_SERVER_KEY"); fcmKey != "" {
		pushChannel := channel.NewResilientPushChannel(
			fcmKey,
			os.Getenv("APNS_KEY_ID"),
			os.Getenv("APNS_TEAM_ID"),
			os.Getenv("APNS_PRIVATE_KEY"),
			os.Getenv("APNS_TOPIC"),
		)
		notificationSvc.RegisterChannel(pushChannel)
		registeredChannels++
	}

	// SMS channel
	if twilioSID := os.Getenv("TWILIO_ACCOUNT_SID"); twilioSID != "" {
		smsChannel := channel.NewResilientSMSChannel(
			twilioSID,
			os.Getenv("TWILIO_AUTH_TOKEN"),
			os.Getenv("SMS_FROM_NUMBER"),
		)
		notificationSvc.RegisterChannel(smsChannel)
		registeredChannels++
	}

	// Webhook channel
	if webhookURL := os.Getenv("WEBHOOK_URL"); webhookURL != "" {
		webhookChannel := channel.NewResilientWebhookChannel(
			webhookURL,
			os.Getenv("WEBHOOK_SECRET"),
			3,
			5*time.Second,
		)
		notificationSvc.RegisterChannel(webhookChannel)
		registeredChannels++
	}

	// Fallback: if no provider is configured for a channel, register a log
	// channel so sends are persisted/logged instead of failing with
	// "channel not registered" (500). Configure real providers in prod.
	if registeredChannels == 0 {
		log.Warn("no notification providers configured; registering log fallback channels")
		for _, ct := range []domain.ChannelType{domain.ChannelEmail, domain.ChannelSMS, domain.ChannelPush, domain.ChannelWebhook} {
			notificationSvc.RegisterChannel(channel.NewLogChannel(ct))
			registeredChannels++
		}
	}

	// Initialize HTTP handler
	notificationHandler := http.NewNotificationHandler(notificationSvc)

	app := fiber.New(fiber.Config{
		BodyLimit:    4 * 1024 * 1024,
		ReadTimeout:  25 * time.Second,
		WriteTimeout: 25 * time.Second,
		IdleTimeout:  60 * time.Second,
		Concurrency:  256 * 1024,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			log.ErrorContext(ctx, "request error", "error", err, "path", c.Path())
			return pmiddleware.RespondError(c, code, err)
		},
	})

	// Observability
	_, obsShutdown, err := observability.SetupObservability("notification-service", os.Getenv("OTLP_ENDPOINT"))
	if err != nil {
		log.ErrorContext(ctx, "failed to setup observability", "error", err)
		os.Exit(1)
	}
	defer obsShutdown()

	app.Get("/metrics", observability.FiberMetricsHandler())
	app.Use(pmiddleware.CorrelationMiddleware())

	// OpenTelemetry tracing middleware
	app.Use(security.SecurityHeadersMiddleware())
	app.Use(tracing.FiberTracingMiddleware("notification-service"))
	app.Use(tracing.FiberTracePropagationMiddleware())

	app.Use(pmiddleware.ErrorMiddleware())
	notificationSLO := platformmetrics.NewSLOTracker(platformmetrics.SLOConfig{Service: "notification-service", Endpoint: "*", Target: 0.999, Window: time.Hour})
	app.Use(platformmetrics.MetricsMiddleware("notification-service", 10000))
	app.Use(platformmetrics.SLOMiddleware(notificationSLO, "notification-service"))
	app.Use(recover.New())
	app.Use(limiter.New(limiter.Config{Max: 1000, Expiration: time.Minute}))
	app.Use(pmiddleware.SanitizeRequestBody(
		pmiddleware.WithPolicy(pmiddleware.UGCPolicy),
		pmiddleware.SkipPath("/metrics"),
		pmiddleware.SkipPath("/health/live"),
		pmiddleware.SkipPath("/health/ready"),
	))
	app.Use(pmiddleware.CSRFMiddleware())
	app.Use(compress.New(compress.Config{Level: 6}))

	// Health endpoints must be registered BEFORE auth middleware (probes are unauthenticated)
	app.Get("/health/live", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
	app.Get("/health/ready", func(c *fiber.Ctx) error {
		pingCtx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
		defer cancel()
		if err := db.Ping(pingCtx); err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"status": "not ready", "reason": "database unavailable"})
		}
		return c.JSON(fiber.Map{"status": "ready"})
	})
	app.Get("/health/ping", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// Apply auth middleware to all routes
	app.Use(auth.AuthMiddleware())

	// Register notification routes
	notificationHandler.RegisterRoutes(app)


	port := getEnv("PORT", "8105")

	go func() {
		log.Info("starting notification server", "port", port)
		if err := app.Listen(":" + port); err != nil {
			// Ignore server closed error on graceful shutdown
			if err.Error() != "http: Server closed" && !strings.Contains(err.Error(), "Server closed") {
				log.ErrorContext(ctx, "server failed to start", "error", err)
				os.Exit(1)
			}
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down server gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		log.ErrorContext(ctx, "server shutdown failed", "error", err)
		os.Exit(1)
	}

	log.Info("server stopped")
}

func runMigrations(db *pgxpool.Pool) error {
	// Migration logic would go here
	return nil
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func getServiceName(cfg *config.Config, fallback string) string {
	if cfg.Tracing.ServiceName != "" {
		return cfg.Tracing.ServiceName
	}
	return fallback
}

func getServiceVersion(cfg *config.Config) string {
	if cfg.Tracing.ServiceVersion != "" {
		return cfg.Tracing.ServiceVersion
	}
	return "1.0.0"
}

func getEnvironment(cfg *config.Config) string {
	if cfg.Tracing.Environment != "" {
		return cfg.Tracing.Environment
	}
	return "development"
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
