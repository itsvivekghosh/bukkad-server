package controller

import (
	"strconv"

	"github.com/bhukkad/engagement/internal/service"
	"github.com/gofiber/fiber/v2"
)

type NotificationController struct {
	service *service.EngagementService
}

func NewNotificationController(s *service.EngagementService) *NotificationController {
	return &NotificationController{service: s}
}

func (c *NotificationController) RegisterRoutes(api fiber.Router) {
	notifications := api.Group("/notifications")

	// Test notification
	notifications.Post("/test", c.TestNotification)

	// User notifications
	notifications.Get("/user/:userId", c.GetUserNotifications)
	notifications.Get("/user/:userId/unread-count", c.GetUnreadCount)

	// Admin
	notifications.Post("/admin/send", c.SendToUser)
	notifications.Post("/admin/broadcast", c.Broadcast)
}

// TestNotification handles POST /api/v1/notifications/test
func (c *NotificationController) TestNotification(ctx *fiber.Ctx) error {
	var req struct {
		UserID   string `json:"user_id" validate:"required"`
		Channel  string `json:"channel" validate:"required"` // email, push, sms
		Template string `json:"template" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	if req.Channel == "" {
		req.Channel = "email"
	}
	if req.UserID == "" || req.Template == "" {
		return ctx.Status(400).JSON(fiber.Map{"error": "user_id and template are required"})
	}
	if _, err := strconv.ParseInt(req.UserID, 10, 64); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": "user_id must be numeric"})
	}

	if err := c.service.TestNotification(ctx.Context(), req.UserID, req.Channel, req.Template); err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"message": "test notification sent"})
}

// GetUserNotifications handles GET /api/v1/notifications/user/:userId
func (c *NotificationController) GetUserNotifications(ctx *fiber.Ctx) error {
	notifications, err := c.service.ListUserNotifications(ctx.Context(), ctx.Params("userId"), ctx.Query("channel"))
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"notifications": notifications})
}

// GetUnreadCount handles GET /api/v1/notifications/user/:userId/unread-count
func (c *NotificationController) GetUnreadCount(ctx *fiber.Ctx) error {
	count, err := c.service.GetUnreadNotificationCount(ctx.Context(), ctx.Params("userId"))
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"unread_count": count})
}

// SendToUser handles POST /api/v1/notifications/admin/send
func (c *NotificationController) SendToUser(ctx *fiber.Ctx) error {
	var req struct {
		UserID  string                 `json:"user_id" validate:"required"`
		Channel string                 `json:"channel" validate:"required"`
		Subject string                 `json:"subject"`
		Body    string                 `json:"body" validate:"required"`
		Data    map[string]interface{} `json:"data"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	notification, err := c.service.SendNotification(ctx.Context(), req.UserID, req.Channel, req.Subject, req.Body, "", req.Data)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"message": "notification queued", "notification": notification})
}

// Broadcast handles POST /api/v1/notifications/admin/broadcast
func (c *NotificationController) Broadcast(ctx *fiber.Ctx) error {
	var req struct {
		UserIDs []string               `json:"user_ids"`
		Channel string                 `json:"channel" validate:"required"`
		Subject string                 `json:"subject"`
		Body    string                 `json:"body" validate:"required"`
		Data    map[string]interface{} `json:"data"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	sent, err := c.service.BroadcastNotifications(ctx.Context(), req.UserIDs, req.Channel, req.Subject, req.Body, req.Data)
	if err != nil && sent == 0 {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"message": "broadcast queued", "sent": sent})
}
