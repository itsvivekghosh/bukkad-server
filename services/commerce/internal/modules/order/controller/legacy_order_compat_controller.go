package controller

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/bhukkad/commerce/internal/entity"
	"github.com/bhukkad/commerce/internal/service"
)

// LegacyOrderCompatController provides backward compatibility for legacy order APIs.
// Maps legacy endpoints to current implementation.
type LegacyOrderCompatController struct {
	orderService *service.OrderService
}

// NewLegacyOrderCompatController creates a new LegacyOrderCompatController.
func NewLegacyOrderCompatController(orderService *service.OrderService) *LegacyOrderCompatController {
	return &LegacyOrderCompatController{orderService: orderService}
}

// RegisterRoutes registers legacy compatibility routes.
func (c *LegacyOrderCompatController) RegisterRoutes(router fiber.Router) {
	legacy := router.Group("/legacy/orders")
	legacy.Post("/", c.CreateLegacyOrder)
	legacy.Get("/:id", c.GetLegacyOrder)
	legacy.Put("/:id", c.UpdateLegacyOrder)
	legacy.Delete("/:id", c.CancelLegacyOrder)
	legacy.Get("/:id/history", c.GetLegacyOrderHistory)
	legacy.Post("/:id/refund", c.RequestLegacyRefund)
	legacy.Post("/batch", c.CreateLegacyOrderBatch)
}

// CreateLegacyOrder handles POST /legacy/orders - legacy order creation format.
func (c *LegacyOrderCompatController) CreateLegacyOrder(ctx *fiber.Ctx) error {
	var req struct {
		UserID        int64   `json:"user_id" validate:"required"`
		RestaurantID  int64   `json:"restaurant_id" validate:"required"`
		Items         []LegacyOrderItem `json:"items" validate:"required,min=1"`
		AddressID     int64   `json:"address_id"`
		Instructions  string  `json:"instructions"`
		CouponCode    string  `json:"coupon_code"`
		PaymentMethod string  `json:"payment_method"`
		WalletAmount  float64 `json:"wallet_amount"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	// Convert legacy format to current format
	items := make([]service.CreateOrderItemRequest, len(req.Items))
	for i, item := range req.Items {
		items[i] = service.CreateOrderItemRequest{
			MenuItemID: item.ItemID,
			Quantity:   item.Qty,
			UnitPrice:  item.Price,
		}
	}

	order, err := c.orderService.CreateOrder(ctx.Context(), service.CreateRequest{
		CustomerID:   req.UserID,
		RestaurantID: req.RestaurantID,
		Items:        items,
	})
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CREATE_FAILED",
			"message": err.Error(),
		})
	}

	// Return legacy response format
	return ctx.Status(http.StatusCreated).JSON(fiber.Map{
		"order_id":     order.ID,
		"order_number": order.OrderNumber,
		"status":       order.Status,
		"total":        order.TotalAmount,
		"currency":     order.Currency,
		"created_at":   order.CreatedAt,
	})
}

// GetLegacyOrder handles GET /legacy/orders/:id - legacy order retrieval format.
func (c *LegacyOrderCompatController) GetLegacyOrder(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	order, err := c.orderService.GetOrderDetails(ctx.Context(), id)
	if err != nil {
		return ctx.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": err.Error(),
		})
	}

	// Return legacy response format
	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"order_id":       order.ID,
		"order_number":   order.OrderNumber,
		"user_id":        order.CustomerID,
		"restaurant_id":  order.RestaurantID,
		"status":         order.Status,
		"subtotal":       order.Subtotal,
		"tax":            order.TaxAmount,
		"delivery_fee":   order.DeliveryFee,
		"discount":       order.DiscountAmount,
		"total":          order.TotalAmount,
		"currency":       order.Currency,
		"items":          convertLegacyItems(order.Items),
		"created_at":     order.CreatedAt,
		"updated_at":     order.UpdatedAt,
	})
}

// UpdateLegacyOrder handles PUT /legacy/orders/:id - legacy order update.
func (c *LegacyOrderCompatController) UpdateLegacyOrder(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	var req struct {
		Status       string  `json:"status"`
		Instructions string  `json:"instructions"`
		AddressID    int64   `json:"address_id"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	if req.Status != "" {
		if err := c.orderService.UpdateOrderStatus(ctx.Context(), id, req.Status); err != nil {
			return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
				"error":   "UPDATE_FAILED",
				"message": err.Error(),
			})
		}
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Order updated successfully",
	})
}

