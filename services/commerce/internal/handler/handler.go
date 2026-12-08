package handler

import (
	"net/http"
	"strconv"
	"time"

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

// Reorder handles POST /api/v1/orders/:id/reorder.
func (h *OrderHandler) Reorder(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	// Get customer ID from context (in real implementation, from auth)
	customerID := c.Locals("customerID")
	if customerID == nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
			"error":   "UNAUTHORIZED",
			"message": "authentication required",
		})
	}

	order, err := h.orderService.Reorder(c.Context(), id, customerID.(int64))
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

// GetTimeline handles GET /api/v1/orders/:id/timeline.
func (h *OrderHandler) GetTimeline(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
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

// PaymentHandler handles payment HTTP requests.
type PaymentHandler struct {
	paymentService *service.PaymentService
}

// NewPaymentHandler creates a new payment handler.
func NewPaymentHandler(paymentService *service.PaymentService) *PaymentHandler {
	return &PaymentHandler{paymentService: paymentService}
}

// Process handles POST /api/v1/payments.
func (h *PaymentHandler) Process(c *fiber.Ctx) error {
	var req service.PaymentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	payment, err := h.paymentService.ProcessPayment(c.Context(), req.OrderID, req.CustomerID, req.Amount, req.PaymentMethod, req.IdempotencyKey)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "PAYMENT_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    payment,
	})
}

// Get handles GET /api/v1/payments/:id.
func (h *PaymentHandler) Get(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid payment ID",
		})
	}

	payment, err := h.paymentService.GetPayment(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    payment,
	})
}

// GetByOrder handles GET /api/v1/payments/order/:orderID.
func (h *PaymentHandler) GetByOrder(c *fiber.Ctx) error {
	orderID, err := strconv.ParseInt(c.Params("orderID"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	payment, err := h.paymentService.GetPaymentByOrder(c.Context(), orderID)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    payment,
	})
}

// Webhook handles POST /api/v1/payments/webhook.
func (h *PaymentHandler) Webhook(c *fiber.Ctx) error {
	var req struct {
		GatewayOrderID   string `json:"gateway_order_id"`
		GatewayPaymentID string `json:"gateway_payment_id"`
		TargetStatus     string `json:"target_status"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	payment, err := h.paymentService.CompleteWebhookPayment(c.Context(), req.GatewayOrderID, req.GatewayPaymentID, req.TargetStatus)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "WEBHOOK_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    payment,
	})
}

// Refund handles POST /api/v1/payments/:id/refund.
func (h *PaymentHandler) Refund(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid payment ID",
		})
	}

	var req struct {
		Amount float64 `json:"amount"`
		Reason string  `json:"reason"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	payment, err := h.paymentService.RefundPayment(c.Context(), id, req.Amount, req.Reason)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "REFUND_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    payment,
	})
}

// Receipt handles GET /api/v1/payments/:id/receipt.
func (h *PaymentHandler) Receipt(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid payment ID",
		})
	}

	receipt, err := h.paymentService.GetPaymentReceipt(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "RECEIPT_FAILED",
			"message": err.Error(),
		})
	}

	c.Set("Content-Type", "text/plain")
	c.Set("Content-Disposition", "attachment; filename=receipt_"+strconv.FormatInt(id, 10)+".txt")
	return c.Send(receipt)
}

// WalletHandler handles wallet HTTP requests.
type WalletHandler struct {
	walletService *service.WalletService
}

// NewWalletHandler creates a new wallet handler.
func NewWalletHandler(walletService *service.WalletService) *WalletHandler {
	return &WalletHandler{walletService: walletService}
}

// TopUp handles POST /api/v1/wallet/topup.
func (h *WalletHandler) TopUp(c *fiber.Ctx) error {
	var req service.TopUpRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	balance, err := h.walletService.TopUp(c.Context(), req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "TOPUP_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    balance,
	})
}

// Get handles GET /api/v1/wallet.
func (h *WalletHandler) Get(c *fiber.Ctx) error {
	customerID := c.Query("customer_id")
	if customerID == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "customer_id query parameter required",
		})
	}

	balance, err := h.walletService.GetWallet(c.Context(), customerID)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    balance,
	})
}

// Withdraw handles POST /api/v1/wallet/withdraw.
func (h *WalletHandler) Withdraw(c *fiber.Ctx) error {
	var req struct {
		CustomerID string  `json:"customer_id"`
		Amount     float64 `json:"amount"`
		Reference  string  `json:"reference"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	if req.CustomerID == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "customer_id is required",
		})
	}
	if req.Amount <= 0 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "amount must be positive",
		})
	}

	balance, err := h.walletService.Withdraw(c.Context(), req.CustomerID, req.Amount, req.Reference)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "WITHDRAW_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    balance,
	})
}

// Transactions handles GET /api/v1/wallet/transactions.
func (h *WalletHandler) Transactions(c *fiber.Ctx) error {
	customerID := c.Query("customer_id")
	if customerID == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "customer_id query parameter required",
		})
	}

	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	transactions, err := h.walletService.GetTransactions(c.Context(), customerID, offset, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "TRANSACTIONS_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    transactions,
	})
}

// DeliveryHandler handles delivery HTTP requests.
type DeliveryHandler struct {
	deliveryService *service.DeliveryService
}

// NewDeliveryHandler creates a new delivery handler.
func NewDeliveryHandler(deliveryService *service.DeliveryService) *DeliveryHandler {
	return &DeliveryHandler{deliveryService: deliveryService}
}

// Assign handles POST /api/v1/delivery/assign.
func (h *DeliveryHandler) Assign(c *fiber.Ctx) error {
	var req struct {
		OrderID   int64  `json:"order_id"`
		AgentID   int64  `json:"agent_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	if _, err := h.deliveryService.AssignDelivery(c.Context(), service.CreateDeliveryAssignmentRequest{
		OrderID: req.OrderID,
		AgentID: strconv.FormatInt(req.AgentID, 10),
	}); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "ASSIGN_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "delivery agent assigned",
	})
}

