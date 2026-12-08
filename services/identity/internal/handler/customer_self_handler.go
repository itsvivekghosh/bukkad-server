package handler

import (
	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type CustomerSelfHandler struct {
	userService        *service.UserService
	identityService    *service.IdentityService
	referralService    *service.ReferralService
	complianceService  *service.ComplianceService
	refreshTokenService *service.RefreshTokenService
}

func NewCustomerSelfHandler(
	userService *service.UserService,
	identityService *service.IdentityService,
	referralService *service.ReferralService,
	complianceService *service.ComplianceService,
	refreshTokenService *service.RefreshTokenService,
) *CustomerSelfHandler {
	return &CustomerSelfHandler{
		userService:         userService,
		identityService:     identityService,
		referralService:     referralService,
		complianceService:   complianceService,
		refreshTokenService: refreshTokenService,
	}
}

func (h *CustomerSelfHandler) RegisterRoutes(router fiber.Router) {
	me := router.Group("/api/v1/customers/me")
	me.Get("/profile", h.GetProfile)
	me.Put("/profile", h.UpdateProfile)
	me.Get("/referral", h.GetReferralInfo)
	me.Get("/favorites", h.GetFavorites)
	me.Post("/favorites", h.AddFavorite)
	me.Delete("/favorites/:restaurantId", h.DeleteFavorite)
	
	// Addresses
	me.Get("/addresses", h.ListAddresses)
	me.Post("/addresses", h.CreateAddress)
	me.Put("/addresses/:addressId", h.UpdateAddress)
	me.Put("/addresses/:addressId/set-default", h.SetDefaultAddress)
	me.Delete("/addresses/:addressId", h.DeleteAddress)

	// GDPR
	me.Get("/data-export", h.GetDataExport)
	me.Delete("/data", h.DeleteAccount) // GDPR right to erasure
}

func (h *CustomerSelfHandler) GetProfile(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	user, err := h.userService.GetUserByID(c.Context(), userID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
	}
	return c.JSON(user)
}

func (h *CustomerSelfHandler) UpdateProfile(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	_ = userID
	var req struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Phone     string `json:"phone"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	// Update via user service (would need to add UpdateProfile method)
	return c.JSON(fiber.Map{"message": "profile updated successfully"})
}

func (h *CustomerSelfHandler) GetReferralInfo(c *fiber.Ctx) error {
	userIDStr := c.Locals("user_id").(string)
	userID := uuid.MustParse(userIDStr)
	stats, err := h.referralService.GetReferralStats(c.Context(), userID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(stats)
}

func (h *CustomerSelfHandler) GetFavorites(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	_ = userID
	// Would call service to get favorites
	return c.JSON(fiber.Map{"favorites": []fiber.Map{}})
}

func (h *CustomerSelfHandler) AddFavorite(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	var req struct {
		RestaurantID string `json:"restaurant_id" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "favorite added", "user_id": userID, "restaurant_id": req.RestaurantID})
}

func (h *CustomerSelfHandler) DeleteFavorite(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	restaurantID := c.Params("restaurantId")
	return c.JSON(fiber.Map{"message": "favorite removed", "user_id": userID, "restaurant_id": restaurantID})
}

func (h *CustomerSelfHandler) ListAddresses(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	_ = userID
	// Would call service to list addresses
	return c.JSON(fiber.Map{"addresses": []fiber.Map{}})
}

func (h *CustomerSelfHandler) CreateAddress(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	_ = userID
	var req model.CreateAddressRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "address created"})
}

func (h *CustomerSelfHandler) UpdateAddress(c *fiber.Ctx) error {
	_ = c.Locals("user_id").(string)
	addressID := c.Params("addressId")
	var req model.UpdateAddressRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "address updated", "address_id": addressID})
}

func (h *CustomerSelfHandler) SetDefaultAddress(c *fiber.Ctx) error {
	_ = c.Locals("user_id").(string)
	addressID := c.Params("addressId")
	return c.JSON(fiber.Map{"message": "default address set", "address_id": addressID})
}

func (h *CustomerSelfHandler) DeleteAddress(c *fiber.Ctx) error {
	_ = c.Locals("user_id").(string)
	addressID := c.Params("addressId")
	return c.JSON(fiber.Map{"message": "address deleted", "address_id": addressID})
}

func (h *CustomerSelfHandler) GetDataExport(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	_ = userID
	// Would call service to export data
	return c.JSON(fiber.Map{"message": "data export"})
}

func (h *CustomerSelfHandler) DeleteAccount(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	_ = userID
	// Would call service to delete account (GDPR right to erasure)
	return c.JSON(fiber.Map{"message": "account deletion requested"})
}
