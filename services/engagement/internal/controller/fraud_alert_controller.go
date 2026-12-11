package controller

import (
	"github.com/bhukkad/engagement/internal/service"
	"github.com/gofiber/fiber/v2"
)

type FraudAlertController struct {
	service *service.EngagementService
}

func NewFraudAlertController(s *service.EngagementService) *FraudAlertController {
	return &FraudAlertController{service: s}
}

func (c *FraudAlertController) RegisterRoutes(api fiber.Router) {
	alerts := api.Group("/support/chat/fraud")

	alerts.Get("/alerts", c.GetAlerts)
	alerts.Get("/alerts/stats", c.GetAlertStats)
	alerts.Get("/alerts/:publicId", c.GetAlert)
	alerts.Post("/alerts/:publicId/review", c.ReviewAlert)
	alerts.Post("/alerts/:publicId/assign", c.AssignAlert)
	alerts.Get("/alerts/:publicId/history", c.GetAlertHistory)
	alerts.Get("/stats", c.GetSupportFraudStats)
}

func (c *FraudAlertController) GetAlerts(ctx *fiber.Ctx) error {
	alerts, err := c.service.GetFraudAlerts(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"alerts": alerts})
}

func (c *FraudAlertController) GetAlertStats(ctx *fiber.Ctx) error {
	stats, err := c.service.GetFraudAlertStats(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(stats)
}

func (c *FraudAlertController) GetAlert(ctx *fiber.Ctx) error {
	alertID := ctx.Params("publicId")
	alert, err := c.service.GetFraudCase(ctx.Context(), alertID)
	if err != nil {
		return ctx.Status(404).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"alert": alert})
}

func (c *FraudAlertController) ReviewAlert(ctx *fiber.Ctx) error {
	alertID := ctx.Params("publicId")
	var req struct {
		Status string `json:"status" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	err := c.service.ReviewFraudAlert(ctx.Context(), alertID, req.Status)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"message": "alert reviewed"})
}

func (c *FraudAlertController) AssignAlert(ctx *fiber.Ctx) error {
	alertID := ctx.Params("publicId")
	var req struct {
		AssignedTo string `json:"assigned_to" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	err := c.service.ReviewFraudAlert(ctx.Context(), alertID, req.AssignedTo)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"message": "alert assigned", "assigned_to": req.AssignedTo})
}

func (c *FraudAlertController) GetAlertHistory(ctx *fiber.Ctx) error {
	alertID := ctx.Params("publicId")
	return ctx.JSON(fiber.Map{"alert_id": alertID, "history": []interface{}{}})
}

func (c *FraudAlertController) GetSupportFraudStats(ctx *fiber.Ctx) error {
	stats, err := c.service.GetFraudStats(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(stats)
}
