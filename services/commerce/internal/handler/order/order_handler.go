package order

import (
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v2"

	"github.com/bhukkad/commerce/internal/service"
)

// OrderHandler handles order HTTP requests.
type OrderHandler struct {
	orderService *service.OrderService
}

// NewOrderHandler creates a new order handler.
func NewOrderHandler(orderService *service.OrderService) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

// Create handles POST /api/v1/orders.
func (h *OrderHandler) Create(c *fiber.Ctx) error {
	var req service.CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	order, err := h.orderService.CreateOrder(c.Context(), req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CREATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    order,
	})
}

// Get handles GET /api/v1/orders/:id.
func (h *OrderHandler) Get(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	order, err := h.orderService.GetOrder(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    order,
	})
}

// ListByCustomer handles GET /api/v1/orders/customer/:customerID.
func (h *OrderHandler) ListByCustomer(c *fiber.Ctx) error {
	customerID, err := strconv.ParseInt(c.Params("customerID"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid customer ID",
		})
	}
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	orders, err := h.orderService.ListOrdersByCustomer(c.Context(), customerID, offset, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    orders,
	})
}

// UpdateStatus handles PATCH /api/v1/orders/:id/status.
func (h *OrderHandler) UpdateStatus(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	var req struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	if err := h.orderService.UpdateOrderStatus(c.Context(), id, req.Status); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "UPDATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "order status updated",
	})
}

// Cancel handles POST /api/v1/orders/:id/cancel.
func (h *OrderHandler) Cancel(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	if err := h.orderService.CancelOrder(c.Context(), id); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CANCEL_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "order cancelled",
	})
}

// ListByCustomerCursor handles GET /api/v1/orders/cursor.
func (h *OrderHandler) ListByCustomerCursor(c *fiber.Ctx) error {
	customerID, err := strconv.ParseInt(c.Params("customerID"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid customer ID",
		})
	}
	cursor := c.Query("cursor", "")
	limit := c.QueryInt("limit", 20)

	orders, nextCursor, err := h.orderService.ListOrdersByCustomerCursor(c.Context(), customerID, cursor, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success":      true,
		"data":         orders,
		"next_cursor":  nextCursor,
	})
}

// GetDetails handles GET /api/v1/orders/:id/details.
func (h *OrderHandler) GetDetails(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	order, err := h.orderService.GetOrderDetails(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    order,
	})
}

// CreateFromCart handles POST /api/v1/orders/from-cart.
func (h *OrderHandler) CreateFromCart(c *fiber.Ctx) error {
	var req service.CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	// Get customer ID from context
	customerID := c.Locals("customerID")
	if customerID == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error":   "UNAUTHORIZED",
			"message": "authentication required",
		})
	}
	req.CustomerID = customerID.(int64)

	order, err := h.orderService.CreateFromCart(c.Context(), customerID.(int64), req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CREATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    order,
	})
}

// CreateGuestOrder handles POST /api/v1/orders/guest.
func (h *OrderHandler) CreateGuestOrder(c *fiber.Ctx) error {
	var req service.CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	order, err := h.orderService.CreateGuestOrder(c.Context(), req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CREATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    order,
	})
}

// GetInvoice handles GET /api/v1/orders/:id/invoice.
func (h *OrderHandler) GetInvoice(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	invoice, err := h.orderService.GenerateInvoice(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "INVOICE_FAILED",
			"message": err.Error(),
		})
	}

	c.Set("Content-Type", "text/plain")
	c.Set("Content-Disposition", "attachment; filename=invoice_"+strconv.FormatInt(id, 10)+".txt")
	return c.Send(invoice)
}

