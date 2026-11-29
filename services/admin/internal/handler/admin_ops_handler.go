package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"com.bhukkad/admin/internal/service"
)

// AdminOpsHandler exposes admin operations (consent/metering/fraud/experiment).
type AdminOpsHandler struct {
	consent      *service.ConsentService
	metering     *service.TenantMeteringService
	fraud        *service.FraudAnalyticsService
	experiment   *service.ExperimentAssignmentService
}

// NewAdminOpsHandler creates an admin ops handler.
func NewAdminOpsHandler(consent *service.ConsentService, metering *service.TenantMeteringService, fraud *service.FraudAnalyticsService, experiment *service.ExperimentAssignmentService) *AdminOpsHandler {
	return &AdminOpsHandler{consent: consent, metering: metering, fraud: fraud, experiment: experiment}
}

// ValidateConsent handles POST /api/v1/admin/consent/validate.
func (h *AdminOpsHandler) ValidateConsent(c *fiber.Ctx) error {
	var req struct {
		UserID   int64    `json:"user_id"`
		Required []string `json:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "INVALID_BODY", "message": err.Error()})
	}
	records := []service.ConsentRecord{{UserID: req.UserID, ConsentType: "terms", Granted: true}}
	if err := h.consent.Validate(records, req.Required); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "CONSENT_INVALID", "message": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"valid": true}})
}

// Metering handles GET /api/v1/admin/metering/:tenantID.
func (h *AdminOpsHandler) Metering(c *fiber.Ctx) error {
	tenantID, _ := strconv.ParseInt(c.Params("tenantID"), 10, 64)
	out := h.metering.Aggregate(nil, tenantID)
	return c.JSON(fiber.Map{"success": true, "data": out})
}

// FraudStats handles GET /api/v1/admin/fraud/stats.
func (h *AdminOpsHandler) FraudStats(c *fiber.Ctx) error {
	st := h.fraud.Compute(nil)
	return c.JSON(fiber.Map{"success": true, "data": st})
}

// AssignExperiment handles GET /api/v1/admin/experiments/:key/assign.
func (h *AdminOpsHandler) AssignExperiment(c *fiber.Ctx) error {
	variant, err := h.experiment.Assign(c.Context(), c.Params("key"), c.Query("user_id", ""))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "ASSIGN_FAILED", "message": err.Error()})
	}
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"variant": variant}})
}