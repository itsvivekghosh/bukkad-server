package handler

import (
	"net/http"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	"github.com/bhukkad/platform/auth"
	"github.com/bhukkad/platform/observability/tracing"
	"go.opentelemetry.io/otel/trace"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type AdminMissingHandler struct {
	service  *service.AdminService
	authSvc  *auth.AuthService
	metrics  interface{}
	tracer   trace.Tracer
}

func NewAdminMissingHandler(svc *service.AdminService, authSvc *auth.AuthService, metrics interface{}, tracer trace.Tracer) *AdminMissingHandler {
	return &AdminMissingHandler{
		service: svc,
		authSvc: authSvc,
		metrics: metrics,
		tracer:  tracer,
	}
}

func (h *AdminMissingHandler) RegisterRoutes(router fiber.Router) {
	protected := router.Group("")

	// Admin core
	admin := protected.Group("/admin")
	admin.Get("/audit", h.GetAuditLogs)
	admin.Get("/fraud", h.GetFraudEvents)
	admin.Post("/fraud", h.CreateFraudAlert)
	admin.Get("/restaurants/stats", h.GetRestaurantStats)
	admin.Get("/restaurants", h.ListRestaurants)
	admin.Get("/restaurants/top", h.GetTopRestaurants)
	admin.Get("/fraud/summary", h.GetFraudSummary)
	admin.Get("/fraud/pending", h.GetPendingFraud)
	admin.Post("/exports", h.CreateExport)
	admin.Post("/api-keys", h.CreateAPIKey)
	admin.Get("/api-keys", h.ListAPIKeys)
	admin.Get("/api-keys/validate", h.ValidateAPIKey)
	admin.Put("/flags/:name", h.UpdateFeatureFlag)
	admin.Get("/flags/:name", h.GetFeatureFlag)

	// Growth
	growth := protected.Group("/admin/growth")
	growth.Get("/fraud/summary", h.GetGrowthFraudSummary)
	growth.Get("/restaurants", h.GetGrowthRestaurants)
	growth.Get("/restaurants/top", h.GetTopGrowthRestaurants)

	// Operations
	operations := protected.Group("/admin")
	operations.Get("/dashboard", h.GetDashboard)
	operations.Get("/fraud-events", h.ListFraudEvents)
	operations.Get("/fraud/dashboard", h.GetFraudDashboard)
	operations.Get("/fraud/events", h.ListFraudEvents)
	operations.Get("/fraud/review-queue", h.GetFraudReviewQueue)
	operations.Post("/fraud/review-queue/:eventId/action", h.ReviewFraudEvent)
	operations.Get("/operations-dashboard", h.GetOperationsDashboard)
	operations.Get("/outbox/dlq", h.GetOutboxDLQ)
	operations.Get("/outbox/dlq/pending/count", h.GetPendingDLQCount)
	operations.Get("/revenue", h.GetRevenueData)
	operations.Post("/settlements/run", h.RunSettlements)

	// User ops
	userOps := protected.Group("/admin")
	userOps.Put("/agents/:userId/verify", h.VerifyAgent)
	userOps.Put("/owners/:userId/verify", h.VerifyOwner)
	userOps.Get("/users", h.ListAdminUsers)
	userOps.Get("/users/:userId", h.GetAdminUser)
	userOps.Put("/users/:userId/activate", h.ActivateUser)
	userOps.Put("/users/:userId/deactivate", h.DeactivateUser)
	userOps.Post("/users/:userId/erase", h.EraseUser)

	// Churn
	churn := protected.Group("/admin/churn")
	churn.Get("/high-risk", h.GetHighRiskChurn)
	churn.Post("/rescore/:userId", h.RescoreChurn)

	// DLQ
	dlq := protected.Group("/admin/dlq")
	dlq.Get("/count", h.GetPendingDLQCount)
	dlq.Post("/reprocess", h.ReprocessDLQ)
	dlq.Post("/reprocess/batch", h.BatchReprocessDLQ)
	dlq.Delete("/skip", h.SkipDLQ)

	// Experiments
	experiments := protected.Group("/admin/experiments")
	experiments.Get("/:experimentKey/exposures", h.GetExperimentExposures)

	// Fraud scoring
	fraud := protected.Group("/admin/fraud")
	fraud.Get("/score", h.GetFraudScore)

	// Analytics export
	analyticsExport := protected.Group("/analytics/export")
	analyticsExport.Get("/payments", h.ExportPayments)
	analyticsExport.Get("/restaurants", h.ExportRestaurants)
	analyticsExport.Get("/riders", h.ExportRiders)
	analyticsExport.Get("/orders", h.ExportOrders)

	// Compliance
	compliance := protected.Group("/compliance")
	compliance.Get("/audit-logs", h.GetComplianceAuditLogs)
	compliance.Get("/audit-logs/export", h.ExportAuditLogs)
	compliance.Get("/users/:userId/consents", h.GetUserConsents)
	compliance.Post("/users/:userId/consents", h.CreateUserConsent)
	compliance.Delete("/users/:userId/consents", h.DeleteUserConsent)
	compliance.Get("/users/:userId/consents/:purpose/satisfied", h.CheckConsentSatisfied)

	// Support
	support := protected.Group("/support/admin")
	support.Get("/tickets", h.GetSupportTickets)
	support.Put("/tickets/:ticketId/status", h.UpdateSupportTicket)
}

// ==================== Admin Core ====================

func (h *AdminMissingHandler) GetAuditLogs(c *fiber.Ctx) error {
	var filter model.AdminSearchFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetAuditLogs")
	defer span.End()

	logs, total, err := h.service.GetAuditLogs(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  logs,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *AdminMissingHandler) GetFraudEvents(c *fiber.Ctx) error {
	var filter model.AdminFraudEventFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetFraudEvents")
	defer span.End()

	events, total, err := h.service.ListFraudEvents(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  events,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *AdminMissingHandler) CreateFraudAlert(c *fiber.Ctx) error {
	var req model.FraudAlertRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "CreateFraudAlert")
	defer span.End()

	alert, err := h.service.CreateFraudAlert(ctx, &req)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(alert)
}

func (h *AdminMissingHandler) GetRestaurantStats(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "GetRestaurantStats")
	defer span.End()

	stats, err := h.service.GetRestaurantStats(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(stats)
}

func (h *AdminMissingHandler) ListRestaurants(c *fiber.Ctx) error {
	var filter model.AdminSearchFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "ListRestaurants")
	defer span.End()

	restaurants, total, err := h.service.GetGrowthRestaurants(ctx, model.AdminGrowthFilter{
		Page:     filter.Page,
		PageSize: filter.PageSize,
	})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  restaurants,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *AdminMissingHandler) GetTopRestaurants(c *fiber.Ctx) error {
	limit := queryInt(c, "limit", 10)

	ctx, span := tracing.StartSpan(c.Context(), "GetTopRestaurants")
	defer span.End()

	restaurants, err := h.service.GetTopGrowthRestaurants(ctx, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"data": restaurants})
}

