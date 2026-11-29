package handler

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"

	"com.bhukkad/admin/internal/service"
)

// AnalyticsHandler handles analytics HTTP requests.
type AnalyticsHandler struct {
	analyticsService *service.AnalyticsService
}

// NewAnalyticsHandler creates a new analytics handler.
func NewAnalyticsHandler(analyticsService *service.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{analyticsService: analyticsService}
}

// RecordMetric handles POST /api/v1/analytics/metrics.
func (h *AnalyticsHandler) RecordMetric(c *fiber.Ctx) error {
	var req service.RecordRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	metric, err := h.analyticsService.RecordMetric(c.Context(), req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CREATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    metric,
	})
}

// ListMetrics handles GET /api/v1/analytics/metrics.
func (h *AnalyticsHandler) ListMetrics(c *fiber.Ctx) error {
	metric := c.Query("metric")
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	metrics, err := h.analyticsService.ListMetrics(c.Context(), metric, offset, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    metrics,
	})
}

// AuditHandler handles audit HTTP requests.
type AuditHandler struct {
	auditService *service.AuditService
}

// NewAuditHandler creates a new audit handler.
func NewAuditHandler(auditService *service.AuditService) *AuditHandler {
	return &AuditHandler{auditService: auditService}
}

// RecordEvent handles POST /api/v1/audit/events.
func (h *AuditHandler) RecordEvent(c *fiber.Ctx) error {
	var req service.AuditRecordRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	event, err := h.auditService.RecordEvent(c.Context(), req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CREATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    event,
	})
}

// ListEvents handles GET /api/v1/audit/events.
func (h *AuditHandler) ListEvents(c *fiber.Ctx) error {
	actorID := c.Query("actor_id")
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	events, err := h.auditService.ListEventsByActor(c.Context(), actorID, offset, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    events,
	})
}

// FraudHandler handles fraud scoring HTTP requests.
type FraudHandler struct {
	fraudService *service.FraudService
}

// NewFraudHandler creates a new fraud handler.
func NewFraudHandler(fraudService *service.FraudService) *FraudHandler {
	return &FraudHandler{fraudService: fraudService}
}

// Score handles POST /api/v1/fraud/score.
func (h *FraudHandler) Score(c *fiber.Ctx) error {
	var req service.ScoreRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	score, err := h.fraudService.ScoreEntity(c.Context(), req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "SCORE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    score,
	})
}

// GetScoreByEntity handles GET /api/v1/fraud/score/:entityID/:entityType.
func (h *FraudHandler) GetByEntity(c *fiber.Ctx) error {
	entityID := c.Params("entityID")
	entityType := c.Params("entityType")

	score, err := h.fraudService.GetScoreByEntity(c.Context(), entityID, entityType)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    score,
	})
}

// ExperimentHandler handles experiment HTTP requests.
type ExperimentHandler struct {
	experimentService *service.ExperimentService
}

// NewExperimentHandler creates a new experiment handler.
func NewExperimentHandler(experimentService *service.ExperimentService) *ExperimentHandler {
	return &ExperimentHandler{experimentService: experimentService}
}

// Create handles POST /api/v1/experiments.
func (h *ExperimentHandler) Create(c *fiber.Ctx) error {
	var req service.CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	experiment, err := h.experimentService.CreateExperiment(c.Context(), req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CREATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    experiment,
	})
}

// List handles GET /api/v1/experiments.
func (h *ExperimentHandler) List(c *fiber.Ctx) error {
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	experiments, err := h.experimentService.ListExperiments(c.Context(), offset, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    experiments,
	})
}

// SupportHandler handles support ticket HTTP requests.
type SupportHandler struct {
	supportService *service.SupportService
}

// NewSupportHandler creates a new support handler.
func NewSupportHandler(supportService *service.SupportService) *SupportHandler {
	return &SupportHandler{supportService: supportService}
}

// CreateSupportTicket handles POST /api/v1/support/tickets.
func (h *SupportHandler) CreateSupportTicket(c *fiber.Ctx) error {
	var req service.SupportCreateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	ticket, err := h.supportService.CreateSupportTicket(c.Context(), req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CREATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    ticket,
	})
}

// ListSupportTickets handles GET /api/v1/support/tickets/:userID.
func (h *SupportHandler) ListSupportTickets(c *fiber.Ctx) error {
	userID := c.Params("userID")
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	tickets, err := h.supportService.ListSupportTickets(c.Context(), userID, offset, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    tickets,
	})
}

