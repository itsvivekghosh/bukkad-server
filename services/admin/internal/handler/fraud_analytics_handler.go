package handler

import (
	"context"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"net/http"

	"github.com/bhukkad/admin/internal/service"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"go.opentelemetry.io/otel/trace"
)

type FraudAnalyticsHandler struct {
	service service.AdminServiceInterface
	tracer  trace.Tracer
}

func NewFraudAnalyticsHandler(svc service.AdminServiceInterface, tracer trace.Tracer) *FraudAnalyticsHandler {
	return &FraudAnalyticsHandler{
		service: svc,
		tracer:  tracer,
	}
}

func (h *FraudAnalyticsHandler) startSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return tracing.StartSpan(ctx, name)
}

func (h *FraudAnalyticsHandler) RegisterRoutes(router fiber.Router) {
	fraud := router.Group("/fraud/analytics")
	fraud.Get("/summary", h.GetFraudAnalyticsSummary)
	fraud.Get("/dashboard", h.GetFraudDashboard)
	fraud.Get("/pending", h.GetPendingFraud)
}

func (h *FraudAnalyticsHandler) GetFraudAnalyticsSummary(c *fiber.Ctx) error {
	_, span := h.startSpan(c.Context(), "GetFraudAnalyticsSummary")
	defer span.End()

	summary, err := h.service.GetFraudSummary(c.Context())
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusOK).JSON(summary)
}

func (h *FraudAnalyticsHandler) GetFraudDashboard(c *fiber.Ctx) error {
	_, span := h.startSpan(c.Context(), "GetFraudDashboard")
	defer span.End()

	dashboard, err := h.service.GetFraudDashboard(c.Context())
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusOK).JSON(dashboard)
}

func (h *FraudAnalyticsHandler) GetPendingFraud(c *fiber.Ctx) error {
	_, span := h.startSpan(c.Context(), "GetPendingFraud")
	defer span.End()

	events, err := h.service.GetPendingFraud(c.Context())
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"data": events})
}
