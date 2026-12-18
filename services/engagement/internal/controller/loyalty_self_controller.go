package controller

import (
	"github.com/bhukkad/engagement/internal/service"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"github.com/gofiber/fiber/v2"
)

type LoyaltySelfController struct {
	service service.EngagementServiceInterface
}

func NewLoyaltySelfController(s service.EngagementServiceInterface) *LoyaltySelfController {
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
		return ctx.JSON(fiber.Map{"user_id": userID, "points": 0})
	}
	return ctx.JSON(fiber.Map{"user_id": userID, "points": points})
}

func (c *LoyaltySelfController) GetLoyaltyHistory(ctx *fiber.Ctx) error {
	userID := ctx.Query("user_id")
	if userID == "" {
		return ctx.Status(400).JSON(fiber.Map{"error": "user_id required"})
	}

	history, err := c.service.GetLoyaltyHistory(ctx.Context(), userID)
	if err != nil {
		return pmiddleware.RespondError(ctx, 500, err)
	}
	return ctx.JSON(fiber.Map{"user_id": userID, "history": history})
}

func (c *LoyaltySelfController) GetAvailableRewards(ctx *fiber.Ctx) error {
	rewards, err := c.service.GetRewards(ctx.Context())
	if err != nil {
		return pmiddleware.RespondError(ctx, 500, err)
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
		return pmiddleware.RespondError(ctx, 400, err)
	}

	result, err := c.service.RedeemReward(ctx.Context(), userID, req.RewardID, req.Points)
	if err != nil {
		return pmiddleware.RespondError(ctx, 500, err)
	}
	return ctx.JSON(fiber.Map{
		"message":   "reward redeemed",
		"reward_id": req.RewardID,
		"points":    req.Points,
		"result":    result,
	})
}
