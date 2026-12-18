package handler

import (
	"context"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"net/http"
	"strconv"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/platform/authz"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/trace"
)

// InventoryServiceInterface defines the subset of CatalogServiceInterface used by InventoryHandler.
type InventoryServiceInterface interface {
	GetInventory(ctx context.Context, menuItemID uuid.UUID) (*model.Inventory, error)
	UpdateInventory(ctx context.Context, inventory *model.Inventory) error
	ReserveStock(ctx context.Context, menuItemID uuid.UUID, quantity int) error
	ReleaseStock(ctx context.Context, menuItemID uuid.UUID, quantity int) error
	ReserveStockItems(ctx context.Context, items []model.StockReservationItem, ttl time.Duration) error
	ReleaseStockItems(ctx context.Context, items []model.StockReservationItem) error
	ExpireReservations(ctx context.Context) (int, error)
	GetActiveReservations(ctx context.Context, menuItemID uuid.UUID) ([]*model.InventoryReservation, error)
	RaiseInventoryAlert(ctx context.Context, alert *model.InventoryAlert) error
	ListInventoryAlerts(ctx context.Context, menuItemID uuid.UUID) ([]*model.InventoryAlert, error)
	SyncStockReservation(ctx context.Context, menuItemID uuid.UUID) error
}

// InventoryHandler handles inventory-related HTTP endpoints.
type InventoryHandler struct {
	service     InventoryServiceInterface
	authSvc     AuthServiceInterface
	metrics     interface{}
	tracer      trace.Tracer
	authzEngine *authz.PolicyEngine
}

// NewInventoryHandler creates a new InventoryHandler.
func NewInventoryHandler(svc InventoryServiceInterface, authSvc AuthServiceInterface, metrics interface{}, tracer trace.Tracer) *InventoryHandler {
	return &InventoryHandler{
		service: svc,
		authSvc: authSvc,
		metrics: metrics,
		tracer:  tracer,
	}
}

// SetAuthzEngine sets the ABAC policy engine.
func (h *InventoryHandler) SetAuthzEngine(e *authz.PolicyEngine) {
	h.authzEngine = e
}

func (h *InventoryHandler) startSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return tracing.StartSpan(ctx, name)
}

// GetInventory returns inventory for a menu item.
func (h *InventoryHandler) GetInventory(c *fiber.Ctx) error {
	idStr := c.Params("menu_item_id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}

	ctx, span := h.startSpan(c.Context(), "GetInventory")
	defer span.End()

	inventory, err := h.service.GetInventory(ctx, id)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	if inventory == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Inventory not found"})
	}

	return c.Status(http.StatusOK).JSON(inventory)
}

// UpdateInventory updates inventory for a menu item.
func (h *InventoryHandler) UpdateInventory(c *fiber.Ctx) error {
	idStr := c.Params("menu_item_id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}

	var req model.Inventory
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}

	req.MenuItemID = id

	ctx, span := h.startSpan(c.Context(), "UpdateInventory")
	defer span.End()

	if err := h.service.UpdateInventory(ctx, &req); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusOK).JSON(req)
}

// ReserveStock reserves stock for a menu item.
func (h *InventoryHandler) ReserveStock(c *fiber.Ctx) error {
	menuItemIDStr := c.Params("menuItemId")
	menuItemID, err := uuid.Parse(menuItemIDStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid menu item ID"})
	}

	var req struct {
		Quantity int `json:"quantity" validate:"required,gt=0"`
	}
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}

	ctx := c.Context()
	if err := h.service.ReserveStock(ctx, menuItemID, req.Quantity); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.JSON(fiber.Map{"message": "stock reserved"})
}

