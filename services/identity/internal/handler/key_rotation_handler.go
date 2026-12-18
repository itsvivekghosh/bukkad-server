package handler

import (
	"github.com/bhukkad/identity/internal/service"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"github.com/gofiber/fiber/v2"
)

type KeyRotationHandler struct {
	jwtService service.JWTServiceInterface
}

func NewKeyRotationHandler(jwtService service.JWTServiceInterface) *KeyRotationHandler {
	return &KeyRotationHandler{jwtService: jwtService}
}

func (h *KeyRotationHandler) RegisterRoutes(router fiber.Router) {
	// Key rotation/status were previously anonymous — anyone could rotate
	// signing keys (DoS) or inspect key state.
	admin := router.Group("/admin/jwt", requireAdminOrServiceToken())
	admin.Post("/refresh", h.RefreshKeys)
	admin.Get("/status", h.GetKeyStatus)
}

func (h *KeyRotationHandler) RefreshKeys(c *fiber.Ctx) error {
	err := h.jwtService.RefreshJWTKeys(c.Context())
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	return c.JSON(fiber.Map{"message": "JWT keys rotated", "kid": "bhukkad-identity-key-1"})
}

func (h *KeyRotationHandler) GetKeyStatus(c *fiber.Ctx) error {
	status, err := h.jwtService.GetJWTKeyStatus(c.Context())
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	return c.JSON(status)
}
