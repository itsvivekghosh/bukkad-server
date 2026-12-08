package handler

import (
	"github.com/bhukkad/platform/auth/jwt"
	"net/http"
	"strconv"
	"strings"
	"time"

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
	pricing.Put("/:ruleId", h.UpdatePricingRule)

	// Inventory alerts
	alerts := protected.Group("/inventory/alerts")
	alerts.Post("", h.RaiseAlert)
	alerts.Get("", h.ListAlerts)

	// Tenants (admin)
	tenants := admin.Group("/tenants")
	tenants.Get("", h.ListTenants)
	tenants.Post("", h.CreateTenant)
	tenants.Get("/:id", h.GetTenantByID)
	tenants.Get("/slug/:slug", h.GetTenantBySlug)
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

	// Menu version endpoints
	menuVersions := protected.Group("/menu-versions")
	menuVersions.Get("/:versionId", h.GetMenuVersion)
	menuVersions.Post("/:versionId/publish", h.PublishMenuVersion)
	menuVersions.Get("/:versionId/preview", h.PreviewMenuVersion)

	// Happy hour
	protected.Get("/pricing/restaurants/:restaurantId/happy-hour", h.GetHappyHour)

	// Inventory stock reservation (service-to-service)
	stockReservations := protected.Group("/stock-reservations")
	stockReservations.Post("/reserve", h.ReserveStock)
	stockReservations.Post("/release", h.ReleaseStock)

	// Customization endpoints
	customizations := protected.Group("/customizations")
	customizations.Post("/choices", h.CreateCustomizationChoice)
	customizations.Get("/choices/:id", h.GetCustomizationChoice)
	customizations.Get("/choices/menu-item/:menuItemId", h.ListCustomizationChoicesByMenuItem)
	customizations.Put("/choices/:id", h.UpdateCustomizationChoice)
	customizations.Delete("/choices/:id", h.DeleteCustomizationChoice)
	customizations.Post("/options", h.CreateCustomizationOption)
	customizations.Get("/options/:id", h.GetCustomizationOption)
	customizations.Get("/options/choice/:choiceId", h.ListCustomizationOptionsByChoice)
	customizations.Put("/options/:id", h.UpdateCustomizationOption)
	customizations.Delete("/options/:id", h.DeleteCustomizationOption)

	// Experiment assignment endpoints
	experiments := protected.Group("/experiments")
	experiments.Post("/assign", h.AssignExperimentVariant)
	experiments.Get("/:key/assignment", h.GetExperimentAssignment)

	// Stock reservation endpoints
	stockReservationRoutes := protected.Group("/stock-reservations")
	stockReservationRoutes.Post("", h.CreateStockReservation)
	stockReservationRoutes.Get("/:id", h.GetStockReservation)
	stockReservationRoutes.Get("/menu-item/:menuItemId", h.ListStockReservationsByMenuItem)
	stockReservationRoutes.Get("/order/:orderId", h.ListStockReservationsByOrder)
	stockReservationRoutes.Post("/:id/confirm", h.ConfirmStockReservation)
	stockReservationRoutes.Post("/:id/release", h.ReleaseStockReservation)
	stockReservationRoutes.Post("/expire", h.ExpireStockReservations)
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

// ==================== MENU VERSION ENDPOINTS ====================

func (h *CatalogHandler) GetMenuVersion(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("versionId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid version ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetMenuVersion")
	defer span.End()

	version, err := h.service.GetMenuVersion(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if version == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "version not found"})
	}
	return c.Status(http.StatusOK).JSON(version)
}

func (h *CatalogHandler) PublishMenuVersion(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("versionId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid version ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "PublishMenuVersion")
	defer span.End()

	_, err = h.service.PublishMenuVersion(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "version published"})
}

