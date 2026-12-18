package handler

import (
	"context"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"net/http"
	"strconv"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/platform/authz"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/trace"
)

// SearchServiceInterface defines the subset of CatalogServiceInterface used by SearchHandler.
type SearchServiceInterface interface {
	UnifiedSearch(ctx context.Context, keyword string, limit int) (interface{}, error)
	SearchSuggest(ctx context.Context, prefix string, limit int) ([]string, error)
	Suggest(ctx context.Context, prefix string, limit int) ([]model.AutocompleteSuggestion, error)
	GetAllCuisines(ctx context.Context) ([]*model.Cuisine, error)
	CreateCuisine(ctx context.Context, name string) (*model.Cuisine, error)
	GetFeed(ctx context.Context) ([]*model.FeedItem, error)
	ListPromotions(ctx context.Context, restaurantID uuid.UUID) ([]*model.RestaurantPromotion, error)
}

// SearchHandler handles search-related HTTP endpoints.
type SearchHandler struct {
	service     SearchServiceInterface
	authSvc     AuthServiceInterface
	metrics     interface{}
	tracer      trace.Tracer
	authzEngine *authz.PolicyEngine
}

// NewSearchHandler creates a new SearchHandler.
func NewSearchHandler(svc SearchServiceInterface, authSvc AuthServiceInterface, metrics interface{}, tracer trace.Tracer) *SearchHandler {
	return &SearchHandler{
		service: svc,
		authSvc: authSvc,
		metrics: metrics,
		tracer:  tracer,
	}
}

// SetAuthzEngine sets the ABAC policy engine.
func (h *SearchHandler) SetAuthzEngine(e *authz.PolicyEngine) {
	h.authzEngine = e
}

func (h *SearchHandler) startSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return tracing.StartSpan(ctx, name)
}

// UnifiedSearch searches across restaurants and menu items (public).
func (h *SearchHandler) UnifiedSearch(c *fiber.Ctx) error {
	keyword := c.Query("q")
	limit := 50
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	ctx, span := h.startSpan(c.Context(), "UnifiedSearch")
	defer span.End()

	result, err := h.service.UnifiedSearch(ctx, keyword, limit)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusOK).JSON(result)
}

// SearchSuggest returns autocomplete suggestions with type (public).
func (h *SearchHandler) SearchSuggest(c *fiber.Ctx) error {
	prefix := c.Query("q")
	limit := 8
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 50 {
			limit = parsed
		}
	}

	ctx, span := h.startSpan(c.Context(), "SearchSuggest")
	defer span.End()

	suggestions, err := h.service.SearchSuggest(ctx, prefix, limit)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"data": suggestions})
}

// Autocomplete returns ranked menu-name suggestions for a prefix.
func (h *SearchHandler) Autocomplete(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}

	prefix := c.Query("q")
	limit := 8
	if raw := c.Query("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = parsed
		}
	}

	ctx, span := h.startSpan(c.Context(), "Autocomplete")
	defer span.End()

	suggestions, err := h.service.Suggest(ctx, prefix, limit)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": suggestions})
}

// ListCuisines returns all cuisines.
func (h *SearchHandler) ListCuisines(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}

	ctx, span := h.startSpan(c.Context(), "ListCuisines")
	defer span.End()

	cuisines, err := h.service.GetAllCuisines(ctx)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	if cuisines == nil {
		cuisines = []*model.Cuisine{}
	}

	return c.Status(http.StatusOK).JSON(cuisines)
}

// CreateCuisine creates a new cuisine (admin only).
func (h *SearchHandler) CreateCuisine(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}

	var req struct {
		Name string `json:"name" binding:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}

	ctx, span := h.startSpan(c.Context(), "CreateCuisine")
	defer span.End()

	cuisine, err := h.service.CreateCuisine(ctx, req.Name)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}

	return c.Status(http.StatusCreated).JSON(cuisine)
}

// GetFeed returns the ranked home feed of active restaurants.
func (h *SearchHandler) GetFeed(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}

	ctx, span := h.startSpan(c.Context(), "GetFeed")
	defer span.End()

	items, err := h.service.GetFeed(ctx)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": items})
}

// ListPromotions returns promotions (public).
func (h *SearchHandler) ListPromotions(c *fiber.Ctx) error {
	ctx, span := h.startSpan(c.Context(), "ListPromotions")
	defer span.End()
	promotions, err := h.service.ListPromotions(ctx, uuid.Nil)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": promotions})
}