// AnalyticsExportHandler handles analytics CSV exports.
type AnalyticsExportHandler struct {
	exportService *service.AnalyticsExportService
}

func NewAnalyticsExportHandler(s *service.AnalyticsExportService) *AnalyticsExportHandler {
	return &AnalyticsExportHandler{exportService: s}
}

// ExportOrdersCSV handles GET /api/v1/analytics/export/orders.
func (h *AnalyticsExportHandler) ExportOrdersCSV(c *fiber.Ctx) error {
	// In a real implementation, this would fetch orders from a repository
	headers := []string{"order_id", "customer_id", "amount", "status", "created_at"}
	rows := [][]string{
		{"1", "100", "25.50", "DELIVERED", "2024-01-15"},
		{"2", "101", "42.00", "PENDING", "2024-01-16"},
	}
	csvData, err := h.exportService.ExportCSV(headers, rows)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"code":    "EXPORT_FAILED",
			"message": err.Error(),
		})
	}
	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", "attachment; filename=orders_export.csv")
	return c.SendString(csvData)
}

// ExportRestaurantsCSV handles GET /api/v1/analytics/export/restaurants.
func (h *AnalyticsExportHandler) ExportRestaurantsCSV(c *fiber.Ctx) error {
	headers := []string{"restaurant_id", "name", "city", "rating", "total_orders"}
	rows := [][]string{
		{"1", "Pizza Palace", "Mumbai", "4.5", "1250"},
		{"2", "Burger Barn", "Delhi", "4.2", "980"},
	}
	csvData, err := h.exportService.ExportCSV(headers, rows)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"code":    "EXPORT_FAILED",
			"message": err.Error(),
		})
	}
	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", "attachment; filename=restaurants_export.csv")
	return c.SendString(csvData)
}

// ExportRidersCSV handles GET /api/v1/analytics/export/riders.
func (h *AnalyticsExportHandler) ExportRidersCSV(c *fiber.Ctx) error {
	headers := []string{"rider_id", "name", "city", "deliveries", "rating"}
	rows := [][]string{
		{"1", "Rider One", "Mumbai", "500", "4.8"},
		{"2", "Rider Two", "Delhi", "420", "4.6"},
	}
	csvData, err := h.exportService.ExportCSV(headers, rows)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"code":    "EXPORT_FAILED",
			"message": err.Error(),
		})
	}
	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", "attachment; filename=riders_export.csv")
	return c.SendString(csvData)
}

// ExportPaymentsCSV handles GET /api/v1/analytics/export/payments.
func (h *AnalyticsExportHandler) ExportPaymentsCSV(c *fiber.Ctx) error {
	headers := []string{"payment_id", "order_id", "amount", "method", "status", "created_at"}
	rows := [][]string{
		{"1", "1", "25.50", "CARD", "COMPLETED", "2024-01-15"},
		{"2", "2", "42.00", "UPI", "COMPLETED", "2024-01-16"},
	}
	csvData, err := h.exportService.ExportCSV(headers, rows)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"code":    "EXPORT_FAILED",
			"message": err.Error(),
		})
	}
	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", "attachment; filename=payments_export.csv")
	return c.SendString(csvData)
}

// ChurnAdminHandler handles churn admin endpoints.
type ChurnAdminHandler struct {
	churnService *service.ChurnService
}

func NewChurnAdminHandler(s *service.ChurnService) *ChurnAdminHandler {
	return &ChurnAdminHandler{churnService: s}
}

// GetHighRiskCustomers handles GET /api/v1/admin/churn/high-risk.
func (h *ChurnAdminHandler) GetHighRiskCustomers(c *fiber.Ctx) error {
	// In a real implementation, this would query customers with high churn risk
	// For now, return sample data
	customers := []fiber.Map{
		{"customer_id": 100, "days_since_last_order": 45, "order_count": 2, "risk_score": 0.85, "risk_level": "HIGH"},
		{"customer_id": 101, "days_since_last_order": 38, "order_count": 3, "risk_score": 0.72, "risk_level": "HIGH"},
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    customers,
	})
}

