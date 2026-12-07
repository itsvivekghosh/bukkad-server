package handler

import (
	"net/http"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	"github.com/bhukkad/platform/auth"
	"github.com/bhukkad/platform/auth/jwt"
	"github.com/bhukkad/platform/observability/tracing"
	"go.opentelemetry.io/otel/trace"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type GDPRHandler struct {
	service  *service.AdminService
	authSvc  *auth.AuthService
	metrics  interface{}
	tracer   trace.Tracer
}

func NewGDPRHandler(svc *service.AdminService, authSvc *auth.AuthService, metrics interface{}, tracer trace.Tracer) *GDPRHandler {
	return &GDPRHandler{
		service: svc,
		authSvc: authSvc,
		metrics: metrics,
		tracer:  tracer,
	}
}

func (h *GDPRHandler) RegisterRoutes(router fiber.Router) {
	// GDPR routes (admin only)
	gdpr := router.Group("/gdpr")
	// gdpr.Use(h.authSvc.AuthMiddleware())
	// gdpr.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))

	// GDPR Requests
	gdpr.Post("/requests", h.CreateGDPRRequest)
	gdpr.Get("/requests", h.ListGDPRRequests)
	gdpr.Get("/requests/:id", h.GetGDPRRequest)
	gdpr.Patch("/requests/:id", h.UpdateGDPRRequest)
	gdpr.Post("/requests/:id/process", h.ProcessGDPRRequest)
	gdpr.Post("/requests/:id/reject", h.RejectGDPRRequest)

	// Retention Policies
	gdpr.Post("/retention-policies", h.CreateRetentionPolicy)
	gdpr.Get("/retention-policies", h.ListRetentionPolicies)
	gdpr.Get("/retention-policies/:id", h.GetRetentionPolicy)
	gdpr.Patch("/retention-policies/:id", h.UpdateRetentionPolicy)

	// Data Export Jobs
	gdpr.Post("/export-jobs", h.CreateDataExportJob)
	gdpr.Get("/export-jobs", h.ListDataExportJobs)
	gdpr.Get("/export-jobs/:id", h.GetDataExportJob)
	gdpr.Patch("/export-jobs/:id", h.UpdateDataExportJob)
}

func (h *GDPRHandler) CreateGDPRRequest(c *fiber.Ctx) error {
	var req model.GDPRRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "CreateGDPRRequest")
	defer span.End()

	if err := h.service.CreateGDPRRequest(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(req)
}

func (h *GDPRHandler) ListGDPRRequests(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "ListGDPRRequests")
	defer span.End()

	var filter model.GDPRRequestFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	requests, total, err := h.service.ListGDPRRequests(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  requests,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *GDPRHandler) GetGDPRRequest(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid GDPR request ID"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetGDPRRequest")
	defer span.End()

	req, err := h.service.GetGDPRRequest(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if req == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "GDPR request not found"})
	}

	return c.Status(http.StatusOK).JSON(req)
}

func (h *GDPRHandler) UpdateGDPRRequest(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid GDPR request ID"})
	}

	var req model.GDPRRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	req.ID = id

	ctx, span := tracing.StartSpan(c.Context(), "UpdateGDPRRequest")
	defer span.End()

	if err := h.service.UpdateGDPRRequest(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(req)
}

func (h *GDPRHandler) ProcessGDPRRequest(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid GDPR request ID"})
	}

	var req struct {
		Status       string `json:"status" binding:"required"`
		DataProvided string `json:"data_provided"`
		Notes        string `json:"notes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	_, span := tracing.StartSpan(c.Context(), "ProcessGDPRRequest")
	defer span.End()

	err = h.service.ProcessGDPRRequest(c.Context(), id, model.GDPRRequestStatus(req.Status), req.DataProvided, req.Notes)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "GDPR request processed successfully"})
}

func (h *GDPRHandler) RejectGDPRRequest(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid GDPR request ID"})
	}

	var req struct {
		Reason string `json:"reason" binding:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	_, span := tracing.StartSpan(c.Context(), "RejectGDPRRequest")
	defer span.End()

	err = h.service.RejectGDPRRequest(c.Context(), id, req.Reason)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "GDPR request rejected"})
}

// Retention Policy handlers
func (h *GDPRHandler) CreateRetentionPolicy(c *fiber.Ctx) error {
	var req model.GDPRRetentionPolicy
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	_, span := tracing.StartSpan(c.Context(), "CreateRetentionPolicy")
	defer span.End()

	claims := c.Locals("claims")
	userClaims := claims.(*jwt.Claims)
	req.CreatedBy, _ = uuid.Parse(userClaims.UserID)

	var err error
	if err = h.service.CreateRetentionPolicy(c.Context(), &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(req)
}

func (h *GDPRHandler) ListRetentionPolicies(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "ListRetentionPolicies")
	defer span.End()

	var filter model.DataRetentionPolicyFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	policies, total, err := h.service.ListRetentionPolicies(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  policies,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *GDPRHandler) GetRetentionPolicy(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid retention policy ID"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetRetentionPolicy")
	defer span.End()

	policy, err := h.service.GetRetentionPolicy(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if policy == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Retention policy not found"})
	}

	return c.Status(http.StatusOK).JSON(policy)
}

func (h *GDPRHandler) UpdateRetentionPolicy(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid retention policy ID"})
	}

	var req model.GDPRRetentionPolicy
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	req.ID = id

	ctx, span := tracing.StartSpan(c.Context(), "UpdateRetentionPolicy")
	defer span.End()

	if err := h.service.UpdateRetentionPolicy(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(req)
}

// Data Export Job handlers
func (h *GDPRHandler) CreateDataExportJob(c *fiber.Ctx) error {
	var req model.DataExportJob
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "CreateDataExportJob")
	defer span.End()

	if err := h.service.CreateDataExportJob(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(req)
}

func (h *GDPRHandler) ListDataExportJobs(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "ListDataExportJobs")
	defer span.End()

	var filter model.DataExportJobFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	jobs, total, err := h.service.ListDataExportJobs(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  jobs,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *GDPRHandler) GetDataExportJob(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid export job ID"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetDataExportJob")
	defer span.End()

	job, err := h.service.GetDataExportJob(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if job == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Export job not found"})
	}

	return c.Status(http.StatusOK).JSON(job)
}

func (h *GDPRHandler) UpdateDataExportJob(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid export job ID"})
	}

	var req model.DataExportJob
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	req.ID = id

	ctx, span := tracing.StartSpan(c.Context(), "UpdateDataExportJob")
	defer span.End()

	if err := h.service.UpdateDataExportJob(ctx, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(req)
}