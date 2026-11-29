package handler

import (
	"net/http"
	"strconv"

	"github.com/bhukkad/catalog-go/internal/model"
	"github.com/bhukkad/platform-go/v2/auth"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// registerExtendedRoutes wires pricing, alerts, tenants, bulk, recommendations,
// surprise-me, experiment admin, and menu-ops endpoints.
func (h *CatalogHandler) registerExtendedRoutes(protected *gin.RouterGroup) {
	admin := protected.Group("/admin")
	admin.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))

	// Dynamic pricing
	pricing := protected.Group("/pricing")
	pricing.POST("", h.CreatePricingRule)
	pricing.GET("", h.ListPricingRules)
	pricing.DELETE("/:ruleId", h.DeletePricingRule)

	// Inventory alerts
	alerts := protected.Group("/inventory/alerts")
	alerts.POST("", h.RaiseAlert)
	alerts.GET("", h.ListAlerts)

	// Tenants (admin)
	tenants := admin.Group("/tenants")
	tenants.GET("", h.ListTenants)
	tenants.POST("", h.CreateTenant)
	tenants.PUT("/:id", h.UpdateTenant)
	tenants.DELETE("/:id", h.DeleteTenant)

	// Bulk menu upsert
	admin.POST("/restaurants/:restaurantId/menu/bulk", h.BulkUpsert)

	// Recommendations
	recs := protected.Group("/customers/me/recommendations")
	recs.GET("/reorder", h.ReorderSuggestions)
	recs.GET("/for-you", h.ForYou)

	// Surprise me
	protected.GET("/customers/surprise-me", h.SurpriseMe)

	// Experiment admin
	admin.GET("/experiments/:key/exposures", h.ExperimentExposures)
}

func (h *CatalogHandler) CreatePricingRule(c *gin.Context) {
	var p model.DynamicPricingRule
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreatePricingRule")
	defer span.End()
	if err := h.service.CreatePricingRule(ctx, &p); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, p)
}

func (h *CatalogHandler) ListPricingRules(c *gin.Context) {
	rid, err := uuid.Parse(c.Query("restaurant_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "restaurant_id required"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListPricingRules")
	defer span.End()
	rules, err := h.service.ListPricingRules(ctx, rid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, rules)
}

func (h *CatalogHandler) DeletePricingRule(c *gin.Context) {
	id, err := uuid.Parse(c.Param("ruleId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "DeletePricingRule")
	defer span.End()
	if err := h.service.DeletePricingRule(ctx, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "rule deleted"})
}

func (h *CatalogHandler) RaiseAlert(c *gin.Context) {
	var a model.InventoryAlert
	if err := c.ShouldBindJSON(&a); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "RaiseAlert")
	defer span.End()
	if err := h.service.RaiseInventoryAlert(ctx, &a); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, a)
}

func (h *CatalogHandler) ListAlerts(c *gin.Context) {
	mid, err := uuid.Parse(c.Query("menu_item_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "menu_item_id required"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListAlerts")
	defer span.End()
	alerts, err := h.service.ListInventoryAlerts(ctx, mid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, alerts)
}

func (h *CatalogHandler) CreateTenant(c *gin.Context) {
	var t model.Tenant
	if err := c.ShouldBindJSON(&t); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateTenant")
	defer span.End()
	if err := h.service.CreateTenant(ctx, &t); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, t)
}

func (h *CatalogHandler) ListTenants(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ListTenants")
	defer span.End()
	ts, err := h.service.ListTenants(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, ts)
}

func (h *CatalogHandler) UpdateTenant(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var t model.Tenant
	if err := c.ShouldBindJSON(&t); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	t.ID = id
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdateTenant")
	defer span.End()
	if err := h.service.UpdateTenant(ctx, &t); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, t)
}

func (h *CatalogHandler) DeleteTenant(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "DeleteTenant")
	defer span.End()
	if err := h.service.DeleteTenant(ctx, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "tenant deleted"})
}

func (h *CatalogHandler) BulkUpsert(c *gin.Context) {
	rid, err := uuid.Parse(c.Param("restaurantId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid restaurant id"})
		return
	}
	var items []model.BulkMenuItem
	if err := c.ShouldBindJSON(&items); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "BulkUpsert")
	defer span.End()
	if err := h.service.BulkUpsertMenuItems(ctx, rid, items); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "menu upserted", "count": len(items)})
}

func (h *CatalogHandler) ReorderSuggestions(c *gin.Context) {
	uid := h.currentUserID(c)
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ReorderSuggestions")
	defer span.End()
	rs, err := h.service.GetReorderSuggestions(ctx, uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, rs)
}

func (h *CatalogHandler) ForYou(c *gin.Context) {
	uid := h.currentUserID(c)
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ForYou")
	defer span.End()
	rs, err := h.service.GetForYou(ctx, uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, rs)
}

func (h *CatalogHandler) SurpriseMe(c *gin.Context) {
	uid := h.currentUserID(c)
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "SurpriseMe")
	defer span.End()
	r, err := h.service.SurpriseMe(ctx, uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, r)
}

func (h *CatalogHandler) ExperimentExposures(c *gin.Context) {
	key := c.Param("key")
	limit := 50
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "ExperimentExposures")
	defer span.End()
	exp, err := h.service.GetExperimentExposure(ctx, key, uuid.Nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"experiment_key": key, "exposure": exp, "limit": limit})
}

var _ = auth.Claims{}

func (h *CatalogHandler) currentUserID(c *gin.Context) uuid.UUID {
	raw, ok := c.Get("claims")
	if !ok {
		return uuid.Nil
	}
	claims, ok := raw.(*auth.Claims)
	if !ok || claims == nil {
		return uuid.Nil
	}
	id, _ := uuid.Parse(claims.UserID)
	return id
}