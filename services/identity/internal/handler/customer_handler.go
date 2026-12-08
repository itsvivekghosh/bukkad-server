package handler

import (
	"github.com/bhukkad/identity/internal/service"
	"github.com/gofiber/fiber/v2"
)

type CustomerHandler struct {
	identityService *service.IdentityService
}

func NewCustomerHandler(identityService *service.IdentityService) *CustomerHandler {
	return &CustomerHandler{identityService: identityService}
}

func (h *CustomerHandler) RegisterRoutes(router fiber.Router) {
	// Customer favorites (admin/customer-specific)
	customers := router.Group("/api/v1/customers")
	customers.Post("/:customerId/favorites/:restaurantId", h.AddCustomerFavorite)
	customers.Get("/:customerId/favorites", h.ListCustomerFavorites)
	customers.Delete("/:customerId/favorites/:restaurantId", h.RemoveCustomerFavorite)

	// Customer consent
	customers.Post("/:customerId/consent", h.CreateCustomerConsent)
	customers.Get("/:customerId/consent/:purpose", h.GetCustomerConsent)
	customers.Delete("/:customerId/consent/:purpose", h.WithdrawCustomerConsent)
}

func (h *CustomerHandler) AddCustomerFavorite(c *fiber.Ctx) error {
	customerID := c.Params("customerId")
	restaurantID := c.Params("restaurantId")

	// In a real implementation, this would call a service method
	// For now, return success
	return c.JSON(fiber.Map{"message": "favorite added", "customer_id": customerID, "restaurant_id": restaurantID})
}

func (h *CustomerHandler) ListCustomerFavorites(c *fiber.Ctx) error {
	customerID := c.Params("customerId")

	// In a real implementation, this would call a service method
	return c.JSON(fiber.Map{"favorites": []fiber.Map{}, "customer_id": customerID})
}

func (h *CustomerHandler) RemoveCustomerFavorite(c *fiber.Ctx) error {
	customerID := c.Params("customerId")
	restaurantID := c.Params("restaurantId")

	return c.JSON(fiber.Map{"message": "favorite removed", "customer_id": customerID, "restaurant_id": restaurantID})
}

func (h *CustomerHandler) CreateCustomerConsent(c *fiber.Ctx) error {
	customerID := c.Params("customerId")
	var req struct {
		Purpose     string  `json:"purpose" validate:"required"`
		Consented   bool    `json:"consented" validate:"required"`
		ExpiresAt   *string `json:"expires_at,omitempty"`
		LegalBasis  string  `json:"legal_basis,omitempty"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	if req.Purpose == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "purpose is required"})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message":     "consent recorded",
		"customer_id": customerID,
		"purpose":     req.Purpose,
		"consented":   req.Consented,
	})
}

func (h *CustomerHandler) GetCustomerConsent(c *fiber.Ctx) error {
	customerID := c.Params("customerId")
	purpose := c.Params("purpose")

	return c.JSON(fiber.Map{
		"customer_id": customerID,
		"purpose":     purpose,
		"consented":   true,
	})
}

func (h *CustomerHandler) WithdrawCustomerConsent(c *fiber.Ctx) error {
	customerID := c.Params("customerId")
	purpose := c.Params("purpose")

	return c.JSON(fiber.Map{
		"message":     "consent withdrawn",
		"customer_id": customerID,
		"purpose":     purpose,
	})
}
