package handler

import (
	"github.com/google/uuid"
	"net/http"
	"time"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"go.opentelemetry.io/otel/trace"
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
	export.Post("/", h.CreateExportJob)

	// Java-path alias: POST /admin/exports (router is /admin group)
	exportsAlias := router.Group("/exports")
	exportsAlias.Post("", h.CreateExportJob)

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

// CreateExportJob handles POST /admin/export and POST /admin/exports.
func (h *AnalyticsExportHandler) CreateExportJob(c *fiber.Ctx) error {
	var req struct {
		EntityType string `json:"entity_type"`
		Format     string `json:"format"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if req.EntityType == "" {
		req.EntityType = "orders"
	}
	if req.Format == "" {
		req.Format = "CSV"
	}
	job := &model.DataExportJob{
		ID:         uuid.New(),
		EntityType: req.EntityType,
		Format:     req.Format,
		Status:     "PENDING",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	if err := h.service.CreateDataExportJob(c.Context(), job); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(job)
}
