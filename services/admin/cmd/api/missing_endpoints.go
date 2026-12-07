package main

import (
	"github.com/gofiber/fiber/v2"
)

func registerAdminMissingEndpoints(app *fiber.App) {
	// Admin core
	app.Get("/api/v1/admin/audit", stub)
	app.Get("/api/v1/admin/fraud", stub)
	app.Post("/api/v1/admin/fraud", stub)
	app.Get("/api/v1/admin/restaurants/stats", stub)
	app.Get("/api/v1/admin/restaurants", stub)
	app.Get("/api/v1/admin/restaurants/top", stub)
	app.Get("/api/v1/admin/fraud/summary", stub)
	app.Get("/api/v1/admin/fraud/pending", stub)
	app.Post("/api/v1/admin/exports", stub)
	app.Post("/api/v1/admin/api-keys", stub)
	app.Get("/api/v1/admin/api-keys", stub)
	app.Get("/api/v1/admin/api-keys/validate", stub)
	app.Put("/api/v1/admin/flags/:name", stub)
	app.Get("/api/v1/admin/flags/:name", stub)

	// Growth
	app.Get("/api/v1/admin/growth/fraud/summary", stub)
	app.Get("/api/v1/admin/growth/restaurants", stub)
	app.Get("/api/v1/admin/growth/restaurants/top", stub)

	// Operations
	app.Get("/api/v1/admin/dashboard", stub)
	app.Get("/api/v1/admin/fraud-events", stub)
	app.Get("/api/v1/admin/fraud/dashboard", stub)
	app.Get("/api/v1/admin/fraud/events", stub)
	app.Get("/api/v1/admin/fraud/review-queue", stub)
	app.Post("/api/v1/admin/fraud/review-queue/:eventId/action", stub)
	app.Get("/api/v1/admin/operations-dashboard", stub)
	app.Get("/api/v1/admin/outbox/dlq", stub)
	app.Get("/api/v1/admin/outbox/dlq/pending/count", stub)
	app.Get("/api/v1/admin/revenue", stub)
	app.Post("/api/v1/admin/settlements/run", stub)

	// User ops
	app.Put("/api/v1/admin/agents/:userId/verify", stub)
	app.Put("/api/v1/admin/owners/:userId/verify", stub)
	app.Get("/api/v1/admin/users", stub)
	app.Get("/api/v1/admin/users/:userId", stub)
	app.Put("/api/v1/admin/users/:userId/activate", stub)
	app.Put("/api/v1/admin/users/:userId/deactivate", stub)
	app.Post("/api/v1/admin/users/:userId/erase", stub)

	// Churn
	app.Get("/api/v1/admin/churn/high-risk", stub)
	app.Post("/api/v1/admin/churn/rescore/:userId", stub)

	// DLQ
	app.Get("/api/v1/admin/dlq/count", stub)
	app.Post("/api/v1/admin/dlq/reprocess", stub)
	app.Post("/api/v1/admin/dlq/reprocess/batch", stub)
	app.Delete("/api/v1/admin/dlq/skip", stub)

	// Experiments
	app.Get("/api/v1/admin/experiments/:experimentKey/exposures", stub)

	// Fraud scoring
	app.Get("/api/v1/admin/fraud/score", stub)

	// Analytics export
	app.Get("/api/v1/analytics/export/payments", stub)
	app.Get("/api/v1/analytics/export/restaurants", stub)
	app.Get("/api/v1/analytics/export/riders", stub)
	app.Get("/api/v1/analytics/export/orders", stub)

	// Compliance
	app.Get("/api/v1/compliance/audit-logs", stub)
	app.Get("/api/v1/compliance/audit-logs/export", stub)
	app.Get("/api/v1/compliance/users/:userId/consents", stub)
	app.Post("/api/v1/compliance/users/:userId/consents", stub)
	app.Delete("/api/v1/compliance/users/:userId/consents", stub)
	app.Get("/api/v1/compliance/users/:userId/consents/:purpose/satisfied", stub)

	// Support
	app.Get("/api/v1/support/admin/tickets", stub)
	app.Put("/api/v1/support/admin/tickets/:ticketId/status", stub)
}

func stub(c *fiber.Ctx) error {
	return c.Status(fiber.StatusNotImplemented).JSON(fiber.Map{"error": "not implemented"})
}