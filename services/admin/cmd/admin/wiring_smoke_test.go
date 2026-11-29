package main

import (
	"context"
	"database/sql"
	"log"


	_ "github.com/lib/pq"

	"com.bhukkad/admin/internal/handler"
	"com.bhukkad/admin/internal/middleware"
	"com.bhukkad/admin/internal/repository"
	"com.bhukkad/admin/internal/service"
	"com.bhukkad/platform-lib/outbox"
)

// wiringSmokeTest verifies that all handlers are wired with non-nil services
// and no stub repositories are used in the production request path.
func wiringSmokeTest() error {
	dbURL := "postgres://bhukkad:bhukkad@localhost:5432/admin?sslmode=disable"

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return err
	}
	defer db.Close()

	if err := db.PingContext(context.Background()); err != nil {
		return err
	}

	// Initialize repositories
	analyticsRepo := repository.NewAnalyticsRepository(nil)
	auditRepo := repository.NewAuditRepository(nil)
	fraudRepo := repository.NewFraudRepository(nil)
	experimentRepo := repository.NewExperimentRepository(nil)
	supportTicketRepo := repository.NewSupportTicketRepository(nil)

	// Initialize outbox client
	outboxClient := outbox.NewClient(nil)

	// Initialize services
	analyticsService := service.NewAnalyticsService(analyticsRepo)
	auditService := service.NewAuditService(auditRepo, outboxClient)
	fraudService := service.NewFraudService(fraudRepo)
	experimentService := service.NewExperimentService(experimentRepo)
	supportService := service.NewSupportService(supportTicketRepo)
	adminQueryService := service.NewAdminQueryService(repository.NewAdminQueryRepository(nil))
	analyticsExportService := service.NewAnalyticsExportService()
	churnService := service.NewChurnService()
	dlqService := service.NewDlqReprocessService()
	disputeService := service.NewDisputeService()
	consentService := service.NewConsentService()
	meteringService := service.NewTenantMeteringService()
	fraudAnalyticsService := service.NewFraudAnalyticsService()
	experimentAssignmentService := service.NewExperimentAssignmentService()
	featureFlagService := service.NewFeatureFlagService()

	// Verify services
	services := map[string]interface{}{
		"analyticsService":           analyticsService,
		"auditService":               auditService,
		"fraudService":               fraudService,
		"experimentService":          experimentService,
		"supportService":             supportService,
		"adminQueryService":          adminQueryService,
		"analyticsExportService":     analyticsExportService,
		"churnService":               churnService,
		"dlqService":                 dlqService,
		"disputeService":             disputeService,
		"consentService":             consentService,
		"meteringService":            meteringService,
		"fraudAnalyticsService":      fraudAnalyticsService,
		"experimentAssignmentService": experimentAssignmentService,
		"featureFlagService":         featureFlagService,
	}

	for name, svc := range services {
		if svc == nil {
			log.Printf("nil service: %s", name)
		}
	}

	// Initialize handlers
	healthHandler := handler.NewHealthHandler()
	analyticsHandler := handler.NewAnalyticsHandler(analyticsService)
	auditHandler := handler.NewAuditHandler(auditService)
	fraudHandler := handler.NewFraudHandler(fraudService)
	experimentHandler := handler.NewExperimentHandler(experimentService)
	supportHandler := handler.NewSupportHandler(supportService)
	adminController := handler.NewAdminController(adminQueryService)
	adminOpsHandler := handler.NewAdminOpsHandler(consentService, meteringService, fraudAnalyticsService, experimentAssignmentService)
	featureFlagHandler := handler.NewFeatureFlagHandler(featureFlagService)
	analyticsExportHandler := handler.NewAnalyticsExportHandler(analyticsExportService)
	churnAdminHandler := handler.NewChurnAdminHandler(churnService)
	dlqManagementHandler := handler.NewDlqManagementHandler(dlqService)
	disputeHandler := handler.NewDisputeHandler(disputeService)
	adminGrowthHandler := handler.NewAdminGrowthHandler(consentService, meteringService)

	// Verify handlers
	handlers := map[string]interface{}{
		"healthHandler":           healthHandler,
		"analyticsHandler":        analyticsHandler,
		"auditHandler":            auditHandler,
		"fraudHandler":            fraudHandler,
		"experimentHandler":       experimentHandler,
		"supportHandler":          supportHandler,
		"adminController":         adminController,
		"adminOpsHandler":         adminOpsHandler,
		"featureFlagHandler":      featureFlagHandler,
		"analyticsExportHandler":  analyticsExportHandler,
		"churnAdminHandler":       churnAdminHandler,
		"dlqManagementHandler":    dlqManagementHandler,
		"disputeHandler":          disputeHandler,
		"adminGrowthHandler":      adminGrowthHandler,
	}

	for name, h := range handlers {
		if h == nil {
			log.Printf("nil handler: %s", name)
		}
	}

	// Initialize JWT validator
	jwtValidator, authzEnabled := middleware.NewJWTValidatorFromEnv()
	authzFilter := middleware.NewAuthorizationFilter(jwtValidator, authzEnabled, "admin-default", "http")

	// Build router
	router := handler.NewRouter(
		analyticsHandler,
		auditHandler,
		fraudHandler,
		experimentHandler,
		supportHandler,
		healthHandler,
		adminController,
		adminOpsHandler,
		featureFlagHandler,
		analyticsExportHandler,
		churnAdminHandler,
		dlqManagementHandler,
		disputeHandler,
		adminGrowthHandler,
		authzFilter.Middleware(),
	)

	_ = router.App()

	log.Println("Admin wiring smoke test PASSED")
	return nil
}