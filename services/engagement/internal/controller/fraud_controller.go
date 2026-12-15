package controller

import (
	"strings"
	"github.com/bhukkad/engagement/internal/service"
	"github.com/gofiber/fiber/v2"
)

type FraudController struct {
	service *service.EngagementService
}

func NewFraudController(s *service.EngagementService) *FraudController {
	return &FraudController{service: s}
}

func (c *FraudController) RegisterRoutes(api fiber.Router) {
	fraud := api.Group("/fraud")
	
	// Cases
	fraud.Get("/cases", c.GetCases)
	fraud.Get("/cases/:caseId", c.GetCase)
	fraud.Post("/cases/:caseId/review", c.ReviewCase)
	fraud.Get("/stats", c.GetStats)
	fraud.Get("/config", c.GetConfig)
	fraud.Get("/health", c.GetHealth)
	
	// Alerts (support chat)
	fraud.Get("/alerts", c.GetAlerts)
	fraud.Get("/alerts/stats", c.GetAlertStats)
	fraud.Post("/alerts/:publicId/review", c.ReviewAlert)
	
	// Support fraud stats
	fraud.Get("/support/stats", c.GetSupportStats)
}

func (c *FraudController) GetCases(ctx *fiber.Ctx) error {
	userID := ctx.Query("user_id")
	cases, err := c.service.GetFraudCases(ctx.Context(), userID)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"cases": cases})
}

func (c *FraudController) GetCase(ctx *fiber.Ctx) error {
	caseID := ctx.Params("caseId")
	caseData, err := c.service.GetFraudCase(ctx.Context(), caseID)
	if err != nil {
		return ctx.Status(404).JSON(fiber.Map{"error": "case not found"})
	}
	return ctx.JSON(caseData)
}

func (c *FraudController) ReviewCase(ctx *fiber.Ctx) error {
	caseID := ctx.Params("caseId")
	var req struct {
		Status string `json:"status" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	
	err := c.service.ReviewFraudCase(ctx.Context(), caseID, req.Status)
	if err != nil {
		if strings.Contains(err.Error(), "no rows") {
			return ctx.Status(404).JSON(fiber.Map{"error": "case not found"})
		}
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"message": "case reviewed"})
}

func (c *FraudController) GetStats(ctx *fiber.Ctx) error {
	stats, err := c.service.GetFraudStats(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(stats)
}

func (c *FraudController) GetConfig(ctx *fiber.Ctx) error {
	config, err := c.service.GetFraudConfig(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(config)
}

func (c *FraudController) GetHealth(ctx *fiber.Ctx) error {
	health, err := c.service.GetFraudHealth(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(health)
}

func (c *FraudController) GetAlerts(ctx *fiber.Ctx) error {
	alerts, err := c.service.GetFraudAlerts(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"alerts": alerts})
}

func (c *FraudController) GetAlertStats(ctx *fiber.Ctx) error {
	stats, err := c.service.GetFraudAlertStats(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(stats)
}

func (c *FraudController) ReviewAlert(ctx *fiber.Ctx) error {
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

func (c *FraudController) GetSupportStats(ctx *fiber.Ctx) error {
	stats, err := c.service.GetSupportFraudStats(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(stats)
}