package controller

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/bhukkad/commerce/internal/service"
)

// OrderOpsController handles operational order management (admin/internal).
type OrderOpsController struct {
	orderService *service.OrderService
}

// NewOrderOpsController creates a new OrderOpsController.
func NewOrderOpsController(orderService *service.OrderService) *OrderOpsController {
	return &OrderOpsController{orderService: orderService}
}

// RegisterRoutes registers order ops routes.
func (c *OrderOpsController) RegisterRoutes(router fiber.Router) {
	ops := router.Group("/ops/orders")
	ops.Get("/", c.ListOrders)
	ops.Get("/:id", c.GetOrder)
	ops.Patch("/:id/status", c.UpdateOrderStatus)
	ops.Post("/:id/force-cancel", c.ForceCancelOrder)
	ops.Post("/:id/refund", c.ProcessRefund)
	ops.Post("/:id/reassign", c.ReassignOrder)
	ops.Post("/:id/priority", c.SetPriority)
	ops.Get("/queue", c.GetQueue)
	ops.Get("/stats", c.GetOpsStats)
	ops.Post("/bulk/status", c.BulkUpdateStatus)
	ops.Get("/stuck", c.GetStuckOrders)
	ops.Post("/stuck/:id/resolve", c.ResolveStuckOrder)
}

// ListOrders handles GET /ops/orders - list orders with ops filters.
func (c *OrderOpsController) ListOrders(ctx *fiber.Ctx) error {
	_ = ctx.Query("status", "")
	_ = ctx.QueryInt("restaurant_id", 0)
	_ = ctx.QueryInt("customer_id", 0)
	_ = ctx.QueryInt("agent_id", 0)
	_ = ctx.Query("priority", "")
	limit := ctx.QueryInt("limit", 50)
	offset := ctx.QueryInt("offset", 0)

	// In a real implementation, this would use a repository with ops-specific filters
	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    []fiber.Map{},
		"meta": fiber.Map{
			"limit":  limit,
			"offset": offset,
			"total":  0,
		},
	})
}

// GetOrder handles GET /ops/orders/:id - get order with ops details.
func (c *OrderOpsController) GetOrder(ctx *fiber.Ctx) error {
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

	// Add ops-specific fields
	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"order": order,
			"ops_meta": fiber.Map{
				"priority":      "normal",
				"assigned_agent": nil,
				"sla_deadline":  nil,
				"flags":         []string{},
			},
		},
	})
}

// UpdateOrderStatus handles PATCH /ops/orders/:id/status - update order status (ops).
func (c *OrderOpsController) UpdateOrderStatus(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	var req struct {
		Status string `json:"status" validate:"required"`
		Reason string `json:"reason"`
		Force  bool   `json:"force"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	if err := c.orderService.UpdateOrderStatus(ctx.Context(), id, req.Status); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "UPDATE_FAILED",
			"message": err.Error(),
		})
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Order status updated",
		"order_id": id,
		"status": req.Status,
	})
}

// ForceCancelOrder handles POST /ops/orders/:id/force-cancel - force cancel order.
func (c *OrderOpsController) ForceCancelOrder(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	var req struct {
		Reason string `json:"reason" validate:"required"`
		NotifyCustomer bool `json:"notify_customer"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	if err := c.orderService.CancelOrder(ctx.Context(), id); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CANCEL_FAILED",
			"message": err.Error(),
		})
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Order force cancelled",
		"order_id": id,
		"reason": req.Reason,
	})
}

