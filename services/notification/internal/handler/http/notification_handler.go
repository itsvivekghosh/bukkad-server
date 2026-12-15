package http

import (
	"encoding/json"
	"time"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/bhukkad/notification/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type NotificationHandler struct {
	service *service.NotificationService
}

func NewNotificationHandler(svc *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{service: svc}
}

func (h *NotificationHandler) RegisterRoutes(router fiber.Router) {
	api := router.Group("/api/v1/notifications")

	api.Post("/", h.SendNotification)
	api.Get("/", h.ListNotifications)
	api.Get("/:id", h.GetNotification)
	api.Post("/batch", h.SendBatch)

	// Template management
	templates := router.Group("/api/v1/templates")
	templates.Post("/", h.CreateTemplate)
	templates.Get("/", h.ListTemplates)
	templates.Get("/:name", h.GetTemplate)
}

func (h *NotificationHandler) SendNotification(c *fiber.Ctx) error {
	var req domain.SendNotificationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if req.Recipient.ID == "" {
		return c.Status(400).JSON(fiber.Map{"error": "recipient.id is required"})
	}
	if req.Channel == "" {
		return c.Status(400).JSON(fiber.Map{"error": "channel is required"})
	}
	if req.Subject == "" {
		return c.Status(400).JSON(fiber.Map{"error": "subject is required"})
	}
	if req.Body == "" {
		return c.Status(400).JSON(fiber.Map{"error": "body is required"})
	}
	// domain.Recipient has no Type field; validate the wire-level
	// recipient.type when clients send it.
	var raw struct {
		Recipient struct {
			Type string `json:"type"`
		} `json:"recipient"`
	}
	_ = json.Unmarshal(c.Body(), &raw)
	switch raw.Recipient.Type {
	case "", "user", "phone", "email", "device_token":
	default:
		return c.Status(400).JSON(fiber.Map{"error": "invalid recipient type"})
	}

	notification := &domain.Notification{
		ID:        uuid.New(),
		Type:      req.Type,
		Channel:   req.Channel,
		Subject:   req.Subject,
		Body:      req.Body,
		Template:  req.Template,
		Data:      req.Data,
		Recipient: req.Recipient,
		Status:    domain.StatusPending,
		CreatedAt: time.Now(),
	}

	if err := h.service.Send(c.Context(), notification); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(fiber.Map{
		"id":      notification.ID,
		"status":  notification.Status,
		"message": "Notification sent",
	})
}

func (h *NotificationHandler) SendBatch(c *fiber.Ctx) error {
	var req domain.SendBatchRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	notifications := make([]*domain.Notification, len(req.Notifications))
	for i, n := range req.Notifications {
		notifications[i] = &domain.Notification{
			ID:        uuid.New(),
			Type:      n.Type,
			Channel:   n.Channel,
			Subject:   n.Subject,
			Body:      n.Body,
			Template:  n.Template,
			Data:      n.Data,
			Recipient: n.Recipient,
			Status:    domain.StatusPending,
			CreatedAt: time.Now(),
		}
	}

	if err := h.service.SendBatch(c.Context(), notifications); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(fiber.Map{
		"sent":    len(notifications),
		"message": "Batch sent successfully",
	})
}

func (h *NotificationHandler) GetNotification(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid notification ID"})
	}

	notification, err := h.service.Get(c.Context(), id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Notification not found"})
	}

	return c.JSON(notification)
}

func (h *NotificationHandler) ListNotifications(c *fiber.Ctx) error {
	var filter domain.NotificationFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid filter"})
	}

	notifications, total, err := h.service.List(c.Context(), &filter)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"data":  notifications,
		"total": total,
	})
}

func (h *NotificationHandler) CreateTemplate(c *fiber.Ctx) error {
	var template domain.Template
	if err := c.BodyParser(&template); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid template"})
	}

	if err := h.service.CreateTemplate(c.Context(), &template); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(template)
}

func (h *NotificationHandler) GetTemplate(c *fiber.Ctx) error {
	name := c.Params("name")
	template, err := h.service.GetTemplate(c.Context(), name)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Template not found"})
	}

	return c.JSON(template)
}

func (h *NotificationHandler) ListTemplates(c *fiber.Ctx) error {
	// Implementation would go here
	return c.JSON(fiber.Map{"templates": []string{}})
}
