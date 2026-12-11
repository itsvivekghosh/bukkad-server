package handler

import (
	"time"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type CustomerHandler struct {
	identityService *service.IdentityService
	complianceService *service.ComplianceService
	userService *service.UserService
}

func NewCustomerHandler(identityService *service.IdentityService, complianceService *service.ComplianceService, userService *service.UserService) *CustomerHandler {
	return &CustomerHandler{
		identityService: identityService,
		complianceService: complianceService,
		userService: userService,
	}
}

func (h *CustomerHandler) RegisterRoutes(router fiber.Router) {
	// Customer favorites (admin/customer-specific)
	customers := router.Group("/customers")
	customers.Post("/:customerId/favorites/:restaurantId", h.AddCustomerFavorite)
	customers.Get("/:customerId/favorites", h.ListCustomerFavorites)
	customers.Delete("/:customerId/favorites/:restaurantId", h.RemoveCustomerFavorite)

	// Customer consent
	customers.Post("/:customerId/consent", h.CreateCustomerConsent)
	customers.Get("/:customerId/consent/:purpose", h.GetCustomerConsent)
	customers.Delete("/:customerId/consent/:purpose", h.WithdrawCustomerConsent)
}

func (h *CustomerHandler) AddCustomerFavorite(c *fiber.Ctx) error {
	customerIDStr := c.Params("customerId")
	customerID, err := uuid.Parse(customerIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid customer ID"})
	}

	restaurantIDStr := c.Params("restaurantId")
	restaurantID, err := uuid.Parse(restaurantIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}

	if err := h.userService.AddFavorite(c.Context(), customerID, restaurantID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "favorite added"})
}

func (h *CustomerHandler) ListCustomerFavorites(c *fiber.Ctx) error {
	customerIDStr := c.Params("customerId")
	customerID, err := uuid.Parse(customerIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid customer ID"})
	}

	favorites, err := h.userService.GetFavorites(c.Context(), customerID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(favorites)
}

func (h *CustomerHandler) RemoveCustomerFavorite(c *fiber.Ctx) error {
	customerIDStr := c.Params("customerId")
	customerID, err := uuid.Parse(customerIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid customer ID"})
	}

	restaurantIDStr := c.Params("restaurantId")
	restaurantID, err := uuid.Parse(restaurantIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}

	if err := h.userService.RemoveFavorite(c.Context(), customerID, restaurantID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "favorite removed"})
}

func (h *CustomerHandler) CreateCustomerConsent(c *fiber.Ctx) error {
	customerIDStr := c.Params("customerId")
	customerID, err := uuid.Parse(customerIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid customer ID"})
	}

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

	var expiresAt *time.Time
	if req.ExpiresAt != nil {
		t, err := time.Parse(time.RFC3339, *req.ExpiresAt)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid expires_at format"})
		}
		expiresAt = &t
	}

	err = h.complianceService.UpdateConsent(c.Context(), customerID.String(), req.Purpose, &model.UpdateConsentRequest{
		Purpose:     req.Purpose,
		Consented:   req.Consented,
		ExpiresAt:   expiresAt,
		LegalBasis:  req.LegalBasis,
	})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message":     "consent recorded",
		"customer_id": customerIDStr,
		"purpose":     req.Purpose,
		"consented":   req.Consented,
	})
}

func (h *CustomerHandler) GetCustomerConsent(c *fiber.Ctx) error {
	customerIDStr := c.Params("customerId")
	customerID, err := uuid.Parse(customerIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid customer ID"})
	}

	purpose := c.Params("purpose")

	consents, err := h.complianceService.ListConsents(c.Context(), customerID.String())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	for _, consent := range consents {
		if consent.Purpose == purpose {
			return c.JSON(fiber.Map{
				"customer_id": customerIDStr,
				"purpose":     consent.Purpose,
				"consented":   consent.Consented,
				"consented_at": consent.ConsentedAt,
				"expires_at": consent.ExpiresAt,
				"legal_basis": consent.LegalBasis,
			})
		}
	}

	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "consent not found"})
}

func (h *CustomerHandler) WithdrawCustomerConsent(c *fiber.Ctx) error {
	customerIDStr := c.Params("customerId")
	customerID, err := uuid.Parse(customerIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid customer ID"})
	}

	purpose := c.Params("purpose")

	if err := h.complianceService.DeleteConsent(c.Context(), customerID.String(), purpose); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"message":     "consent withdrawn",
		"customer_id": customerIDStr,
		"purpose":     purpose,
	})
}