// CreateAgent handles POST /api/v1/delivery/agents.
func (h *DeliveryHandler) CreateAgent(c *fiber.Ctx) error {
	var req service.CreateDeliveryAgentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	agent, err := h.deliveryService.CreateDeliveryAgent(c.Context(), req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "CREATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"data":    agent,
	})
}

// GetAgent handles GET /api/v1/delivery/agents/:id.
func (h *DeliveryHandler) GetAgent(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid agent ID",
		})
	}

	agent, err := h.deliveryService.GetDeliveryAgent(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    agent,
	})
}

// ListAgents handles GET /api/v1/delivery/agents.
func (h *DeliveryHandler) ListAgents(c *fiber.Ctx) error {
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	agents, err := h.deliveryService.ListDeliveryAgents(c.Context(), offset, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    agents,
	})
}

// UpdateAgent handles PUT /api/v1/delivery/agents/:id.
func (h *DeliveryHandler) UpdateAgent(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid agent ID",
		})
	}

	var req service.CreateDeliveryAgentRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	agent, err := h.deliveryService.UpdateDeliveryAgent(c.Context(), id, req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "UPDATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    agent,
	})
}

// UpdateAgentLocation handles PUT /api/v1/delivery/agents/:id/location.
func (h *DeliveryHandler) UpdateAgentLocation(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid agent ID",
		})
	}

	var req struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	if err := h.deliveryService.UpdateAgentLocation(c.Context(), id, req.Latitude, req.Longitude); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "UPDATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "location updated",
	})
}

// SetAgentOnline handles PUT /api/v1/delivery/agents/:id/online.
func (h *DeliveryHandler) SetAgentOnline(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid agent ID",
		})
	}

	var req struct {
		Online bool `json:"online"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	if err := h.deliveryService.SetAgentOnline(c.Context(), id, req.Online); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "UPDATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "online status updated",
	})
}

// GetAssignment handles GET /api/v1/delivery/assignments/:id.
func (h *DeliveryHandler) GetAssignment(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid assignment ID",
		})
	}

	assignment, err := h.deliveryService.GetDeliveryAssignment(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    assignment,
	})
}

// GetAssignmentByOrder handles GET /api/v1/delivery/assignments/order/:orderID.
func (h *DeliveryHandler) GetAssignmentByOrder(c *fiber.Ctx) error {
	orderID, err := strconv.ParseInt(c.Params("orderID"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid order ID",
		})
	}

	assignment, err := h.deliveryService.GetDeliveryAssignmentByOrder(c.Context(), orderID)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    assignment,
	})
}

// UpdateAssignmentStatus handles PUT /api/v1/delivery/assignments/:id/status.
func (h *DeliveryHandler) UpdateAssignmentStatus(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid assignment ID",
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

	if err := h.deliveryService.UpdateDeliveryStatus(c.Context(), id, req.Status); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "UPDATE_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "status updated",
	})
}

// MarkPickedUp handles POST /api/v1/delivery/assignments/:id/pickup.
func (h *DeliveryHandler) MarkPickedUp(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid assignment ID",
		})
	}

	if err := h.deliveryService.MarkPickedUp(c.Context(), id); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "PICKUP_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "marked as picked up",
	})
}

// MarkDelivered handles POST /api/v1/delivery/assignments/:id/deliver.
func (h *DeliveryHandler) MarkDelivered(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "invalid assignment ID",
		})
	}

	if err := h.deliveryService.MarkDelivered(c.Context(), id); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "DELIVER_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"message": "marked as delivered",
	})
}

// GetAgentAssignments handles GET /api/v1/delivery/agents/:agentID/assignments.
func (h *DeliveryHandler) GetAgentAssignments(c *fiber.Ctx) error {
	agentID := c.Params("agentID")
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	assignments, err := h.deliveryService.GetAssignmentsByAgent(c.Context(), agentID, offset, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "LIST_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    assignments,
	})
}

// CheckServiceability handles POST /api/v1/delivery/serviceability.
func (h *DeliveryHandler) CheckServiceability(c *fiber.Ctx) error {
	var req service.ServiceabilityCheckRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "invalid request body",
		})
	}

	response, err := h.deliveryService.CheckServiceability(c.Context(), req)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "SERVICEABILITY_FAILED",
			"message": err.Error(),
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    response,
	})
}

// HealthHandler handles health check requests.
type HealthHandler struct{}

// NewHealthHandler creates a new health handler.
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// Health handles GET /health.
func (h *HealthHandler) Health(c *fiber.Ctx) error {
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"status":    "UP",
		"service":   "commerce",
		"timestamp": time.Now().Unix(),
	})
}