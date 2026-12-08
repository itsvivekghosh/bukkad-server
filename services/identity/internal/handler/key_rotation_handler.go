package handler

import (
	"github.com/bhukkad/identity/internal/service"
	"github.com/gofiber/fiber/v2"
)

type KeyRotationHandler struct {
	jwtService *service.JWTService
}

func NewKeyRotationHandler(jwtService *service.JWTService) *KeyRotationHandler {
	return &KeyRotationHandler{jwtService: jwtService}
}

func (h *KeyRotationHandler) RegisterRoutes(router fiber.Router) {
	admin := router.Group("/api/v1/admin/jwt")
	admin.Post("/refresh", h.RefreshKeys)
	admin.Get("/status", h.GetKeyStatus)
}

func (h *KeyRotationHandler) RefreshKeys(c *fiber.Ctx) error {
	err := h.jwtService.RefreshJWTKeys(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "JWT keys rotated", "kid": "bhukkad-identity-key-1"})
}

func (h *KeyRotationHandler) GetKeyStatus(c *fiber.Ctx) error {
	status, err := h.jwtService.GetJWTKeyStatus(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(status)
}