// CreateDispute handles POST /api/v1/orders/:id/dispute.
func (h *OrderHandler) CreateDispute(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	var req struct {
		Reason string `json:"reason"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	if req.Reason == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "reason is required",
		})
	}

	// Get customer ID from context
	customerID := c.Locals("customerID")
	if customerID == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error":   "UNAUTHORIZED",
			"message": "authentication required",
		})
	}

	dispute, err := h.orderService.CreateDispute(c.Context(), id, customerID.(int64), req.Reason)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "DISPUTE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    dispute,
	})
}

// ListDisputes handles GET /api/v1/admin/disputes.
func (h *OrderHandler) ListDisputes(c *fiber.Ctx) error {
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	disputes, err := h.orderService.ListDisputes(c.Context(), offset, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    disputes,
	})
}

// GetDispute handles GET /api/v1/admin/disputes/:id.
func (h *OrderHandler) GetDispute(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid dispute ID",
		})
	}

	dispute, err := h.orderService.GetDispute(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    dispute,
	})
}

// ResolveDispute handles POST /api/v1/admin/disputes/:id/resolve.
func (h *OrderHandler) ResolveDispute(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid dispute ID",
		})
	}

	var req struct {
		Resolution string `json:"resolution"`
		Refund     bool   `json:"refund"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	if err := h.orderService.ResolveDispute(c.Context(), id, req.Resolution, req.Refund); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "RESOLVE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "dispute resolved",
	})
}

// AutoResolveDisputes handles POST /api/v1/admin/disputes/auto-resolve.
func (h *OrderHandler) AutoResolveDisputes(c *fiber.Ctx) error {
	var req struct {
		MaxAgeDays int `json:"max_age_days"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	if err := h.orderService.AutoResolveDisputes(c.Context(), req.MaxAgeDays); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "AUTO_RESOLVE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "auto resolution completed",
	})
}

// GetCustomerDisputes handles GET /api/v1/customers/disputes.
func (h *OrderHandler) GetCustomerDisputes(c *fiber.Ctx) error {
	customerID := c.Locals("customerID")
	if customerID == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error":   "UNAUTHORIZED",
			"message": "authentication required",
		})
	}

	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	disputes, err := h.orderService.GetCustomerDisputes(c.Context(), customerID.(int64), offset, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    disputes,
	})
}

// CancelOrder handles POST /api/v1/orders/customer/:orderId/cancel.
func (h *OrderHandler) CancelOrder(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("orderId"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	customerID := c.Locals("customerID")
	if customerID == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error":   "UNAUTHORIZED",
			"message": "authentication required",
		})
	}

	if err := h.orderService.CancelOrderByCustomer(c.Context(), id, customerID.(int64)); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CANCEL_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "order cancelled",
	})
}

// GetCustomerOrder handles GET /api/v1/orders/customer/:orderId.
func (h *OrderHandler) GetCustomerOrder(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("orderId"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	order, err := h.orderService.GetOrder(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    order,
	})
}

// GetOrderInvoice handles GET /api/v1/orders/:orderId/invoice.
func (h *OrderHandler) GetOrderInvoice(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("orderId"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	invoice, err := h.orderService.GenerateInvoice(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "INVOICE_FAILED",
			"message": err.Error(),
		})
	}

	c.Set("Content-Type", "text/plain")
	c.Set("Content-Disposition", "attachment; filename=invoice_"+strconv.FormatInt(id, 10)+".txt")
	return c.Send(invoice)
}

// GetOrderTimeline handles GET /api/v1/orders/:orderId/timeline.
func (h *OrderHandler) GetOrderTimeline(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("orderId"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	events, err := h.orderService.GetOrderTimeline(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "TIMELINE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    events,
	})
}

// GetTrackingToken handles POST /api/v1/orders/stream/customer/:orderId/tracking-token.
func (h *OrderHandler) GetTrackingToken(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("orderId"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	token, err := h.orderService.GenerateTrackingToken(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "TOKEN_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"token":   token,
	})
}

// CancelScheduledOrder handles PUT /api/v1/orders/customer/scheduled-orders/:orderId/cancel.
func (h *OrderHandler) CancelScheduledOrder(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("orderId"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	if err := h.orderService.CancelScheduledOrder(c.Context(), id); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CANCEL_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "scheduled order cancelled",
	})
}

// GetDeliveryETA handles GET /api/v1/orders/delivery-truth/:orderId/eta.
func (h *OrderHandler) GetDeliveryETA(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("orderId"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	eta, err := h.orderService.GetDeliveryETA(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"eta":     eta,
	})
}

// GetOrderETA handles GET /api/v1/orders/delivery-truth/:orderId/eta (alias).
func (h *OrderHandler) GetOrderETA(c *fiber.Ctx) error {
	return h.GetDeliveryETA(c)
}

// CancelOrderAlt handles POST /api/v1/orders/:orderId/cancel.
func (h *OrderHandler) CancelOrderAlt(c *fiber.Ctx) error {
	return h.Cancel(c)
}

// GetOrderDetailsAlt handles GET /api/v1/orders/:orderId/details.
func (h *OrderHandler) GetOrderDetailsAlt(c *fiber.Ctx) error {
	return h.GetDetails(c)
}

// UpdateOrderStatusAlt handles POST /api/v1/orders/:orderId/status/:status.
func (h *OrderHandler) UpdateOrderStatusAlt(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("orderId"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	status := c.Params("status")
	if err := h.orderService.UpdateOrderStatus(c.Context(), id, status); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "UPDATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "order status updated",
	})
}

// ReorderAlt handles POST /api/v1/orders/:oid/reorder.
func (h *OrderHandler) ReorderAlt(c *fiber.Ctx) error {
	return h.ReorderAlt(c)
}

// GetTrackingTokenAlt handles POST /api/v1/orders/stream/customer/:orderId/tracking-token.
func (h *OrderHandler) GetTrackingTokenAlt(c *fiber.Ctx) error {
	return h.GetTrackingToken(c)
}

// InviteToGroup handles POST /api/v1/orders/stream/api/v1/customers/group-orders/:groupOrderId/invite.
func (h *OrderHandler) InviteToGroup(c *fiber.Ctx) error {
	groupOrderID, err := strconv.ParseInt(c.Params("groupOrderId"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid group order ID",
		})
	}

	var req struct {
		CustomerIDs []int64 `json:"customer_ids"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	if err := h.orderService.InviteToGroupOrder(c.Context(), groupOrderID, req.CustomerIDs); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVITE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "invitations sent",
	})
}