func (h *AdminMissingHandler) GetFraudSummary(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "GetFraudSummary")
	defer span.End()

	summary, err := h.service.GetFraudSummary(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(summary)
}

func (h *AdminMissingHandler) GetPendingFraud(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "GetPendingFraud")
	defer span.End()

	events, err := h.service.GetPendingFraud(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"data": events})
}

func (h *AdminMissingHandler) CreateExport(c *fiber.Ctx) error {
	var req model.ExportRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "CreateExport")
	defer span.End()

	job, err := h.service.CreateExport(ctx, &req)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(job)
}

func (h *AdminMissingHandler) CreateAPIKey(c *fiber.Ctx) error {
	var req model.APIKeyRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "CreateAPIKey")
	defer span.End()

	key, err := h.service.CreateAPIKey(ctx, &req)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(key)
}

func (h *AdminMissingHandler) ListAPIKeys(c *fiber.Ctx) error {
	var filter model.APIKeyFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "ListAPIKeys")
	defer span.End()

	keys, total, err := h.service.ListAPIKeys(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  keys,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *AdminMissingHandler) ValidateAPIKey(c *fiber.Ctx) error {
	key := c.Query("key")
	if key == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "key parameter required"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "ValidateAPIKey")
	defer span.End()

	valid, err := h.service.ValidateAPIKey(ctx, key)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"valid": valid})
}

