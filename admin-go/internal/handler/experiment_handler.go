package handler

import (
	"net/http"
	"strconv"

	"github.com/bhukkad/admin-go/internal/model"
	"github.com/bhukkad/admin-go/internal/service"
	"github.com/bhukkad/platform-go/v2/auth"
	"github.com/bhukkad/platform-go/v2/observability/metrics"
	"github.com/bhukkad/platform-go/v2/observability/tracing"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ExperimentHandler struct {
	service *service.AdminService
	authSvc *auth.AuthService
	metrics *metrics.Metrics
	tracer  *tracing.Tracer
}

func NewExperimentHandler(svc *service.AdminService, authSvc *auth.AuthService, metrics *metrics.Metrics, tracer *tracing.Tracer) *ExperimentHandler {
	return &ExperimentHandler{service: svc, authSvc: authSvc, metrics: metrics, tracer: tracer}
}

func (h *ExperimentHandler) RegisterRoutes(router *gin.RouterGroup) {
	e := router.Group("/experiments")
	e.Use(h.authSvc.AuthMiddleware(), h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	e.POST("", h.CreateExperiment)
	e.GET("", h.ListExperiments)
	e.GET("/:id", h.GetExperimentByID)
	e.GET("/key/:key", h.GetExperimentByKey)
	e.PATCH("/:id", h.UpdateExperiment)
	e.DELETE("/:id", h.DeleteExperiment)
	e.GET("/:key/exposures", h.ListExposures)
}

func (h *ExperimentHandler) CreateExperiment(c *gin.Context) {
	var req model.ExperimentCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateExperiment")
	defer span.End()
	resp, err := h.service.CreateExperiment(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, resp)
}

func (h *ExperimentHandler) ListExperiments(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListExperiments")
	defer span.End()
	var filter model.ExperimentFilter
	filter.Status = nil
	if s := c.Query("status"); s != "" {
		filter.Status = &s
	}
	filter.Page = queryIntAdmin(c, "page", 1)
	filter.PageSize = queryIntAdmin(c, "page_size", 20)
	items, total, err := h.service.ListExperiments(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items, "total": total})
}

func (h *ExperimentHandler) GetExperimentByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetExperimentByID")
	defer span.End()
	resp, err := h.service.GetExperimentByID(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *ExperimentHandler) GetExperimentByKey(c *gin.Context) {
	key := c.Param("key")
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetExperimentByKey")
	defer span.End()
	resp, err := h.service.GetExperimentByKey(ctx, key)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *ExperimentHandler) UpdateExperiment(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req model.ExperimentUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.ID = id
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdateExperiment")
	defer span.End()
	resp, err := h.service.UpdateExperiment(ctx, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (h *ExperimentHandler) DeleteExperiment(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "DeleteExperiment")
	defer span.End()
	if err := h.service.DeleteExperiment(ctx, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "experiment deleted"})
}

func (h *ExperimentHandler) ListExposures(c *gin.Context) {
	key := c.Param("key")
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListExposures")
	defer span.End()
	items, err := h.service.ListExperimentExposures(ctx, key, queryIntAdmin(c, "limit", 50), queryIntAdmin(c, "offset", 0))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

func queryIntAdmin(c *gin.Context, key string, def int) int {
	if v := c.Query(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}