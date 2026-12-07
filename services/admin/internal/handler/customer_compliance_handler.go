package handler

import (
	"net/http"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	"github.com/bhukkad/platform/auth"
	"github.com/bhukkad/platform/auth/jwt"
	"github.com/bhukkad/platform/observability/tracing"
	"go.opentelemetry.io/otel/trace"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type CustomerComplianceHandler struct {
	service *service.AdminService
	authSvc *auth.AuthService
	metrics interface{}
	tracer  trace.Tracer
}

func NewCustomerComplianceHandler(svc *service.AdminService, authSvc *auth.AuthService, metrics interface{}, tracer trace.Tracer) *CustomerComplianceHandler {
	return &CustomerComplianceHandler{service: svc, authSvc: authSvc, metrics: metrics, tracer: tracer}
}

func (h *CustomerComplianceHandler) RegisterRoutes(router fiber.Router) {
	consent := router.Group("/users/:userId/consents")
	// consent.Use(h.authSvc.AuthMiddleware())
	consent.Get("", h.GetConsents)
	consent.Post("", h.SetConsent)
	consent.Get("/:purpose/satisfied", h.ConsentSatisfied)
	consent.Delete("", h.RevokeAll)
}

func (h *CustomerComplianceHandler) GetConsents(c *fiber.Ctx) error {
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}

	// Check authorization - user can only access their own consents or admin can access any
	if !h.authorize(c, userID) {
		return c.Status(http.StatusForbidden).JSON(fiber.Map{"error": "cannot access another user's consent records"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetUserConsents")
	defer span.End()

	consents, err := h.service.GetUserConsents(ctx, userID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(consents)
}

func (h *CustomerComplianceHandler) SetConsent(c *fiber.Ctx) error {
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}

	if !h.authorize(c, userID) {
		return c.Status(http.StatusForbidden).JSON(fiber.Map{"error": "cannot access another user's consent records"})
	}

	var req model.UserConsentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	// Validate purpose
	if req.Purpose == "" || len(req.Purpose) > 64 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid consent purpose"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "SetConsent")
	defer span.End()

	consent, err := h.service.CreateUserConsent(ctx, userID, &req)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(consent)
}

func (h *CustomerComplianceHandler) ConsentSatisfied(c *fiber.Ctx) error {
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}

	purpose := c.Params("purpose")
	if purpose == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "purpose is required"})
	}

	if !h.authorize(c, userID) {
		return c.Status(http.StatusForbidden).JSON(fiber.Map{"error": "cannot access another user's consent records"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "CheckConsentSatisfied")
	defer span.End()

	satisfied, err := h.service.CheckConsentSatisfied(ctx, userID, purpose)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"satisfied": satisfied})
}

func (h *CustomerComplianceHandler) RevokeAll(c *fiber.Ctx) error {
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}

	if !h.authorize(c, userID) {
		return c.Status(http.StatusForbidden).JSON(fiber.Map{"error": "cannot access another user's consent records"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "RevokeAllConsents")
	defer span.End()

	if err := h.service.DeleteUserConsent(ctx, userID, ""); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.SendStatus(http.StatusNoContent)
}

func (h *CustomerComplianceHandler) authorize(c *fiber.Ctx, targetUserID uuid.UUID) bool {
	v := c.Locals("claims")
	if v == nil {
		return false
	}
	claims, ok := v.(*jwt.Claims)
	if !ok {
		return false
	}
	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return false
	}
	// Admin can access any user's consents
	isAdmin := claims.Roles != nil && (contains(claims.Roles, "admin") || contains(claims.Roles, "super_admin"))
	return isAdmin || userID == targetUserID
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}