package handler

import (
	"net/http"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	"github.com/bhukkad/platform/observability/tracing"
	"go.opentelemetry.io/otel/trace"
	"github.com/gofiber/fiber/v2"
)

type AnalyticsExportHandler struct {
	service *service.AdminService
	authSvc AuthServiceInterface
	tracer  trace.Tracer
}

func NewAnalyticsExportHandler(svc *service.AdminService, tracer trace.Tracer) *AnalyticsExportHandler {
	return &AnalyticsExportHandler{service: svc, authSvc: &realAuthService{}, tracer: tracer}
}

func (h *AnalyticsExportHandler) RegisterRoutes(router fiber.Router) {
	export := router.Group("/export")
	export.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	export.Get("/orders", h.ExportOrders)
	export.Get("/restaurants", h.ExportRestaurants)
	export.Get("/riders", h.ExportRiders)
	export.Get("/payments", h.ExportPayments)

	// Revenue data (JSON, not CSV)
	revenue := router.Group("/revenue")
	revenue.Get("/data", h.GetRevenueData)
}

func (h *AnalyticsExportHandler) ExportOrders(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "ExportOrders")
	defer span.End()

	data, err := h.service.ExportPayments(ctx, model.PaymentExportFilter{})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", "attachment; filename=orders_export.csv")
	return c.Send(data)
}

func (h *AnalyticsExportHandler) ExportRestaurants(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "ExportRestaurants")
	defer span.End()

	data, err := h.service.ExportRestaurants(ctx, model.RestaurantExportFilter{})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", "attachment; filename=restaurants_export.csv")
	return c.Send(data)
}

func (h *AnalyticsExportHandler) ExportRiders(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "ExportRiders")
	defer span.End()

	data, err := h.service.ExportRiders(ctx, model.RiderExportFilter{})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", "attachment; filename=riders_export.csv")
	return c.Send(data)
}

func (h *AnalyticsExportHandler) ExportPayments(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "ExportPayments")
	defer span.End()

	data, err := h.service.ExportPayments(ctx, model.PaymentExportFilter{})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	c.Set("Content-Type", "text/csv")
	c.Set("Content-Disposition", "attachment; filename=payments_export.csv")
	return c.Send(data)
}

// GetRevenueData returns revenue data as JSON
func (h *AnalyticsExportHandler) GetRevenueData(c *fiber.Ctx) error {
	var filter model.RevenueFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetRevenueData")
	defer span.End()

	data, err := h.service.GetRevenueData(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(data)
}