// PlaceGroupOrder handles POST /api/v1/orders/stream/api/v1/customers/group-orders/:groupOrderId/place.
func (h *OrderHandler) PlaceGroupOrder(c *fiber.Ctx) error {
	groupOrderID, err := strconv.ParseInt(c.Params("groupOrderId"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid group order ID",
		})
	}

	if err := h.orderService.PlaceGroupOrder(c.Context(), groupOrderID); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "PLACE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "group order placed",
	})
}

// SplitBill handles POST /api/v1/orders/stream/api/v1/customers/group-orders/:groupOrderId/split.
func (h *OrderHandler) SplitBill(c *fiber.Ctx) error {
	groupOrderID, err := strconv.ParseInt(c.Params("groupOrderId"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid group order ID",
		})
	}

	var req struct {
		Splits []struct {
			CustomerID int64   `json:"customer_id"`
			Amount     float64 `json:"amount"`
		} `json:"splits"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	if err := h.orderService.SplitGroupOrder(c.Context(), groupOrderID, req.Splits); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "SPLIT_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "bill split successfully",
	})
}

// CancelSubscription handles POST /api/v1/orders/stream/api/v1/customers/subscriptions/:planId/cancel.
func (h *OrderHandler) CancelSubscription(c *fiber.Ctx) error {
	planID, err := strconv.ParseInt(c.Params("planId"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid plan ID",
		})
	}

	if err := h.orderService.CancelSubscription(c.Context(), planID); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CANCEL_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "subscription cancelled",
	})
}

// MarkOrderDelivered handles PUT /api/v1/orders/:orderId/api/v1/orders/delivery/:orderId/delivered.
func (h *OrderHandler) MarkOrderDelivered(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("orderId"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	if err := h.orderService.UpdateOrderStatus(c.Context(), id, "delivered"); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "UPDATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "order marked as delivered",
	})
}

// MarkOrderPickedUp handles PUT /api/v1/orders/:orderId/api/v1/orders/delivery/:orderId/picked-up.
func (h *OrderHandler) MarkOrderPickedUp(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("orderId"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	if err := h.orderService.UpdateOrderStatus(c.Context(), id, "picked_up"); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "UPDATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "order marked as picked up",
	})
}

// AcceptOrder handles PUT /api/v1/orders/:orderId/api/v1/orders/restaurant/:orderId/accept.
func (h *OrderHandler) AcceptOrder(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("orderId"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	if err := h.orderService.UpdateOrderStatus(c.Context(), id, "confirmed"); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "UPDATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "order accepted",
	})
}

// AssignOrderDelivery handles PUT /api/v1/orders/:orderId/api/v1/orders/restaurant/:orderId/assign-delivery.
func (h *OrderHandler) AssignOrderDelivery(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("orderId"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	var req struct {
		AgentID int64 `json:"agent_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	if err := h.orderService.AssignDelivery(c.Context(), id, req.AgentID); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "ASSIGN_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "delivery assigned",
	})
}

