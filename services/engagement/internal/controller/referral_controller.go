package controller

import (
	"strings"
	"github.com/bhukkad/engagement/internal/service"
	"github.com/gofiber/fiber/v2"
)

type ReferralController struct {
	service *service.EngagementService
}

func NewReferralController(s *service.EngagementService) *ReferralController {
	return &ReferralController{service: s}
}

func (c *ReferralController) RegisterRoutes(api fiber.Router) {
	referrals := api.Group("/referrals")

	// Customer referral code
	referrals.Get("/customers/:customerId/code", c.GetReferralCode)
	referrals.Post("/customers/:customerId/code", c.GenerateReferralCode)
	referrals.Get("/customers/:customerId/stats", c.GetReferralStats)
	referrals.Get("/customers/:customerId/history", c.GetReferralHistory)
	referrals.Get("/customers/:customerId/info", c.GetReferralInfo)

	// Apply referral
	referrals.Post("/apply", c.ApplyReferral)
	referrals.Post("/validate", c.ValidateReferral)
	referrals.Get("/validate/:code", c.ValidateReferralCode)

	// Affiliates
	referrals.Get("/affiliates", c.ListAffiliates)
	referrals.Post("/affiliates", c.CreateAffiliate)
	referrals.Get("/affiliates/:affiliateId", c.GetAffiliate)
	referrals.Put("/affiliates/:affiliateId", c.UpdateAffiliate)
	referrals.Delete("/affiliates/:affiliateId", c.DeleteAffiliate)
	referrals.Get("/affiliates/:affiliateId/stats", c.GetAffiliateStats)

	// Rewards
	referrals.Get("/rewards", c.GetRewards)

	// Internal endpoints
	referrals.Post("/internal/affiliate-signup", c.InternalAffiliateSignup)
	referrals.Post("/internal/apply", c.InternalApplyReferral)
	referrals.Post("/internal/code", c.InternalGenerateCode)
}

func (c *ReferralController) GetReferralCode(ctx *fiber.Ctx) error {
	customerID := ctx.Params("customerId")
	rc, err := c.service.GetReferralCode(ctx.Context(), customerID)
	if err != nil {
		return ctx.Status(404).JSON(fiber.Map{"error": "referral code not found"})
	}
	return ctx.JSON(rc)
}

func (c *ReferralController) GenerateReferralCode(ctx *fiber.Ctx) error {
	customerID := ctx.Params("customerId")
	code, err := c.service.GenerateReferralCode(ctx.Context(), customerID)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": "failed to generate referral code"})
	}
	return ctx.JSON(fiber.Map{"code": code})
}

func (c *ReferralController) GetReferralStats(ctx *fiber.Ctx) error {
	customerID := ctx.Params("customerId")
	stats, err := c.service.GetReferralStats(ctx.Context(), customerID)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(stats)
}

func (c *ReferralController) GetReferralHistory(ctx *fiber.Ctx) error {
	customerID := ctx.Params("customerId")
	history, err := c.service.GetReferralHistory(ctx.Context(), customerID)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"customer_id": customerID, "history": history})
}

func (c *ReferralController) GetReferralInfo(ctx *fiber.Ctx) error {
	customerID := ctx.Params("customerId")
	rc, err := c.service.GetReferralCode(ctx.Context(), customerID)
	if err != nil {
		return ctx.Status(404).JSON(fiber.Map{"error": "referral code not found"})
	}
	return ctx.JSON(rc)
}

func (c *ReferralController) ApplyReferral(ctx *fiber.Ctx) error {
	var req struct {
		CustomerID string `json:"customer_id" validate:"required"`
		Code       string `json:"code" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	err := c.service.ApplyReferral(ctx.Context(), req.CustomerID, req.Code)
	if err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"message": "referral applied successfully"})
}

func (c *ReferralController) ValidateReferral(ctx *fiber.Ctx) error {
	var req struct {
		Code string `json:"code" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	valid, err := c.service.ValidateReferral(ctx.Context(), req.Code)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"valid": valid})
}

