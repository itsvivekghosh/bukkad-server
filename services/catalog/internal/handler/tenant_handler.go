package handler

import (
	"context"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"net/http"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/platform/authz"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/trace"
)

// TenantServiceInterface defines the subset of CatalogServiceInterface used by TenantHandler.
type TenantServiceInterface interface {
	ListTenants(ctx context.Context) ([]*model.Tenant, error)
	CreateTenant(ctx context.Context, tenant *model.Tenant) error
	UpdateTenant(ctx context.Context, tenant *model.Tenant) error
	DeleteTenant(ctx context.Context, id uuid.UUID) error
}

// TenantHandler handles tenant-related HTTP endpoints.
type TenantHandler struct {
	service     TenantServiceInterface
	authSvc     AuthServiceInterface
	metrics     interface{}
	tracer      trace.Tracer
	authzEngine *authz.PolicyEngine
}

// NewTenantHandler creates a new TenantHandler.
func NewTenantHandler(svc TenantServiceInterface, authSvc AuthServiceInterface, metrics interface{}, tracer trace.Tracer) *TenantHandler {
	return &TenantHandler{
		service: svc,
		authSvc: authSvc,
		metrics: metrics,
		tracer:  tracer,
	}
}

// SetAuthzEngine sets the ABAC policy engine.
func (h *TenantHandler) SetAuthzEngine(e *authz.PolicyEngine) {
	h.authzEngine = e
}

func (h *TenantHandler) startSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return tracing.StartSpan(ctx, name)
}

// ListTenantsHandler lists tenants (admin).
func (h *TenantHandler) ListTenantsHandler(c *fiber.Ctx) error {
	ctx, span := h.startSpan(c.Context(), "ListTenants")
	defer span.End()
	tenants, err := h.service.ListTenants(ctx)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": tenants})
}

// CreateTenantHandler creates a tenant (admin).
func (h *TenantHandler) CreateTenantHandler(c *fiber.Ctx) error {
	var req model.Tenant
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}
	ctx, span := h.startSpan(c.Context(), "CreateTenant")
	defer span.End()
	if err := h.service.CreateTenant(ctx, &req); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusCreated).JSON(req)
}

// UpdateTenantHandler updates a tenant (admin).
func (h *TenantHandler) UpdateTenantHandler(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("tenantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid tenant ID"})
	}
	var req model.Tenant
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}
	req.ID = id
	ctx, span := h.startSpan(c.Context(), "UpdateTenant")
	defer span.End()
	if err := h.service.UpdateTenant(ctx, &req); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(req)
}

// DeleteTenantHandler deactivates/deletes a tenant (admin).
func (h *TenantHandler) DeleteTenantHandler(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("tenantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid tenant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "DeleteTenant")
	defer span.End()
	if err := h.service.DeleteTenant(ctx, id); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Tenant deactivated", "id": id})
}
