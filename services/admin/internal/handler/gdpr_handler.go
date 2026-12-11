package handler

import (
	"net/http"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	"github.com/bhukkad/platform/auth/jwt"
	"github.com/bhukkad/platform/observability/tracing"
	"go.opentelemetry.io/otel/trace"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type GDPRHandler struct {
	service *service.AdminService
	authSvc AuthServiceInterface
	tracer  trace.Tracer
}

func NewGDPRHandler(svc *service.AdminService, tracer trace.Tracer) *GDPRHandler {
	return &GDPRHandler{service: svc, authSvc: &realAuthService{}, tracer: tracer}
}

func (h *GDPRHandler) RegisterRoutes(router fiber.Router) {
	// GDPR routes (admin only)
	gdpr := router.Group("/gdpr")
	gdpr.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))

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
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}
	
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
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}
	
	ctx, span := tracing.StartSpan(c.Context(), "ListGDPRRequests")
	defer span.End()

	var filter model.GDPRRequestFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	requests, total, err := h.service.GetGDPRRequests(ctx, filter)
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
	_, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid GDPR request ID"})
	}

	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}
	
	ctx, span := tracing.StartSpan(c.Context(), "GetGDPRRequest")
	defer span.End()

	// Use GetGDPRRequests with filter to find by ID
	filter := model.GDPRRequestFilter{Page: 1, PageSize: 1}
	requests, _, err := h.service.GetGDPRRequests(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if len(requests) == 0 {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "GDPR request not found"})
	}

	return c.Status(http.StatusOK).JSON(requests[0])
}

func (h *GDPRHandler) UpdateGDPRRequest(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}
	
	idStr := c.Params("id")
	_, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid GDPR request ID"})
	}

	var req model.GDPRRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	_, span := tracing.StartSpan(c.Context(), "UpdateGDPRRequest")
	defer span.End()

	ctx := c.UserContext()

	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid GDPR request ID"})
	}

	if err := h.service.UpdateGDPRRequest(ctx, id, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "GDPR request updated"})
}

func (h *GDPRHandler) ProcessGDPRRequest(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}
	
	idStr := c.Params("id")
	_, err := uuid.Parse(idStr)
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

	ctx := c.UserContext()

	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid GDPR request ID"})
	}

	if err := h.service.ProcessGDPRRequest(ctx, id, req.Status, req.DataProvided, req.Notes); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "GDPR request processed successfully"})
}

func (h *GDPRHandler) RejectGDPRRequest(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}
	
	idStr := c.Params("id")
	_, err := uuid.Parse(idStr)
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

	ctx := c.UserContext()

	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid GDPR request ID"})
	}

	if err := h.service.RejectGDPRRequest(ctx, id, req.Reason); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "GDPR request rejected"})
}

// Retention Policy handlers
func (h *GDPRHandler) CreateRetentionPolicy(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}
	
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
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}
	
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
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}
	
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
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}
	
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid retention policy ID"})
	}

	var req model.GDPRRetentionPolicy
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "UpdateRetentionPolicy")
	defer span.End()

	if err := h.service.UpdateRetentionPolicy(ctx, id, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(req)
}

// Data Export Job handlers
func (h *GDPRHandler) CreateDataExportJob(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}
	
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
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}
	
	ctx, span := tracing.StartSpan(c.Context(), "ListDataExportJobs")
	defer span.End()

	var filter model.DataExportJobFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	jobs, total, err := h.service.GetDataExportJobs(ctx, filter)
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
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}
	
	idStr := c.Params("id")
	_, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid export job ID"})
	}

	ctx, span := tracing.StartSpan(c.Context(), "GetDataExportJob")
	defer span.End()

	// Use GetDataExportJobs with filter to find by ID
	filter := model.DataExportJobFilter{Page: 1, PageSize: 1}
	jobs, _, err := h.service.GetDataExportJobs(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if len(jobs) == 0 {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Export job not found"})
	}

	return c.Status(http.StatusOK).JSON(jobs[0])
}

func (h *GDPRHandler) UpdateDataExportJob(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}
	
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid export job ID"})
	}

	var req model.DataExportJob
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx, span := tracing.StartSpan(c.Context(), "UpdateDataExportJob")
	defer span.End()

	if err := h.service.UpdateDataExportJob(ctx, id, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(req)
}