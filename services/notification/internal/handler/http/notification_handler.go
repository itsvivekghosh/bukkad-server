package http

import (
	"github.com/bhukkad/notification/internal/domain"
	"github.com/bhukkad/notification/internal/service"
	"github.com/bhukkad/platform/errors"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type NotificationHandler struct {
	service *service.NotificationService
}

func NewNotificationHandler(svc *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{service: svc}
}

func (h *NotificationHandler) RegisterRoutes(app *fiber.App) {
	api := app.Group("/api/v1/notifications")
	api.Post("/", h.SendNotification)
	api.Post("/batch", h.SendBatchNotification)
	api.Get("/:id", h.GetNotification)
	api.Get("/", h.ListNotifications)

	templates := app.Group("/api/v1/templates")
	templates.Post("/", h.CreateTemplate)
	templates.Get("/:id", h.GetTemplate)
	templates.Get("/", h.ListTemplates)
	templates.Put("/:id", h.UpdateTemplate)
	templates.Delete("/:id", h.DeleteTemplate)
}

func (h *NotificationHandler) SendNotification(c *fiber.Ctx) error {
	var req domain.SendNotificationRequest
	if err := c.BodyParser(&req); err != nil {
		return errors.NewWithStatus(errors.CodeInvalidArgument, "invalid request body", 400, false)
	}

	if req.Recipient.ID == "" {
		req.Recipient.ID = uuid.NewString()
	}

	notification, err := h.service.Send(c.Context(), &req)
	if err != nil {
		return err
	}

	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"id":      notification.ID,
		"status":  notification.Status,
		"message": "notification queued for delivery",
	})
}

func (h *NotificationHandler) SendBatchNotification(c *fiber.Ctx) error {
	var req domain.SendBatchRequest
	if err := c.BodyParser(&req); err != nil {
		return errors.NewWithStatus(errors.CodeInvalidArgument, "invalid request body", 400, false)
	}

	for i := range req.Notifications {
		if req.Notifications[i].Recipient.ID == "" {
			req.Notifications[i].Recipient.ID = uuid.NewString()
		}
	}

	notifications, err := h.service.SendBatch(c.Context(), &req)
	if err != nil {
		return err
	}

	return c.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"count":   len(notifications),
		"message": "notifications queued for delivery",
	})
}

func (h *NotificationHandler) GetNotification(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return errors.NewWithStatus(errors.CodeInvalidArgument, "notification ID is required", 400, false)
	}

	notification, err := h.service.GetNotification(c.Context(), id)
	if err != nil {
		return errors.NewWithStatus(errors.CodeNotFound, "notification not found", 404, false)
	}

	return c.JSON(notification)
}

func (h *NotificationHandler) ListNotifications(c *fiber.Ctx) error {
	var filter domain.NotificationFilter
	if err := c.QueryParser(&filter); err != nil {
		return errors.NewWithStatus(errors.CodeInvalidArgument, "invalid query parameters", 400, false)
	}

	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}

	notifications, total, err := h.service.ListNotifications(c.Context(), filter)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"data":  notifications,
		"total": total,
		"limit": filter.Limit,
		"offset": filter.Offset,
	})
}

func (h *NotificationHandler) CreateTemplate(c *fiber.Ctx) error {
	var tmpl domain.Template
	if err := c.BodyParser(&tmpl); err != nil {
		return errors.NewWithStatus(errors.CodeInvalidArgument, "invalid request body", 400, false)
	}

	if err := h.service.CreateTemplate(c.Context(), &tmpl); err != nil {
		return err
	}

	return c.Status(fiber.StatusCreated).JSON(tmpl)
}

func (h *NotificationHandler) GetTemplate(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return errors.NewWithStatus(errors.CodeInvalidArgument, "template ID is required", 400, false)
	}

	tmpl, err := h.service.GetTemplate(c.Context(), id)
	if err != nil {
		return errors.NewWithStatus(errors.CodeNotFound, "template not found", 404, false)
	}

	return c.JSON(tmpl)
}

func (h *NotificationHandler) ListTemplates(c *fiber.Ctx) error {
	channel := c.Query("channel")
	limit := c.QueryInt("limit", 20)
	offset := c.QueryInt("offset", 0)

	if limit > 100 {
		limit = 100
	}

	templates, err := h.service.ListTemplates(c.Context(), domain.ChannelType(channel), limit, offset)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"data":   templates,
		"limit":  limit,
		"offset": offset,
	})
}

func (h *NotificationHandler) UpdateTemplate(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return errors.NewWithStatus(errors.CodeInvalidArgument, "template ID is required", 400, false)
	}

	var tmpl domain.Template
	if err := c.BodyParser(&tmpl); err != nil {
		return errors.NewWithStatus(errors.CodeInvalidArgument, "invalid request body", 400, false)
	}

	tmpl.ID, _ = uuid.Parse(id)
	if err := h.service.UpdateTemplate(c.Context(), &tmpl); err != nil {
		return err
	}

	return c.JSON(tmpl)
}

func (h *NotificationHandler) DeleteTemplate(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return errors.NewWithStatus(errors.CodeInvalidArgument, "template ID is required", 400, false)
	}

	if err := h.service.DeleteTemplate(c.Context(), id); err != nil {
		return err
	}

	return c.SendStatus(fiber.StatusNoContent)
}