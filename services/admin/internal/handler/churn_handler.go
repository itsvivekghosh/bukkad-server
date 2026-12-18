package handler

import (
	pmiddleware "github.com/bhukkad/platform/middleware"
	"net/http"

	"github.com/bhukkad/admin/internal/service"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/trace"
)

type ChurnHandler struct {
	service service.AdminServiceInterface
	tracer  trace.Tracer
}

func NewChurnHandler(svc service.AdminServiceInterface, tracer trace.Tracer) *ChurnHandler {
	return &ChurnHandler{service: svc, tracer: tracer}
}

func (h *ChurnHandler) RegisterRoutes(router fiber.Router) {
	churn := router.Group("/churn")
	churn.Get("/high-risk", h.GetHighRisk)
	churn.Post("/rescore/:userId", h.Rescore)
}

func (h *ChurnHandler) GetHighRisk(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "GetHighRiskChurn")
	defer span.End()

	users, err := h.service.GetHighRiskChurn(ctx)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusOK).JSON(users)
}

func (h *ChurnHandler) Rescore(c *fiber.Ctx) error {
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "RescoreChurn")
	defer span.End()

	if err := h.service.RescoreChurn(ctx, userID); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "churn rescored successfully"})
}
