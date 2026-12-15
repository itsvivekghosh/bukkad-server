package controller

import (
	"github.com/bhukkad/engagement/internal/repository"
	"github.com/bhukkad/engagement/internal/service"
	"github.com/gofiber/fiber/v2"
)

type GrowthController struct {
	service *service.EngagementService
}

func NewGrowthController(s *service.EngagementService) *GrowthController {
	return &GrowthController{service: s}
}

func (c *GrowthController) RegisterRoutes(api fiber.Router) {
	growth := api.Group("/growth")

	// Loyalty
	growth.Get("/customers/:customerId/loyalty", c.GetLoyalty)
	growth.Post("/customers/:customerId/loyalty/credit", c.CreditLoyalty)
	growth.Post("/customers/:customerId/loyalty/redeem", c.RedeemLoyalty)
	growth.Get("/customers/:customerId/loyalty/calculate", c.CalculateLoyalty)
	growth.Get("/customers/:customerId/loyalty/history", c.GetLoyaltyHistory)
	growth.Post("/customers/:customerId/loyalty/reconcile", c.ReconcileLoyalty)

	// Referral stats
	growth.Get("/customers/:customerId/referral/stats", c.GetReferralStats)
	growth.Get("/customers/:customerId/referral/history", c.GetReferralHistory)
	growth.Get("/referral/leaderboard", c.GetReferralLeaderboard)

	// Campaigns
	growth.Get("/campaigns/active", c.GetActiveCampaigns)
	growth.Get("/campaigns/best-discount", c.GetBestDiscount)
	growth.Get("/campaigns/:campaignId", c.GetCampaign)
	growth.Get("/campaigns/:id", c.GetCampaign)

	// Java-path aliases (top-level /campaigns, /customers/...)
	campaigns := api.Group("/campaigns")
	campaigns.Get("/active", c.GetActiveCampaigns)
	campaigns.Get("/best-discount", c.GetBestDiscount)
	campaigns.Get("/:id", c.GetCampaign)
	api.Get("/customers/:customerId/loyalty/calculate", c.CalculateLoyalty)
	api.Get("/customers/:customerId/referral/stats", c.GetReferralStats)
	api.Get("/customers/:customerId/referral/history", c.GetReferralHistory)

	// Growth metrics
	growth.Get("/metrics/overview", c.GetGrowthOverview)
	growth.Get("/metrics/retention", c.GetRetentionMetrics)
	growth.Get("/metrics/acquisition", c.GetAcquisitionMetrics)
}

func (c *GrowthController) GetLoyalty(ctx *fiber.Ctx) error {
	customerID := ctx.Params("customerId")
	points, err := c.service.GetLoyaltyPoints(ctx.Context(), customerID)
	if err != nil {
		return ctx.JSON(fiber.Map{"customer_id": customerID, "points": 0})
	}
	return ctx.JSON(fiber.Map{"customer_id": customerID, "points": points})
}

func (c *GrowthController) CreditLoyalty(ctx *fiber.Ctx) error {
	customerID := ctx.Params("customerId")
	var req struct {
		Points int `json:"points" validate:"required,gt=0"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	newTotal, err := c.service.CreditLoyaltyPoints(ctx.Context(), customerID, req.Points)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"customer_id": customerID, "points": newTotal})
}

func (c *GrowthController) RedeemLoyalty(ctx *fiber.Ctx) error {
	customerID := ctx.Params("customerId")
	var req struct {
		Points int `json:"points" validate:"required,gt=0"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	newTotal, err := c.service.RedeemLoyaltyPoints(ctx.Context(), customerID, req.Points)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"customer_id": customerID, "points": newTotal})
}

func (c *GrowthController) CalculateLoyalty(ctx *fiber.Ctx) error {
	customerID := ctx.Params("customerId")
	points, err := c.service.CalculateLoyaltyPoints(ctx.Context(), customerID)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"customer_id": customerID, "calculated_points": points})
}

func (c *GrowthController) GetLoyaltyHistory(ctx *fiber.Ctx) error {
	customerID := ctx.Params("customerId")
	history, err := c.service.GetLoyaltyHistory(ctx.Context(), customerID)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"customer_id": customerID, "history": history})
}

func (c *GrowthController) ReconcileLoyalty(ctx *fiber.Ctx) error {
	customerID := ctx.Params("customerId")
	_, err := c.service.ReconcileLoyalty(ctx.Context(), customerID)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"customer_id": customerID, "message": "loyalty reconciled"})
}

func (c *GrowthController) GetReferralStats(ctx *fiber.Ctx) error {
	customerID := ctx.Params("customerId")
	stats, err := c.service.GetReferralStats(ctx.Context(), customerID)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(stats)
}

func (c *GrowthController) GetReferralHistory(ctx *fiber.Ctx) error {
	customerID := ctx.Params("customerId")
	history, err := c.service.GetReferralHistory(ctx.Context(), customerID)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"customer_id": customerID, "history": history})
}

func (c *GrowthController) GetReferralLeaderboard(ctx *fiber.Ctx) error {
	leaderboard, err := c.service.GetReferralLeaderboard(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"leaderboard": leaderboard})
}

func (c *GrowthController) GetActiveCampaigns(ctx *fiber.Ctx) error {
	campaigns, err := c.service.GetActiveCampaigns(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if campaigns == nil {
		campaigns = []*repository.Campaign{}
	}
	return ctx.JSON(fiber.Map{"campaigns": campaigns})
}

func (c *GrowthController) GetCampaign(ctx *fiber.Ctx) error {
	campaignID := ctx.Params("campaignId")
	campaign, err := c.service.GetCampaign(ctx.Context(), campaignID)
	if err != nil {
		return ctx.Status(404).JSON(fiber.Map{"error": "campaign not found"})
	}
	return ctx.JSON(campaign)
}

func (c *GrowthController) GetBestDiscount(ctx *fiber.Ctx) error {
	discount, err := c.service.GetBestDiscount(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"best_discount": discount})
}

func (c *GrowthController) GetGrowthOverview(ctx *fiber.Ctx) error {
	overview, err := c.service.GetGrowthOverview(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(overview)
}

func (c *GrowthController) GetRetentionMetrics(ctx *fiber.Ctx) error {
	metrics, err := c.service.GetRetentionMetrics(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(metrics)
}

func (c *GrowthController) GetAcquisitionMetrics(ctx *fiber.Ctx) error {
	metrics, err := c.service.GetAcquisitionMetrics(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(metrics)
}
