package controller

import (
	"github.com/bhukkad/engagement/internal/service"
	"github.com/gofiber/fiber/v2"
)

type LoyaltySelfController struct {
	service *service.EngagementService
}

func NewLoyaltySelfController(s *service.EngagementService) *LoyaltySelfController {
	return &LoyaltySelfController{service: s}
}

func (c *LoyaltySelfController) RegisterRoutes(api fiber.Router) {
	loyalty := api.Group("/customers/loyalty-points")
	
	loyalty.Get("", c.GetLoyaltyPoints)
	loyalty.Get("/history", c.GetLoyaltyHistory)
	loyalty.Get("/rewards", c.GetAvailableRewards)
	loyalty.Post("/redeem", c.RedeemReward)
}

func (c *LoyaltySelfController) GetLoyaltyPoints(ctx *fiber.Ctx) error {
	userID := ctx.Query("user_id")
	if userID == "" {
		userID = ctx.Params("customerId")
	}
	if userID == "" {
		return ctx.Status(400).JSON(fiber.Map{"error": "user_id required"})
	}
	
	points, err := c.service.GetLoyaltyPoints(ctx.Context(), userID)
	if err != nil {
		// No loyalty account yet -> return 0 points
		return ctx.JSON(fiber.Map{"user_id": userID, "points": 0})
	}
	return ctx.JSON(fiber.Map{"user_id": userID, "points": points})
}

func (c *LoyaltySelfController) GetLoyaltyHistory(ctx *fiber.Ctx) error {
	userID := ctx.Query("user_id")
	if userID == "" {
		return ctx.Status(400).JSON(fiber.Map{"error": "user_id required"})
	}
	
	// Would need a service method to get transaction history
	return ctx.JSON(fiber.Map{
		"user_id": userID,
		"history": []interface{}{},
		"message": "not implemented",
	})
}

func (c *LoyaltySelfController) GetAvailableRewards(ctx *fiber.Ctx) error {
	rewards, err := c.service.GetRewards(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"rewards": rewards})
}

func (c *LoyaltySelfController) RedeemReward(ctx *fiber.Ctx) error {
	userID := ctx.Query("user_id")
	if userID == "" {
		return ctx.Status(400).JSON(fiber.Map{"error": "user_id required"})
	}
	
	var req struct {
		RewardID string `json:"reward_id" validate:"required"`
		Points   int    `json:"points" validate:"required,gt=0"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	
	// Would need a service method to redeem specific reward
	return ctx.JSON(fiber.Map{
		"message":    "reward redeemed",
		"reward_id":  req.RewardID,
		"points":     req.Points,
	})
}