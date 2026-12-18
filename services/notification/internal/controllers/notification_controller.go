package controllers

import (
	"github.com/bhukkad/notification/internal/domain"
	"github.com/bhukkad/notification/internal/service"
	"github.com/gofiber/fiber/v2"
)

type NotificationController struct {
	service *service.NotificationService
}

func NewNotificationController(svc *service.NotificationService) *NotificationController {
	return &NotificationController{service: svc}
}

func (c *NotificationController) SendNotification(ctx *fiber.Ctx) error {
	var req domain.SendNotificationRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	notification, err := c.service.Send(ctx.Context(), &req)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return ctx.Status(fiber.StatusAccepted).JSON(fiber.Map{
		"id":      notification.ID,
		"status":  notification.Status,
		"message": "notification queued for delivery",
	})
}

func (c *NotificationController) GetNotification(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	if id == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "notification ID is required",
		})
	}

	notification, err := c.service.GetNotification(ctx.Context(), id)
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "notification not found",
		})
	}

	return ctx.JSON(notification)
}

func (c *NotificationController) ListNotifications(ctx *fiber.Ctx) error {
	var filter domain.NotificationFilter
	if err := ctx.QueryParser(&filter); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid query parameters",
		})
	}

	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}

	notifications, total, err := c.service.ListNotifications(ctx.Context(), filter)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return ctx.JSON(fiber.Map{
		"data":   notifications,
		"total":  total,
		"limit":  filter.Limit,
		"offset": filter.Offset,
	})
}