// ReleaseStock releases reserved stock for a menu item.
func (h *InventoryHandler) ReleaseStock(c *fiber.Ctx) error {
	menuItemIDStr := c.Params("menuItemId")
	menuItemID, err := uuid.Parse(menuItemIDStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid menu item ID"})
	}

	var req struct {
		Quantity int `json:"quantity" validate:"required,gt=0"`
	}
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}

	ctx := c.Context()
	if err := h.service.ReleaseStock(ctx, menuItemID, req.Quantity); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.JSON(fiber.Map{"message": "stock released"})
}

// ReserveStockItems reserves every line of a checkout, all-or-nothing.
func (h *InventoryHandler) ReserveStockItems(c *fiber.Ctx) error {
	var req model.StockReservationRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}

	ttl := 15 * time.Minute
	if raw := c.Query("ttl_seconds"); raw != "" {
		if seconds, err := strconv.Atoi(raw); err == nil && seconds > 0 {
			ttl = time.Duration(seconds) * time.Second
		}
	}

	ctx, span := h.startSpan(c.Context(), "ReserveStockItems")
	defer span.End()

	if err := h.service.ReserveStockItems(ctx, req.Items, ttl); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Stock reserved successfully"})
}

// ReleaseStockItems releases reserved stock for each line.
func (h *InventoryHandler) ReleaseStockItems(c *fiber.Ctx) error {
	var req model.StockReservationRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}

	ctx, span := h.startSpan(c.Context(), "ReleaseStockItems")
	defer span.End()

	if err := h.service.ReleaseStockItems(ctx, req.Items); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Stock released successfully"})
}

// ExpireReservations releases and expires any reservations past their TTL.
func (h *InventoryHandler) ExpireReservations(c *fiber.Ctx) error {
	ctx, span := h.startSpan(c.Context(), "ExpireReservations")
	defer span.End()

	count, err := h.service.ExpireReservations(ctx)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"expired": count})
}

// GetActiveReservations returns the active reservations for a menu item.
func (h *InventoryHandler) GetActiveReservations(c *fiber.Ctx) error {
	menuItemID, err := uuid.Parse(c.Params("menu_item_id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}

	ctx, span := h.startSpan(c.Context(), "GetActiveReservations")
	defer span.End()

	reservations, err := h.service.GetActiveReservations(ctx, menuItemID)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": reservations})
}

// RaiseInventoryAlertHandler raises an inventory alert from query parameters.
func (h *InventoryHandler) RaiseInventoryAlertHandler(c *fiber.Ctx) error {
	menuItemID, err := uuid.Parse(c.Query("menuItemId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}
	currentStock, err := strconv.Atoi(c.Query("currentStock"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid currentStock"})
	}
	threshold, err := strconv.Atoi(c.Query("threshold"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid threshold"})
	}
	ctx, span := h.startSpan(c.Context(), "RaiseInventoryAlert")
	defer span.End()
	alert := &model.InventoryAlert{ID: uuid.New(), MenuItemID: menuItemID, CurrentStock: currentStock, Threshold: threshold, CreatedAt: time.Now()}
	if err := h.service.RaiseInventoryAlert(ctx, alert); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusCreated).JSON(alert)
}

// ListInventoryAlertsHandler lists recent alerts for a menu item.
func (h *InventoryHandler) ListInventoryAlertsHandler(c *fiber.Ctx) error {
	menuItemID, err := uuid.Parse(c.Query("menuItemId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}
	ctx, span := h.startSpan(c.Context(), "ListInventoryAlerts")
	defer span.End()
	alerts, err := h.service.ListInventoryAlerts(ctx, menuItemID)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(alerts)
}

// SyncStockReservationHandler syncs a stock reservation for a menu item.
func (h *InventoryHandler) SyncStockReservationHandler(c *fiber.Ctx) error {
	menuItemID, err := uuid.Parse(c.Params("menuItemId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}
	ctx, span := h.startSpan(c.Context(), "SyncStockReservation")
	defer span.End()
	if err := h.service.SyncStockReservation(ctx, menuItemID); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.SendStatus(http.StatusOK)
}
