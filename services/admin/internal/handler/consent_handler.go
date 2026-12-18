package handler

import (
	"context"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"net/http"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/trace"
)

type ConsentHandler struct {
	service service.AdminServiceInterface
	tracer  trace.Tracer
}

func NewConsentHandler(svc service.AdminServiceInterface, tracer trace.Tracer) *ConsentHandler {
	return &ConsentHandler{
		service: svc,
		tracer:  tracer,
	}
}

func (h *ConsentHandler) startSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return tracing.StartSpan(ctx, name)
}

func (h *ConsentHandler) RegisterRoutes(router fiber.Router) {
	consent := router.Group("/consent")
	consent.Post("/:userId", h.CreateUserConsent)
	consent.Delete("/:userId/:purpose", h.DeleteUserConsent)
	consent.Get("/:userId/:purpose/satisfied", h.CheckConsentSatisfied)
}

func (h *ConsentHandler) CreateUserConsent(c *fiber.Ctx) error {
	userIdStr := c.Params("userId")
	userID, err := uuid.Parse(userIdStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	var req model.UserConsentRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}

	_, span := h.startSpan(c.Context(), "CreateUserConsent")
	defer span.End()

	consent, err := h.service.CreateUserConsent(c.Context(), userID, &req)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusCreated).JSON(consent)
}

func (h *ConsentHandler) DeleteUserConsent(c *fiber.Ctx) error {
	userIdStr := c.Params("userId")
	userID, err := uuid.Parse(userIdStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	_, span := h.startSpan(c.Context(), "DeleteUserConsent")
	defer span.End()

	if err := h.service.DeleteUserConsent(c.Context(), userID, c.Params("purpose")); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Consent deleted"})
}

func (h *ConsentHandler) CheckConsentSatisfied(c *fiber.Ctx) error {
	userIdStr := c.Params("userId")
	userID, err := uuid.Parse(userIdStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	_, span := h.startSpan(c.Context(), "CheckConsentSatisfied")
	defer span.End()

	satisfied, err := h.service.CheckConsentSatisfied(c.Context(), userID, c.Params("purpose"))
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"satisfied": satisfied})
}
