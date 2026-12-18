package handler

import (
	"context"
	"encoding/json"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"net/http"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/platform/authz"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/trace"
)

// MenuVersionServiceInterface defines the subset of CatalogServiceInterface used by MenuVersionHandler.
type MenuVersionServiceInterface interface {
	SnapshotMenuVersion(ctx context.Context, restaurantID uuid.UUID, label string, snapshot map[string]interface{}) (*model.MenuVersion, error)
	GetMenuVersion(ctx context.Context, id uuid.UUID) (*model.MenuVersion, error)
	GetMenuVersionHistory(ctx context.Context, restaurantID uuid.UUID) ([]*model.MenuVersion, error)
	PublishMenuVersion(ctx context.Context, id uuid.UUID) (*model.MenuVersion, error)
	PreviewMenuVersion(ctx context.Context, id uuid.UUID) (map[string]interface{}, error)
	GetMenuSnapshot(ctx context.Context, restaurantID string) (interface{}, error)
	GetRestaurantOwner(ctx context.Context, restaurantID string) (interface{}, error)
}

// MenuVersionHandler handles menu version-related HTTP endpoints.
type MenuVersionHandler struct {
	service     MenuVersionServiceInterface
	authSvc     AuthServiceInterface
	metrics     interface{}
	tracer      trace.Tracer
	authzEngine *authz.PolicyEngine
}

// NewMenuVersionHandler creates a new MenuVersionHandler.
func NewMenuVersionHandler(svc MenuVersionServiceInterface, authSvc AuthServiceInterface, metrics interface{}, tracer trace.Tracer) *MenuVersionHandler {
	return &MenuVersionHandler{
		service: svc,
		authSvc: authSvc,
		metrics: metrics,
		tracer:  tracer,
	}
}

// SetAuthzEngine sets the ABAC policy engine.
func (h *MenuVersionHandler) SetAuthzEngine(e *authz.PolicyEngine) {
	h.authzEngine = e
}

func (h *MenuVersionHandler) startSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return tracing.StartSpan(ctx, name)
}

// SnapshotMenuVersion stamps a new draft snapshot of a restaurant's menu.
func (h *MenuVersionHandler) SnapshotMenuVersion(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Query("restaurant_id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}

	label := c.Query("label")
	var snapshot map[string]interface{}
	if c.Request().Header.ContentLength() != 0 {
		if err := c.BodyParser(&snapshot); err != nil {
			return pmiddleware.RespondError(c, http.StatusBadRequest, err)
		}
	}

	ctx, span := h.startSpan(c.Context(), "SnapshotMenuVersion")
	defer span.End()

	version, err := h.service.SnapshotMenuVersion(ctx, restaurantID, label, snapshot)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusCreated).JSON(version)
}

// GetMenuVersionHistory returns the version history for a restaurant.
func (h *MenuVersionHandler) GetMenuVersionHistory(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Query("restaurant_id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}

	ctx, span := h.startSpan(c.Context(), "GetMenuVersionHistory")
	defer span.End()

	versions, err := h.service.GetMenuVersionHistory(ctx, restaurantID)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": versions})
}

// GetMenuVersion returns a menu version by ID.
func (h *MenuVersionHandler) GetMenuVersion(c *fiber.Ctx) error {
	menuVersionIDStr := c.Params("menuVersionId")
	menuVersionID, err := uuid.Parse(menuVersionIDStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid menu version ID"})
	}

	ctx := c.Context()
	version, err := h.service.GetMenuVersion(ctx, menuVersionID)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.JSON(version)
}

// PublishMenuVersion publishes a menu version.
func (h *MenuVersionHandler) PublishMenuVersion(c *fiber.Ctx) error {
	menuVersionIDStr := c.Params("menuVersionId")
	menuVersionID, err := uuid.Parse(menuVersionIDStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid menu version ID"})
	}

	ctx := c.Context()
	version, err := h.service.PublishMenuVersion(ctx, menuVersionID)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.JSON(version)
}

// PreviewMenuVersion returns a preview of a menu version.
func (h *MenuVersionHandler) PreviewMenuVersion(c *fiber.Ctx) error {
	menuVersionIDStr := c.Params("menuVersionId")
	if menuVersionIDStr == "" {
		menuVersionIDStr = c.Params("id")
	}
	menuVersionID, err := uuid.Parse(menuVersionIDStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid menu version ID"})
	}

	ctx, span := h.startSpan(c.Context(), "PreviewMenuVersion")
	defer span.End()

	preview, err := h.service.PreviewMenuVersion(ctx, menuVersionID)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(preview)
}

// GetInternalMenuSnapshot returns a menu snapshot by query restaurantId.
func (h *MenuVersionHandler) GetInternalMenuSnapshot(c *fiber.Ctx) error {
	restaurantID := c.Query("restaurantId")
	if restaurantID == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "restaurantId is required"})
	}
	ctx, span := h.startSpan(c.Context(), "GetInternalMenuSnapshot")
	defer span.End()
	snapshot, err := h.service.GetMenuSnapshot(ctx, restaurantID)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(snapshot)
}

// GetInternalRestaurantOwner returns the owner reference for a restaurant.
func (h *MenuVersionHandler) GetInternalRestaurantOwner(c *fiber.Ctx) error {
	restaurantID := c.Params("restaurantId")
	ctx, span := h.startSpan(c.Context(), "GetInternalRestaurantOwner")
	defer span.End()
	owner, err := h.service.GetRestaurantOwner(ctx, restaurantID)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(owner)
}

// encodeSnapshot encodes a snapshot map to JSON string.
func encodeSnapshot(snapshot map[string]interface{}) (string, error) {
	bytes, err := json.Marshal(snapshot)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}
