package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	_ "github.com/lib/pq"

	"com.bhukkad/admin/internal/config"
	"com.bhukkad/admin/internal/handler"
	"com.bhukkad/admin/internal/middleware"
	"com.bhukkad/admin/internal/repository"
	"com.bhukkad/admin/internal/service"
	"com.bhukkad/platform-lib/outbox"
t"com.bhukkad/platform-lib/resilience"
"com.bhukkad/platform-lib/migrate"
)

func main() {
	cfg, err := config.Load(os.Getenv("ADMIN_CONFIG_FILE"))
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db, err := sql.Open("postgres", cfg.DATABASE_URL)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	if err := db.PingContext(context.Background()); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}

	// Auto-migrate: ensure required tables exist
	_ = migrate.Run(context.Background(), db, `
		CREATE TABLE IF NOT EXISTS outbox_events (
			id bigserial PRIMARY KEY,
			aggregate_id bigint NOT NULL,
			aggregate_type character varying(50) NOT NULL,
			event_type character varying(80) NOT NULL,
			payload text NOT NULL,
			status character varying(20) NOT NULL DEFAULT 'pending',
			created_at timestamp(6) without time zone NOT NULL DEFAULT NOW(),
			processed_at timestamp(6) without time zone
		);
	`)

	// Initialize repositories
	analyticsRepo := repository.NewAnalyticsRepository(db)
	auditRepo := repository.NewAuditRepository(db)
	fraudRepo := repository.NewFraudRepository(db)
	experimentRepo := repository.NewExperimentRepository(db)
	supportTicketRepo := repository.NewSupportTicketRepository(db)

	// Initialize outbox client for event publishing
	outboxClient := outbox.NewClient(outbox.NewSQLRepository(db))
	go outbox.NewRelay(outboxClient, outbox.PublisherFunc(func(ctx context.Context, e *outbox.Event) error {
		log.Printf("admin outbox publish: type=%s aggregate=%s", e.EventType, e.AggregateID)
		return nil
	}), 5*time.Second, 100, 5).Run(context.Background())

	// Initialize services
	analyticsService := service.NewAnalyticsService(analyticsRepo)
	auditService := service.NewAuditService(auditRepo, outboxClient)
	fraudService := service.NewFraudService(fraudRepo)
	experimentService := service.NewExperimentService(experimentRepo)
	supportService := service.NewSupportService(supportTicketRepo)
	adminQueryService := service.NewAdminQueryService(repository.NewAdminQueryRepository(db))

	analyticsExportService := service.NewAnalyticsExportService()
	churnService := service.NewChurnService()
	dlqService := service.NewDlqReprocessService()
	disputeService := service.NewDisputeService()
	consentService := service.NewConsentService()
	meteringService := service.NewTenantMeteringService()
	fraudAnalyticsService := service.NewFraudAnalyticsService()
	experimentAssignmentService := service.NewExperimentAssignmentService()

	// Initialize handlers
	analyticsHandler := handler.NewAnalyticsHandler(analyticsService)
	auditHandler := handler.NewAuditHandler(auditService)
	fraudHandler := handler.NewFraudHandler(fraudService)
	experimentHandler := handler.NewExperimentHandler(experimentService)
	supportHandler := handler.NewSupportHandler(supportService)
	adminController := handler.NewAdminController(adminQueryService)
	adminOpsHandler := handler.NewAdminOpsHandler(consentService, meteringService, fraudAnalyticsService, experimentAssignmentService)
	featureFlagHandler := handler.NewFeatureFlagHandler(service.NewFeatureFlagService())
	analyticsExportHandler := handler.NewAnalyticsExportHandler(analyticsExportService)
	churnAdminHandler := handler.NewChurnAdminHandler(churnService)
	dlqManagementHandler := handler.NewDlqManagementHandler(dlqService)
	disputeHandler := handler.NewDisputeHandler(disputeService)
	adminGrowthHandler := handler.NewAdminGrowthHandler(consentService, meteringService)
	healthHandler := handler.NewHealthHandler()

	// Setup router
	// JWT authorization middleware (disabled when no key configured).
	authzValidator, authzEnabled := middleware.NewJWTValidatorFromEnv()
	authzFilter := middleware.NewAuthorizationFilter(authzValidator, authzEnabled, "admin-default", "http")
	router := handler.NewRouter(analyticsHandler, auditHandler, fraudHandler, experimentHandler, supportHandler, healthHandler, adminController, adminOpsHandler, featureFlagHandler, analyticsExportHandler, churnAdminHandler, dlqManagementHandler, disputeHandler, adminGrowthHandler, authzFilter.Middleware())
	app := router.App()
t// Resilience middleware
	authzMiddleware := resilience.NewResilienceMiddleware()
	app.Use(authzMiddleware.Middleware())

	// Prometheus metrics endpoint
	app.Get("/metrics", func(c *fiber.Ctx) error {
		c.Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		return c.SendString("# HELP service_up Service is up\n# TYPE service_up gauge\nservice_up{service=\"admin\"} 1\n")
	})

	// Start server
	port := cfg.Port

	go func() {
		log.Printf("Admin service starting on port %s", port)
		if err := app.Listen(":" + port); err != nil {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down admin service...")
	if err := app.Shutdown(); err != nil {
		log.Fatalf("server shutdown failed: %v", err)
	}
	log.Println("Admin service stopped")
}
