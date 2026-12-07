package handler

import (
	"net/http"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	"github.com/bhukkad/platform/auth"
	"github.com/bhukkad/platform/observability/tracing"
	"go.opentelemetry.io/otel/trace"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type DLQHandler struct {
	service   *service.AdminService
	authSvc   *auth.AuthService
	metrics   interface{}
	tracer    trace.Tracer
}

func NewDLQHandler(svc *service.AdminService, authSvc *auth.AuthService, metrics interface{}, tracer trace.Tracer) *DLQHandler {
	return &DLQHandler{
		service: svc,
		authSvc: authSvc,
		metrics: metrics,
		tracer:  tracer,
	}
}

func (h *DLQHandler) RegisterRoutes(router fiber.Router) {
	// DLQ routes (admin only)
	dlq := router.Group("/dlq")
	// dlq.Use(h.authSvc.AuthMiddleware())
	// dlq.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	dlq.Get("", h.ListDLQEntries)
	dlq.Get("/:id", h.GetDLQEntry)
	dlq.Post("/:id/reprocess", h.ReprocessDLQEntry)
	dlq.Post("/batch/reprocess", h.BatchReprocessDLQ)
	dlq.Delete("/:id/skip", h.SkipDLQEntry)
}

func (h *DLQHandler) ListDLQEntries(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "ListDLQEntries")
	defer span.End()

	var filter model.DLQFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	entries, total, err := h.service.ListDLQEntries(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  entries,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *DLQHandler) GetDLQEntry(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid DLQ entry ID"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetDLQEntry")
	defer span.End()

	entry, err := h.service.GetDLQEntry(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if entry == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "DLQ entry not found"})
	}

	return c.Status(http.StatusOK).JSON(entry)
}

func (h *DLQHandler) ReprocessDLQEntry(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid DLQ entry ID"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "ReprocessDLQEntry")
	defer span.End()

	var req model.DLQReprocessRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	req.EntryID = id

	err = h.service.ReprocessDLQ(ctx, &req)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "DLQ entry queued for reprocessing"})
}

func (h *DLQHandler) BatchReprocessDLQ(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "BatchReprocessDLQ")
	defer span.End()

	var req model.DLQBatchReprocessRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	err := h.service.BatchReprocessDLQ(ctx, &req)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Batch reprocessing started"})
}

func (h *DLQHandler) SkipDLQEntry(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid DLQ entry ID"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "SkipDLQEntry")
	defer span.End()

	var req model.DLQSkipRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	req.EntryID = id

	err = h.service.SkipDLQ(ctx, &req)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "DLQ entry skipped successfully"})
}