package handler

import (
	"github.com/bhukkad/identity/internal/service"
	"github.com/gofiber/fiber/v2"
)

type JwksHandler struct {
	jwtService *service.JWTService
}

func NewJwksHandler(jwtService *service.JWTService) *JwksHandler {
	return &JwksHandler{jwtService: jwtService}
}

func (h *JwksHandler) RegisterRoutes(router fiber.Router) {
	router.Get("/.well-known/jwks.json", h.GetJWKS)
	router.Get("/well-known/jwks.json", h.GetJWKS)
	router.Get("/api/v1/.well-known/jwks.json", h.GetJWKS)
}

func (h *JwksHandler) GetJWKS(c *fiber.Ctx) error {
	jwks, err := h.jwtService.GetJWKS(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	c.Set("Content-Type", "application/json")
	c.Set("Cache-Control", "public, max-age=3600")
	return c.JSON(jwks)
}
