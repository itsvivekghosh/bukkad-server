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

// registerExtendedRoutes wires pricing, alerts, tenants, bulk, recommendations,
// surprise-me, experiment admin, and menu-ops endpoints.
func (h *CatalogHandler) registerExtendedRoutes(protected fiber.Router) {
	admin := protected.Group("/admin")
	// admin.Use(h.authSvc.Authorize("admin", "manager"))

	// Dynamic pricing
	pricing := protected.Group("/pricing")
	pricing.Post("", h.CreatePricingRule)
	pricing.Get("", h.ListPricingRules)
	pricing.Delete("/:ruleId", h.DeletePricingRule)

	// Inventory alerts
	alerts := protected.Group("/inventory/alerts")
	alerts.Post("", h.RaiseAlert)
	alerts.Get("", h.ListAlerts)

	// Tenants (admin)
	tenants := admin.Group("/tenants")
	tenants.Get("", h.ListTenants)
	tenants.Post("", h.CreateTenant)
	tenants.Put("/:id", h.UpdateTenant)
	tenants.Delete("/:id", h.DeleteTenant)

	// Bulk menu upsert
	admin.Post("/restaurants/:restaurantId/menu/bulk", h.BulkUpsert)

	// Recommendations
	recs := protected.Group("/customers/me/recommendations")
	recs.Get("/reorder", h.ReorderSuggestions)
	recs.Get("/for-you", h.ForYou)
	recs.Get("/feed-rank", h.ReorderSuggestions)
	recs.Get("/time-aware", h.ForYou)

	// Surprise me
	protected.Get("/customers/surprise-me", h.SurpriseMe)

	// Experiment admin
	admin.Get("/experiments/:key/exposures", h.ExperimentExposures)

	// Restaurant categories (Java MenuCategoryController alias: /api/v1/restaurants/categories)
	restCat := protected.Group("/restaurants/categories")
	restCat.Get("", h.ListMenuCategories)
	restCat.Post("", h.CreateMenuCategory)
	restCat.Put("/:id", h.UpdateMenuCategory)
	restCat.Delete("/:id", h.DeleteMenuCategory)

	// Inventory stock-reservation enabled (Java alias: /api/v1/inventory/stock-reservation/enabled)
	protected.Get("/inventory/stock-reservation/enabled", h.StockReservationEnabled)

	// Internal restaurant owner lookup (Java InternalRestaurantController: /api/v1/internal/restaurants/{id}/owner)
	protected.Get("/internal/restaurants/:restaurantId/owner", h.GetRestaurantOwner)

	// Internal menu snapshot (Java InternalMenuController: /internal/menu/snapshot)
	protected.Get("/internal/menu/snapshot", h.MenuSnapshot)

	// Owner settlements cursor (Java RestaurantOwnerController: /api/v1/restaurants/owner/{id}/settlements/cursor)
	protected.Get("/restaurants/owner/:id/settlements/cursor", h.GetOwnerSettlementsCursor)
}

func (h *CatalogHandler) CreatePricingRule(c *fiber.Ctx) error {
	var p model.DynamicPricingRule
	if err := c.BodyParser(&p); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "CreatePricingRule")
	defer span.End()
	if err := h.service.CreatePricingRule(ctx, &p); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(p)
}

func (h *CatalogHandler) ListPricingRules(c *fiber.Ctx) error {
	rid, err := uuid.Parse(c.Query("restaurant_id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "restaurant_id required"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "ListPricingRules")
	defer span.End()
	rules, err := h.service.ListPricingRules(ctx, rid)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(rules)
}

func (h *CatalogHandler) DeletePricingRule(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("ruleId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "DeletePricingRule")
	defer span.End()
	if err := h.service.DeletePricingRule(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "rule deleted"})
}

func (h *CatalogHandler) RaiseAlert(c *fiber.Ctx) error {
	var a model.InventoryAlert
	if err := c.BodyParser(&a); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "RaiseAlert")
	defer span.End()
	if err := h.service.RaiseInventoryAlert(ctx, &a); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(a)
}

func (h *CatalogHandler) ListAlerts(c *fiber.Ctx) error {
	mid, err := uuid.Parse(c.Query("menu_item_id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "menu_item_id required"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "ListAlerts")
	defer span.End()
	alerts, err := h.service.ListInventoryAlerts(ctx, mid)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(alerts)
}

func (h *CatalogHandler) CreateTenant(c *fiber.Ctx) error {
	var t model.Tenant
	if err := c.BodyParser(&t); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "CreateTenant")
	defer span.End()
	if err := h.service.CreateTenant(ctx, &t); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(t)
}

func (h *CatalogHandler) ListTenants(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "ListTenants")
	defer span.End()
	ts, err := h.service.ListTenants(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(ts)
}

func (h *CatalogHandler) UpdateTenant(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	var t model.Tenant
	if err := c.BodyParser(&t); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	t.ID = id
	ctx, span := tracing.StartSpan(c.Context(), "UpdateTenant")
	defer span.End()
	if err := h.service.UpdateTenant(ctx, &t); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(t)
}

func (h *CatalogHandler) DeleteTenant(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "DeleteTenant")
	defer span.End()
	if err := h.service.DeleteTenant(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "tenant deleted"})
}