func (h *AdminMissingHandler) UpdateFeatureFlag(c *fiber.Ctx) error {
	name := c.Params("name")
	var req model.FeatureFlag
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	req.Name = name

	ctx, span := tracing.StartSpan(c.Context(), "UpdateFeatureFlag")
	defer span.End()

	if err := h.service.UpdateFeatureFlag(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(req)
}

func (h *AdminMissingHandler) GetFeatureFlag(c *fiber.Ctx) error {
	name := c.Params("name")

	ctx, span := tracing.StartSpan(c.Context(), "GetFeatureFlag")
	defer span.End()

	flag, err := h.service.GetFeatureFlag(ctx, name)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if flag == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Feature flag not found"})
	}

	return c.Status(http.StatusOK).JSON(flag)
}

// ==================== Growth ====================

func (h *AdminMissingHandler) GetGrowthFraudSummary(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "GetGrowthFraudSummary")
	defer span.End()

	summary, err := h.service.GetGrowthFraudSummary(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(summary)
}

func (h *AdminMissingHandler) GetGrowthRestaurants(c *fiber.Ctx) error {
	var filter model.AdminGrowthFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetGrowthRestaurants")
	defer span.End()

	restaurants, total, err := h.service.GetGrowthRestaurants(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  restaurants,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *AdminMissingHandler) GetTopGrowthRestaurants(c *fiber.Ctx) error {
	limit := queryInt(c, "limit", 10)

	ctx, span := tracing.StartSpan(c.Context(), "GetTopGrowthRestaurants")
	defer span.End()

	restaurants, err := h.service.GetTopGrowthRestaurants(ctx, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"data": restaurants})
}

// ==================== Operations ====================

func (h *AdminMissingHandler) GetDashboard(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "GetDashboard")
	defer span.End()

	dashboard, err := h.service.GetDashboard(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(dashboard)
}

func (h *AdminMissingHandler) ListFraudEvents(c *fiber.Ctx) error {
	var filter model.AdminFraudEventFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "ListFraudEvents")
	defer span.End()

	events, total, err := h.service.ListFraudEvents(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  events,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *AdminMissingHandler) GetFraudDashboard(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "GetFraudDashboard")
	defer span.End()

	dashboard, err := h.service.GetFraudDashboard(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(dashboard)
}

func (h *AdminMissingHandler) GetFraudReviewQueue(c *fiber.Ctx) error {
	var filter model.AdminFraudReviewQueueFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetFraudReviewQueue")
	defer span.End()

	queue, total, err := h.service.GetFraudReviewQueue(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  queue,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *AdminMissingHandler) ReviewFraudEvent(c *fiber.Ctx) error {
	eventIdStr := c.Params("eventId")
	eventID, err := uuid.Parse(eventIdStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid event ID"})
	}

	var req model.FraudReviewActionRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "ReviewFraudEvent")
	defer span.End()

	err = h.service.ReviewFraudEvent(ctx, adminIDFromContext(c), eventID, req.Action, req.Reason)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Fraud event reviewed"})
}

func (h *AdminMissingHandler) GetOperationsDashboard(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "GetOperationsDashboard")
	defer span.End()

	dashboard, err := h.service.GetOperationsDashboard(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(dashboard)
}

func (h *AdminMissingHandler) GetOutboxDLQ(c *fiber.Ctx) error {
	var filter model.DLQFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetOutboxDLQ")
	defer span.End()

	entries, total, err := h.service.GetOutboxDLQ(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  entries,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *AdminMissingHandler) GetPendingDLQCount(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "GetPendingDLQCount")
	defer span.End()

	count, err := h.service.GetPendingDLQCount(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"count": count})
}

