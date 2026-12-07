package handler

import (
	"net/http"

	"github.com/bhukkad/admin/internal/service"
	"github.com/bhukkad/platform/auth"
	"github.com/bhukkad/platform/observability/tracing"
	"go.opentelemetry.io/otel/trace"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type ChurnHandler struct {
	service *service.AdminService
	authSvc *auth.AuthService
	metrics interface{}
	tracer  trace.Tracer
}

func NewChurnHandler(svc *service.AdminService, authSvc *auth.AuthService, metrics interface{}, tracer trace.Tracer) *ChurnHandler {
	return &ChurnHandler{service: svc, authSvc: authSvc, metrics: metrics, tracer: tracer}
}

func (h *ChurnHandler) RegisterRoutes(router fiber.Router) {
	churn := router.Group("/churn")
	// churn.Use(h.authSvc.AuthMiddleware(), h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	churn.Get("/high-risk", h.GetHighRisk)
	churn.Post("/rescore/:userId", h.Rescore)
}

func (h *ChurnHandler) GetHighRisk(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "GetHighRiskChurn")
	defer span.End()

	users, err := h.service.GetHighRiskChurn(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "churn rescored successfully"})
}