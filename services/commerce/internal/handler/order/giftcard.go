package order

import (
	pmiddleware "github.com/bhukkad/platform/middleware"
	"strconv"
	"strings"
	"time"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	order_service "github.com/bhukkad/commerce/internal/service/order"
	"github.com/gofiber/fiber/v2"
	"github.com/shopspring/decimal"
)

type GiftCardHandler struct {
	svc *order_service.GiftCardService
}

func NewGiftCardHandler(svc *order_service.GiftCardService) *GiftCardHandler {
	return &GiftCardHandler{svc: svc}
}

func (h *GiftCardHandler) RegisterRoutes(router fiber.Router) {
	giftcards := router.Group("/gift-cards")
	giftcards.Post("/", h.CreateGiftCard)
	giftcards.Get("/:code", h.GetGiftCard)
	giftcards.Post("/redeem", h.RedeemGiftCard)
	giftcards.Get("/:code/balance", h.GetBalance)
}

type CreateGiftCardRequest struct {
	Amount         string  `json:"amount" validate:"required"`
	RecipientEmail string  `json:"recipient_email" validate:"required,email"`
	RecipientName  string  `json:"recipient_name" validate:"required"`
	Message        string  `json:"message"`
	ExpiresAt      *string `json:"expires_at"`
	IdempotencyKey string  `json:"idempotency_key" validate:"required"`
}

func (h *GiftCardHandler) CreateGiftCard(c *fiber.Ctx) error {
	var req CreateGiftCardRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	amount, err := strconv.ParseFloat(req.Amount, 64)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid amount"})
	}

	var expiresAt *time.Time
	if req.ExpiresAt != nil {
		t, err := time.Parse(time.RFC3339, *req.ExpiresAt)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid expires_at format, use RFC3339"})
		}
		expiresAt = &t
	}

	gc := &order_domain.GiftCard{
		Code:           "", // Will be generated
		Balance:        decimal.NewFromFloat(amount),
		Status:         "ACTIVE",
		Amount:         decimal.NewFromFloat(amount),
		RecipientEmail: req.RecipientEmail,
		RecipientName:  req.RecipientName,
		Message:        req.Message,
		ExpiresAt:      expiresAt,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if req.IdempotencyKey != "" {
		// Check for existing gift card with same idempotency key
		// This would require adding idempotency key field to gift card model
	}

	gc, err = h.svc.CreateGiftCard(c.Context(), gc)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.Status(201).JSON(gc)
}

func (h *GiftCardHandler) GetGiftCard(c *fiber.Ctx) error {
	code := c.Params("code")
	if code == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Gift card code is required"})
	}
	// Reserved segments owned by ExtraHandler (registered later); without
	// this fall-through, /:code shadows /my-cards and /received and returns
	// a spurious 500 "no rows" for those list endpoints.
	if code == "my-cards" || code == "received" {
		return c.Next()
	}

	gc, err := h.svc.GetGiftCard(c.Context(), code)
	if err != nil {
		if strings.Contains(err.Error(), "no rows") {
			return c.Status(404).JSON(fiber.Map{"error": "Gift card not found"})
		}
		return pmiddleware.RespondError(c, 500, err)
	}
	if gc == nil {
		return c.Status(404).JSON(fiber.Map{"error": "Gift card not found"})
	}

	return c.JSON(gc)
}

type RedeemGiftCardRequest struct {
	Code           string `json:"code" validate:"required"`
	CustomerID     int64  `json:"customer_id" validate:"required"`
	IdempotencyKey string `json:"idempotency_key" validate:"required"`
}

func (h *GiftCardHandler) RedeemGiftCard(c *fiber.Ctx) error {
	var req RedeemGiftCardRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	gc, err := h.svc.RedeemGiftCard(c.Context(), req.Code, req.CustomerID)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if gc == nil {
		return c.Status(404).JSON(fiber.Map{"error": "Gift card not found or already redeemed"})
	}

	return c.JSON(gc)
}

func (h *GiftCardHandler) GetBalance(c *fiber.Ctx) error {
	code := c.Params("code")
	if code == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Gift card code is required"})
	}

	balance, err := h.svc.GetBalance(c.Context(), code)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if balance == nil {
		return c.Status(404).JSON(fiber.Map{"error": "Gift card not found"})
	}

	return c.JSON(fiber.Map{"balance": balance})
}