func (h *AdminMissingHandler) GetRevenueData(c *fiber.Ctx) error {
	var filter model.RevenueFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetRevenueData")
	defer span.End()

	data, err := h.service.GetRevenueData(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(data)
}

func (h *AdminMissingHandler) RunSettlements(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "RunSettlements")
	defer span.End()

	err := h.service.RunSettlements(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Settlements completed"})
}

// ==================== User Ops ====================

func (h *AdminMissingHandler) VerifyAgent(c *fiber.Ctx) error {
	userIdStr := c.Params("userId")
	userID, err := uuid.Parse(userIdStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "VerifyAgent")
	defer span.End()

	err = h.service.VerifyAgent(ctx, userID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Agent verified"})
}

func (h *AdminMissingHandler) VerifyOwner(c *fiber.Ctx) error {
	userIdStr := c.Params("userId")
	userID, err := uuid.Parse(userIdStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "VerifyOwner")
	defer span.End()

	err = h.service.VerifyOwner(ctx, userID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Owner verified"})
}

func (h *AdminMissingHandler) ListAdminUsers(c *fiber.Ctx) error {
	var filter model.AdminUserFilter
	if v := c.Query("role"); v != "" {
		filter.Role = &v
	}
	if v := c.Query("is_active"); v != "" {
		active := v == "true"
		filter.IsActive = &active
	}
	filter.Query = c.Query("q")
	filter.Page = queryInt(c, "page", 1)
	filter.PageSize = queryInt(c, "page_size", 20)

	ctx, span := tracing.StartSpan(c.Context(), "ListAdminUsers")
	defer span.End()

	users, total, err := h.service.ListAdminUsers(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  users,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *AdminMissingHandler) GetAdminUser(c *fiber.Ctx) error {
	userIdStr := c.Params("userId")
	id, err := uuid.Parse(userIdStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetAdminUser")
	defer span.End()

	user, err := h.service.GetAdminUserByID(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if user == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "User not found"})
	}

	return c.Status(http.StatusOK).JSON(user)
}

func (h *AdminMissingHandler) ActivateUser(c *fiber.Ctx) error {
	userIdStr := c.Params("userId")
	userID, err := uuid.Parse(userIdStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "ActivateUser")
	defer span.End()

	err = h.service.ActivateUser(ctx, userID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "User activated"})
}

func (h *AdminMissingHandler) DeactivateUser(c *fiber.Ctx) error {
	userIdStr := c.Params("userId")
	userID, err := uuid.Parse(userIdStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "DeactivateUser")
	defer span.End()

	err = h.service.DeactivateUser(ctx, userID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "User deactivated"})
}

func (h *AdminMissingHandler) EraseUser(c *fiber.Ctx) error {
	userIdStr := c.Params("userId")
	userID, err := uuid.Parse(userIdStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "EraseUser")
	defer span.End()

	err = h.service.EraseUser(ctx, userID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "User erased"})
}

// ==================== Churn ====================

func (h *AdminMissingHandler) GetHighRiskChurn(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "GetHighRiskChurn")
	defer span.End()

	users, err := h.service.GetHighRiskChurn(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"data": users})
}

func (h *AdminMissingHandler) RescoreChurn(c *fiber.Ctx) error {
	userIdStr := c.Params("userId")
	userID, err := uuid.Parse(userIdStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "RescoreChurn")
	defer span.End()

	err = h.service.RescoreChurn(ctx, userID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Churn rescored"})
}

// ==================== DLQ ====================

func (h *AdminMissingHandler) ReprocessDLQ(c *fiber.Ctx) error {
	var req model.DLQReprocessRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "ReprocessDLQ")
	defer span.End()

	var err error
	err = h.service.ReprocessDLQ(ctx, &req)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "DLQ entry reprocessed"})
}

func (h *AdminMissingHandler) BatchReprocessDLQ(c *fiber.Ctx) error {
	var req model.DLQBatchReprocessRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "BatchReprocessDLQ")
	defer span.End()

	if err := h.service.BatchReprocessDLQ(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "DLQ batch reprocessed"})
}

func (h *AdminMissingHandler) SkipDLQ(c *fiber.Ctx) error {
	var req model.DLQSkipRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "SkipDLQ")
	defer span.End()

	if err := h.service.SkipDLQ(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "DLQ entry skipped"})
}

// ==================== Experiments ====================

func (h *AdminMissingHandler) GetExperimentExposures(c *fiber.Ctx) error {
	experimentKey := c.Params("experimentKey")

	ctx, span := tracing.StartSpan(c.Context(), "GetExperimentExposures")
	defer span.End()

	exposures, err := h.service.GetExperimentExposures(ctx, experimentKey)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(exposures)
}

// ==================== Fraud Scoring ====================

func (h *AdminMissingHandler) GetFraudScore(c *fiber.Ctx) error {
	userIdStr := c.Query("user_id")
	if userIdStr == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "user_id query parameter required"})
	}

	userID, err := uuid.Parse(userIdStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetFraudScore")
	defer span.End()

	score, err := h.service.GetFraudScore(ctx, userID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"score": score})
}