func (h *CatalogHandler) PreviewMenuVersion(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("versionId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid version ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "PreviewMenuVersion")
	defer span.End()

	preview, err := h.service.PreviewMenuVersion(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(preview)
}

// ==================== HAPPY HOUR ====================

func (h *CatalogHandler) GetHappyHour(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetHappyHour")
	defer span.End()

	// Get pricing rules that are happy hour type
	rules, err := h.service.ListPricingRules(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	
	// Filter for happy hour rules by name
	var happyHourRules []*model.DynamicPricingRule
	for _, rule := range rules {
		if strings.Contains(strings.ToLower(rule.Name), "happy") || strings.Contains(strings.ToLower(rule.Name), "hour") {
			happyHourRules = append(happyHourRules, rule)
		}
	}
	
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  happyHourRules,
		"total": len(happyHourRules),
	})
}

// ==================== INVENTORY STOCK RESERVATION ====================

func (h *CatalogHandler) ReserveStock(c *fiber.Ctx) error {
	var req struct {
		MenuItemID uuid.UUID `json:"menu_item_id" binding:"required"`
		Quantity   int       `json:"quantity" binding:"required,min=1"`
		OrderID    uuid.UUID `json:"order_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "ReserveStock")
	defer span.End()

	if err := h.service.ReserveStock(ctx, req.MenuItemID, req.Quantity); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "stock reserved"})
}

func (h *CatalogHandler) ReleaseStock(c *fiber.Ctx) error {
	var req struct {
		MenuItemID uuid.UUID `json:"menu_item_id" binding:"required"`
		Quantity   int       `json:"quantity" binding:"required,min=1"`
		OrderID    uuid.UUID `json:"order_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "ReleaseStock")
	defer span.End()

	if err := h.service.ReleaseStock(ctx, req.MenuItemID, req.Quantity); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "stock released"})
}

// ==================== TENANT ENDPOINTS ====================

func (h *CatalogHandler) GetTenantByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid tenant ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetTenantByID")
	defer span.End()

	tenant, err := h.service.GetTenantByID(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if tenant == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "tenant not found"})
	}
	return c.Status(http.StatusOK).JSON(tenant)
}

func (h *CatalogHandler) GetTenantBySlug(c *fiber.Ctx) error {
	slug := c.Params("slug")
	ctx, span := tracing.StartSpan(c.Context(), "GetTenantBySlug")
	defer span.End()

	tenant, err := h.service.GetTenantBySlug(ctx, slug)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if tenant == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "tenant not found"})
	}
	return c.Status(http.StatusOK).JSON(tenant)
}

// ==================== CUSTOMIZATION ENDPOINTS ====================

func (h *CatalogHandler) CreateCustomizationChoice(c *fiber.Ctx) error {
	var choice model.CustomizationChoice
	if err := c.BodyParser(&choice); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "CreateCustomizationChoice")
	defer span.End()

	if err := h.service.CreateCustomizationChoice(ctx, &choice); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(choice)
}

func (h *CatalogHandler) GetCustomizationChoice(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid choice ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetCustomizationChoice")
	defer span.End()

	choice, err := h.service.GetCustomizationChoice(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if choice == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "choice not found"})
	}
	return c.Status(http.StatusOK).JSON(choice)
}

func (h *CatalogHandler) ListCustomizationChoicesByMenuItem(c *fiber.Ctx) error {
	menuItemID, err := uuid.Parse(c.Params("menuItemId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid menu item ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "ListCustomizationChoicesByMenuItem")
	defer span.End()

	choices, err := h.service.ListCustomizationChoicesByMenuItem(ctx, menuItemID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": choices})
}

func (h *CatalogHandler) UpdateCustomizationChoice(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid choice ID"})
	}
	var choice model.CustomizationChoice
	if err := c.BodyParser(&choice); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	choice.ID = id
	ctx, span := tracing.StartSpan(c.Context(), "UpdateCustomizationChoice")
	defer span.End()

	if err := h.service.UpdateCustomizationChoice(ctx, &choice); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(choice)
}

func (h *CatalogHandler) DeleteCustomizationChoice(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid choice ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "DeleteCustomizationChoice")
	defer span.End()

	if err := h.service.DeleteCustomizationChoice(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "customization choice deleted"})
}

func (h *CatalogHandler) CreateCustomizationOption(c *fiber.Ctx) error {
	var option model.CustomizationOption
	if err := c.BodyParser(&option); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "CreateCustomizationOption")
	defer span.End()

	if err := h.service.CreateCustomizationOption(ctx, &option); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(option)
}

func (h *CatalogHandler) GetCustomizationOption(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid option ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetCustomizationOption")
	defer span.End()

	option, err := h.service.GetCustomizationOption(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if option == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "option not found"})
	}
	return c.Status(http.StatusOK).JSON(option)
}

