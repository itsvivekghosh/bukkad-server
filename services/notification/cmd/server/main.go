package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/bhukkad/notification/internal/channel"
	"github.com/bhukkad/notification/internal/handler/http"
	"github.com/bhukkad/notification/internal/repository"
	"github.com/bhukkad/notification/internal/service"
	"github.com/bhukkad/platform/auth"
	"github.com/bhukkad/platform/config"
	"github.com/bhukkad/platform/observability"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()

	// Load platform configuration
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	// Initialize OpenTelemetry tracer
	tracerProvider, err := tracing.InitTracer(tracing.TracerConfig{
		ServiceName:         getServiceName(cfg, "notification-service"),
		ServiceVersion:      getServiceVersion(cfg),
		Environment:         getEnvironment(cfg),
		OTLPEndpoint:        cfg.Tracing.OTLPEndpoint,
		SampleRate:          cfg.Tracing.SampleRate,
		EnableStdoutExporter: cfg.Tracing.EnableStdoutExporter,
	})
	if err != nil {
		slog.Error("failed to initialize tracer", "error", err)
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
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Run migrations
	if err := runMigrations(db); err != nil {
		slog.Error("failed to run migrations", "error", err)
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
		slog.Error("failed to initialize JWKS manager", "error", err)
		os.Exit(1)
	}

	// Initialize repositories
	notificationRepo := repository.NewNotificationRepository(db)
	templateRepo := repository.NewTemplateRepository(db)

	// Initialize notification service
	notificationSvc := service.NewNotificationService(notificationRepo, templateRepo, db)

	// Register notification channels (configured via environment variables).
	// Channels are wrapped in ResilientChannel (circuit breaker + retry).
	// Email channel
	if emailAPIKey := os.Getenv("SENDGRID_API_KEY"); emailAPIKey != "" {
		emailChannel := channel.NewResilientEmailChannel(
			emailAPIKey,
			os.Getenv("EMAIL_FROM"),
			os.Getenv("EMAIL_FROM_NAME"),
		)
		notificationSvc.RegisterChannel(emailChannel)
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
	}

	// SMS channel
	if twilioSID := os.Getenv("TWILIO_ACCOUNT_SID"); twilioSID != "" {
		smsChannel := channel.NewResilientSMSChannel(
			twilioSID,
			os.Getenv("TWILIO_AUTH_TOKEN"),
			os.Getenv("SMS_FROM_NUMBER"),
		)
		notificationSvc.RegisterChannel(smsChannel)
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
	}

	// Initialize HTTP handler
	notificationHandler := http.NewNotificationHandler(notificationSvc)

	app := fiber.New(fiber.Config{
		BodyLimit: 4 * 1024 * 1024,
		ReadTimeout:  25 * time.Second,
		WriteTimeout: 25 * time.Second,
		IdleTimeout:  60 * time.Second,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			slog.Error("request error", "error", err, "path", c.Path())
			return c.Status(code).JSON(fiber.Map{"error": err.Error()})
		},
	})

	// Observability
	_, obsShutdown, err := observability.SetupObservability("notification-service", os.Getenv("OTLP_ENDPOINT"))
	if err != nil {
		slog.Error("failed to setup observability", "error", err)
		os.Exit(1)
	}
	defer obsShutdown()

	app.Get("/metrics", observability.FiberMetricsHandler())

	// OpenTelemetry tracing middleware
	app.Use(tracing.FiberTracingMiddleware("notification-service"))
	app.Use(tracing.FiberTracePropagationMiddleware())

	app.Use(recover.New())
	app.Use(compress.New(compress.Config{Level: 6}))

	// Apply auth middleware to all routes
	app.Use(auth.AuthMiddleware())

	app.Get("/health/live", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
	app.Get("/health/ready", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ready"})
	})

	// Register notification routes
	notificationHandler.RegisterRoutes(app)

	port := getEnv("SERVER_PORT", "8105")

	go func() {
		slog.Info("starting notification server", "port", port)
		if err := app.Listen(":" + port); err != nil {
			// Ignore server closed error on graceful shutdown
			if err.Error() != "http: Server closed" && !strings.Contains(err.Error(), "Server closed") {
				slog.Error("server failed to start", "error", err)
				os.Exit(1)
			}
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down server gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		slog.Error("server shutdown failed", "error", err)
		os.Exit(1)
	}

	slog.Info("server stopped")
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