// MarkOrderReady handles PUT /api/v1/orders/:orderId/api/v1/orders/restaurant/:orderId/ready.
func (h *OrderHandler) MarkOrderReady(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("orderId"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	if err := h.orderService.UpdateOrderStatus(c.Context(), id, "ready_for_pickup"); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "UPDATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "order marked as ready",
	})
}

// GetKitchenCursor handles GET /api/v1/orders/:orderId/api/v1/orders/restaurant/:restaurantId/cursor.
func (h *OrderHandler) GetKitchenCursor(c *fiber.Ctx) error {
	restaurantID, err := strconv.ParseInt(c.Params("restaurantId"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid restaurant ID",
		})
	}

	cursor := c.Query("cursor", "")
	limit := c.QueryInt("limit", 20)

	orders, nextCursor, err := h.orderService.GetKitchenCursor(c.Context(), restaurantID, cursor, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success":      true,
		"data":         orders,
		"next_cursor":  nextCursor,
	})
}

// GetKitchenQueue handles GET /api/v1/orders/:orderId/api/v1/orders/restaurant/:restaurantId/kitchen-queue.
func (h *OrderHandler) GetKitchenQueue(c *fiber.Ctx) error {
	restaurantID, err := strconv.ParseInt(c.Params("restaurantId"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid restaurant ID",
		})
	}

	queue, err := h.orderService.GetKitchenQueue(c.Context(), restaurantID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "QUEUE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    queue,
	})
}

// GetPendingOrders handles GET /api/v1/orders/:orderId/api/v1/orders/restaurant/:restaurantId/pending.
func (h *OrderHandler) GetPendingOrders(c *fiber.Ctx) error {
	restaurantID, err := strconv.ParseInt(c.Params("restaurantId"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid restaurant ID",
		})
	}

	orders, err := h.orderService.GetPendingOrders(c.Context(), restaurantID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    orders,
	})
}

// GetDeliveryTracking handles GET /api/v1/orders/stream/kitchen/:id.
func (h *OrderHandler) GetDeliveryTracking(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid ID",
		})
	}

	tracking, err := h.orderService.GetDeliveryTracking(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "TRACKING_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    tracking,
	})
}

// GetCustomerTracking handles GET /api/v1/orders/stream/customer/:id.
func (h *OrderHandler) GetCustomerTracking(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid ID",
		})
	}

	tracking, err := h.orderService.GetCustomerTracking(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "TRACKING_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    tracking,
	})
}

// GetRiderTracking handles GET /api/v1/orders/stream/rider.
func (h *OrderHandler) GetRiderTracking(c *fiber.Ctx) error {
	riderID := c.Query("rider_id")
	if riderID == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "rider_id query parameter required",
		})
	}

	tracking, err := h.orderService.GetRiderTracking(c.Context(), riderID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "TRACKING_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    tracking,
	})
}

// GetCustomerToken handles GET /api/v1/orders/stream/customer-token/:token.
func (h *OrderHandler) GetCustomerToken(c *fiber.Ctx) error {
	token := c.Params("token")
	if token == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "token parameter required",
		})
	}

	data, err := h.orderService.GetCustomerByToken(c.Context(), token)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    data,
	})
}

