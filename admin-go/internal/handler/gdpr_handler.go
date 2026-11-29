package handler

import (
	"net/http"

	"github.com/bhukkad/admin-go/internal/model"
	"github.com/bhukkad/admin-go/internal/service"
	"github.com/bhukkad/platform-go/v2/auth"
	"github.com/bhukkad/platform-go/v2/observability/metrics"
	"github.com/bhukkad/platform-go/v2/observability/tracing"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type GDPRHandler struct {
	service  *service.AdminService
	authSvc  *auth.AuthService
	metrics  *metrics.Metrics
	tracer   *tracing.Tracer
}

func NewGDPRHandler(svc *service.AdminService, authSvc *auth.AuthService, metrics *metrics.Metrics, tracer *tracing.Tracer) *GDPRHandler {
	return &GDPRHandler{
		service: svc,
		authSvc: authSvc,
		metrics: metrics,
		tracer:  tracer,
	}
}

func (h *GDPRHandler) RegisterRoutes(router *gin.RouterGroup) {
	// GDPR routes (admin only)
	gdpr := router.Group("/gdpr")
	gdpr.Use(h.authSvc.AuthMiddleware())
	gdpr.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))

	// GDPR Requests
	gdpr.POST("/requests", h.CreateGDPRRequest)
	gdpr.GET("/requests", h.ListGDPRRequests)
	gdpr.GET("/requests/:id", h.GetGDPRRequest)
	gdpr.PATCH("/requests/:id", h.UpdateGDPRRequest)
	gdpr.POST("/requests/:id/process", h.ProcessGDPRRequest)
	gdpr.POST("/requests/:id/reject", h.RejectGDPRRequest)

	// Retention Policies
	gdpr.POST("/retention-policies", h.CreateRetentionPolicy)
	gdpr.GET("/retention-policies", h.ListRetentionPolicies)
	gdpr.GET("/retention-policies/:id", h.GetRetentionPolicy)
	gdpr.PATCH("/retention-policies/:id", h.UpdateRetentionPolicy)

	// Data Export Jobs
	gdpr.POST("/export-jobs", h.CreateDataExportJob)
	gdpr.GET("/export-jobs", h.ListDataExportJobs)
	gdpr.GET("/export-jobs/:id", h.GetDataExportJob)
	gdpr.PATCH("/export-jobs/:id", h.UpdateDataExportJob)
}

func (h *GDPRHandler) CreateGDPRRequest(c *gin.Context) {
	var req model.GDPRRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateGDPRRequest")
	defer span.End()

	if err := h.service.CreateGDPRRequest(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, req)
}

func (h *GDPRHandler) ListGDPRRequests(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListGDPRRequests")
	defer span.End()

	var filter model.GDPRRequestFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	requests, total, err := h.service.ListGDPRRequests(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  requests,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *GDPRHandler) GetGDPRRequest(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid GDPR request ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetGDPRRequest")
	defer span.End()

	req, err := h.service.GetGDPRRequest(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if req == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "GDPR request not found"})
		return
	}

	c.JSON(http.StatusOK, req)
}

func (h *GDPRHandler) UpdateGDPRRequest(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid GDPR request ID"})
		return
	}

	var req model.GDPRRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.ID = id

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdateGDPRRequest")
	defer span.End()

	if err := h.service.UpdateGDPRRequest(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, req)
}

func (h *GDPRHandler) ProcessGDPRRequest(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid GDPR request ID"})
		return
	}

	var req struct {
		Status       string `json:"status" binding:"required"`
		DataProvided string `json:"data_provided"`
		Notes        string `json:"notes"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, span := h.tracer.StartSpan(c.Request.Context(), "ProcessGDPRRequest")
	defer span.End()

	err = h.service.ProcessGDPRRequest(c.Request.Context(), id, model.GDPRRequestStatus(req.Status), req.DataProvided, req.Notes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "GDPR request processed successfully"})
}

func (h *GDPRHandler) RejectGDPRRequest(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid GDPR request ID"})
		return
	}

	var req struct {
		Reason string `json:"reason" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, span := h.tracer.StartSpan(c.Request.Context(), "RejectGDPRRequest")
	defer span.End()

	err = h.service.RejectGDPRRequest(c.Request.Context(), id, req.Reason)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "GDPR request rejected"})
}

// Retention Policy handlers
func (h *GDPRHandler) CreateRetentionPolicy(c *gin.Context) {
	var req model.GDPRRetentionPolicy
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, span := h.tracer.StartSpan(c.Request.Context(), "CreateRetentionPolicy")
	defer span.End()

	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	req.CreatedBy, _ = uuid.Parse(userClaims.UserID)

	var err error
	if err = h.service.CreateRetentionPolicy(c.Request.Context(), &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, req)
}

func (h *GDPRHandler) ListRetentionPolicies(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListRetentionPolicies")
	defer span.End()

	var filter model.DataRetentionPolicyFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	policies, total, err := h.service.ListRetentionPolicies(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  policies,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *GDPRHandler) GetRetentionPolicy(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid retention policy ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetRetentionPolicy")
	defer span.End()

	policy, err := h.service.GetRetentionPolicy(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if policy == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Retention policy not found"})
		return
	}

	c.JSON(http.StatusOK, policy)
}

func (h *GDPRHandler) UpdateRetentionPolicy(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid retention policy ID"})
		return
	}

	var req model.GDPRRetentionPolicy
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.ID = id

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdateRetentionPolicy")
	defer span.End()

	if err := h.service.UpdateRetentionPolicy(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, req)
}

// Data Export Job handlers
func (h *GDPRHandler) CreateDataExportJob(c *gin.Context) {
	var req model.DataExportJob
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateDataExportJob")
	defer span.End()

	if err := h.service.CreateDataExportJob(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, req)
}

func (h *GDPRHandler) ListDataExportJobs(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListDataExportJobs")
	defer span.End()

	var filter model.DataExportJobFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	jobs, total, err := h.service.ListDataExportJobs(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  jobs,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *GDPRHandler) GetDataExportJob(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid export job ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetDataExportJob")
	defer span.End()

	job, err := h.service.GetDataExportJob(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if job == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Export job not found"})
		return
	}

	c.JSON(http.StatusOK, job)
}

func (h *GDPRHandler) UpdateDataExportJob(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid export job ID"})
		return
	}

	var req model.DataExportJob
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.ID = id

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdateDataExportJob")
	defer span.End()

	if err := h.service.UpdateDataExportJob(ctx, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, req)
}