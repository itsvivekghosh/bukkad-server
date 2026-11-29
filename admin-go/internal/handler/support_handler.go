package handler

import (
	"net/http"
	"time"

	"github.com/bhukkad/admin-go/internal/model"
	"github.com/bhukkad/admin-go/internal/service"
	"github.com/bhukkad/platform-go/v2/auth"
	"github.com/bhukkad/platform-go/v2/observability/metrics"
	"github.com/bhukkad/platform-go/v2/observability/tracing"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// SupportHandler exposes dispute resolution and support ticket endpoints.
type SupportHandler struct {
	svc     *service.SupportService
	authSvc *auth.AuthService
	metrics *metrics.Metrics
	tracer  *tracing.Tracer
}

func NewSupportHandler(svc *service.SupportService, authSvc *auth.AuthService, metrics *metrics.Metrics, tracer *tracing.Tracer) *SupportHandler {
	return &SupportHandler{
		svc:     svc,
		authSvc: authSvc,
		metrics: metrics,
		tracer:  tracer,
	}
}

func (h *SupportHandler) RegisterRoutes(router *gin.RouterGroup) {
	protected := router.Group("")
	protected.Use(h.authSvc.AuthMiddleware())

	// Customer-facing dispute routes.
	disputes := protected.Group("/disputes")
	disputes.POST("", h.FileDispute)
	disputes.GET("/mine", h.ListMyDisputes)

	// Admin dispute routes.
	adminDisputes := protected.Group("/admin/disputes")
	adminDisputes.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin", "moderator"))
	adminDisputes.GET("", h.ListDisputes)
	adminDisputes.GET("/:id", h.GetDispute)
	adminDisputes.POST("/resolve/:id", h.ResolveDispute)
	adminDisputes.POST("/auto-resolve", h.AutoResolve)

	// Customer-facing support ticket routes.
	tickets := protected.Group("/support/tickets")
	tickets.POST("", h.CreateTicket)
	tickets.GET("", h.ListMyTickets)

	// Admin support ticket routes.
	adminTickets := protected.Group("/admin/support/tickets")
	adminTickets.Use(h.authSvc.RequireAnyRoleMiddleware("super_admin", "admin", "support"))
	adminTickets.GET("", h.ListTickets)
	adminTickets.PUT("/:id/status", h.UpdateTicketStatus)
	adminTickets.GET("/:id/sla", h.GetTicketSLA)
}

func (h *SupportHandler) FileDispute(c *gin.Context) {
	var req struct {
		OrderID          string `json:"order_id" binding:"required"`
		Type             string `json:"type" binding:"required"`
		CustomerEvidence string `json:"customer_evidence" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	customerID, ok := customerIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authenticated customer required"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "FileDispute")
	defer span.End()

	dispute, err := h.svc.FileDispute(ctx, customerID, req.OrderID, model.DisputeRequest{
		Type:             req.Type,
		CustomerEvidence: req.CustomerEvidence,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, dispute)
}

func (h *SupportHandler) ListMyDisputes(c *gin.Context) {
	customerID, ok := customerIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authenticated customer required"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListMyDisputes")
	defer span.End()

	disputes, err := h.svc.ListDisputesForCustomer(ctx, customerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, disputes)
}

func (h *SupportHandler) ListDisputes(c *gin.Context) {
	var filter model.DisputeFilter
	if v := c.Query("status"); v != "" {
		filter.Status = &v
	}
	if v := c.Query("type"); v != "" {
		filter.Type = &v
	}
	if v := c.Query("customer_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid customer_id"})
			return
		}
		filter.CustomerID = &id
	}
	filter.Page = queryInt(c, "page", 1)
	filter.PageSize = queryInt(c, "page_size", 20)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListDisputes")
	defer span.End()

	disputes, total, err := h.svc.ListDisputesForAdmin(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": disputes, "total": total, "page": filter.Page, "size": filter.PageSize})
}

func (h *SupportHandler) GetDispute(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid dispute id"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetDispute")
	defer span.End()

	dispute, err := h.svc.GetDispute(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if dispute == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "dispute not found"})
		return
	}
	c.JSON(http.StatusOK, dispute)
}

func (h *SupportHandler) ResolveDispute(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid dispute id"})
		return
	}

	var req model.DisputeResolveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ResolveDispute")
	defer span.End()

	dispute, err := h.svc.ManualResolve(ctx, adminIDFromContext(c), id, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, dispute)
}

func (h *SupportHandler) AutoResolve(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "AutoResolve")
	defer span.End()

	resolved, err := h.svc.TriggerAutoResolution(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"resolved": resolved})
}

func (h *SupportHandler) CreateTicket(c *gin.Context) {
	var req model.SupportTicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	customerID, ok := customerIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authenticated customer required"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateTicket")
	defer span.End()

	ticket, err := h.svc.CreateTicket(ctx, customerID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, ticket)
}

func (h *SupportHandler) ListMyTickets(c *gin.Context) {
	customerID, ok := customerIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "authenticated customer required"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListMyTickets")
	defer span.End()

	tickets, err := h.svc.ListCustomerTickets(ctx, customerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, tickets)
}

func (h *SupportHandler) ListTickets(c *gin.Context) {
	var filter model.SupportTicketFilter
	if v := c.Query("status"); v != "" {
		filter.Status = &v
	}
	if v := c.Query("priority"); v != "" {
		filter.Priority = &v
	}
	filter.Page = queryInt(c, "page", 1)
	filter.PageSize = queryInt(c, "page_size", 20)

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListTickets")
	defer span.End()

	tickets, total, err := h.svc.ListAllTickets(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": tickets, "total": total, "page": filter.Page, "size": filter.PageSize})
}

func (h *SupportHandler) UpdateTicketStatus(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ticket id"})
		return
	}

	var req model.SupportTicketUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdateTicketStatus")
	defer span.End()

	ticket, err := h.svc.AdminUpdateTicketStatus(ctx, adminIDFromContext(c), id, req.Status, req.ResolutionNotes)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, ticket)
}

func (h *SupportHandler) GetTicketSLA(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ticket id"})
		return
	}

	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetTicketSLA")
	defer span.End()

	breached, remaining, deadline, err := h.svc.TicketSLAStatus(ctx, id, time.Now().UTC())
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"breached":  breached,
		"remaining": remaining.String(),
		"deadline":  deadline,
	})
}

func customerIDFromContext(c *gin.Context) (uuid.UUID, bool) {
	v, exists := c.Get("claims")
	if !exists {
		return uuid.Nil, false
	}
	claims, ok := v.(*auth.Claims)
	if !ok {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(claims.UserID)
	if err != nil {
		return uuid.Nil, false
	}
	return id, true
}
