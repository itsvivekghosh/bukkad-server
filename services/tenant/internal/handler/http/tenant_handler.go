package http

import (
	"errors"
	"strings"
	"time"

	"github.com/bhukkad/tenant/internal/domain/dto"
	"github.com/bhukkad/tenant/internal/domain/service"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type TenantHandler struct {
	tenantService service.TenantService
	logger        *zap.Logger
}

func NewTenantHandler(tenantService service.TenantService, logger *zap.Logger) *TenantHandler {
	return &TenantHandler{
		tenantService: tenantService,
		logger:        logger,
	}
}

func (h *TenantHandler) RegisterRoutes(router fiber.Router) {
	api := router.Group("/api/v1/tenants")

	// Tenant CRUD
	api.Post("/", h.CreateTenant)
	api.Get("/", h.ListTenants)
	api.Get("/:id", h.GetTenant)
	api.Put("/:id", h.UpdateTenant)
	api.Delete("/:id", h.DeleteTenant)

	// By slug and domain
	api.Get("/by-slug/:slug", h.GetTenantBySlug)
	api.Get("/by-domain/:domain", h.GetTenantByDomain)

	// Owner tenants
	api.Get("/owner/:owner_id", h.GetTenantsByOwner)

	// Onboarding
	onboarding := api.Group("/onboarding")
	onboarding.Post("/", h.StartOnboarding)
	onboarding.Post("/:session_id/step", h.CompleteOnboardingStep)
	onboarding.Get("/:session_id", h.GetOnboardingStatus)

	// Domain verification
	domains := api.Group("/domains")
	domains.Post("/verify", h.VerifyDomain)
	domains.Get("/:domain/status", h.GetDomainStatus)
	domains.Post("/request", h.RequestDomainVerification)

	// Feature flags
	features := api.Group("/:tenant_id/features")
	features.Get("/", h.GetFeatureFlags)
	features.Put("/", h.UpdateFeatureFlags)
	features.Get("/:key", h.GetFeatureFlag)
	features.Put("/:key/override", h.SetFeatureFlagOverride)

	// Usage and Quota
	api.Post("/:tenant_id/usage", h.GetUsage)
	api.Post("/:tenant_id/quota", h.GetQuota)
	api.Put("/:tenant_id/quota", h.SetQuota)
}

func (h *TenantHandler) CreateTenant(c *fiber.Ctx) error {
	var req struct {
		Name         string            `json:"name" validate:"required"`
		Slug         string            `json:"slug" validate:"required"`
		Domain       string            `json:"domain,omitempty"`
		OwnerID      string            `json:"owner_id" validate:"required"`
		Settings     map[string]string `json:"settings,omitempty"`
		FeatureFlags map[string]string `json:"feature_flags,omitempty"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	ownerID, err := uuid.Parse(req.OwnerID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid owner ID"})
	}

	resp, err := h.tenantService.CreateTenant(c.Context(), &service.CreateTenantRequest{
		Name:         req.Name,
		Slug:         req.Slug,
		Domain:       req.Domain,
		OwnerID:      ownerID,
		Settings:     req.Settings,
		FeatureFlags: req.FeatureFlags,
	})
	if err != nil {
		return h.handleError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(resp)
}

func (h *TenantHandler) GetTenant(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant ID required"})
	}

	// Validate UUID format early
	if _, err := uuid.Parse(id); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid tenant ID format"})
	}

	resp, err := h.tenantService.GetTenant(c.Context(), id)
	if err != nil {
		return h.handleError(c, err)
	}

	if resp == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Tenant not found"})
	}

	return c.JSON(resp)
}

func (h *TenantHandler) GetTenantBySlug(c *fiber.Ctx) error {
	slug := c.Params("slug")
	if slug == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Slug required"})
	}

	resp, err := h.tenantService.GetTenantBySlug(c.Context(), slug)
	if err != nil {
		return h.handleError(c, err)
	}

	return c.JSON(resp)
}

func (h *TenantHandler) GetTenantByDomain(c *fiber.Ctx) error {
	domain := c.Params("domain")
	if domain == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Domain required"})
	}

	resp, err := h.tenantService.GetTenantByDomain(c.Context(), domain)
	if err != nil {
		return h.handleError(c, err)
	}

	return c.JSON(resp)
}

func (h *TenantHandler) GetTenantsByOwner(c *fiber.Ctx) error {
	ownerIDStr := c.Params("owner_id")
	if ownerIDStr == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Owner ID required"})
	}

	ownerID, err := uuid.Parse(ownerIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid owner ID"})
	}

	resp, err := h.tenantService.GetTenantByOwner(c.Context(), ownerID)
	if err != nil {
		return h.handleError(c, err)
	}

	return c.JSON(resp)
}

func (h *TenantHandler) UpdateTenant(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant ID required"})
	}

	var req struct {
		Name         string            `json:"name,omitempty"`
		Domain       string            `json:"domain,omitempty"`
		LogoURL      string            `json:"logo_url,omitempty"`
		Status       string            `json:"status,omitempty"`
		Settings     map[string]string `json:"settings,omitempty"`
		FeatureFlags map[string]string `json:"feature_flags,omitempty"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	resp, err := h.tenantService.UpdateTenant(c.Context(), id, &service.UpdateTenantRequest{
		Name:         req.Name,
		Domain:       req.Domain,
		LogoURL:      req.LogoURL,
		Status:       req.Status,
		Settings:     req.Settings,
		FeatureFlags: req.FeatureFlags,
	})
	if err != nil {
		return h.handleError(c, err)
	}

	return c.JSON(resp)
}

func (h *TenantHandler) DeleteTenant(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant ID required"})
	}

	err := h.tenantService.DeleteTenant(c.Context(), id)
	if err != nil {
		return h.handleError(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *TenantHandler) ListTenants(c *fiber.Ctx) error {
	limit := c.QueryInt("limit", 20)
	offset := c.QueryInt("offset", 0)

	if limit > 100 {
		limit = 100
	}

	resp, total, err := h.tenantService.ListTenants(c.Context(), limit, offset)
	if err != nil {
		return h.handleError(c, err)
	}

	return c.JSON(fiber.Map{
		"data":   resp,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// Onboarding handlers

func (h *TenantHandler) StartOnboarding(c *fiber.Ctx) error {
	var req struct {
		Name    string `json:"name" validate:"required"`
		Slug    string `json:"slug" validate:"required"`
		OwnerID string `json:"owner_id" validate:"required"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	ownerID, err := uuid.Parse(req.OwnerID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid owner ID"})
	}

	resp, err := h.tenantService.StartOnboarding(c.Context(), &service.StartOnboardingRequest{
		Name:    req.Name,
		Slug:    req.Slug,
		OwnerID: ownerID,
	})
	if err != nil {
		return h.handleError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(resp)
}

func (h *TenantHandler) CompleteOnboardingStep(c *fiber.Ctx) error {
	sessionID := c.Params("session_id")
	if sessionID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Session ID required"})
	}

	var req struct {
		Step int               `json:"step" validate:"required,min=1,max=5"`
		Data map[string]string `json:"data,omitempty"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	resp, err := h.tenantService.CompleteOnboardingStep(c.Context(), &service.CompleteOnboardingStepRequest{
		SessionID: sessionID,
		Step:      req.Step,
		Data:      req.Data,
	})
	if err != nil {
		return h.handleError(c, err)
	}

	return c.JSON(resp)
}

func (h *TenantHandler) GetOnboardingStatus(c *fiber.Ctx) error {
	sessionID := c.Params("session_id")
	if sessionID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Session ID required"})
	}

	resp, err := h.tenantService.GetOnboardingStatus(c.Context(), sessionID)
	if err != nil {
		return h.handleError(c, err)
	}

	return c.JSON(resp)
}

// Domain verification handlers

func (h *TenantHandler) VerifyDomain(c *fiber.Ctx) error {
	var req struct {
		Domain string `json:"domain" validate:"required"`
		Method string `json:"method" validate:"required,oneof=dns_txt dns_cname http"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	resp, err := h.tenantService.VerifyDomain(c.Context(), &service.VerifyDomainRequest{
		Domain: req.Domain,
		Method: req.Method,
	})
	if err != nil {
		return h.handleError(c, err)
	}

	return c.JSON(resp)
}

func (h *TenantHandler) GetDomainStatus(c *fiber.Ctx) error {
	domain := c.Params("domain")
	if domain == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Domain required"})
	}

	resp, err := h.tenantService.GetDomainStatus(c.Context(), domain)
	if err != nil {
		return h.handleError(c, err)
	}

	return c.JSON(resp)
}

func (h *TenantHandler) RequestDomainVerification(c *fiber.Ctx) error {
	var req struct {
		Domain string `json:"domain" validate:"required"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	resp, err := h.tenantService.RequestDomainVerification(c.Context(), &service.RequestDomainVerificationRequest{
		Domain: req.Domain,
	})
	if err != nil {
		return h.handleError(c, err)
	}

	return c.JSON(resp)
}

// Feature flag handlers

func (h *TenantHandler) GetFeatureFlags(c *fiber.Ctx) error {
	tenantID := c.Params("tenant_id")
	if tenantID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant ID required"})
	}

	resp, err := h.tenantService.GetFeatureFlags(c.Context(), tenantID)
	if err != nil {
		return h.handleError(c, err)
	}

	return c.JSON(resp)
}

func (h *TenantHandler) UpdateFeatureFlags(c *fiber.Ctx) error {
	tenantID := c.Params("tenant_id")
	if tenantID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant ID required"})
	}

	var req map[string]*dto.FeatureFlagDTO
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	err := h.tenantService.UpdateFeatureFlags(c.Context(), tenantID, req)
	if err != nil {
		return h.handleError(c, err)
	}

	// Return updated flags
	updated, err := h.tenantService.GetFeatureFlags(c.Context(), tenantID)
	if err != nil {
		return h.handleError(c, err)
	}

	return c.JSON(updated)
}

func (h *TenantHandler) GetFeatureFlag(c *fiber.Ctx) error {
	tenantID := c.Params("tenant_id")
	key := c.Params("key")
	if tenantID == "" || key == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant ID and key required"})
	}

	resp, err := h.tenantService.GetFeatureFlag(c.Context(), tenantID, key)
	if err != nil {
		return h.handleError(c, err)
	}

	return c.JSON(resp)
}

func (h *TenantHandler) SetFeatureFlagOverride(c *fiber.Ctx) error {
	tenantID := c.Params("tenant_id")
	key := c.Params("key")
	if tenantID == "" || key == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant ID and key required"})
	}

	var req *dto.FeatureFlagDTO
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	err := h.tenantService.SetFeatureFlagOverride(c.Context(), tenantID, key, req)
	if err != nil {
		return h.handleError(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// Usage and Quota handlers

func (h *TenantHandler) GetUsage(c *fiber.Ctx) error {
	tenantID := c.Params("tenant_id")
	if tenantID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant ID required"})
	}

	var req struct {
		Metrics     []string  `json:"metrics,omitempty"`
		WindowStart time.Time `json:"window_start"`
		WindowEnd   time.Time `json:"window_end"`
		Buckets     int       `json:"buckets,omitempty"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	resp, err := h.tenantService.GetUsage(c.Context(), &dto.GetUsageRequest{
		TenantID:    tenantID,
		Metrics:     req.Metrics,
		WindowStart: req.WindowStart,
		WindowEnd:   req.WindowEnd,
		Buckets:     req.Buckets,
	})
	if err != nil {
		return h.handleError(c, err)
	}

	return c.JSON(resp)
}

func (h *TenantHandler) GetQuota(c *fiber.Ctx) error {
	tenantID := c.Params("tenant_id")
	if tenantID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant ID required"})
	}

	var req struct {
		Metrics []string `json:"metrics,omitempty"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	resp, err := h.tenantService.GetQuota(c.Context(), &dto.GetQuotaRequest{
		TenantID: tenantID,
		Metrics:  req.Metrics,
	})
	if err != nil {
		return h.handleError(c, err)
	}

	return c.JSON(resp)
}

func (h *TenantHandler) SetQuota(c *fiber.Ctx) error {
	tenantID := c.Params("tenant_id")
	if tenantID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Tenant ID required"})
	}

	var req struct {
		Quotas map[string]int64 `json:"quotas" validate:"required"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	resp, err := h.tenantService.SetQuota(c.Context(), &dto.SetQuotaRequest{
		TenantID: tenantID,
		Quotas:   req.Quotas,
	})
	if err != nil {
		return h.handleError(c, err)
	}

	return c.JSON(resp)
}

func (h *TenantHandler) handleError(c *fiber.Ctx, err error) error {
	h.logger.Error("Tenant handler error", zap.Error(err))

	switch {
	case errors.Is(err, service.ErrTenantNotFound),
		errors.Is(err, service.ErrOnboardingNotFound),
		errors.Is(err, service.ErrDomainNotVerified),
		errors.Is(err, service.ErrFeatureFlagNotFound):
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "resource not found"})
	case errors.Is(err, service.ErrTenantSlugExists),
		errors.Is(err, service.ErrTenantDomainExists):
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "conflict"})
	case errors.Is(err, service.ErrTenantNotActive):
		return c.Status(fiber.StatusPreconditionFailed).JSON(fiber.Map{"error": "tenant not active"})
	case errors.Is(err, service.ErrInvalidStep):
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
	case errors.Is(err, service.ErrQuotaExceeded):
		return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{"error": "quota exceeded", "retryable": true})
	case strings.Contains(err.Error(), "invalid domain format"):
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
	case strings.Contains(err.Error(), "duplicate key"):
		// Raw PG unique violations leaking from lower layers are conflicts,
		// not server faults.
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "conflict"})
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Internal server error"})
	}
}
