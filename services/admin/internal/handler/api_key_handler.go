package handler

import (
	"context"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"net/http"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"go.opentelemetry.io/otel/trace"
)

type ApiKeyHandler struct {
	service service.AdminServiceInterface
	tracer  trace.Tracer
}

func NewApiKeyHandler(svc service.AdminServiceInterface, tracer trace.Tracer) *ApiKeyHandler {
	return &ApiKeyHandler{
		service: svc,
		tracer:  tracer,
	}
}

func (h *ApiKeyHandler) startSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return tracing.StartSpan(ctx, name)
}

func (h *ApiKeyHandler) RegisterRoutes(router fiber.Router) {
	apiKeys := router.Group("/api-keys")
	apiKeys.Get("/", h.ListAPIKeys)
	apiKeys.Post("/", h.CreateAPIKey)
	apiKeys.Get("/validate", h.ValidateAPIKey)
}

func (h *ApiKeyHandler) ListAPIKeys(c *fiber.Ctx) error {
	_, span := h.startSpan(c.Context(), "ListAPIKeys")
	defer span.End()

	filter := model.APIKeyFilter{
		Page:     c.QueryInt("page", 1),
		PageSize: c.QueryInt("page_size", 50),
	}

	keys, total, err := h.service.ListAPIKeys(c.Context(), filter)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  keys,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *ApiKeyHandler) CreateAPIKey(c *fiber.Ctx) error {
	var req model.APIKeyRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}

	_, span := h.startSpan(c.Context(), "CreateAPIKey")
	defer span.End()

	key, err := h.service.CreateAPIKey(c.Context(), &req)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusCreated).JSON(key)
}

func (h *ApiKeyHandler) ValidateAPIKey(c *fiber.Ctx) error {
	key := c.Query("key")
	if key == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "key query parameter required"})
	}

	_, span := h.startSpan(c.Context(), "ValidateAPIKey")
	defer span.End()

	valid, err := h.service.ValidateAPIKey(c.Context(), key)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"valid": valid})
}
