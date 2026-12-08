package handler

import (
	"github.com/bhukkad/identity/internal/service"
	"github.com/gofiber/fiber/v2"
)

type PlatformHandler struct {
	platformService *service.PlatformService
}

func NewPlatformHandler(platformService *service.PlatformService) *PlatformHandler {
	return &PlatformHandler{platformService: platformService}
}

func (h *PlatformHandler) RegisterRoutes(router fiber.Router) {
	platform := router.Group("/api/v1/platform")
	platform.Get("/cities", h.GetPlatformCities)
	platform.Get("/tenants/:domain", h.GetTenantByDomain)
}

func (h *PlatformHandler) GetPlatformCities(c *fiber.Ctx) error {
	cities, err := h.platformService.GetPlatformCities(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"cities": cities})
}

func (h *PlatformHandler) GetTenantByDomain(c *fiber.Ctx) error {
	domain := c.Params("domain")
	if domain == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "domain parameter required"})
	}

	tenant, err := h.platformService.GetTenantByDomain(c.Context(), domain)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(tenant)
}
