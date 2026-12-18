package handler

import (
	piauth "github.com/bhukkad/platform/auth"
	pmiddleware "github.com/bhukkad/platform/middleware"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type AffiliateHandler struct {
	affiliateService service.AffiliateServiceInterface
}

func NewAffiliateHandler(affiliateService service.AffiliateServiceInterface) *AffiliateHandler {
	return &AffiliateHandler{affiliateService: affiliateService}
}

func (h *AffiliateHandler) RegisterRoutes(router fiber.Router) {
	// Code administration was previously anonymous (anyone could list or
	// delete affiliate codes, including the ADMIN code). Tracking stays
	// public by design (pre-signup click attribution).
	affiliate := router.Group("/affiliate")
	affiliate.Get("/codes", requireAdminOrServiceToken(), h.ListAffiliateCodes)
	affiliate.Post("/codes", requireAdminOrServiceToken(), h.CreateAffiliateCode)
	affiliate.Put("/codes/:id", requireAdminOrServiceToken(), h.UpdateAffiliateCode)
	affiliate.Delete("/codes/:id", requireAdminOrServiceToken(), h.DeleteAffiliateCode)
	affiliate.Get("/codes/:id/stats", piauth.AuthMiddleware(), h.GetAffiliateCodeStats)
	affiliate.Post("/track", h.TrackAffiliate)
}

func (h *AffiliateHandler) ListAffiliateCodes(c *fiber.Ctx) error {
	codes, err := h.affiliateService.ListAffiliateCodes(c.Context())
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	return c.JSON(fiber.Map{"data": codes})
}

func (h *AffiliateHandler) CreateAffiliateCode(c *fiber.Ctx) error {
	var req model.CreateAffiliateCodeRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}
	if req.UserID == uuid.Nil || req.Code == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "user_id and code are required"})
	}

	code, err := h.affiliateService.CreateAffiliateCode(c.Context(), &model.CreateAffiliateCodeRequest{
		UserID:         req.UserID,
		Code:           req.Code,
		Name:           req.Name,
		CommissionRate: req.CommissionRate,
	})
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"id": code.ID, "code": code.Code})
}

func (h *AffiliateHandler) UpdateAffiliateCode(c *fiber.Ctx) error {
	id := c.Params("id")
	var req model.UpdateAffiliateCodeRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}
	if err := h.affiliateService.UpdateAffiliateCode(c.Context(), id, &model.UpdateAffiliateCodeRequest{
		Name:           req.Name,
		CommissionRate: req.CommissionRate,
		IsActive:       req.IsActive,
	}); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	return c.JSON(fiber.Map{"message": "affiliate code updated"})
}

func (h *AffiliateHandler) DeleteAffiliateCode(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.affiliateService.DeleteAffiliateCode(c.Context(), id); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	return c.JSON(fiber.Map{"message": "affiliate code deleted"})
}

func (h *AffiliateHandler) GetAffiliateCodeStats(c *fiber.Ctx) error {
	id := c.Params("id")
	totalReferrals, totalEarnings, err := h.affiliateService.GetAffiliateCodeStats(c.Context(), id)
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	return c.JSON(fiber.Map{"total_referrals": totalReferrals, "total_earnings": totalEarnings})
}

func (h *AffiliateHandler) TrackAffiliate(c *fiber.Ctx) error {
	var req model.TrackAffiliateRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}
	if req.Code == "" || req.ReferredUserID == uuid.Nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "code and referred_user_id are required"})
	}
	if err := h.affiliateService.TrackAffiliate(c.Context(), &req); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	return c.JSON(fiber.Map{"message": "referral tracked"})
}
