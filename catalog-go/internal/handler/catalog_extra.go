package handler

import (
	"net/http"
	"strconv"

	"github.com/bhukkad/catalog-go/internal/model"
	"github.com/bhukkad/platform-go/v2/auth"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func queryFloat(c *gin.Context, key string, def float64) float64 {
	if v := c.Query(key); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return def
}

// registerExtraRoutes wires the remaining service methods (variants, ratings,
// images, low-stock, nearby, restaurant status/hours, category update/delete,
// menu item get, autocomplete refresh, experiment exposure).
func (h *CatalogHandler) registerExtraRoutes(protected *gin.RouterGroup) {
	admin := protected.Group("/admin")
	admin.Use(h.authSvc.RequireAnyRoleMiddleware("admin", "manager"))

	// Menu item variants
	protected.POST("/menu-items/:id/variants", h.CreateVariant)
	protected.GET("/menu-items/:id/variants", h.GetVariants)
	protected.GET("/menu-items/:id", h.GetMenuItem)
	protected.PATCH("/menu-items/:id/availability", h.UpdateAvailability)

	// Ratings
	protected.POST("/ratings", h.CreateRating)
	protected.GET("/ratings/entity/:entity_type/:entity_id", h.GetRatingsByEntity)

	// Images
	protected.POST("/images", h.UploadImage)
	protected.GET("/images/entity/:entity_type/:entity_id", h.GetImagesByEntity)

	// Low stock (manager/admin)
	admin.GET("/inventory/low-stock/:restaurant_id", h.GetLowStockItems)

	// Nearby restaurants
	protected.GET("/restaurants/nearby", h.GetNearbyRestaurants)

	// Restaurant status/hours (owner/admin)
	admin.PATCH("/restaurants/:id/status", h.UpdateRestaurantStatus)
	admin.PATCH("/restaurants/:id/hours", h.UpdateRestaurantHours)

	// Category update/delete
	admin.PUT("/categories/:id", h.UpdateCategory)
	admin.DELETE("/categories/:id", h.DeleteCategory)
	protected.GET("/menu-categories/:id", h.GetMenuCategory)

	// Autocomplete refresh (admin)
	admin.POST("/autocomplete/refresh", h.RefreshAutocomplete)

	// Experiment exposure
	protected.POST("/experiments/exposure", h.RecordExposure)
	protected.GET("/experiments/exposure/:key", h.GetExposure)

	// Reviews
	protected.GET("/reviews/:id", h.GetReview)

	h.registerExtraRoutes2(protected)
}

func (h *CatalogHandler) CreateVariant(c *gin.Context) {
	var v model.MenuItemVariant
	if err := c.ShouldBindJSON(&v); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateVariant")
	defer span.End()
	if err := h.service.CreateMenuItemVariant(ctx, &v); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, v)
}

func (h *CatalogHandler) GetVariants(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetVariants")
	defer span.End()
	vs, err := h.service.GetMenuItemVariants(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, vs)
}

func (h *CatalogHandler) GetMenuItem(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetMenuItem")
	defer span.End()
	mi, err := h.service.GetMenuItem(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, mi)
}

