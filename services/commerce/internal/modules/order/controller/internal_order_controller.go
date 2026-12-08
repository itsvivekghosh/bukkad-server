package controller

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/bhukkad/commerce/internal/service"
)

// InternalOrderController handles internal order APIs (service-to-service).
type InternalOrderController struct {
	orderService *service.OrderService
}

// NewInternalOrderController creates a new InternalOrderController.
func NewInternalOrderController(orderService *service.OrderService) *InternalOrderController {
	return &InternalOrderController{orderService: orderService}
}

// RegisterRoutes registers internal order routes.
func (c *InternalOrderController) RegisterRoutes(router fiber.Router) {
	internal := router.Group("/internal/orders")
	internal.Get("/:id", c.GetOrder)
	internal.Get("/:id/details", c.GetOrderDetails)
	internal.Post("/batch", c.GetOrdersBatch)
	internal.Post("/:id/validate", c.ValidateOrder)
	internal.Post("/:id/price", c.CalculatePrice)
	internal.Get("/customer/:customerId", c.GetCustomerOrders)
	internal.Get("/restaurant/:restaurantId", c.GetRestaurantOrders)
	internal.Post("/:id/events", c.EmitOrderEvent)
	internal.Get("/:id/state", c.GetOrderState)
	internal.Patch("/:id/state", c.UpdateOrderState)
}

// GetOrder handles GET /internal/orders/:id - get order for internal services.
func (c *InternalOrderController) GetOrder(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	order, err := c.orderService.GetOrder(ctx.Context(), id)
	if err != nil {
		return ctx.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": err.Error(),
		})
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    order,
	})
}

// GetOrderDetails handles GET /internal/orders/:id/details - get order with items.
func (c *InternalOrderController) GetOrderDetails(ctx *fiber.Ctx) error {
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

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    order,
	})
}

// GetOrdersBatch handles POST /internal/orders/batch - get multiple orders by IDs.
func (c *InternalOrderController) GetOrdersBatch(ctx *fiber.Ctx) error {
	var req struct {
		OrderIDs []int64 `json:"order_ids" validate:"required,min=1"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	orders := make([]fiber.Map, 0, len(req.OrderIDs))
	for _, id := range req.OrderIDs {
		order, err := c.orderService.GetOrder(ctx.Context(), id)
		if err == nil && order != nil {
			orders = append(orders, fiber.Map{
				"id":             order.ID,
				"customer_id":    order.CustomerID,
				"restaurant_id":  order.RestaurantID,
				"status":         order.Status,
				"total_amount":   order.TotalAmount,
				"currency":       order.Currency,
				"order_number":   order.OrderNumber,
				"created_at":     order.CreatedAt,
			})
		}
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    orders,
	})
}

// ValidateOrder handles POST /internal/orders/:id/validate - validate order for processing.
func (c *InternalOrderController) ValidateOrder(ctx *fiber.Ctx) error {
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

	// Perform validation checks
	valid := true
	issues := []string{}

	if order.Status != "CREATED" && order.Status != "CONFIRMED" {
		valid = false
		issues = append(issues, "Order not in valid state for processing")
	}

	if len(order.Items) == 0 {
		valid = false
		issues = append(issues, "Order has no items")
	}

	if order.TotalAmount <= 0 {
		valid = false
		issues = append(issues, "Order total amount is invalid")
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"order_id": id,
			"valid":    valid,
			"issues":   issues,
		},
	})
}

// CalculatePrice handles POST /internal/orders/:id/price - calculate order price.
func (c *InternalOrderController) CalculatePrice(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	var req struct {
		CouponCode    string  `json:"coupon_code"`
		WalletAmount  float64 `json:"wallet_amount"`
		TipAmount     float64 `json:"tip_amount"`
		DeliveryFee   float64 `json:"delivery_fee"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	order, err := c.orderService.GetOrderDetails(ctx.Context(), id)
	if err != nil {
		return ctx.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": err.Error(),
		})
	}

	// Calculate price breakdown
	subtotal := order.Subtotal
	deliveryFee := req.DeliveryFee
	if deliveryFee == 0 {
		deliveryFee = order.DeliveryFee
	}
	taxAmount := order.TaxAmount
	discountAmount := order.DiscountAmount
	walletAmount := req.WalletAmount
	tipAmount := req.TipAmount
	total := subtotal + deliveryFee + taxAmount - discountAmount - walletAmount + tipAmount

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"order_id":       id,
			"subtotal":       subtotal,
			"delivery_fee":   deliveryFee,
			"tax_amount":     taxAmount,
			"discount":       discountAmount,
			"wallet_amount":  walletAmount,
			"tip_amount":     tipAmount,
			"total":          total,
			"currency":       order.Currency,
		},
	})
}