// CreateCustomerOrder handles POST /api/v1/customers/:id/orders.
func (h *OrderHandler) CreateCustomerOrder(c *fiber.Ctx) error {
	customerID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid customer ID",
		})
	}

	var req struct {
		RestaurantID int64                            `json:"restaurant_id"`
		Items        []service.CreateOrderItemRequest `json:"items"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	order, err := h.orderService.CreateOrder(c.Context(), service.CreateRequest{
		CustomerID:   customerID,
		RestaurantID: req.RestaurantID,
		Items:        req.Items,
	})
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CREATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    order,
	})
}

// GetCustomerOrders handles GET /api/v1/customers/:id/orders.
func (h *OrderHandler) GetCustomerOrders(c *fiber.Ctx) error {
	customerID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid customer ID",
		})
	}

	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	orders, err := h.orderService.ListOrdersByCustomer(c.Context(), customerID, offset, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    orders,
	})
}

// UpdateOrderStatusCustomer handles POST /api/v1/orders/:id/status/:status.
func (h *OrderHandler) UpdateOrderStatusCustomer(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	status := c.Params("status")
	if err := h.orderService.UpdateOrderStatus(c.Context(), id, status); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "UPDATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "order status updated",
	})
}

// ReorderCustomer handles POST /api/v1/orders/customer/:id/reorder/:oid.
func (h *OrderHandler) ReorderCustomer(c *fiber.Ctx) error {
	orderID, err := strconv.ParseInt(c.Params("oid"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	customerID := c.Locals("customerID")
	if customerID == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error":   "UNAUTHORIZED",
			"message": "authentication required",
		})
	}

	order, err := h.orderService.Reorder(c.Context(), orderID, customerID.(int64))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "REORDER_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    order,
	})
}

// GetGroupOrder handles GET /api/v1/customers/group-orders/:gid.
func (h *OrderHandler) GetGroupOrder(c *fiber.Ctx) error {
	groupOrderID, err := strconv.ParseInt(c.Params("gid"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid group order ID",
		})
	}

	groupOrder, err := h.orderService.GetGroupOrder(c.Context(), groupOrderID)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    groupOrder,
	})
}

// CreateCustomerOrderAlt handles POST /api/v1/orders/customer/create.
func (h *OrderHandler) CreateCustomerOrderAlt(c *fiber.Ctx) error {
	var req service.CreateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	customerID := c.Locals("customerID")
	if customerID == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error":   "UNAUTHORIZED",
			"message": "authentication required",
		})
	}
	req.CustomerID = customerID.(int64)

	order, err := h.orderService.CreateOrder(c.Context(), req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CREATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    order,
	})
}

// GetCreateJob handles GET /api/v1/orders/customer/create/jobs/:id.
func (h *OrderHandler) GetCreateJob(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid job ID",
		})
	}

	job, err := h.orderService.GetCreateJob(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    job,
	})
}

// GetMyOrders handles GET /api/v1/orders/customer/my-orders.
func (h *OrderHandler) GetMyOrders(c *fiber.Ctx) error {
	customerID := c.Locals("customerID")
	if customerID == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error":   "UNAUTHORIZED",
			"message": "authentication required",
		})
	}

	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	orders, err := h.orderService.ListOrdersByCustomer(c.Context(), customerID.(int64), offset, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    orders,
	})
}

// GetMyOrdersCursor handles GET /api/v1/orders/customer/my-orders/cursor.
func (h *OrderHandler) GetMyOrdersCursor(c *fiber.Ctx) error {
	customerID := c.Locals("customerID")
	if customerID == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error":   "UNAUTHORIZED",
			"message": "authentication required",
		})
	}

	cursor := c.Query("cursor", "")
	limit := c.QueryInt("limit", 20)

	orders, nextCursor, err := h.orderService.ListOrdersByCustomerCursor(c.Context(), customerID.(int64), cursor, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success":      true,
		"data":         orders,
		"next_cursor":  nextCursor,
	})
}

// CancelMyOrder handles POST /api/v1/orders/customer/:id/cancel.
func (h *OrderHandler) CancelMyOrder(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	customerID := c.Locals("customerID")
	if customerID == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error":   "UNAUTHORIZED",
			"message": "authentication required",
		})
	}

	if err := h.orderService.CancelOrderByCustomer(c.Context(), id, customerID.(int64)); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CANCEL_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "order cancelled",
	})
}

// TrackMyOrder handles GET /api/v1/orders/customer/track/:id.
func (h *OrderHandler) TrackMyOrder(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	tracking, err := h.orderService.TrackOrder(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    tracking,
	})
}

// GetScheduledOrders handles GET /api/v1/orders/customer/scheduled-orders.
func (h *OrderHandler) GetScheduledOrders(c *fiber.Ctx) error {
	customerID := c.Locals("customerID")
	if customerID == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error":   "UNAUTHORIZED",
			"message": "authentication required",
		})
	}

	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	orders, err := h.orderService.GetScheduledOrders(c.Context(), customerID.(int64), offset, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    orders,
	})
}

// GetScheduledOrdersCursor handles GET /api/v1/orders/customer/scheduled-orders/cursor.
func (h *OrderHandler) GetScheduledOrdersCursor(c *fiber.Ctx) error {
	customerID := c.Locals("customerID")
	if customerID == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error":   "UNAUTHORIZED",
			"message": "authentication required",
		})
	}

	cursor := c.Query("cursor", "")
	limit := c.QueryInt("limit", 20)

	orders, nextCursor, err := h.orderService.GetScheduledOrdersCursor(c.Context(), customerID.(int64), cursor, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success":      true,
		"data":         orders,
		"next_cursor":  nextCursor,
	})
}

// GetScheduledOrders handles GET /api/v1/orders/customer/scheduled-orders.
// GetScheduledOrdersCursor handles GET /api/v1/orders/customer/scheduled-orders/cursor.
// GetOrderBatch handles GET /api/v1/orders/customer/batch.
func (h *OrderHandler) GetOrderBatch(c *fiber.Ctx) error {
	customerID := c.Locals("customerID")
	if customerID == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error":   "UNAUTHORIZED",
			"message": "authentication required",
		})
	}

	ids := c.Query("ids")
	if ids == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "ids query parameter required",
		})
	}

	orders, err := h.orderService.GetOrdersByIDs(c.Context(), customerID.(int64), ids)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    orders,
	})
}

// CreateOrderBatch handles POST /api/v1/orders/customer/create-batch.
func (h *OrderHandler) CreateOrderBatch(c *fiber.Ctx) error {
	var req struct {
		Orders []service.CreateRequest `json:"orders"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	customerID := c.Locals("customerID")
	if customerID == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error":   "UNAUTHORIZED",
			"message": "authentication required",
		})
	}

	for i := range req.Orders {
		req.Orders[i].CustomerID = customerID.(int64)
	}

	orders, err := h.orderService.CreateOrderBatch(c.Context(), req.Orders)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CREATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    orders,
	})
}

