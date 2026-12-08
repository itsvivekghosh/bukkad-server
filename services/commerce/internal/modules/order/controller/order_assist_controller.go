package controller

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/bhukkad/commerce/internal/service"
)

// OrderAssistController handles order assistance and support operations.
type OrderAssistController struct {
	orderService *service.OrderService
}

// NewOrderAssistController creates a new OrderAssistController.
func NewOrderAssistController(orderService *service.OrderService) *OrderAssistController {
	return &OrderAssistController{orderService: orderService}
}

// RegisterRoutes registers order assist routes.
func (c *OrderAssistController) RegisterRoutes(router fiber.Router) {
	assist := router.Group("/orders/:id/assist")
	assist.Post("/chat", c.StartAssistChat)
	assist.Get("/chat/:chatId", c.GetAssistChat)
	assist.Post("/chat/:chatId/messages", c.SendAssistMessage)
	assist.Post("/issues", c.ReportIssue)
	assist.Get("/issues", c.ListIssues)
	assist.Post("/issues/:issueId/resolve", c.ResolveIssue)
	assist.Post("/callbacks", c.RequestCallback)
	assist.Get("/callbacks", c.ListCallbacks)
	assist.Post("/escalate", c.EscalateOrder)
	assist.Get("/status", c.GetAssistStatus)
}

// StartAssistChat handles POST /orders/:id/assist/chat - start assistance chat.
func (c *OrderAssistController) StartAssistChat(ctx *fiber.Ctx) error {
	orderID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	var req struct {
		CustomerID int64  `json:"customer_id" validate:"required"`
		IssueType  string `json:"issue_type" validate:"required"`
		Priority   string `json:"priority"`
		Summary    string `json:"summary" validate:"required"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	// Verify order belongs to customer
	order, err := c.orderService.GetOrder(ctx.Context(), orderID)
	if err != nil {
		return ctx.Status(http.StatusNotFound).JSON(fiber.Map{
			"error":   "NOT_FOUND",
			"message": "Order not found",
		})
	}

	if order.CustomerID != req.CustomerID {
		return ctx.Status(http.StatusForbidden).JSON(fiber.Map{
			"error":   "FORBIDDEN",
			"message": "Order does not belong to customer",
		})
	}

	// In a real implementation, this would create a chat session
	return ctx.Status(http.StatusCreated).JSON(fiber.Map{
		"success": true,
		"chat_id": "CHAT-" + strconv.FormatInt(orderID, 10) + "-" + strconv.FormatInt(time.Now().UnixNano(), 10),
		"status":  "waiting_for_agent",
		"issue_type": req.IssueType,
		"priority": req.Priority,
	})
}

// GetAssistChat handles GET /orders/:id/assist/chat/:chatId - get chat details.
func (c *OrderAssistController) GetAssistChat(ctx *fiber.Ctx) error {
	orderID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	chatID := ctx.Params("chatId")
	if chatID == "" {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_CHAT_ID",
			"message": "Chat ID is required",
		})
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"chat_id":    chatID,
		"order_id":   orderID,
		"status":     "active",
		"messages":   []fiber.Map{},
		"agent_id":   nil,
		"created_at": time.Now(),
	})
}

// SendAssistMessage handles POST /orders/:id/assist/chat/:chatId/messages - send chat message.
func (c *OrderAssistController) SendAssistMessage(ctx *fiber.Ctx) error {
	orderID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	chatID := ctx.Params("chatId")
	if chatID == "" {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_CHAT_ID",
			"message": "Chat ID is required",
		})
	}

	var req struct {
		SenderID   int64  `json:"sender_id" validate:"required"`
		SenderType string `json:"sender_type" validate:"required"` // customer, agent, bot
		Message    string `json:"message" validate:"required"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	return ctx.Status(http.StatusCreated).JSON(fiber.Map{
		"message_id": "MSG-" + strconv.FormatInt(time.Now().UnixNano(), 10),
		"chat_id":    chatID,
		"order_id":   orderID,
		"sender_id":  req.SenderID,
		"sender_type": req.SenderType,
		"message":    req.Message,
		"sent_at":    time.Now(),
	})
}

// ReportIssue handles POST /orders/:id/assist/issues - report order issue.
func (c *OrderAssistController) ReportIssue(ctx *fiber.Ctx) error {
	orderID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	var req struct {
		CustomerID  int64  `json:"customer_id" validate:"required"`
		IssueType   string `json:"issue_type" validate:"required"` // missing_item, wrong_item, quality, late, other
		Severity    string `json:"severity"` // low, medium, high, critical
		Description string `json:"description" validate:"required"`
		Photos      []string `json:"photos"`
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

	if order.CustomerID != req.CustomerID {
		return ctx.Status(http.StatusForbidden).JSON(fiber.Map{
			"error":   "FORBIDDEN",
			"message": "Order does not belong to customer",
		})
	}

	return ctx.Status(http.StatusCreated).JSON(fiber.Map{
		"issue_id":    "ISSUE-" + strconv.FormatInt(orderID, 10) + "-" + strconv.FormatInt(time.Now().UnixNano(), 10),
		"order_id":    orderID,
		"issue_type":  req.IssueType,
		"severity":    req.Severity,
		"status":      "open",
		"reported_at": time.Now(),
	})
}

// ListIssues handles GET /orders/:id/assist/issues - list order issues.
func (c *OrderAssistController) ListIssues(ctx *fiber.Ctx) error {
	orderID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"order_id": orderID,
		"issues":   []fiber.Map{},
	})
}