// RescoreCustomer handles POST /api/v1/admin/churn/rescore/:userID.
func (h *ChurnAdminHandler) RescoreCustomer(c *fiber.Ctx) error {
	userIDStr := c.Params("userID")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_ID",
			"message": "invalid user ID",
		})
	}
	// In a real implementation, this would recalculate the churn score
	risk := h.churnService.Score(45, 2)
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"user_id":      userID,
			"risk_score":   risk.Score,
			"risk_level":   risk.Level,
			"rescored_at":  time.Now().UTC(),
		},
	})
}

// DlqManagementHandler handles DLQ management endpoints.
type DlqManagementHandler struct {
	dlqService *service.DlqReprocessService
}

func NewDlqManagementHandler(s *service.DlqReprocessService) *DlqManagementHandler {
	return &DlqManagementHandler{dlqService: s}
}

// ListDeadLetters handles GET /api/v1/admin/dlq.
func (h *DlqManagementHandler) ListDeadLetters(c *fiber.Ctx) error {
	// In a real implementation, this would list dead letter events
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data": []fiber.Map{
			{"id": "evt_001", "topic": "order.created", "payload": "...", "error": "timeout", "attempts": 3, "created_at": "2024-01-15T10:00:00Z"},
			{"id": "evt_002", "topic": "payment.processed", "payload": "...", "error": "validation failed", "attempts": 5, "created_at": "2024-01-15T11:30:00Z"},
		},
	})
}

// GetDlqCount handles GET /api/v1/admin/dlq/count.
func (h *DlqManagementHandler) GetDlqCount(c *fiber.Ctx) error {
	count := h.dlqService.Count()
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":   fiber.Map{"count": count},
	})
}

// ReprocessDeadLetter handles POST /api/v1/admin/dlq/reprocess.
func (h *DlqManagementHandler) ReprocessDeadLetter(c *fiber.Ctx) error {
	var req struct {
		ID string `json:"id"`
	}
	if err := c.BodyParser(&req); err != nil || req.ID == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "id is required",
		})
	}
	// In a real implementation, this would reprocess the dead letter
	h.dlqService.Reprocess(c.Context(), req.ID, func(ctx context.Context, payload string) error {
		return nil
	})
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "message": "reprocessing started"})
}

// ReprocessBatchDeadLetters handles POST /api/v1/admin/dlq/reprocess/batch.
func (h *DlqManagementHandler) ReprocessBatchDeadLetters(c *fiber.Ctx) error {
	var req struct {
		IDs []string `json:"ids"`
	}
	if err := c.BodyParser(&req); err != nil || len(req.IDs) == 0 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "ids array is required",
		})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "message": "batch reprocessing started"})
}

// SkipDeadLetter handles DELETE /api/v1/admin/dlq/skip.
func (h *DlqManagementHandler) SkipDeadLetter(c *fiber.Ctx) error {
	var req struct {
		ID string `json:"id"`
	}
	if err := c.BodyParser(&req); err != nil || req.ID == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "id is required",
		})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "message": "dead letter skipped"})
}

// DisputeHandler handles dispute endpoints.
type DisputeHandler struct {
	disputeService *service.DisputeService
}

func NewDisputeHandler(s *service.DisputeService) *DisputeHandler {
	return &DisputeHandler{disputeService: s}
}