func (c *ReferralController) ValidateReferralCode(ctx *fiber.Ctx) error {
	code := ctx.Params("code")
	valid, err := c.service.ValidateReferralCode(ctx.Context(), code)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"valid": valid})
}

func (c *ReferralController) ListAffiliates(ctx *fiber.Ctx) error {
	affiliates, err := c.service.ListAffiliates(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"affiliates": affiliates})
}

func (c *ReferralController) CreateAffiliate(ctx *fiber.Ctx) error {
	var req struct {
		UserID string `json:"user_id" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	if req.UserID == "" {
		return ctx.Status(400).JSON(fiber.Map{"error": "user_id is required"})
	}
	rc, err := c.service.CreateAffiliate(ctx.Context(), req.UserID)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			return ctx.Status(409).JSON(fiber.Map{"error": "affiliate already exists for user"})
		}
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.Status(201).JSON(rc)
}

func (c *ReferralController) GetAffiliate(ctx *fiber.Ctx) error {
	affiliateID := ctx.Params("affiliateId")
	rc, err := c.service.GetReferralCode(ctx.Context(), affiliateID)
	if err != nil {
		return ctx.Status(404).JSON(fiber.Map{"error": "affiliate not found"})
	}
	return ctx.JSON(rc)
}

func (c *ReferralController) UpdateAffiliate(ctx *fiber.Ctx) error {
	affiliateID := ctx.Params("affiliateId")
	var req map[string]interface{}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	err := c.service.UpdateAffiliate(ctx.Context(), affiliateID, req)
	if err != nil {
		if strings.Contains(err.Error(), "no rows") {
			return ctx.Status(404).JSON(fiber.Map{"error": "affiliate not found"})
		}
		if strings.Contains(err.Error(), "only code updates") {
			return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"message": "affiliate updated"})
}

func (c *ReferralController) DeleteAffiliate(ctx *fiber.Ctx) error {
	affiliateID := ctx.Params("affiliateId")
	err := c.service.DeleteAffiliate(ctx.Context(), affiliateID)
	if err != nil {
		if strings.Contains(err.Error(), "no rows") {
			return ctx.Status(404).JSON(fiber.Map{"error": "affiliate not found"})
		}
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"message": "affiliate deleted"})
}

func (c *ReferralController) GetAffiliateStats(ctx *fiber.Ctx) error {
	affiliateID := ctx.Params("affiliateId")
	stats, err := c.service.GetAffiliateStats(ctx.Context(), affiliateID)
	if err != nil {
		if strings.Contains(err.Error(), "no rows") {
			return ctx.Status(404).JSON(fiber.Map{"error": "affiliate not found"})
		}
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(stats)
}

func (c *ReferralController) GetRewards(ctx *fiber.Ctx) error {
	rewards, err := c.service.GetRewards(ctx.Context())
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"rewards": rewards})
}

func (c *ReferralController) InternalAffiliateSignup(ctx *fiber.Ctx) error {
	var req struct {
		UserID string `json:"user_id" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	rc, err := c.service.InternalAffiliateSignup(ctx.Context(), req.UserID)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.Status(201).JSON(rc)
}

func (c *ReferralController) InternalApplyReferral(ctx *fiber.Ctx) error {
	var req struct {
		UserID string `json:"user_id" validate:"required"`
		Code   string `json:"code" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	err := c.service.InternalApplyReferral(ctx.Context(), req.UserID, req.Code)
	if err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"message": "referral applied"})
}

func (c *ReferralController) InternalGenerateCode(ctx *fiber.Ctx) error {
	var req struct {
		UserID string `json:"user_id" validate:"required"`
	}
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	code, err := c.service.InternalGenerateCode(ctx.Context(), req.UserID)
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return ctx.JSON(fiber.Map{"code": code})
}