// ResolveIssue handles POST /orders/:id/assist/issues/:issueId/resolve - resolve issue.
func (c *OrderAssistController) ResolveIssue(ctx *fiber.Ctx) error {
	orderID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	issueID := ctx.Params("issueId")
	if issueID == "" {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ISSUE_ID",
			"message": "Issue ID is required",
		})
	}

	var req struct {
		Resolution string `json:"resolution" validate:"required"`
		Refund     float64 `json:"refund_amount"`
		Compensation float64 `json:"compensation"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"issue_id":      issueID,
		"order_id":      orderID,
		"status":        "resolved",
		"resolution":    req.Resolution,
		"refund_amount": req.Refund,
		"compensation":  req.Compensation,
		"resolved_at":   time.Now(),
	})
}

// RequestCallback handles POST /orders/:id/assist/callbacks - request callback.
func (c *OrderAssistController) RequestCallback(ctx *fiber.Ctx) error {
	orderID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	var req struct {
		CustomerID int64  `json:"customer_id" validate:"required"`
		Phone      string `json:"phone" validate:"required"`
		PreferredTime string `json:"preferred_time"`
		Reason     string `json:"reason" validate:"required"`
	}
	
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_REQUEST",
			"message": "Invalid request body",
		})
	}

	return ctx.Status(http.StatusCreated).JSON(fiber.Map{
		"callback_id":     "CALLBACK-" + strconv.FormatInt(orderID, 10) + "-" + strconv.FormatInt(time.Now().UnixNano(), 10),
		"order_id":        orderID,
		"phone":           req.Phone,
		"preferred_time":  req.PreferredTime,
		"reason":          req.Reason,
		"status":          "scheduled",
		"requested_at":    time.Now(),
	})
}

// ListCallbacks handles GET /orders/:id/assist/callbacks - list callbacks.
func (c *OrderAssistController) ListCallbacks(ctx *fiber.Ctx) error {
	orderID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"order_id": orderID,
		"callbacks": []fiber.Map{},
	})
}

// EscalateOrder handles POST /orders/:id/assist/escalate - escalate order to supervisor.
func (c *OrderAssistController) EscalateOrder(ctx *fiber.Ctx) error {
	orderID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	var req struct {
		CustomerID int64  `json:"customer_id" validate:"required"`
		Reason     string `json:"reason" validate:"required"`
		Priority   string `json:"priority"` // normal, urgent, critical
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

	if order.CustomerID != req.CustomerID {
		return ctx.Status(http.StatusForbidden).JSON(fiber.Map{
			"error":   "FORBIDDEN",
			"message": "Order does not belong to customer",
		})
	}

	return ctx.Status(http.StatusCreated).JSON(fiber.Map{
		"escalation_id": "ESC-" + strconv.FormatInt(orderID, 10) + "-" + strconv.FormatInt(time.Now().UnixNano(), 10),
		"order_id":      orderID,
		"reason":        req.Reason,
		"priority":      req.Priority,
		"status":        "escalated",
		"escalated_at":  time.Now(),
	})
}

// GetAssistStatus handles GET /orders/:id/assist/status - get assistance status.
func (c *OrderAssistController) GetAssistStatus(ctx *fiber.Ctx) error {
	orderID, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "INVALID_ID",
			"message": "Invalid order ID",
		})
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"order_id":       orderID,
		"has_active_chat": false,
		"open_issues":    0,
		"pending_callbacks": 0,
		"escalations":    0,
		"last_activity":  nil,
	})
}