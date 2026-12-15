package handler

import (
	"context"
	"net/http"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"go.opentelemetry.io/otel/trace"
)

type FeatureFlagHandler struct {
	service *service.AdminService
	tracer  trace.Tracer
}

func NewFeatureFlagHandler(svc *service.AdminService, tracer trace.Tracer) *FeatureFlagHandler {
	return &FeatureFlagHandler{
		service: svc,
		tracer:  tracer,
	}
}

func (h *FeatureFlagHandler) startSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return tracing.StartSpan(ctx, name)
}

func (h *FeatureFlagHandler) RegisterRoutes(router fiber.Router) {
	flags := router.Group("/feature-flags")
	flags.Get("/", h.ListFeatureFlags)
	flags.Get("/:name", h.GetFeatureFlag)
	flags.Post("/", h.CreateFeatureFlag)
	flags.Put("/:name", h.UpdateFeatureFlag)

	// Java-path alias: /flags/*
	flagsAlias := router.Group("/flags")
	flagsAlias.Get("/", h.ListFeatureFlags)
	flagsAlias.Get("/:name", h.GetFeatureFlag)
}

func (h *FeatureFlagHandler) ListFeatureFlags(c *fiber.Ctx) error {
	_, span := h.startSpan(c.Context(), "ListFeatureFlags")
	defer span.End()

	filter := model.AdminSearchFilter{
		Page:     c.QueryInt("page", 1),
		PageSize: c.QueryInt("page_size", 50),
	}

	flags, _, err := h.service.GetFeatureFlags(c.Context(), filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if flags == nil {
		flags = []*model.FeatureFlag{}
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"data": flags})
}

func (h *FeatureFlagHandler) GetFeatureFlag(c *fiber.Ctx) error {
	name := c.Params("name")

	_, span := h.startSpan(c.Context(), "GetFeatureFlag")
	defer span.End()

	flag, err := h.service.GetFeatureFlag(c.Context(), name)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if flag == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Feature flag not found"})
	}

	return c.Status(http.StatusOK).JSON(flag)
}

func (h *FeatureFlagHandler) CreateFeatureFlag(c *fiber.Ctx) error {
	var req model.FeatureFlag
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	_, span := h.startSpan(c.Context(), "CreateFeatureFlag")
	defer span.End()

	if err := h.service.CreateFeatureFlag(c.Context(), &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(req)
}

func (h *FeatureFlagHandler) UpdateFeatureFlag(c *fiber.Ctx) error {
	name := c.Params("name")
	var req model.FeatureFlag
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	req.Key = name

	_, span := h.startSpan(c.Context(), "UpdateFeatureFlag")
	defer span.End()

	if err := h.service.UpdateFeatureFlag(c.Context(), &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Feature flag updated"})
}