func (h *CatalogHandler) UpdateAvailability(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req struct {
		IsAvailable bool `json:"is_available"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdateAvailability")
	defer span.End()
	if err := h.service.UpdateMenuItemAvailability(ctx, id, req.IsAvailable); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "availability updated"})
}

func (h *CatalogHandler) CreateRating(c *gin.Context) {
	var r model.Rating
	if err := c.ShouldBindJSON(&r); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "CreateRating")
	defer span.End()
	if err := h.service.CreateRating(ctx, &r); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, r)
}

func (h *CatalogHandler) GetRatingsByEntity(c *gin.Context) {
	entityType := c.Param("entity_type")
	id, err := uuid.Parse(c.Param("entity_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetRatingsByEntity")
	defer span.End()
	rs, total, err := h.service.GetRatingsByEntity(ctx, entityType, id, model.SearchFilter{Page: 1, PageSize: 50})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rs, "total": total})
}

func (h *CatalogHandler) UploadImage(c *gin.Context) {
	var img model.Image
	if err := c.ShouldBindJSON(&img); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UploadImage")
	defer span.End()
	if err := h.service.UploadImage(ctx, &img); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, img)
}

func (h *CatalogHandler) GetImagesByEntity(c *gin.Context) {
	entityType := c.Param("entity_type")
	id, err := uuid.Parse(c.Param("entity_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetImagesByEntity")
	defer span.End()
	imgs, err := h.service.GetImagesByEntity(ctx, entityType, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, imgs)
}

func (h *CatalogHandler) GetLowStockItems(c *gin.Context) {
	id, err := uuid.Parse(c.Param("restaurant_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetLowStockItems")
	defer span.End()
	items, err := h.service.GetLowStockItems(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *CatalogHandler) GetNearbyRestaurants(c *gin.Context) {
	lat := queryFloat(c, "lat", 0)
	lng := queryFloat(c, "lng", 0)
	radius := queryFloat(c, "radius", 5)
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetNearbyRestaurants")
	defer span.End()
	rs, total, err := h.service.GetNearbyRestaurants(ctx, lat, lng, radius, model.RestaurantSearchFilter{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rs, "total": total})
}

func (h *CatalogHandler) UpdateRestaurantStatus(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req struct {
		IsOpen bool `json:"is_open"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdateRestaurantStatus")
	defer span.End()
	if err := h.service.UpdateRestaurantStatus(ctx, id, req.IsOpen); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "status updated"})
}

func (h *CatalogHandler) UpdateRestaurantHours(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req struct {
		Hours string `json:"hours"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdateRestaurantHours")
	defer span.End()
	if err := h.service.UpdateRestaurantOperatingHours(ctx, id, req.Hours); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "hours updated"})
}

func (h *CatalogHandler) UpdateCategory(c *gin.Context) {
	var cat model.Category
	if err := c.ShouldBindJSON(&cat); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdateCategory")
	defer span.End()
	if err := h.service.UpdateCategory(ctx, &cat); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, cat)
}

func (h *CatalogHandler) DeleteCategory(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "DeleteCategory")
	defer span.End()
	if err := h.service.DeleteCategory(ctx, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "category deleted"})
}

func (h *CatalogHandler) GetMenuCategory(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetMenuCategory")
	defer span.End()
	mc, err := h.service.GetMenuCategory(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, mc)
}

func (h *CatalogHandler) RefreshAutocomplete(c *gin.Context) {
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "RefreshAutocomplete")
	defer span.End()
	if err := h.service.RefreshAutocomplete(ctx); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "autocomplete refreshed"})
}

func (h *CatalogHandler) RecordExposure(c *gin.Context) {
	var e model.RestaurantExperiment
	if err := c.ShouldBindJSON(&e); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "RecordExposure")
	defer span.End()
	if err := h.service.RecordExperimentExposure(ctx, &e); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "exposure recorded"})
}

func (h *CatalogHandler) GetExposure(c *gin.Context) {
	key := c.Param("key")
	claims, _ := c.Get("claims")
	userClaims := claims.(*auth.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetExposure")
	defer span.End()
	e, err := h.service.GetExperimentExposure(ctx, key, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, e)
}

func (h *CatalogHandler) GetReview(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "GetReview")
	defer span.End()
	r, err := h.service.GetReview(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, r)
}
func (h *CatalogHandler) UpdateVariant(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var v model.MenuItemVariant
	if err := c.ShouldBindJSON(&v); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	v.ID = id
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "UpdateVariant")
	defer span.End()
	if err := h.service.UpdateMenuItemVariant(ctx, &v); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, v)
}

func (h *CatalogHandler) DeleteVariant(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "DeleteVariant")
	defer span.End()
	if err := h.service.DeleteMenuItemVariant(ctx, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "variant deleted"})
}

func (h *CatalogHandler) DeleteImage(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	ctx, span := h.tracer.StartSpan(c.Request.Context(), "DeleteImage")
	defer span.End()
	if err := h.service.DeleteImage(ctx, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "image deleted"})
}

func (h *CatalogHandler) registerExtraRoutes2(protected *gin.RouterGroup) {
	protected.PUT("/menu-item-variants/:id", h.UpdateVariant)
	protected.DELETE("/menu-item-variants/:id", h.DeleteVariant)
	protected.DELETE("/images/:id", h.DeleteImage)
}
