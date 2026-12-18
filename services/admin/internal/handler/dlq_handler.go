package handler

import (
	"context"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"github.com/google/uuid"
	"net/http"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"go.opentelemetry.io/otel/trace"
)

type DLQHandler struct {
	service service.AdminServiceInterface
	tracer  trace.Tracer
}

func NewDLQHandler(svc service.AdminServiceInterface, tracer trace.Tracer) *DLQHandler {
	return &DLQHandler{service: svc, tracer: tracer}
}

func (h *DLQHandler) startSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return tracing.StartSpan(ctx, name)
}

func (h *DLQHandler) RegisterRoutes(router fiber.Router) {
	dlq := router.Group("/dlq")
	dlq.Get("", h.ListDLQEntries)
	dlq.Get("/count", h.GetDLQCount)
	dlq.Post("/reprocess", h.ReprocessDLQEntry)
	dlq.Post("/reprocess/batch", h.BatchReprocessDLQ)
	dlq.Delete("/skip", h.SkipDLQEntry)

	// Java-path aliases under /admin/outbox/dlq (router is /admin group)
	outboxDlq := router.Group("/outbox/dlq")
	outboxDlq.Get("", h.ListDLQEntries)
	outboxDlq.Get("/pending/count", h.GetDLQCount)
	outboxDlq.Post("/reprocess", h.ReprocessDLQEntry)
	outboxDlq.Post("/reprocess/batch", h.BatchReprocessDLQ)
	outboxDlq.Delete("/skip", h.SkipDLQEntry)
}

func (h *DLQHandler) ListDLQEntries(c *fiber.Ctx) error {
	ctx, span := h.startSpan(c.Context(), "ListDLQEntries")
	defer span.End()

	filter := model.DLQFilter{
		Page:     c.QueryInt("page", 1),
		PageSize: c.QueryInt("pageSize", 20),
	}
	if q := c.Query("queue"); q != "" {
		filter.QueueName = &q
	}
	if s := c.Query("status"); s != "" {
		st := model.DLQStatus(s)
		filter.Status = &st
	}
	entries, total, err := h.service.GetOutboxDLQ(ctx, filter)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": entries, "total": total})
}

func (h *DLQHandler) GetDLQCount(c *fiber.Ctx) error {
	ctx, span := h.startSpan(c.Context(), "GetDLQCount")
	defer span.End()

	count, err := h.service.GetDLQCount(ctx)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"count": count})
}

func (h *DLQHandler) ReprocessDLQEntry(c *fiber.Ctx) error {
	ctx, span := h.startSpan(c.Context(), "ReprocessDLQEntry")
	defer span.End()

	var req model.DLQReprocessRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if req.EntryID == uuid.Nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "entry_id is required"})
	}
	if err := h.service.ReprocessDLQ(ctx, &req); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "DLQ entry queued for reprocessing"})
}

func (h *DLQHandler) BatchReprocessDLQ(c *fiber.Ctx) error {
	ctx, span := h.startSpan(c.Context(), "BatchReprocessDLQ")
	defer span.End()

	var req model.DLQBatchReprocessRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if err := h.service.BatchReprocessDLQ(ctx, &req); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "batch reprocessing started"})
}

func (h *DLQHandler) SkipDLQEntry(c *fiber.Ctx) error {
	ctx, span := h.startSpan(c.Context(), "SkipDLQEntry")
	defer span.End()

	var req model.DLQSkipRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if req.EntryID == uuid.Nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "entry_id is required"})
	}
	if err := h.service.SkipDLQ(ctx, &req); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "DLQ entry skipped"})
}
