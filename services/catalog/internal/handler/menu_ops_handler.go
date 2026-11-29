package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"com.bhukkad/catalog/internal/service"
)

// MenuOpsHandler exposes bulk menu operations.
type MenuOpsHandler struct {
	menuItemService *service.MenuItemService
	restaurantQuery *service.RestaurantQueryService
}

// NewMenuOpsHandler creates a MenuOps handler.
func NewMenuOpsHandler(menuItemService *service.MenuItemService, restaurantQuery *service.RestaurantQueryService) *MenuOpsHandler {
	return &MenuOpsHandler{
		menuItemService:  menuItemService,
		restaurantQuery:  restaurantQuery,
	}
}

// SetAvailability handles PUT /api/v1/menu/ops/:id/availability.
func (h *MenuOpsHandler) SetAvailability(c *fiber.Ctx) error {
	id, _ := strconv.ParseInt(c.Params("id"), 10, 64)
	var req struct {
		IsAvailable bool `json:"is_available"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}
	item, err := h.menuItemService.Update(c.Context(), id, &service.UpdateMenuItemRequest{IsAvailable: req.IsAvailable})
	if err != nil {
		return writeError(c, 400, "UPDATE_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": item})
}

// ListAvailable handles GET /api/v1/menu/ops/restaurant/:restaurantID/available.
func (h *MenuOpsHandler) ListAvailable(c *fiber.Ctx) error {
	restaurantID, _ := strconv.ParseInt(c.Params("restaurantID"), 10, 64)
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	items, err := h.menuItemService.ListAvailableByRestaurant(c.Context(), restaurantID, offset, limit)
	if err != nil {
		return writeError(c, 400, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": items})
}

// MenuSnapshot handles GET /internal/menu/snapshot.
func (h *MenuOpsHandler) MenuSnapshot(c *fiber.Ctx) error {
	restaurantIDStr := c.Query("restaurant_id")
	if restaurantIDStr == "" {
		return writeError(c, 400, "INVALID_REQUEST", "restaurant_id query parameter required")
	}
	restaurantID, err := strconv.ParseInt(restaurantIDStr, 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid restaurant_id")
	}

	snapshot, err := h.restaurantQuery.MenuSnapshot(c.Context(), restaurantID)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": snapshot})
}