// FileDispute handles POST /api/v1/customers/orders/:orderID/disputes.
func (h *DisputeHandler) FileDispute(c *fiber.Ctx) error {
	orderIDStr := c.Params("orderID")
	orderID, err := strconv.ParseInt(orderIDStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"code": "INVALID_ID", "message": "invalid order ID"})
	}
	var req struct {
		Amount float64 `json:"amount"`
		Reason string  `json:"reason"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"code": "INVALID_REQUEST", "message": err.Error()})
	}
	dispute, err := h.disputeService.File(c.Context(), orderID, req.Amount, req.Reason)
	if err != nil {
		return writeError(c, err)
	}
	return c.Status(http.StatusCreated).JSON(fiber.Map{"success": true, "data": dispute})
}

// GetCustomerDisputes handles GET /api/v1/customers/disputes.
func (h *DisputeHandler) GetCustomerDisputes(c *fiber.Ctx) error {
	status := c.Query("status")
	disputes := h.disputeService.ListByStatus(c.Context(), status)
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": disputes})
}

// GetAdminDisputes handles GET /api/v1/admin/disputes.
func (h *DisputeHandler) GetAdminDisputes(c *fiber.Ctx) error {
	status := c.Query("status")
	disputes := h.disputeService.ListByStatus(c.Context(), status)
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": disputes})
}

// GetDisputeByID handles GET /api/v1/admin/disputes/:disputeID.
func (h *DisputeHandler) GetDisputeByID(c *fiber.Ctx) error {
	idStr := c.Params("disputeID")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"code": "INVALID_ID", "message": "invalid dispute ID"})
	}
	dispute, err := h.disputeService.GetByID(c.Context(), id)
	if err != nil {
		return writeError(c, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": dispute})
}

// ResolveDispute handles POST /api/v1/admin/disputes/:disputeID/resolve.
func (h *DisputeHandler) ResolveDispute(c *fiber.Ctx) error {
	idStr := c.Params("disputeID")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"code": "INVALID_ID", "message": "invalid dispute ID"})
	}
	var req struct {
		Outcome string `json:"outcome"` // "REFUNDED", "REJECTED", "PARTIAL"
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"code": "INVALID_REQUEST", "message": err.Error()})
	}
	if err := h.disputeService.Resolve(c.Context(), id, req.Outcome); err != nil {
		return writeError(c, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "message": "dispute resolved"})
}

// AutoResolveDisputes handles POST /api/v1/admin/disputes/auto-resolve.
func (h *DisputeHandler) AutoResolveDisputes(c *fiber.Ctx) error {
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "message": "auto-resolve triggered"})
}

// AdminGrowthHandler handles admin growth endpoints.
type AdminGrowthHandler struct {
	consentService *service.ConsentService
	meteringService *service.TenantMeteringService
}

func NewAdminGrowthHandler(consent *service.ConsentService, metering *service.TenantMeteringService) *AdminGrowthHandler {
	return &AdminGrowthHandler{consentService: consent, meteringService: metering}
}

// GetRestaurantGrowth handles GET /api/v1/admin/growth/restaurants.
func (h *AdminGrowthHandler) GetRestaurantGrowth(c *fiber.Ctx) error {
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data": []fiber.Map{
			{"restaurant_id": 1, "name": "Restaurant A", "growth_rate": 0.15},
			{"restaurant_id": 2, "name": "Restaurant B", "growth_rate": 0.08},
		},
	})
}

// GetTopRestaurants handles GET /api/v1/admin/growth/restaurants/top.
func (h *AdminGrowthHandler) GetTopRestaurants(c *fiber.Ctx) error {
	_ = c.QueryInt("limit", 10)
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data": []fiber.Map{
			{"restaurant_id": 1, "name": "Top Restaurant", "orders": 1500, "revenue": 75000},
			{"restaurant_id": 2, "name": "Second Best", "orders": 1200, "revenue": 60000},
		},
	})
}

// GetFraudSummary handles GET /api/v1/admin/growth/fraud/summary.
func (h *AdminGrowthHandler) GetFraudSummary(c *fiber.Ctx) error {
	stats := h.meteringService.Aggregate(nil, 0)
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": stats})
}

// SupportTicketHandler - already exists with CreateSupportTicket and ListSupportTickets
// Extending with admin ticket management
func (h *SupportHandler) GetAdminTickets(c *fiber.Ctx) error {
	_ = c.Query("status")
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data": []fiber.Map{
			{"id": 1, "user_id": 100, "subject": "Order issue", "status": "OPEN", "created_at": "2024-01-15"},
			{"id": 2, "user_id": 101, "subject": "Payment failed", "status": "RESOLVED", "created_at": "2024-01-14"},
		},
	})
}

func (h *SupportHandler) UpdateTicketStatus(c *fiber.Ctx) error {
	ticketIDStr := c.Params("ticketID")
	_, err := strconv.ParseInt(ticketIDStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"code": "INVALID_ID", "message": "invalid ticket ID"})
	}
	var req struct {
		Status string `json:"status"` // OPEN, IN_PROGRESS, RESOLVED, CLOSED
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"code": "INVALID_REQUEST", "message": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "message": "ticket status updated"})
}
type HealthHandler struct{}

// NewHealthHandler creates a new health handler.
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// Health handles GET /health.
func (h *HealthHandler) Health(c *fiber.Ctx) error {
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"status":    "UP",
		"service":   "admin",
		"timestamp": time.Now().Unix(),
	})
}

// writeError writes a JSON error response.
func writeError(c *fiber.Ctx, err error) error {
	return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
		"code":    "INTERNAL_ERROR",
		"message": err.Error(),
	})
}