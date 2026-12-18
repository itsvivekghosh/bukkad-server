package handler

import (
	"github.com/bhukkad/identity/internal/service"
	piauth "github.com/bhukkad/platform/auth"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type PlatformHandler struct {
	platformService service.PlatformServiceInterface
}

func NewPlatformHandler(platformService service.PlatformServiceInterface) *PlatformHandler {
	return &PlatformHandler{platformService: platformService}
}

func (h *PlatformHandler) RegisterRoutes(router fiber.Router) {
	platform := router.Group("/platform")
	platform.Get("/status", h.GetPlatformStatus)
	platform.Get("/cities", h.GetPlatformCities)
	platform.Get("/tenants/:domain", h.GetTenantByDomain)
	platform.Post("/cities", piauth.AuthMiddleware(), h.CreateCity)
	platform.Delete("/cities/:id", piauth.AuthMiddleware(), h.DeleteCity)
}

func (h *PlatformHandler) GetPlatformStatus(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"status": "ok", "service": "identity"})
}

func (h *PlatformHandler) GetPlatformCities(c *fiber.Ctx) error {
	cities, err := h.platformService.GetPlatformCities(c.Context())
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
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
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	return c.JSON(tenant)
}

func isAdminLocals(c *fiber.Ctx) bool {
	roles, _ := c.Locals("roles").([]string)
	for _, r := range roles {
		if r == "admin" || r == "super_admin" {
			return true
		}
	}
	return false
}

// CreateCity handles POST /platform/cities (admin only).
func (h *PlatformHandler) CreateCity(c *fiber.Ctx) error {
	if !isAdminLocals(c) {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "admin role required"})
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := c.BodyParser(&req); err != nil || req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "name is required"})
	}
	id, err := h.platformService.CreateCity(c.Context(), req.Name)
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	if id == "" {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "city already exists"})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"id": id, "name": req.Name})
}

// DeleteCity handles DELETE /platform/cities/:id (admin only).
func (h *PlatformHandler) DeleteCity(c *fiber.Ctx) error {
	if !isAdminLocals(c) {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "admin role required"})
	}
	if _, err := uuid.Parse(c.Params("id")); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid city ID"})
	}
	if err := h.platformService.DeleteCity(c.Context(), c.Params("id")); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	return c.JSON(fiber.Map{"message": "city deleted"})
}
