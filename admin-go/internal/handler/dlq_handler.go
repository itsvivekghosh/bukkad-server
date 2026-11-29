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

type DLQHandler struct {
	service   *service.AdminService
	authSvc   *auth.AuthService
	metrics   *metrics.Metrics
	tracer    *tracing.Tracer
}

func NewDLQHandler(svc *service.AdminService, authSvc *auth.AuthService, metrics *metrics.Metrics, tracer *tracing.Tracer) *DLQHandler {
	return &DLQHandler{
		service: svc,
		authSvc: authSvc,
		metrics: metrics,
		tracer:  tracer,
	}
}

func (h *DLQHandler) RegisterRoutes(router *gin.RouterGroup) {
	// DLQ routes (admin only)
	dlq := router.Group("/dlq")
	dlq.Use(h.authSvc.AuthMiddleware())
	dlq.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin"))
	dlq.GET("", h.ListDLQEntries)
	dlq.GET("/:id", h.GetDLQEntry)
	dlq.POST("/:id/retry", h.RetryDLQEntry)
	dlq.POST("/:id/resolve", h.ResolveDLQEntry)
	dlq.POST("/:id/discard", h.DiscardDLQEntry)
}

func (h *DLQHandler) ListDLQEntries(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListDLQEntries")
	defer span.End()

	var filter model.DLQFilter
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	entries, total, err := h.service.ListDLQEntries(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  entries,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *DLQHandler) GetDLQEntry(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid DLQ entry ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetDLQEntry")
	defer span.End()

	entry, err := h.service.GetDLQEntry(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if entry == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "DLQ entry not found"})
		return
	}

	c.JSON(http.StatusOK, entry)
}

func (h *DLQHandler) RetryDLQEntry(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid DLQ entry ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "RetryDLQEntry")
	defer span.End()

	var req model.DLQRetryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.MaxRetries != nil {
		entry, err := h.service.GetDLQEntry(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if entry != nil {
			entry.MaxRetries = *req.MaxRetries
			if err := h.service.UpdateDLQEntry(c.Request.Context(), entry); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
		}
	}

	err = h.service.RetryDLQEntry(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "DLQ entry queued for retry"})
}

func (h *DLQHandler) ResolveDLQEntry(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid DLQ entry ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ResolveDLQEntry")
	defer span.End()

	var req model.DLQResolveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	resolvedBy, _ := uuid.Parse(userClaims.UserID)

	if req.Action != "retry" && req.Action != "discard" && req.Action != "resolve" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid action, must be: retry, discard, or resolve"})
		return
	}

	switch req.Action {
	case "retry":
		if req.MaxRetries != nil {
			entry, err := h.service.GetDLQEntry(c.Request.Context(), id)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			if entry != nil {
				entry.MaxRetries = *req.MaxRetries
				if err := h.service.UpdateDLQEntry(c.Request.Context(), entry); err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
					return
				}
			}
		}
		err = h.service.RetryDLQEntry(ctx, id)
	case "discard":
		err = h.service.DiscardDLQEntry(ctx, id, uuid.MustParse(userClaims.UserID), req.Notes)
	case "resolve":
		err = h.service.ResolveDLQEntry(ctx, id, resolvedBy, req.Notes)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "DLQ entry " + req.Action + "ed successfully"})
}

func (h *DLQHandler) DiscardDLQEntry(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid DLQ entry ID"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "DiscardDLQEntry")
	defer span.End()

	var req model.DLQResolveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	resolvedBy, _ := uuid.Parse(userClaims.UserID)

	err = h.service.DiscardDLQEntry(ctx, id, resolvedBy, req.Notes)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "DLQ entry discarded successfully"})
}