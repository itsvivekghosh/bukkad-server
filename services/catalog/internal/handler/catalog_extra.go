package handler

import (
	"github.com/bhukkad/platform/auth/jwt"
	"net/http"
	"strconv"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func queryFloat(c *fiber.Ctx, key string, def float64) float64 {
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
func (h *CatalogHandler) registerExtraRoutes(protected fiber.Router) {
	admin := protected.Group("/admin")
	// admin.Use(h.authSvc.Authorize("admin", "manager"))

	// Menu item variants
	protected.Post("/menu-items/:id/variants", h.CreateVariant)
	protected.Get("/menu-items/:id/variants", h.GetVariants)
	protected.Get("/menu-items/:id", h.GetMenuItem)
	protected.Patch("/menu-items/:id/availability", h.UpdateAvailability)

	// Ratings
	protected.Post("/ratings", h.CreateRating)
	protected.Get("/ratings/entity/:entity_type/:entity_id", h.GetRatingsByEntity)

	// Images
	protected.Post("/images", h.UploadImage)
	protected.Get("/images/entity/:entity_type/:entity_id", h.GetImagesByEntity)

	// Low stock (manager/admin)
	admin.Get("/inventory/low-stock/:restaurant_id", h.GetLowStockItems)

	// Nearby restaurants
	protected.Get("/restaurants/nearby", h.GetNearbyRestaurants)

	// Restaurant status/hours (owner/admin)
	admin.Patch("/restaurants/:id/status", h.UpdateRestaurantStatus)
	admin.Patch("/restaurants/:id/hours", h.UpdateRestaurantHours)

	// Category update/delete
	admin.Put("/categories/:id", h.UpdateCategory)
	admin.Delete("/categories/:id", h.DeleteCategory)
	protected.Get("/menu-categories/:id", h.GetMenuCategory)

	// Autocomplete refresh (admin)
	admin.Post("/autocomplete/refresh", h.RefreshAutocomplete)

	// Experiment exposure
	protected.Post("/experiments/exposure", h.RecordExposure)
	protected.Get("/experiments/exposure/:key", h.GetExposure)

	// Reviews
	protected.Get("/reviews/:id", h.GetReview)

	h.registerExtraRoutes2(protected)
}

func (h *CatalogHandler) CreateVariant(c *fiber.Ctx) error {
	var v model.MenuItemVariant
	if err := c.BodyParser(&v); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "CreateVariant")
	defer span.End()
	if err := h.service.CreateMenuItemVariant(ctx, &v); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(v)
}

func (h *CatalogHandler) GetVariants(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetVariants")
	defer span.End()
	vs, err := h.service.GetMenuItemVariants(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(vs)
}

func (h *CatalogHandler) GetMenuItem(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetMenuItem")
	defer span.End()
	mi, err := h.service.GetMenuItem(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(mi)
}

func (h *CatalogHandler) UpdateAvailability(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	var req struct {
		IsAvailable bool `json:"is_available"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "UpdateAvailability")
	defer span.End()
	if err := h.service.UpdateMenuItemAvailability(ctx, id, req.IsAvailable); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "availability updated"})
}

func (h *CatalogHandler) CreateRating(c *fiber.Ctx) error {
	var r model.Rating
	if err := c.BodyParser(&r); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "CreateRating")
	defer span.End()
	if err := h.service.CreateRating(ctx, &r); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(r)
}

func (h *CatalogHandler) GetRatingsByEntity(c *fiber.Ctx) error {
	entityType := c.Params("entity_type")
	id, err := uuid.Parse(c.Params("entity_id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetRatingsByEntity")
	defer span.End()
	rs, total, err := h.service.GetRatingsByEntity(ctx, entityType, id, model.SearchFilter{Page: 1, PageSize: 50})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": rs, "total": total})
}

func (h *CatalogHandler) UploadImage(c *fiber.Ctx) error {
	var img model.Image
	if err := c.BodyParser(&img); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "UploadImage")
	defer span.End()
	if err := h.service.UploadImage(ctx, &img); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(img)
}

func (h *CatalogHandler) GetImagesByEntity(c *fiber.Ctx) error {
	entityType := c.Params("entity_type")
	id, err := uuid.Parse(c.Params("entity_id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetImagesByEntity")
	defer span.End()
	imgs, err := h.service.GetImagesByEntity(ctx, entityType, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(imgs)
}

func (h *CatalogHandler) GetLowStockItems(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("restaurant_id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetLowStockItems")
	defer span.End()
	items, err := h.service.GetLowStockItems(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(items)
}

func (h *CatalogHandler) GetNearbyRestaurants(c *fiber.Ctx) error {
	lat := queryFloat(c, "lat", 0)
	lng := queryFloat(c, "lng", 0)
	radius := queryFloat(c, "radius", 5)
	ctx, span := tracing.StartSpan(c.Context(), "GetNearbyRestaurants")
	defer span.End()
	rs, total, err := h.service.GetNearbyRestaurants(ctx, lat, lng, radius, model.RestaurantSearchFilter{})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": rs, "total": total})
}

func (h *CatalogHandler) UpdateRestaurantStatus(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	var req struct {
		IsOpen bool `json:"is_open"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "UpdateRestaurantStatus")
	defer span.End()
	if err := h.service.UpdateRestaurantStatus(ctx, id, req.IsOpen); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "status updated"})
}

func (h *CatalogHandler) UpdateRestaurantHours(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	var req struct {
		Hours string `json:"hours"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "UpdateRestaurantHours")
	defer span.End()
	if err := h.service.UpdateRestaurantOperatingHours(ctx, id, req.Hours); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "hours updated"})
}

func (h *CatalogHandler) UpdateCategory(c *fiber.Ctx) error {
	var cat model.Category
	if err := c.BodyParser(&cat); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "UpdateCategory")
	defer span.End()
	if err := h.service.UpdateCategory(ctx, &cat); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(cat)
}

func (h *CatalogHandler) DeleteCategory(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "DeleteCategory")
	defer span.End()
	if err := h.service.DeleteCategory(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "category deleted"})
}

func (h *CatalogHandler) GetMenuCategory(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetMenuCategory")
	defer span.End()
	mc, err := h.service.GetMenuCategory(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(mc)
}

func (h *CatalogHandler) RefreshAutocomplete(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "RefreshAutocomplete")
	defer span.End()
	if err := h.service.RefreshAutocomplete(ctx); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "autocomplete refreshed"})
}

func (h *CatalogHandler) RecordExposure(c *fiber.Ctx) error {
	var e model.RestaurantExperiment
	if err := c.BodyParser(&e); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "RecordExposure")
	defer span.End()
	if err := h.service.RecordExperimentExposure(ctx, &e); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(fiber.Map{"message": "exposure recorded"})
}

func (h *CatalogHandler) GetExposure(c *fiber.Ctx) error {
	key := c.Params("key")
	claims := c.Locals("claims")
	userClaims := claims.(*jwt.Claims)
	userID, _ := uuid.Parse(userClaims.UserID)
	ctx, span := tracing.StartSpan(c.Context(), "GetExposure")
	defer span.End()
	e, err := h.service.GetExperimentExposure(ctx, key, userID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(e)
}

func (h *CatalogHandler) GetReview(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetReview")
	defer span.End()
	r, err := h.service.GetReview(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(r)
}
func (h *CatalogHandler) UpdateVariant(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	var v model.MenuItemVariant
	if err := c.BodyParser(&v); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	v.ID = id
	ctx, span := tracing.StartSpan(c.Context(), "UpdateVariant")
	defer span.End()
	if err := h.service.UpdateMenuItemVariant(ctx, &v); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(v)
}

func (h *CatalogHandler) DeleteVariant(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "DeleteVariant")
	defer span.End()
	if err := h.service.DeleteMenuItemVariant(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "variant deleted"})
}

func (h *CatalogHandler) DeleteImage(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "DeleteImage")
	defer span.End()
	if err := h.service.DeleteImage(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "image deleted"})
}

func (h *CatalogHandler) registerExtraRoutes2(protected fiber.Router) {
	protected.Put("/menu-item-variants/:id", h.UpdateVariant)
	protected.Delete("/menu-item-variants/:id", h.DeleteVariant)
	protected.Delete("/images/:id", h.DeleteImage)
}
