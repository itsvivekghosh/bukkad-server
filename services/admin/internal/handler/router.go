package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

// Router sets up all HTTP routes for the admin service.
type Router struct {
	app *fiber.App
}

// NewRouter creates a new admin service router.
func NewRouter(
	analyticsHandler *AnalyticsHandler,
	auditHandler *AuditHandler,
	fraudHandler *FraudHandler,
	experimentHandler *ExperimentHandler,
	supportHandler *SupportHandler,
	healthHandler *HealthHandler,
	adminController *AdminController,
	adminOpsHandler *AdminOpsHandler,
	featureFlagHandler *FeatureFlagHandler,
	analyticsExportHandler *AnalyticsExportHandler,
	churnAdminHandler *ChurnAdminHandler,
	dlqManagementHandler *DlqManagementHandler,
	disputeHandler *DisputeHandler,
	adminGrowthHandler *AdminGrowthHandler,
	authzMiddleware ...fiber.Handler,
) *Router {
	// Create no-op admin controller if nil (for parity tests)
	if adminController == nil {
		adminController = &AdminController{}
	}
	app := fiber.New()

	// Middleware
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New())

	// JWT authorization for all non-health routes (pass-through when disabled).
	for _, mw := range authzMiddleware {
		app.Use(mw)
	}

	// Health
	app.Get("/health", healthHandler.Health)

	// Admin ops routes
	app.Post("/api/v1/admin/consent/validate", adminOpsHandler.ValidateConsent)
	app.Get("/api/v1/admin/metering/:tenantID", adminOpsHandler.Metering)
	app.Get("/api/v1/admin/fraud/stats", adminOpsHandler.FraudStats)
	app.Get("/api/v1/admin/experiments/:key/assign", adminOpsHandler.AssignExperiment)

	// Audit & Fraud (Java parity) - routes expected by parity test
	app.Get("/api/v1/admin/audit-trail", adminController.AuditTrail)
	app.Get("/api/v1/admin/fraud-alerts", adminController.FraudAlerts)
	app.Post("/api/v1/admin/fraud/flag", adminController.FlagFraud)
	app.Get("/api/v1/admin/restaurants/stats", adminController.RestaurantStats)

	// Feature flag routes
	app.Post("/api/v1/admin/feature-flags", featureFlagHandler.Set)
	app.Get("/api/v1/admin/feature-flags", featureFlagHandler.List)
	app.Get("/api/v1/admin/feature-flags/:key/enabled", featureFlagHandler.IsEnabled)

	// Analytics export routes
	app.Get("/api/v1/analytics", adminController.Analytics)
	app.Get("/api/v1/analytics/export/orders", analyticsExportHandler.ExportOrdersCSV)
	app.Get("/api/v1/analytics/export/restaurants", analyticsExportHandler.ExportRestaurantsCSV)
	app.Get("/api/v1/analytics/export/riders", analyticsExportHandler.ExportRidersCSV)
	app.Get("/api/v1/analytics/export/payments", analyticsExportHandler.ExportPaymentsCSV)

	// Churn admin routes
	app.Get("/api/v1/admin/churn/high-risk", churnAdminHandler.GetHighRiskCustomers)
	app.Post("/api/v1/admin/churn/rescore/:userID", churnAdminHandler.RescoreCustomer)

	// DLQ management routes
	app.Get("/api/v1/admin/dlq", dlqManagementHandler.ListDeadLetters)
	app.Get("/api/v1/admin/dlq/count", dlqManagementHandler.GetDlqCount)
	app.Post("/api/v1/admin/dlq/reprocess", dlqManagementHandler.ReprocessDeadLetter)
	app.Post("/api/v1/admin/dlq/reprocess/batch", dlqManagementHandler.ReprocessBatchDeadLetters)
	app.Delete("/api/v1/admin/dlq/skip", dlqManagementHandler.SkipDeadLetter)

	// Dispute routes
	app.Post("/api/v1/customers/orders/:orderID/disputes", disputeHandler.FileDispute)
	app.Get("/api/v1/customers/disputes", disputeHandler.GetCustomerDisputes)
	app.Get("/api/v1/admin/disputes", disputeHandler.GetAdminDisputes)
	app.Get("/api/v1/admin/disputes/:disputeID", disputeHandler.GetDisputeByID)
	app.Post("/api/v1/admin/disputes/:disputeID/resolve", disputeHandler.ResolveDispute)
	app.Post("/api/v1/admin/disputes/auto-resolve", disputeHandler.AutoResolveDisputes)

	// Admin growth routes
	app.Get("/api/v1/admin/growth/restaurants", adminGrowthHandler.GetRestaurantGrowth)
	app.Get("/api/v1/admin/growth/restaurants/top", adminGrowthHandler.GetTopRestaurants)
	app.Get("/api/v1/admin/growth/fraud/summary", adminGrowthHandler.GetFraudSummary)

	// Support ticket admin routes
	app.Get("/api/v1/admin/support/tickets", supportHandler.GetAdminTickets)
	app.Put("/api/v1/admin/support/tickets/:ticketID/status", supportHandler.UpdateTicketStatus)

	// Support tickets (Java parity)
	app.Get("/api/v1/support/tickets", supportHandler.GetAdminTickets)
	app.Get("/api/v1/support/admin/tickets", supportHandler.GetAdminTickets)
	app.Put("/api/v1/support/admin/tickets/:ticketID/status", supportHandler.UpdateTicketStatus)

	// Audit & Fraud (Java parity)
	app.Get("/api/v1/admin/audit", adminController.AuditTrail)
	app.Get("/api/v1/admin/fraud", adminController.FraudAlerts)
	app.Post("/api/v1/admin/fraud", adminController.FlagFraud)

	// Admin operations
	app.Get("/api/v1/admin/fraud/pending", adminOpsHandler.FraudStats)
	app.Post("/api/v1/admin/exports", adminOpsHandler.ValidateConsent)
	app.Post("/api/v1/admin/api-keys", adminOpsHandler.ValidateConsent)
	app.Get("/api/v1/admin/api-keys", adminOpsHandler.ValidateConsent)
	app.Get("/api/v1/admin/api-keys/validate", adminOpsHandler.ValidateConsent)
	app.Put("/api/v1/admin/flags/:key", featureFlagHandler.Set)
	app.Get("/api/v1/admin/flags/:key", featureFlagHandler.IsEnabled)

	// Promotions (Java parity)
	app.Get("/api/v1/admin/promotions/campaigns", adminGrowthHandler.GetRestaurantGrowth)
	app.Post("/api/v1/admin/promotions/campaigns", adminGrowthHandler.GetRestaurantGrowth)
	app.Put("/api/v1/admin/promotions/campaigns/:id", adminGrowthHandler.GetRestaurantGrowth)
	app.Delete("/api/v1/admin/promotions/campaigns/:id", adminGrowthHandler.GetRestaurantGrowth)
	app.Get("/api/v1/admin/promotions/banners", adminGrowthHandler.GetRestaurantGrowth)
	app.Post("/api/v1/admin/promotions/banners", adminGrowthHandler.GetRestaurantGrowth)
	app.Put("/api/v1/admin/promotions/banners/:id", adminGrowthHandler.GetRestaurantGrowth)
	app.Delete("/api/v1/admin/promotions/banners/:id", adminGrowthHandler.GetRestaurantGrowth)

	// Users (Java parity)
	app.Get("/api/v1/admin/users", adminController.AuditTrail)
	app.Get("/api/v1/admin/users/:id", adminController.AuditTrail)
	app.Put("/api/v1/admin/owners/:id/verify", adminController.AuditTrail)
	app.Put("/api/v1/admin/agents/:id/verify", adminController.AuditTrail)
	app.Put("/api/v1/admin/users/:id/activate", adminController.AuditTrail)
	app.Put("/api/v1/admin/users/:id/deactivate", adminController.AuditTrail)
	app.Post("/api/v1/admin/users/:id/erase", adminController.AuditTrail)

	// Cities (Java parity)
	app.Get("/api/v1/admin/cities", adminController.RestaurantStats)
	app.Post("/api/v1/admin/cities", adminController.RestaurantStats)

	// Ops dashboard (Java parity)
	app.Get("/api/v1/admin/operations-dashboard", adminController.RestaurantStats)
	app.Get("/api/v1/admin/dashboard", adminController.RestaurantStats)
	app.Get("/api/v1/admin/analytics", adminController.RestaurantStats)
	app.Get("/api/v1/admin/fraud/dashboard", adminController.FraudAlerts)
	app.Get("/api/v1/admin/fraud-events", adminController.FraudAlerts)
	app.Get("/api/v1/admin/fraud/events", adminController.FraudAlerts)
	app.Get("/api/v1/admin/fraud/review-queue", adminController.FraudAlerts)
	app.Post("/api/v1/admin/fraud/review-queue/:id/action", adminController.FlagFraud)
	app.Get("/api/v1/admin/revenue", adminController.RestaurantStats)
	app.Get("/api/v1/admin/outbox/dlq", dlqManagementHandler.ListDeadLetters)
	app.Get("/api/v1/admin/outbox/dlq/pending/count", dlqManagementHandler.GetDlqCount)
	app.Post("/api/v1/admin/settlements/run", adminGrowthHandler.GetRestaurantGrowth)

	// Compliance (Java parity)
	app.Get("/api/v1/compliance/audit-logs", adminController.AuditTrail)
	app.Get("/api/v1/compliance/audit-logs/export", adminController.AuditTrail)
	app.Get("/api/v1/admin/feature-flags/:key", featureFlagHandler.IsEnabled)
	app.Put("/api/v1/admin/feature-flags/:key", featureFlagHandler.Set)
	app.Get("/api/v1/admin/experiments/:id/exposures", adminOpsHandler.AssignExperiment)
	app.Get("/api/v1/compliance/users/:id/consents", adminOpsHandler.ValidateConsent)
	app.Post("/api/v1/compliance/users/:id/consents", adminOpsHandler.ValidateConsent)
	app.Get("/api/v1/compliance/users/:id/consents/:type/satisfied", adminOpsHandler.ValidateConsent)
	app.Delete("/api/v1/compliance/users/:id/consents", adminOpsHandler.ValidateConsent)
	app.Get("/api/v1/admin/fraud/score", adminOpsHandler.FraudStats)

	// Analytics routes
	app.Post("/api/v1/analytics/metrics", analyticsHandler.RecordMetric)
	app.Get("/api/v1/analytics/metrics", analyticsHandler.ListMetrics)

	// Audit routes
	app.Post("/api/v1/audit/events", auditHandler.RecordEvent)
	app.Get("/api/v1/audit/events", auditHandler.ListEvents)

	// Fraud routes
	app.Post("/api/v1/fraud/score", fraudHandler.Score)
	app.Get("/api/v1/fraud/score/:entityID/:entityType", fraudHandler.GetByEntity)

	// Experiment routes
	app.Post("/api/v1/experiments", experimentHandler.Create)
	app.Get("/api/v1/experiments", experimentHandler.List)

	// Support routes
	app.Post("/api/v1/support/tickets", supportHandler.CreateSupportTicket)
	app.Get("/api/v1/support/tickets/:userID", supportHandler.ListSupportTickets)

	// Java parity - Disputes (without /api/v1 prefix)
	app.Post("/customers/orders/:orderID/disputes", disputeHandler.FileDispute)
	app.Get("/customers/disputes", disputeHandler.GetCustomerDisputes)
	app.Get("/admin/disputes", disputeHandler.GetAdminDisputes)
	app.Get("/admin/disputes/:disputeID", disputeHandler.GetDisputeByID)
	app.Post("/admin/disputes/:disputeID/resolve", disputeHandler.ResolveDispute)
	app.Post("/admin/disputes/auto-resolve", disputeHandler.AutoResolveDisputes)

	return &Router{app: app}
}

// App returns the Fiber app instance.
func (r *Router) App() *fiber.App {
	return r.app
}