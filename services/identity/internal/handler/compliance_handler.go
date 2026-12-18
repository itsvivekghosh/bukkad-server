package handler

import (
	"github.com/bhukkad/platform/auth"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"strings"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/service"
	"github.com/gofiber/fiber/v2"
)

type ComplianceHandler struct {
	complianceService service.ComplianceServiceInterface
}

func NewComplianceHandler(complianceService service.ComplianceServiceInterface) *ComplianceHandler {
	return &ComplianceHandler{complianceService: complianceService}
}

func (h *ComplianceHandler) RegisterRoutes(router fiber.Router) {
	// Consent endpoints require authentication and act only on the
	// caller's own consents (admins may act for any user). Previously
	// anonymous: anyone could read/modify any user's consents by passing
	// ?user_id=<victim>.
	compliance := router.Group("/compliance", auth.AuthMiddleware())
	compliance.Get("/consents", h.ListConsents)
	compliance.Put("/consents/:purpose", h.UpdateConsent)
	compliance.Delete("/consents/:purpose", h.DeleteConsent)
	compliance.Get("/consents/:purpose/satisfied", h.CheckConsentSatisfied)
	compliance.Post("/export", h.ExportCompliance)

	// Java-compatibility paths: /compliance/users/{userId}/consents[...]
	// NOTE: no param-based guard in Use() here — Fiber runs Use middleware
	// before route params are populated, so c.Params("userId") is empty
	// there. The self-or-admin check lives in the handlers via
	// authorizedConsentUserID (withUserID copies the path param into the
	// user_id query param the handlers authorize against).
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
	users.Delete("/:userId/consents/:purpose", withUserID(h.DeleteConsent))
	users.Get("/:userId/consents/:purpose/satisfied", withUserID(h.CheckConsentSatisfied))
}

func (h *ComplianceHandler) ListConsents(c *fiber.Ctx) error {
	userID, ok := authorizedConsentUserID(c)
	if !ok {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "FORBIDDEN", "message": "insufficient permissions"})
	}
	consents, err := h.complianceService.ListConsents(c.Context(), userID)
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	return c.JSON(fiber.Map{"data": consents})
}

func (h *ComplianceHandler) UpdateConsent(c *fiber.Ctx) error {
	purpose := c.Params("purpose")
	userID, ok := authorizedConsentUserID(c)
	if !ok {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "FORBIDDEN", "message": "insufficient permissions"})
	}
	if userID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "user_id query parameter required"})
	}

	var req model.UpdateConsentRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}

	err := h.complianceService.UpdateConsent(c.Context(), userID, purpose, &req)
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	return c.JSON(fiber.Map{"message": "consent updated"})
}

func (h *ComplianceHandler) DeleteConsent(c *fiber.Ctx) error {
	purpose := c.Params("purpose")
	userID, ok := authorizedConsentUserID(c)
	if !ok {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "FORBIDDEN", "message": "insufficient permissions"})
	}
	if userID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "user_id query parameter required"})
	}

	err := h.complianceService.DeleteConsent(c.Context(), userID, purpose)
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	return c.JSON(fiber.Map{"message": "consent deleted"})
}

func (h *ComplianceHandler) CheckConsentSatisfied(c *fiber.Ctx) error {
	purpose := c.Params("purpose")
	userID, ok := authorizedConsentUserID(c)
	if !ok {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "FORBIDDEN", "message": "insufficient permissions"})
	}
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
	userID, ok := authorizedConsentUserID(c)
	if !ok {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "FORBIDDEN", "message": "insufficient permissions"})
	}
	if userID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "user_id query parameter required"})
	}

	data, err := h.complianceService.ExportCompliance(c.Context(), userID)
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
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