// ==================== Analytics Export ====================

func (h *AdminMissingHandler) ExportPayments(c *fiber.Ctx) error {
	var filter model.PaymentExportFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "ExportPayments")
	defer span.End()

	data, err := h.service.ExportPayments(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", "attachment; filename=payments_export.csv")
	return c.Send(data)
}

func (h *AdminMissingHandler) ExportRestaurants(c *fiber.Ctx) error {
	var filter model.RestaurantExportFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "ExportRestaurants")
	defer span.End()

	data, err := h.service.ExportRestaurants(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", "attachment; filename=restaurants_export.csv")
	return c.Send(data)
}

func (h *AdminMissingHandler) ExportRiders(c *fiber.Ctx) error {
	var filter model.RiderExportFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "ExportRiders")
	defer span.End()

	data, err := h.service.ExportRiders(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", "attachment; filename=riders_export.csv")
	return c.Send(data)
}

func (h *AdminMissingHandler) ExportOrders(c *fiber.Ctx) error {
	var filter model.ExportRequest
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "ExportOrders")
	defer span.End()

	data, err := h.service.ExportPayments(ctx, model.PaymentExportFilter{})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", "attachment; filename=orders_export.csv")
	return c.Send(data)
}

// ==================== Compliance ====================

func (h *AdminMissingHandler) GetComplianceAuditLogs(c *fiber.Ctx) error {
	var filter model.ComplianceAuditFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetComplianceAuditLogs")
	defer span.End()

	logs, total, err := h.service.GetComplianceAuditLogs(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  logs,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *AdminMissingHandler) ExportAuditLogs(c *fiber.Ctx) error {
	var filter model.ComplianceAuditFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "ExportAuditLogs")
	defer span.End()

	data, err := h.service.ExportAuditLogs(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", "attachment; filename=audit_logs_export.csv")
	return c.Send(data)
}

func (h *AdminMissingHandler) GetUserConsents(c *fiber.Ctx) error {
	userIdStr := c.Params("userId")
	userID, err := uuid.Parse(userIdStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetUserConsents")
	defer span.End()

	consents, err := h.service.GetUserConsents(ctx, userID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"data": consents})
}

func (h *AdminMissingHandler) CreateUserConsent(c *fiber.Ctx) error {
	userIdStr := c.Params("userId")
	userID, err := uuid.Parse(userIdStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	var req model.UserConsentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "CreateUserConsent")
	defer span.End()

	consent, err := h.service.CreateUserConsent(ctx, userID, &req)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(consent)
}

func (h *AdminMissingHandler) DeleteUserConsent(c *fiber.Ctx) error {
	userIdStr := c.Params("userId")
	userID, err := uuid.Parse(userIdStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	purpose := c.Params("purpose")
	if purpose == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Purpose parameter required"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "DeleteUserConsent")
	defer span.End()

	err = h.service.DeleteUserConsent(ctx, userID, purpose)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Consent deleted"})
}

func (h *AdminMissingHandler) CheckConsentSatisfied(c *fiber.Ctx) error {
	userIdStr := c.Params("userId")
	userID, err := uuid.Parse(userIdStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	purpose := c.Params("purpose")

	ctx, span := tracing.StartSpan(c.Context(), "CheckConsentSatisfied")
	defer span.End()

	satisfied, err := h.service.CheckConsentSatisfied(ctx, userID, purpose)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"satisfied": satisfied})
}

// ==================== Support ====================

func (h *AdminMissingHandler) GetSupportTickets(c *fiber.Ctx) error {
	var filter model.SupportTicketFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetSupportTickets")
	defer span.End()

	tickets, total, err := h.service.GetSupportTickets(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  tickets,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *AdminMissingHandler) UpdateSupportTicket(c *fiber.Ctx) error {
	ticketIdStr := c.Params("ticketId")
	ticketID, err := uuid.Parse(ticketIdStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ticket ID"})
	}

	var req model.SupportTicketStatusUpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "UpdateSupportTicket")
	defer span.End()

	err = h.service.UpdateSupportTicket(ctx, ticketID, &req)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Ticket updated"})
}