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

type TenantMeteringHandler struct {
	service service.AdminServiceInterface
	tracer  trace.Tracer
}

func NewTenantMeteringHandler(svc service.AdminServiceInterface, tracer trace.Tracer) *TenantMeteringHandler {
	return &TenantMeteringHandler{
		service: svc,
		tracer:  tracer,
	}
}

func (h *TenantMeteringHandler) startSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return tracing.StartSpan(ctx, name)
}

func (h *TenantMeteringHandler) RegisterRoutes(router fiber.Router) {
	metering := router.Group("/tenant-metering")
	metering.Get("/:tenantId", h.GetTenantMetering)
	metering.Get("/:tenantId/usage", h.GetTenantUsage)
	metering.Post("/:tenantId/record", h.RecordUsage)
}

func (h *TenantMeteringHandler) parseTenantID(c *fiber.Ctx) (uuid.UUID, error) {
	return uuid.Parse(c.Params("tenantId"))
}

func (h *TenantMeteringHandler) listRecords(c *fiber.Ctx, tenantID uuid.UUID) error {
	ctx, span := h.startSpan(c.Context(), "TenantMeteringList")
	defer span.End()

	filter := model.TenantMeteringFilter{
		TenantID: &tenantID,
		Page:     c.QueryInt("page", 1),
		PageSize: c.QueryInt("pageSize", 20),
	}
	if m := c.Query("metric"); m != "" {
		metric := model.MeteringMetric(m)
		filter.Metric = &metric
	}
	records, total, err := h.service.ListMeteringRecords(ctx, filter)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": records, "total": total})
}

func (h *TenantMeteringHandler) GetTenantMetering(c *fiber.Ctx) error {
	tenantID, err := h.parseTenantID(c)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid tenant ID"})
	}
	return h.listRecords(c, tenantID)
}

func (h *TenantMeteringHandler) GetTenantUsage(c *fiber.Ctx) error {
	tenantID, err := h.parseTenantID(c)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid tenant ID"})
	}
	return h.listRecords(c, tenantID)
}

func (h *TenantMeteringHandler) RecordUsage(c *fiber.Ctx) error {
	ctx, span := h.startSpan(c.Context(), "RecordUsage")
	defer span.End()

	tenantID, err := h.parseTenantID(c)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid tenant ID"})
	}
	var req struct {
		Metric model.MeteringMetric `json:"metric"`
		Count  int64                `json:"count"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if req.Metric == "" || req.Count <= 0 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "metric and count (positive) are required"})
	}
	if err := h.service.RecordMeteringEvent(ctx, &model.TenantMeteringRecordRequest{
		TenantID: tenantID,
		Metric:   req.Metric,
		Count:    req.Count,
	}); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusCreated).JSON(fiber.Map{"message": "usage recorded", "tenant_id": tenantID, "metric": req.Metric, "count": req.Count})
}
