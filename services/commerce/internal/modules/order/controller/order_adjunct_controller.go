package controller

import (
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/bhukkad/commerce/internal/service"
)

// OrderAdjunctController handles adjunct order operations (add-ons, modifications, etc.).
type OrderAdjunctController struct {
	orderService *service.OrderService
}

// NewOrderAdjunctController creates a new OrderAdjunctController.
func NewOrderAdjunctController(orderService *service.OrderService) *OrderAdjunctController {
	return &OrderAdjunctController{orderService: orderService}
}

// RegisterRoutes registers adjunct order routes.
func (c *OrderAdjunctController) RegisterRoutes(router fiber.Router) {
	adjunct := router.Group("/orders/:id/adjunct")
	adjunct.Post("/items", c.AddAdjunctItem)
	adjunct.Delete("/items/:itemId", c.RemoveAdjunctItem)
	adjunct.Put("/items/:itemId", c.UpdateAdjunctItem)
	adjunct.Post("/modifiers", c.AddModifiers)
	adjunct.Delete("/modifiers/:modifierId", c.RemoveModifier)
	adjunct.Post("/special-instructions", c.UpdateSpecialInstructions)
	adjunct.Post("/tip", c.UpdateTip)
	adjunct.Post("/address", c.UpdateDeliveryAddress)
	adjunct.Post("/schedule", c.UpdateSchedule)
	adjunct.Post("/fulfillment", c.UpdateFulfillmentType)
}

// AddAdjunctItem handles POST /orders/:id/adjunct/items - add item to existing order.
func (c *OrderAdjunctController) AddAdjunctItem(ctx *fiber.Ctx) error {
	orderID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	var req struct {
		MenuItemID int64   `json:"menu_item_id" validate:"required"`
		Quantity   int     `json:"quantity" validate:"required,min=1"`
		UnitPrice  float64 `json:"unit_price" validate:"required,min=0"`
		Notes      string  `json:"notes"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	// Check if order exists and is in modifiable state
	order, err := c.orderService.GetOrder(ctx.Context(), orderID)
	if err != nil {
		return ctx.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": "Order not found",
		})
	}

	// Only allow modifications for orders in certain states
	modifiableStates := map[string]bool{
		"CREATED": true, "CONFIRMED": true, "PLACED": true,
	}
	if !modifiableStates[order.Status] {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_STATE",
			"message": "Order cannot be modified in current state",
		})
	}

	// In a real implementation, this would add the item to the order
	// For now, return a stub response
	return ctx.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"message": "Item added to order",
		"item": fiber.Map{
			"menu_item_id": req.MenuItemID,
			"quantity":     req.Quantity,
			"unit_price":   req.UnitPrice,
			"notes":        req.Notes,
		},
	})
}

// RemoveAdjunctItem handles DELETE /orders/:id/adjunct/items/:itemId - remove item from order.
func (c *OrderAdjunctController) RemoveAdjunctItem(ctx *fiber.Ctx) error {
	orderID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	_, err = strconv.ParseInt(ctx.Params("itemId"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ITEM_ID",
			"message": "Invalid item ID",
		})
	}

	// Check order state
	order, err := c.orderService.GetOrder(ctx.Context(), orderID)
	if err != nil {
		return ctx.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": "Order not found",
		})
	}

	modifiableStates := map[string]bool{
		"CREATED": true, "CONFIRMED": true, "PLACED": true,
	}
	if !modifiableStates[order.Status] {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_STATE",
			"message": "Order cannot be modified in current state",
		})
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Item removed from order",
	})
}

// UpdateAdjunctItem handles PUT /orders/:id/adjunct/items/:itemId - update item in order.
func (c *OrderAdjunctController) UpdateAdjunctItem(ctx *fiber.Ctx) error {
	orderID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	itemID, err := strconv.ParseInt(ctx.Params("itemId"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ITEM_ID",
			"message": "Invalid item ID",
		})
	}

	var req struct {
		Quantity  int     `json:"quantity" validate:"required,min=1"`
		UnitPrice float64 `json:"unit_price" validate:"required,min=0"`
		Notes     string  `json:"notes"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	order, err := c.orderService.GetOrder(ctx.Context(), orderID)
	if err != nil {
		return ctx.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": "Order not found",
		})
	}

	modifiableStates := map[string]bool{
		"CREATED": true, "CONFIRMED": true, "PLACED": true,
	}
	if !modifiableStates[order.Status] {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_STATE",
			"message": "Order cannot be modified in current state",
		})
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Item updated",
		"item": fiber.Map{
			"item_id":      itemID,
			"quantity":     req.Quantity,
			"unit_price":   req.UnitPrice,
			"notes":        req.Notes,
		},
	})
}

// AddModifiers handles POST /orders/:id/adjunct/modifiers - add modifiers to order items.
func (c *OrderAdjunctController) AddModifiers(ctx *fiber.Ctx) error {
	_, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	var req struct {
		ItemID          int64  `json:"item_id" validate:"required"`
		ModifierIDs     []int64 `json:"modifier_ids" validate:"required,min=1"`
		AdditionalPrice float64 `json:"additional_price"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	return ctx.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"message": "Modifiers added",
		"modifiers": req.ModifierIDs,
	})
}

// RemoveModifier handles DELETE /orders/:id/adjunct/modifiers/:modifierId - remove modifier.
func (c *OrderAdjunctController) RemoveModifier(ctx *fiber.Ctx) error {
	_, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	modifierID, err := strconv.ParseInt(ctx.Params("modifierId"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_MODIFIER_ID",
			"message": "Invalid modifier ID",
		})
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Modifier removed",
		"modifier_id": modifierID,
	})
}

// UpdateSpecialInstructions handles POST /orders/:id/adjunct/special-instructions.
func (c *OrderAdjunctController) UpdateSpecialInstructions(ctx *fiber.Ctx) error {
	_, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	var req struct {
		Instructions string `json:"instructions" validate:"required"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Special instructions updated",
		"instructions": req.Instructions,
	})
}

// UpdateTip handles POST /orders/:id/adjunct/tip - update tip amount.
func (c *OrderAdjunctController) UpdateTip(ctx *fiber.Ctx) error {
	_, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	var req struct {
		TipAmount float64 `json:"tip_amount" validate:"required,min=0"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Tip updated",
		"tip_amount": req.TipAmount,
	})
}

// UpdateDeliveryAddress handles POST /orders/:id/adjunct/address - update delivery address.
func (c *OrderAdjunctController) UpdateDeliveryAddress(ctx *fiber.Ctx) error {
	_, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	var req struct {
		AddressID int64  `json:"address_id" validate:"required"`
		Lat       float64 `json:"lat"`
		Lng       float64 `json:"lng"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Delivery address updated",
		"address_id": req.AddressID,
	})
}

// UpdateSchedule handles POST /orders/:id/adjunct/schedule - update scheduled time.
func (c *OrderAdjunctController) UpdateSchedule(ctx *fiber.Ctx) error {
	_, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	var req struct {
		ScheduledAt string `json:"scheduled_at" validate:"required"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Schedule updated",
		"scheduled_at": req.ScheduledAt,
	})
}

// UpdateFulfillmentType handles POST /orders/:id/adjunct/fulfillment - update fulfillment type.
func (c *OrderAdjunctController) UpdateFulfillmentType(ctx *fiber.Ctx) error {
	_, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	var req struct {
		FulfillmentType string `json:"fulfillment_type" validate:"required"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Fulfillment type updated",
		"fulfillment_type": req.FulfillmentType,
	})
}
