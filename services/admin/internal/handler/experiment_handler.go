package handler

import (
	"context"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"net/http"
	"sort"

	"github.com/bhukkad/admin/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/trace"
)

type ExperimentHandler struct {
	service service.AdminServiceInterface
	tracer  trace.Tracer
}

// SpanEnder adapts a trace.Span to the { End() } shape used by handler helpers.
type SpanEnder struct {
	span trace.Span
}

func (s *SpanEnder) End() {
	s.span.End()
}

func NewExperimentHandler(svc service.AdminServiceInterface, tracer trace.Tracer) *ExperimentHandler {
	return &ExperimentHandler{
		service: svc,
		tracer:  tracer,
	}
}

func (h *ExperimentHandler) startSpan(ctx context.Context, name string) (context.Context, interface{ End() }) {
	ctx, span := h.tracer.Start(ctx, name)
	return ctx, &SpanEnder{span: span}
}

func (h *ExperimentHandler) RegisterRoutes(router fiber.Router) {
	exp := router.Group("/experiments")
	exp.Get("/:key/exposures", h.ListExposures)
}

func (h *ExperimentHandler) ListExposures(c *fiber.Ctx) error {
	key := c.Params("key")
	if _, err := uuid.Parse(key); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid experiment key format"})
	}
	if h.service == nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "service unavailable"})
	}

	ctx, span := h.startSpan(c.Context(), "ListExposures")
	defer span.End()

	counts, err := h.service.GetExperimentExposures(ctx, key)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	variants := make([]string, 0, len(counts))
	total := 0
	for v, n := range counts {
		variants = append(variants, v)
		total += n
	}
	sort.Strings(variants)
	data := make([]fiber.Map, 0, len(variants))
	for _, v := range variants {
		data = append(data, fiber.Map{"variant": v, "count": counts[v]})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": data, "total": total})
}
