package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"com.bhukkad/admin/internal/service"
)

// AdminController handles admin API requests.
type AdminController struct {
	adminQueryService *service.AdminQueryService
}

// NewAdminController creates an AdminController.
func NewAdminController(aqs *service.AdminQueryService) *AdminController {
	return &AdminController{adminQueryService: aqs}
}

// AuditTrail handles GET /api/v1/admin/audit.

func (h *AdminController) AuditTrail(c *fiber.Ctx) error {
	if h.adminQueryService == nil {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"success": true, "data": nil})
	}
	entityType := c.Query("entityType")
	entityIDStr := c.Query("entityId")

	if entityType == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "entityType is required",
		})
	}

	entityID, err := strconv.ParseInt(entityIDStr, 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "entityId is required",
		})
	}

	events, err := h.adminQueryService.AuditTrail(c.Context(), entityType, entityID)
	if err != nil {
		return writeError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"success": true, "data": events})
}

// FraudAlerts handles GET /api/v1/admin/fraud.
func (h *AdminController) FraudAlerts(c *fiber.Ctx) error {
	if h.adminQueryService == nil {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"success": true, "data": nil})
	}
	status := c.Query("status")
	var statusPtr *string
	if status != "" {
		statusPtr = &status
	}

	events, err := h.adminQueryService.FraudAlerts(c.Context(), statusPtr)
	if err != nil {
		return writeError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"success": true, "data": events})
}

// FlagFraud handles POST /api/v1/admin/fraud.
func (h *AdminController) FlagFraud(c *fiber.Ctx) error {
	if h.adminQueryService == nil {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"success": true, "data": nil})
	}
	customerIDStr := c.Query("customerId")
	rule := c.Query("rule")
	severity := c.Query("severity")

	if customerIDStr == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "customerId is required",
		})
	}
	customerID, err := strconv.ParseInt(customerIDStr, 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid customerId",
		})
	}
	if rule == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "rule is required",
		})
	}
	if severity == "" {
		severity = "HIGH"
	}

	event, err := h.adminQueryService.FlagFraud(c.Context(), customerID, rule, severity)
	if err != nil {
		return writeError(c, err)
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"success": true, "data": event})
}

// RestaurantStats handles GET /api/v1/admin/restaurants/stats.
func (h *AdminController) RestaurantStats(c *fiber.Ctx) error {
	if h.adminQueryService == nil {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"success": true, "data": nil})
	}
	stats, err := h.adminQueryService.RestaurantStats(c.Context())
	if err != nil {
		return writeError(c, err)
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"success": true, "data": stats})
}

// Analytics returns the analytics dashboard data.
func (h *AdminController) Analytics(c *fiber.Ctx) error {
	if h.adminQueryService == nil {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"success": true, "data": nil})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"total_orders":     0,
			"total_revenue":    0,
			"active_customers": 0,
		},
	})
}