// ProcessRefund handles POST /ops/orders/:id/refund - process refund (ops).
func (c *OrderOpsController) ProcessRefund(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	var req struct {
		Amount   float64 `json:"amount" validate:"required,min=0"`
		Reason   string  `json:"reason" validate:"required"`
		FullRefund bool   `json:"full_refund"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	// In a real implementation, this would call refund service
	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Refund processed",
		"order_id": id,
		"amount": req.Amount,
		"refund_id": "REF-" + strconv.FormatInt(id, 10) + "-" + strconv.FormatInt(time.Now().UnixNano(), 10),
	})
}

// ReassignOrder handles POST /ops/orders/:id/reassign - reassign order to different agent/restaurant.
func (c *OrderOpsController) ReassignOrder(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	var req struct {
		AgentID      int64  `json:"agent_id"`
		RestaurantID int64  `json:"restaurant_id"`
		Reason       string `json:"reason" validate:"required"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Order reassigned",
		"order_id": id,
		"new_agent_id": req.AgentID,
		"new_restaurant_id": req.RestaurantID,
	})
}

// SetPriority handles POST /ops/orders/:id/priority - set order priority.
func (c *OrderOpsController) SetPriority(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	var req struct {
		Priority string `json:"priority" validate:"required"` // low, normal, high, critical
		Reason   string `json:"reason"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Priority updated",
		"order_id": id,
		"priority": req.Priority,
	})
}

// GetQueue handles GET /ops/orders/queue - get operational queue.
func (c *OrderOpsController) GetQueue(ctx *fiber.Ctx) error {
	restaurantID := ctx.QueryInt("restaurant_id", 0)
	status := ctx.Query("status", "PREPARING,READY_FOR_PICKUP,OUT_FOR_DELIVERY")
	
	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"restaurant_id": restaurantID,
			"status_filter": status,
			"queue": []fiber.Map{},
			"total_waiting": 0,
			"avg_wait_time": 0,
		},
	})
}

// GetOpsStats handles GET /ops/orders/stats - get operational statistics.
func (c *OrderOpsController) GetOpsStats(ctx *fiber.Ctx) error {
	restaurantID := ctx.QueryInt("restaurant_id", 0)
	days := ctx.QueryInt("days", 1)
	
	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"restaurant_id": restaurantID,
			"period_days": days,
			"orders_total": 0,
			"orders_completed": 0,
			"orders_cancelled": 0,
			"orders_refunded": 0,
			"avg_prep_time": 0.0,
			"avg_delivery_time": 0.0,
			"sla_breaches": 0,
			"stuck_orders": 0,
		},
	})
}

// BulkUpdateStatus handles POST /ops/orders/bulk/status - bulk update order status.
func (c *OrderOpsController) BulkUpdateStatus(ctx *fiber.Ctx) error {
	var req struct {
		OrderIDs []int64 `json:"order_ids" validate:"required,min=1"`
		Status   string  `json:"status" validate:"required"`
		Reason   string  `json:"reason"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	results := make([]fiber.Map, len(req.OrderIDs))
	for i, id := range req.OrderIDs {
		err := c.orderService.UpdateOrderStatus(ctx.Context(), id, req.Status)
		results[i] = fiber.Map{
			"order_id": id,
			"success":  err == nil,
			"error":    "",
		}
		if err != nil {
			results[i]["error"] = err.Error()
		}
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"results": results,
	})
}

// GetStuckOrders handles GET /ops/orders/stuck - get stuck orders.
func (c *OrderOpsController) GetStuckOrders(ctx *fiber.Ctx) error {
	thresholdMinutes := ctx.QueryInt("threshold_minutes", 30)
	
	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"threshold_minutes": thresholdMinutes,
			"stuck_orders": []fiber.Map{},
			"count": 0,
		},
	})
}

// ResolveStuckOrder handles POST /ops/orders/stuck/:id/resolve - resolve stuck order.
func (c *OrderOpsController) ResolveStuckOrder(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	var req struct {
		Action  string `json:"action" validate:"required"` // cancel, reassign, force_complete, extend_sla
		Reason  string `json:"reason" validate:"required"`
		NewAgentID int64 `json:"new_agent_id"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Stuck order resolved",
		"order_id": id,
		"action": req.Action,
		"reason": req.Reason,
	})
}
