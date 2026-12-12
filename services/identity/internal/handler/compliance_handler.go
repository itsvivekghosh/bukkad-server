package handler

import (
	"github.com/bhukkad/platform/auth"
	"strings"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/service"
	"github.com/gofiber/fiber/v2"
)

type ComplianceHandler struct {
	complianceService *service.ComplianceService
}

func NewComplianceHandler(complianceService *service.ComplianceService) *ComplianceHandler {
	return &ComplianceHandler{complianceService: complianceService}
}

func (h *ComplianceHandler) RegisterRoutes(router fiber.Router) {
	compliance := router.Group("/compliance")
	compliance.Get("/consents", h.ListConsents)
	compliance.Put("/consents/:purpose", h.UpdateConsent)
	compliance.Delete("/consents/:purpose", h.DeleteConsent)
	compliance.Get("/consents/:purpose/satisfied", h.CheckConsentSatisfied)
	compliance.Post("/export", h.ExportCompliance)

	// Java-compatibility paths: /compliance/users/{userId}/consents[...]
	users := router.Group("/compliance/users")
	users.Use(auth.AuthMiddleware())
	withUserID := func(next fiber.Handler) fiber.Handler {
		return func(c *fiber.Ctx) error {
			c.Context().URI().QueryArgs().Set("user_id", c.Params("userId"))
			return next(c)
		}
	}
	users.Get("/:userId/consents", withUserID(h.ListConsents))
	users.Post("/:userId/consents", withUserID(h.UpdateConsent))
	users.Delete("/:userId/consents/:purpose", h.DeleteConsent)
	users.Get("/:userId/consents/:purpose/satisfied", withUserID(h.CheckConsentSatisfied))
}

func (h *ComplianceHandler) ListConsents(c *fiber.Ctx) error {
	userID := c.Query("user_id")
	consents, err := h.complianceService.ListConsents(c.Context(), userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"data": consents})
}

func (h *ComplianceHandler) UpdateConsent(c *fiber.Ctx) error {
	purpose := c.Params("purpose")
	userID := c.Query("user_id")
	if userID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "user_id query parameter required"})
	}

	var req model.UpdateConsentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	err := h.complianceService.UpdateConsent(c.Context(), userID, purpose, &req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "consent updated"})
}

func (h *ComplianceHandler) DeleteConsent(c *fiber.Ctx) error {
	purpose := c.Params("purpose")
	userID := c.Query("user_id")
	if userID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "user_id query parameter required"})
	}

	err := h.complianceService.DeleteConsent(c.Context(), userID, purpose)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "consent deleted"})
}

func (h *ComplianceHandler) CheckConsentSatisfied(c *fiber.Ctx) error {
	purpose := c.Params("purpose")
	userID := c.Query("user_id")
	if userID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "user_id query parameter required"})
	}

	satisfied, err := h.complianceService.CheckConsentSatisfied(c.Context(), userID, purpose)
	if err != nil {
		return c.JSON(fiber.Map{"satisfied": false})
	}
	return c.JSON(fiber.Map{"satisfied": satisfied})
}

func (h *ComplianceHandler) ExportCompliance(c *fiber.Ctx) error {
	userID := c.Query("user_id")
	if userID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "user_id query parameter required"})
	}

	data, err := h.complianceService.ExportCompliance(c.Context(), userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// Convert [][]string to CSV bytes
	var csvBuilder strings.Builder
	for _, row := range data {
		csvBuilder.WriteString(strings.Join(row, ","))
		csvBuilder.WriteString("\n")
	}

	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", "attachment; filename=consents_export.csv")
	return c.Send([]byte(csvBuilder.String()))
}