func (h *CatalogHandler) BulkUpsert(c *fiber.Ctx) error {
	rid, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant id"})
	}
	var items []model.BulkMenuItem
	if err := c.BodyParser(&items); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "BulkUpsert")
	defer span.End()
	if err := h.service.BulkUpsertMenuItems(ctx, rid, items); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "menu upserted", "count": len(items)})
}

func (h *CatalogHandler) ReorderSuggestions(c *fiber.Ctx) error {
	uid := h.currentUserID(c)
	ctx, span := tracing.StartSpan(c.Context(), "ReorderSuggestions")
	defer span.End()
	rs, err := h.service.GetReorderSuggestions(ctx, uid)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(rs)
}

func (h *CatalogHandler) ForYou(c *fiber.Ctx) error {
	uid := h.currentUserID(c)
	ctx, span := tracing.StartSpan(c.Context(), "ForYou")
	defer span.End()
	rs, err := h.service.GetForYou(ctx, uid)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(rs)
}

func (h *CatalogHandler) SurpriseMe(c *fiber.Ctx) error {
	uid := h.currentUserID(c)
	ctx, span := tracing.StartSpan(c.Context(), "SurpriseMe")
	defer span.End()
	r, err := h.service.SurpriseMe(ctx, uid)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(r)
}

func (h *CatalogHandler) ExperimentExposures(c *fiber.Ctx) error {
	key := c.Params("key")
	limit := 50
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = n
		}
	}
	ctx, span := tracing.StartSpan(c.Context(), "ExperimentExposures")
	defer span.End()
	exp, err := h.service.GetExperimentExposure(ctx, key, uuid.Nil)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"experiment_key": key, "exposure": exp, "limit": limit})
}

var _ = jwt.Claims{}

func (h *CatalogHandler) currentUserID(c *fiber.Ctx) uuid.UUID {
	raw := c.Locals("claims")
	claims, ok := raw.(*jwt.Claims)
	if !ok || claims == nil {
		return uuid.Nil
	}
	id, _ := uuid.Parse(claims.UserID)
	return id
}
// GetRestaurantOwner handles GET /api/v1/internal/restaurants/:restaurantId/owner
func (h *CatalogHandler) GetRestaurantOwner(c *fiber.Ctx) error {
	restaurantID := c.Params("restaurantId")
	owner, err := h.service.GetRestaurantOwner(c.Context(), restaurantID)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(owner)
}

// MenuSnapshot handles GET /internal/menu/snapshot
func (h *CatalogHandler) MenuSnapshot(c *fiber.Ctx) error {
	restaurantID := c.Query("restaurant_id")
	if restaurantID == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "restaurant_id required"})
	}
	snapshot, err := h.service.GetMenuSnapshot(c.Context(), restaurantID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(snapshot)
}

// GetOwnerSettlementsCursor handles GET /api/v1/restaurants/owner/:id/settlements/cursor
func (h *CatalogHandler) GetOwnerSettlementsCursor(c *fiber.Ctx) error {
	id := c.Params("id")
	cursor := c.Query("cursor", "")
	limit := 20
	if l := c.Query("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}
	settlements, next, err := h.service.GetOwnerSettlementsCursor(c.Context(), id, cursor, limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": settlements, "next_cursor": next})
}
