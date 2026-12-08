package handler

import (
	"github.com/bhukkad/identity/internal/service"
	"github.com/gofiber/fiber/v2"
)

type TenantHandler struct {
	platformService *service.PlatformService
}

func NewTenantHandler(platformService *service.PlatformService) *TenantHandler {
	return &TenantHandler{platformService: platformService}
}

func (h *TenantHandler) RegisterRoutes(router fiber.Router) {
	tenants := router.Group("/api/v1/tenants")
	tenants.Get("/by-domain", h.GetTenantByDomain)
	tenants.Get("/:tenantId/verify-domain", h.VerifyTenantDomain)
	tenants.Get("/:tenantId/features/:flag", h.GetTenantFeature)
	tenants.Put("/:tenantId/features/:flag", h.SetTenantFeature)
}

func (h *TenantHandler) GetTenantByDomain(c *fiber.Ctx) error {
	domain := c.Query("domain")
	if domain == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "domain query parameter required"})
	}

	tenant, err := h.platformService.GetTenantByDomain(c.Context(), domain)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(tenant)
}

func (h *TenantHandler) VerifyTenantDomain(c *fiber.Ctx) error {
	tenantID := c.Params("tenantId")
	tenant, err := h.platformService.VerifyTenantDomain(c.Context(), tenantID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(tenant)
}

func (h *TenantHandler) GetTenantFeature(c *fiber.Ctx) error {
	tenantID := c.Params("tenantId")
	flag := c.Params("flag")

	feature, err := h.platformService.GetTenantFeature(c.Context(), tenantID, flag)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(feature)
}

func (h *TenantHandler) SetTenantFeature(c *fiber.Ctx) error {
	tenantID := c.Params("tenantId")
	flag := c.Params("flag")

	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	feature, err := h.platformService.SetTenantFeature(c.Context(), tenantID, flag, req.Enabled)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(feature)
}