// GetCustomerOrders handles GET /internal/orders/customer/:customerId - get orders for customer.
func (c *InternalOrderController) GetCustomerOrders(ctx *fiber.Ctx) error {
	customerID, err := strconv.ParseInt(ctx.Params("customerId"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_CUSTOMER_ID",
			"message": "Invalid customer ID",
		})
	}

	limit := ctx.QueryInt("limit", 20)
	offset := ctx.QueryInt("offset", 0)
	_ = ctx.Query("status", "") // status filter not implemented yet

	orders, err := c.orderService.ListOrdersByCustomer(ctx.Context(), customerID, offset, limit)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    orders,
		"meta": fiber.Map{
			"customer_id": customerID,
			"limit":       limit,
			"offset":      offset,
		},
	})
}

// GetRestaurantOrders handles GET /internal/orders/restaurant/:restaurantId - get orders for restaurant.
func (c *InternalOrderController) GetRestaurantOrders(ctx *fiber.Ctx) error {
	restaurantID, err := strconv.ParseInt(ctx.Params("restaurantId"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_RESTAURANT_ID",
			"message": "Invalid restaurant ID",
		})
	}

	limit := ctx.QueryInt("limit", 50)
	offset := ctx.QueryInt("offset", 0)
	_ = ctx.Query("status", "") // status filter not implemented yet

	orders, err := c.orderService.GetPendingOrders(ctx.Context(), restaurantID)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	// Filter by limit/offset
	if offset < len(orders) {
		end := offset + limit
		if end > len(orders) {
			end = len(orders)
		}
		orders = orders[offset:end]
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    orders,
		"meta": fiber.Map{
			"restaurant_id": restaurantID,
			"limit":         limit,
			"offset":        offset,
		},
	})
}

// EmitOrderEvent handles POST /internal/orders/:id/events - emit order event for internal services.
func (c *InternalOrderController) EmitOrderEvent(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	var req struct {
		EventType string                 `json:"event_type" validate:"required"`
		Payload   map[string]interface{} `json:"payload"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	// In a real implementation, this would publish to event bus
	return ctx.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"message": "Event emitted",
		"event_id": "EVT-" + strconv.FormatInt(id, 10) + "-" + strconv.FormatInt(time.Now().UnixNano(), 10),
		"event_type": req.EventType,
	})
}

// GetOrderState handles GET /internal/orders/:id/state - get order state machine state.
func (c *InternalOrderController) GetOrderState(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	order, err := c.orderService.GetOrder(ctx.Context(), id)
	if err != nil {
		return ctx.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": err.Error(),
		})
	}

	// Define valid transitions
	validTransitions := map[string][]string{
		"CREATED":          {"CONFIRMED", "CANCELLED"},
		"CONFIRMED":        {"PLACED", "CANCELLED"},
		"PLACED":           {"PREPARING", "CANCELLED"},
		"PREPARING":        {"READY_FOR_PICKUP", "CANCELLED"},
		"READY_FOR_PICKUP": {"OUT_FOR_DELIVERY", "CANCELLED"},
		"OUT_FOR_DELIVERY": {"DELIVERED", "FAILED"},
		"DELIVERED":        {"REFUNDED"},
		"CANCELLED":        {},
		"REFUNDED":         {},
		"FAILED":           {"CANCELLED"},
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"order_id":            id,
			"current_state":       order.Status,
			"valid_transitions":   validTransitions[order.Status],
			"is_terminal":         len(validTransitions[order.Status]) == 0,
		},
	})
}

// UpdateOrderState handles PATCH /internal/orders/:id/state - update order state (with validation).
func (c *InternalOrderController) UpdateOrderState(ctx *fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	var req struct {
		NewState string `json:"new_state" validate:"required"`
		Force    bool   `json:"force"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	order, err := c.orderService.GetOrder(ctx.Context(), id)
	if err != nil {
		return ctx.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": err.Error(),
		})
	}

	// Validate transition
	validTransitions := map[string][]string{
		"CREATED":          {"CONFIRMED", "CANCELLED"},
		"CONFIRMED":        {"PLACED", "CANCELLED"},
		"PLACED":           {"PREPARING", "CANCELLED"},
		"PREPARING":        {"READY_FOR_PICKUP", "CANCELLED"},
		"READY_FOR_PICKUP": {"OUT_FOR_DELIVERY", "CANCELLED"},
		"OUT_FOR_DELIVERY": {"DELIVERED", "FAILED"},
		"DELIVERED":        {"REFUNDED"},
		"CANCELLED":        {},
		"REFUNDED":         {},
		"FAILED":           {"CANCELLED"},
	}

	allowed := false
	for _, s := range validTransitions[order.Status] {
		if s == req.NewState {
			allowed = true
			break
		}
	}

	if !allowed && !req.Force {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_TRANSITION",
			"message": "Invalid state transition",
			"current": order.Status,
			"requested": req.NewState,
			"allowed": validTransitions[order.Status],
		})
	}

	if err := c.orderService.UpdateOrderStatus(ctx.Context(), id, req.NewState); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "UPDATE_FAILED",
			"message": err.Error(),
		})
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "Order state updated",
		"order_id": id,
		"previous_state": order.Status,
		"new_state": req.NewState,
	})
}