// CancelLegacyOrder handles DELETE /legacy/orders/:id - legacy order cancellation.
func (c *LegacyOrderCompatController) CancelLegacyOrder(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	if err := c.orderService.CancelOrder(ctx.Context(), id); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CANCEL_FAILED",
			"message": err.Error(),
		})
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Order cancelled successfully",
	})
}

// GetLegacyOrderHistory handles GET /legacy/orders/:id/history - legacy timeline format.
func (c *LegacyOrderCompatController) GetLegacyOrderHistory(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	events, err := c.orderService.GetOrderTimeline(ctx.Context(), id)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "HISTORY_FAILED",
			"message": err.Error(),
		})
	}

	// Convert to legacy format
	history := make([]fiber.Map, len(events))
	for i, event := range events {
		history[i] = fiber.Map{
			"event_id":   event.ID,
			"order_id":   event.OrderID,
			"event_type": event.EventType,
			"status":     event.Status,
			"message":    event.Message,
			"timestamp":  event.CreatedAt,
		}
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"order_id": id,
		"history":  history,
	})
}

// RequestLegacyRefund handles POST /legacy/orders/:id/refund - legacy refund request.
func (c *LegacyOrderCompatController) RequestLegacyRefund(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	var req struct {
		Reason string  `json:"reason" validate:"required"`
		Amount float64 `json:"amount"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	// In a real implementation, this would call a refund service
	// For now, return a stub response
	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"refund_id":     "REF-" + strconv.FormatInt(id, 10) + "-" + strconv.FormatInt(time.Now().UnixNano(), 10),
		"order_id":      id,
		"status":        "PENDING",
		"requested_at":  time.Now(),
	})
}

// CreateLegacyOrderBatch handles POST /legacy/orders/batch - legacy batch order creation.
func (c *LegacyOrderCompatController) CreateLegacyOrderBatch(ctx *fiber.Ctx) error {
	var reqs []struct {
		UserID       int64             `json:"user_id" validate:"required"`
		RestaurantID int64             `json:"restaurant_id" validate:"required"`
		Items        []LegacyOrderItem `json:"items" validate:"required,min=1"`
	}
	
	if err := ctx.BodyParser(&reqs); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	createReqs := make([]service.CreateRequest, len(reqs))
	for i, req := range reqs {
		items := make([]service.CreateOrderItemRequest, len(req.Items))
		for j, item := range req.Items {
			items[j] = service.CreateOrderItemRequest{
				MenuItemID: item.ItemID,
				Quantity:   item.Qty,
				UnitPrice:  item.Price,
			}
		}
		createReqs[i] = service.CreateRequest{
			CustomerID:   req.UserID,
			RestaurantID: req.RestaurantID,
			Items:        items,
		}
	}

	orders, err := c.orderService.CreateOrderBatch(ctx.Context(), createReqs)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "BATCH_CREATE_FAILED",
			"message": err.Error(),
		})
	}

	// Return legacy batch response
	responses := make([]fiber.Map, len(orders))
	for i, order := range orders {
		responses[i] = fiber.Map{
			"order_id":     order.ID,
			"order_number": order.OrderNumber,
			"status":       order.Status,
			"total":        order.TotalAmount,
		}
	}

	return ctx.Status(http.StatusCreated).JSON(fiber.Map{
		"orders": responses,
	})
}

// LegacyOrderItem represents a legacy order item format.
type LegacyOrderItem struct {
	ItemID int64   `json:"item_id" validate:"required"`
	Qty    int     `json:"qty" validate:"required,min=1"`
	Price  float64 `json:"price" validate:"required,min=0"`
}

// convertLegacyItems converts order items to legacy format.
func convertLegacyItems(items []*entity.OrderItem) []fiber.Map {
	result := make([]fiber.Map, len(items))
	for i, item := range items {
		result[i] = fiber.Map{
			"item_id":   item.MenuItemID,
			"name":      item.ItemName,
			"qty":       item.Quantity,
			"price":     item.UnitPrice,
			"total":     item.TotalPrice,
		}
	}
	return result
}