func (h *CatalogHandler) ListCustomizationOptionsByChoice(c *fiber.Ctx) error {
	choiceID, err := uuid.Parse(c.Params("choiceId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid choice ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "ListCustomizationOptionsByChoice")
	defer span.End()

	options, err := h.service.ListCustomizationOptionsByChoice(ctx, choiceID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": options})
}

func (h *CatalogHandler) UpdateCustomizationOption(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid option ID"})
	}
	var option model.CustomizationOption
	if err := c.BodyParser(&option); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	option.ID = id
	ctx, span := tracing.StartSpan(c.Context(), "UpdateCustomizationOption")
	defer span.End()

	if err := h.service.UpdateCustomizationOption(ctx, &option); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(option)
}

func (h *CatalogHandler) DeleteCustomizationOption(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid option ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "DeleteCustomizationOption")
	defer span.End()

	if err := h.service.DeleteCustomizationOption(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "customization option deleted"})
}

// ==================== EXPERIMENT ASSIGNMENT ENDPOINTS ====================

func (h *CatalogHandler) AssignExperimentVariant(c *fiber.Ctx) error {
	var req struct {
		ExperimentKey string    `json:"experiment_key" binding:"required"`
		UserID        uuid.UUID `json:"user_id" binding:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "AssignExperimentVariant")
	defer span.End()

	variant, err := h.service.AssignExperimentVariant(ctx, req.ExperimentKey, req.UserID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"experiment_key": req.ExperimentKey,
		"user_id":        req.UserID,
		"variant":        variant,
	})
}

func (h *CatalogHandler) GetExperimentAssignment(c *fiber.Ctx) error {
	experimentKey := c.Params("key")
	userIDStr := c.Query("user_id")
	if userIDStr == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "user_id required"})
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetExperimentAssignment")
	defer span.End()

	assignment, err := h.service.GetExperimentAssignment(ctx, experimentKey, userID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(assignment)
}

// ==================== STOCK RESERVATION ENDPOINTS ====================

func (h *CatalogHandler) CreateStockReservation(c *fiber.Ctx) error {
	var reservation model.StockReservation
	if err := c.BodyParser(&reservation); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	ctx, span := tracing.StartSpan(c.Context(), "CreateStockReservation")
	defer span.End()

	if err := h.service.CreateStockReservation(ctx, &reservation); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(reservation)
}

func (h *CatalogHandler) GetStockReservation(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid reservation ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "GetStockReservation")
	defer span.End()

	reservation, err := h.service.GetStockReservation(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if reservation == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "reservation not found"})
	}
	return c.Status(http.StatusOK).JSON(reservation)
}

func (h *CatalogHandler) ListStockReservationsByMenuItem(c *fiber.Ctx) error {
	menuItemID, err := uuid.Parse(c.Params("menuItemId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid menu item ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "ListStockReservationsByMenuItem")
	defer span.End()

	reservations, err := h.service.ListStockReservationsByMenuItem(ctx, menuItemID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": reservations})
}

func (h *CatalogHandler) ListStockReservationsByOrder(c *fiber.Ctx) error {
	orderID, err := uuid.Parse(c.Params("orderId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid order ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "ListStockReservationsByOrder")
	defer span.End()

	reservations, err := h.service.ListStockReservationsByOrder(ctx, orderID)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": reservations})
}

func (h *CatalogHandler) ConfirmStockReservation(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid reservation ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "ConfirmStockReservation")
	defer span.End()

	if err := h.service.ConfirmStockReservation(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "reservation confirmed"})
}

func (h *CatalogHandler) ReleaseStockReservation(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid reservation ID"})
	}
	ctx, span := tracing.StartSpan(c.Context(), "ReleaseStockReservation")
	defer span.End()

	if err := h.service.ReleaseStockReservation(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "reservation released"})
}

func (h *CatalogHandler) ExpireStockReservations(c *fiber.Ctx) error {
	ctx, span := tracing.StartSpan(c.Context(), "ExpireStockReservations")
	defer span.End()

	count, err := h.service.ExpireStockReservations(ctx, time.Now())
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"expired": count})
}
