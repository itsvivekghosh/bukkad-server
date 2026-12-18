package handler

import (
	pmiddleware "github.com/bhukkad/platform/middleware"
	"strings"

	piauth "github.com/bhukkad/platform/auth"

	"github.com/bhukkad/identity/internal/model"
	"github.com/bhukkad/identity/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type TenantHandler struct {
	platformService service.PlatformServiceInterface
}

func NewTenantHandler(platformService service.PlatformServiceInterface) *TenantHandler {
	return &TenantHandler{platformService: platformService}
}

func (h *TenantHandler) RegisterRoutes(router fiber.Router) {
	// Tenant administration was previously reachable anonymously (anyone
	// could list/create/delete tenants). List + mutations now require an
	// admin JWT or the mesh service token; single-tenant reads require any
	// authenticated user. Domain resolution stays public: the frontend
	// must resolve the tenant from the host before login.
	tenants := router.Group("/tenants")
	tenants.Get("/", requireAdminOrServiceToken(), h.ListTenants)
	tenants.Post("/", requireAdminOrServiceToken(), h.CreateTenant)
	tenants.Get("/by-domain", h.GetTenantByDomain)
	tenants.Get("/:tenantId", piauth.AuthMiddleware(), h.GetTenantByID)
	tenants.Put("/:tenantId", requireAdminOrServiceToken(), h.UpdateTenant)
	tenants.Delete("/:tenantId", requireAdminOrServiceToken(), h.DeleteTenant)
	tenants.Get("/:tenantId/verify-domain", h.VerifyTenantDomain)
	tenants.Get("/:tenantId/features/:flag", piauth.AuthMiddleware(), h.GetTenantFeature)
	tenants.Put("/:tenantId/features/:flag", requireAdminOrServiceToken(), h.SetTenantFeature)
}

func (h *TenantHandler) ListTenants(c *fiber.Ctx) error {
	tenants, err := h.platformService.ListTenants(c.Context())
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	return c.JSON(fiber.Map{"data": tenants})
}

func (h *TenantHandler) CreateTenant(c *fiber.Ctx) error {
	var req model.CreateTenantRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}

	tenant, err := h.platformService.CreateTenant(c.Context(), &model.CreateTenantRequest{
		Name:        req.Name,
		Domain:      req.Domain,
		Description: req.Description,
		Enabled:     req.Enabled,
	})
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			return pmiddleware.RespondError(c, fiber.StatusConflict, err)
		}
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"id": tenant.ID, "name": tenant.Name})
}

func (h *TenantHandler) GetTenantByDomain(c *fiber.Ctx) error {
	domain := c.Query("domain")
	if domain == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "domain query parameter required"})
	}

	tenant, err := h.platformService.GetTenantByDomain(c.Context(), domain)
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	return c.JSON(tenant)
}

func (h *TenantHandler) GetTenantByID(c *fiber.Ctx) error {
	tenantIDStr := c.Params("tenantId")
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid tenant ID"})
	}

	tenant, err := h.platformService.GetTenantByID(c.Context(), tenantID)
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	return c.JSON(tenant)
}

func (h *TenantHandler) UpdateTenant(c *fiber.Ctx) error {
	tenantIDStr := c.Params("tenantId")
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid tenant ID"})
	}

	var req model.UpdateTenantRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}

	tenant, err := h.platformService.UpdateTenant(c.Context(), tenantID, &model.UpdateTenantRequest{
		Name:        req.Name,
		Domain:      req.Domain,
		Description: req.Description,
		Enabled:     req.Enabled,
	})
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}

	return c.JSON(fiber.Map{"id": tenant.ID, "name": tenant.Name})
}

func (h *TenantHandler) DeleteTenant(c *fiber.Ctx) error {
	tenantIDStr := c.Params("tenantId")
	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid tenant ID"})
	}

	if err := h.platformService.DeleteTenant(c.Context(), tenantID); err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}

	return c.JSON(fiber.Map{"message": "tenant deleted"})
}

func (h *TenantHandler) VerifyTenantDomain(c *fiber.Ctx) error {
	tenantID := c.Params("tenantId")
	domain := c.Query("domain")
	if domain == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "domain query parameter required"})
	}
	verified, err := h.platformService.VerifyTenantDomain(c.Context(), tenantID, domain)
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	return c.JSON(fiber.Map{"tenantId": tenantID, "domain": domain, "verified": verified})
}

func (h *TenantHandler) GetTenantFeature(c *fiber.Ctx) error {
	tenantID := c.Params("tenantId")
	flag := c.Params("flag")

	feature, err := h.platformService.GetTenantFeature(c.Context(), tenantID, flag)
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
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
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}

	feature, err := h.platformService.SetTenantFeature(c.Context(), tenantID, flag, req.Enabled)
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	return c.JSON(feature)
}
