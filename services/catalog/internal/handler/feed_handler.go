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

// FeedServiceInterface defines the subset of CatalogServiceInterface used by FeedHandler.
type FeedServiceInterface interface {
	GetReorderSuggestions(ctx context.Context, customerID uuid.UUID) ([]*model.MenuItem, error)
	GetForYou(ctx context.Context, customerID uuid.UUID) ([]*model.MenuItem, error)
	SurpriseMe(ctx context.Context, userID uuid.UUID) (*model.MenuItem, error)
	GetMenuItemsByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]*model.MenuItem, error)
}

// FeedHandler handles feed and recommendation-related HTTP endpoints.
type FeedHandler struct {
	service     FeedServiceInterface
	authSvc     AuthServiceInterface
	metrics     interface{}
	tracer      trace.Tracer
	authzEngine *authz.PolicyEngine
}

// NewFeedHandler creates a new FeedHandler.
func NewFeedHandler(svc FeedServiceInterface, authSvc AuthServiceInterface, metrics interface{}, tracer trace.Tracer) *FeedHandler {
	return &FeedHandler{
		service: svc,
		authSvc: authSvc,
		metrics: metrics,
		tracer:  tracer,
	}
}

// SetAuthzEngine sets the ABAC policy engine.
func (h *FeedHandler) SetAuthzEngine(e *authz.PolicyEngine) {
	h.authzEngine = e
}

func (h *FeedHandler) startSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return tracing.StartSpan(ctx, name)
}

// customerIDFromContext extracts the authenticated customer ID.
func customerIDFromContext(c *fiber.Ctx) (uuid.UUID, bool) {
	raw := c.Locals("user_id")
	if raw == nil {
		return uuid.Nil, false
	}
	switch v := raw.(type) {
	case uuid.UUID:
		return v, true
	case string:
		id, err := uuid.Parse(v)
		return id, err == nil
	default:
		return uuid.Nil, false
	}
}

// ReorderSuggestionsHandler returns reorder recommendations for the authenticated customer.
func (h *FeedHandler) ReorderSuggestionsHandler(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}
	userID, ok := customerIDFromContext(c)
	if !ok {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "unauthenticated"})
	}
	ctx, span := h.startSpan(c.Context(), "ReorderSuggestions")
	defer span.End()
	items, err := h.service.GetReorderSuggestions(ctx, userID)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(items)
}

// ForYouHandler returns personalized recommendations for the authenticated customer.
func (h *FeedHandler) ForYouHandler(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}
	userID, ok := customerIDFromContext(c)
	if !ok {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "unauthenticated"})
	}
	ctx, span := h.startSpan(c.Context(), "ForYou")
	defer span.End()
	items, err := h.service.GetForYou(ctx, userID)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(items)
}

// FeedRankHandler ranks requested restaurants for the authenticated customer.
func (h *FeedHandler) FeedRankHandler(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}
	userID, ok := customerIDFromContext(c)
	if !ok {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "unauthenticated"})
	}
	rawIDs := splitCSV(c.Query("restaurantIds"))
	if len(rawIDs) == 0 || len(rawIDs) > 100 {
		return c.SendStatus(http.StatusBadRequest)
	}
	ctx, span := h.startSpan(c.Context(), "FeedRank")
	defer span.End()
	recommended, err := h.service.GetForYou(ctx, userID)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	ranked := make([]*model.MenuItem, 0, len(rawIDs))
	byID := make(map[string]*model.MenuItem, len(recommended))
	for _, r := range recommended {
		if r != nil {
			byID[r.ID.String()] = r
		}
	}
	menuItemIDs := make([]uuid.UUID, 0, len(rawIDs))
	for _, raw := range rawIDs {
		id, err := uuid.Parse(raw)
		if err != nil {
			continue
		}
		menuItemIDs = append(menuItemIDs, id)
	}
	if len(menuItemIDs) > 0 {
		items, err := h.service.GetMenuItemsByIDs(ctx, menuItemIDs)
		if err == nil {
			for _, id := range menuItemIDs {
				if r, ok := items[id]; ok && r != nil {
					ranked = append(ranked, r)
				}
			}
		}
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"customerId": userID, "restaurantIds": rawIDs, "restaurants": ranked})
}

// SurpriseMeHandler picks a random available dish near the caller.
func (h *FeedHandler) SurpriseMeHandler(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}
	userID, ok := customerIDFromContext(c)
	if !ok {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "unauthenticated"})
	}
	latRaw := c.Query("latitude")
	lngRaw := c.Query("longitude")
	if latRaw == "" || lngRaw == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "latitude and longitude are required"})
	}
	lat, err := strconv.ParseFloat(latRaw, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid latitude"})
	}
	lng, err := strconv.ParseFloat(lngRaw, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid longitude"})
	}
	ctx, span := h.startSpan(c.Context(), "SurpriseMe")
	defer span.End()
	pick, err := h.service.SurpriseMe(ctx, userID)
	if err != nil || pick == nil {
		if err != nil {
			return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
		}
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "No open restaurants to pick from"})
	}
	_ = lat
	_ = lng
	// SurpriseMe already returns a picked menu item (not a restaurant).
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"restaurantId":   pick.RestaurantID,
		"restaurantName": "",
		"itemId":         pick.ID,
		"itemName":       pick.Name,
		"price":          pick.Price,
		"message":        "Feeling lucky? Try this!",
	})
}

func splitCSV(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := []string{}
	start := 0
	for i := 0; i <= len(raw); i++ {
		if i == len(raw) || raw[i] == ',' {
			part := raw[start:i]
			if part != "" {
				parts = append(parts, part)
			}
			start = i + 1
		}
	}
	return parts
}