// CancelScheduledOrderAlt handles PUT /api/v1/orders/customer/scheduled-orders/:id/cancel.
func (h *OrderHandler) CancelScheduledOrderAlt(c *fiber.Ctx) error {
	return h.CancelScheduledOrder(c)
}

// GetOrderStats handles GET /api/v1/orders/customer/stats.
func (h *OrderHandler) GetOrderStats(c *fiber.Ctx) error {
	customerID := c.Locals("customerID")
	if customerID == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error":   "UNAUTHORIZED",
			"message": "authentication required",
		})
	}

	stats, err := h.orderService.GetOrderStats(c.Context(), customerID.(int64))
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "STATS_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    stats,
	})
}

// CancelScheduledOrder handles PUT /api/v1/orders/customer/scheduled-orders/:id/cancel.
// GetOrderStats handles GET /api/v1/orders/customer/stats.
// CancelScheduledOrderAlt handles PUT /api/v1/orders/customer/scheduled-orders/:id/cancel.
// GetOrderStats handles GET /api/v1/orders/customer/stats.
// CancelScheduledOrder handles PUT /api/v1/orders/customer/scheduled-orders/:id/cancel.
// GetOrderStats handles GET /api/v1/orders/customer/stats.
// CancelScheduledOrder handles PUT /api/v1/orders/customer/scheduled-orders/:id/cancel.
// GetOrderStats handles GET /api/v1/orders/customer/stats.
