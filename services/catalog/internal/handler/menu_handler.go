package handler

import (
	"context"
	"encoding/json"
	"errors"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"net/http"
	"strconv"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/catalog/internal/service"
	"github.com/bhukkad/platform/authz"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/shopspring/decimal"
	"go.opentelemetry.io/otel/trace"
)

// MenuServiceInterface defines the subset of CatalogServiceInterface used by MenuHandler.
type MenuServiceInterface interface {
	CreateMenuItem(ctx context.Context, item *model.MenuItem) error
	GetMenuItem(ctx context.Context, id uuid.UUID) (*model.MenuItem, error)
	UpdateMenuItem(ctx context.Context, item *model.MenuItem) error
	DeleteMenuItem(ctx context.Context, id uuid.UUID) error
	UpdateMenuItemAvailability(ctx context.Context, id uuid.UUID, isAvailable bool) error
	GetMenuItems(ctx context.Context, restaurantID uuid.UUID, filter model.MenuItemSearchFilter) ([]*model.MenuItem, int64, error)
	SearchMenuItems(ctx context.Context, query string, limit int) ([]*model.MenuItem, error)
	CreateMenuItemVariant(ctx context.Context, variant *model.MenuItemVariant) error
	GetMenuItemVariants(ctx context.Context, menuItemID uuid.UUID) ([]*model.MenuItemVariant, error)
	UpdateMenuItemVariant(ctx context.Context, variant *model.MenuItemVariant) error
	DeleteMenuItemVariant(ctx context.Context, id uuid.UUID) error
	GetMenuItemsByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]*model.MenuItem, error)
	GetImageUploadURL(ctx context.Context, id uuid.UUID, contentType string) (string, error)
	GetLowStockItems(ctx context.Context, restaurantID uuid.UUID) ([]*model.Inventory, error)
	CreateMenuCategory(ctx context.Context, category *model.MenuCategory) error
	ListMenuCategories(ctx context.Context, filter model.MenuCategoryFilter) ([]*model.MenuCategory, error)
	UpdateMenuCategory(ctx context.Context, category *model.MenuCategory) error
	DeleteMenuCategory(ctx context.Context, id uuid.UUID) error
	GetMenuCategoriesByRestaurant(ctx context.Context, restaurantID uuid.UUID) ([]*model.MenuCategory, error)
	GetCuisineByID(ctx context.Context, id uuid.UUID) (*model.Cuisine, error)
	BulkUpsertMenuItems(ctx context.Context, restaurantID uuid.UUID, items []model.BulkMenuItem) error
}

// MenuHandler handles menu-related HTTP endpoints.
type MenuHandler struct {
	service     MenuServiceInterface
	authSvc     AuthServiceInterface
	metrics     interface{}
	tracer      trace.Tracer
	authzEngine *authz.PolicyEngine
}

// NewMenuHandler creates a new MenuHandler.
func NewMenuHandler(svc MenuServiceInterface, authSvc AuthServiceInterface, metrics interface{}, tracer trace.Tracer) *MenuHandler {
	return &MenuHandler{
		service: svc,
		authSvc: authSvc,
		metrics: metrics,
		tracer:  tracer,
	}
}

// SetAuthzEngine sets the ABAC policy engine.
func (h *MenuHandler) SetAuthzEngine(e *authz.PolicyEngine) {
	h.authzEngine = e
}

func (h *MenuHandler) startSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return tracing.StartSpan(ctx, name)
}

// CreateMenuItem creates a new menu item.
func (h *MenuHandler) CreateMenuItem(c *fiber.Ctx) error {
	var req model.MenuItem
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}
	if req.RestaurantID == uuid.Nil || req.Name == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "restaurant_id and name are required"})
	}

	ctx, span := h.startSpan(c.Context(), "CreateMenuItem")
	defer span.End()

	if err := h.service.CreateMenuItem(ctx, &req); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusCreated).JSON(req)
}

// UpdateMenuItem updates a menu item (partial update: only fields present
// in the request body are changed; snake_case and camelCase keys are both
// accepted). Previously the body was decoded straight into a MenuItem and
// written back wholesale, so a partial body zeroed restaurant_id/category_id
// and failed with a leaked FK-violation 500.
func (h *MenuHandler) UpdateMenuItem(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(c.Body(), &raw); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid JSON body"})
	}

	ctx, span := h.startSpan(c.Context(), "UpdateMenuItem")
	defer span.End()

	existing, err := h.service.GetMenuItem(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Menu item not found"})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to load menu item"})
	}
	merged := *existing

	badField := ""
	getUUID := func(keys ...string) (uuid.UUID, bool, bool) {
		for _, k := range keys {
			if v, ok := raw[k]; ok {
				var u uuid.UUID
				if err := json.Unmarshal(v, &u); err != nil {
					badField = k
					return uuid.Nil, false, false
				}
				return u, true, true
			}
		}
		return uuid.Nil, false, true
	}
	getString := func(dst *string, keys ...string) {
		for _, k := range keys {
			if v, ok := raw[k]; ok {
				var s string
				if err := json.Unmarshal(v, &s); err == nil {
					*dst = s
				} else {
					badField = k
				}
				return
			}
		}
	}
	getBool := func(dst *bool, keys ...string) {
		for _, k := range keys {
			if v, ok := raw[k]; ok {
				var b bool
				if err := json.Unmarshal(v, &b); err == nil {
					*dst = b
				} else {
					badField = k
				}
				return
			}
		}
	}

	if u, present, ok := getUUID("restaurant_id", "restaurantId"); present && ok {
		merged.RestaurantID = u
	}
	if u, present, ok := getUUID("category_id", "categoryId"); present && ok {
		merged.CategoryID = u
	}
	getString(&merged.Name, "name")
	var desc string
	hasDesc := false
	for _, k := range []string{"description"} {
		if v, ok := raw[k]; ok {
			if err := json.Unmarshal(v, &desc); err == nil {
				hasDesc = true
			}
		}
	}
	if hasDesc {
		merged.Description = &desc
	}
	var img string
	for _, k := range []string{"image_url", "imageUrl"} {
		if v, ok := raw[k]; ok {
			if err := json.Unmarshal(v, &img); err == nil {
				merged.ImageURL = &img
			}
		}
	}
	if v, ok := raw["price"]; ok {
		var p decimal.Decimal
		if err := json.Unmarshal(v, &p); err != nil {
			badField = "price"
		} else if p.IsNegative() {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "price must not be negative"})
		} else {
			merged.Price = p
		}
	}
	getBool(&merged.IsVeg, "is_veg", "isVeg")
	getBool(&merged.IsActive, "is_active", "isActive")
	getBool(&merged.IsAvailable, "is_available", "isAvailable")
	if v, ok := raw["sort_order"]; ok {
		var n int
		if err := json.Unmarshal(v, &n); err == nil {
			merged.SortOrder = n
		}
	}
	if v, ok := raw["tags"]; ok {
		var tags []string
		if err := json.Unmarshal(v, &tags); err == nil {
			merged.Tags = tags
		}
	}
	if badField != "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid value for field: " + badField})
	}

	if err := h.service.UpdateMenuItem(ctx, &merged); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Menu item not found"})
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant_id or category_id"})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update menu item"})
	}

	return c.Status(http.StatusOK).JSON(merged)
}

// DeleteMenuItem deletes a menu item.
func (h *MenuHandler) DeleteMenuItem(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}

	ctx, span := h.startSpan(c.Context(), "DeleteMenuItem")
	defer span.End()

	if err := h.service.DeleteMenuItem(ctx, id); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Menu item deleted"})
}

// GetPublicMenuItem returns a public menu item by ID.
func (h *MenuHandler) GetPublicMenuItem(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetPublicMenuItem")
	defer span.End()
	item, err := h.service.GetMenuItem(ctx, id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Menu item not found"})
	}
	return c.Status(http.StatusOK).JSON(item)
}

// SearchMenuItems searches menu items.
func (h *MenuHandler) SearchMenuItems(c *fiber.Ctx) error {
	query := c.Query("q")
	limit := c.QueryInt("limit", 20)

	ctx := c.Context()
	result, err := h.service.SearchMenuItems(ctx, query, limit)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.JSON(result)
}

// GetMenuItemsByCategory returns menu items for a category.
func (h *MenuHandler) GetMenuItemsByCategory(c *fiber.Ctx) error {
	categoryID, err := uuid.Parse(c.Params("categoryId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid category ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetMenuItemsByCategory")
	defer span.End()
	items, _, err := h.service.GetMenuItems(ctx, uuid.Nil, model.MenuItemSearchFilter{CategoryID: categoryID, Page: 1, PageSize: 100})
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": items})
}

// ToggleMenuItemAvailability toggles a menu item's availability.
func (h *MenuHandler) ToggleMenuItemAvailability(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}
	available := true
	if raw := c.Query("available"); raw != "" {
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid available value"})
		}
		available = parsed
	}
	ctx, span := h.startSpan(c.Context(), "ToggleMenuItemAvailability")
	defer span.End()

	if err := h.service.UpdateMenuItemAvailability(ctx, id, available); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Menu item not found"})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update menu item availability"})
	}
	item, err := h.service.GetMenuItem(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Menu item not found"})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to load menu item"})
	}
	return c.Status(http.StatusOK).JSON(item)
}

// GetMenuItemImageUploadURL issues an upload URL for a menu item image.
func (h *MenuHandler) GetMenuItemImageUploadURL(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid menu item ID"})
	}
	var body map[string]interface{}
	_ = c.BodyParser(&body)
	contentType, _ := body["contentType"].(string)
	if contentType == "" {
		contentType = c.Query("contentType")
	}
	if contentType == "" || contentType == "null" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "contentType is required"})
	}
	ctx, span := h.startSpan(c.Context(), "GetMenuItemImageUploadURL")
	defer span.End()
	if _, err := h.service.GetMenuItem(ctx, id); err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Menu item not found"})
	}
	url, err := h.service.GetImageUploadURL(ctx, id, contentType)
	if err != nil {
		if errors.Is(err, service.ErrImageStorageNotConfigured) {
			return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "image upload storage not configured"})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to generate upload URL"})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"uploadUrl": url, "expiresIn": 900, "contentType": contentType})
}

// GetLowStockMenuItems returns low-stock menu items for a restaurant.
func (h *MenuHandler) GetLowStockMenuItems(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetLowStockMenuItems")
	defer span.End()
	inventory, err := h.service.GetLowStockItems(ctx, restaurantID)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	// Collect menu item IDs for batch lookup (eliminate N+1)
	itemIDs := make([]uuid.UUID, 0, len(inventory))
	for _, inv := range inventory {
		if inv != nil {
			itemIDs = append(itemIDs, inv.MenuItemID)
		}
	}

	items := make([]*model.MenuItem, 0, len(itemIDs))
	if len(itemIDs) > 0 {
		itemMap, err := h.service.GetMenuItemsByIDs(ctx, itemIDs)
		if err == nil {
			for _, id := range itemIDs {
				if item, ok := itemMap[id]; ok && item != nil {
					items = append(items, item)
				}
			}
		}
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": items})
}

// CreateMenuCategory creates a new menu category.
func (h *MenuHandler) CreateMenuCategory(c *fiber.Ctx) error {
	var req model.MenuCategory
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}
	if req.RestaurantID == uuid.Nil || req.Name == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "restaurant_id and name are required"})
	}

	ctx, span := h.startSpan(c.Context(), "CreateMenuCategory")
	defer span.End()

	if err := h.service.CreateMenuCategory(ctx, &req); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusCreated).JSON(req)
}

// ListMenuCategories returns menu categories for a restaurant.
func (h *MenuHandler) ListMenuCategories(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Query("restaurant_id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}

	filter := model.MenuCategoryFilter{
		RestaurantID: restaurantID,
		SortBy:       c.Query("sort_by", "display_order"),
		SortOrder:    c.Query("sort_order", "asc"),
	}
	if raw := c.Query("is_active"); raw != "" {
		active := raw == "true"
		filter.IsActive = &active
	}

	ctx, span := h.startSpan(c.Context(), "ListMenuCategories")
	defer span.End()

	categories, err := h.service.ListMenuCategories(ctx, filter)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": categories})
}

// UpdateMenuCategory updates an existing menu category.
func (h *MenuHandler) UpdateMenuCategory(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid category ID"})
	}

	var req model.MenuCategory
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}
	req.ID = id

	ctx, span := h.startSpan(c.Context(), "UpdateMenuCategory")
	defer span.End()

	if err := h.service.UpdateMenuCategory(ctx, &req); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(req)
}

// DeleteMenuCategory deletes a menu category.
func (h *MenuHandler) DeleteMenuCategory(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid category ID"})
	}

	ctx, span := h.startSpan(c.Context(), "DeleteMenuCategory")
	defer span.End()

	if err := h.service.DeleteMenuCategory(ctx, id); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Menu category deleted"})
}

// GetMenuCategoriesForRestaurant returns menu categories for a restaurant.
func (h *MenuHandler) GetMenuCategoriesForRestaurant(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetMenuCategoriesForRestaurant")
	defer span.End()
	categories, err := h.service.GetMenuCategoriesByRestaurant(ctx, restaurantID)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": categories})
}

// BulkUpsertMenuItemsHandler bulk-upserts menu items for a restaurant.
func (h *MenuHandler) BulkUpsertMenuItemsHandler(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	var items []model.BulkMenuItem
	if err := c.BodyParser(&items); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}
	if len(items) == 0 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Bulk list must not be empty"})
	}
	if len(items) > 200 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Bulk list exceeds 200 items"})
	}
	for _, item := range items {
		if item.Name == "" {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Item name is required"})
		}
		if item.Price.IsNegative() {
			return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Item price must be >= 0"})
		}
	}
	ctx, span := h.startSpan(c.Context(), "BulkUpsertMenuItems")
	defer span.End()
	if err := h.service.BulkUpsertMenuItems(ctx, restaurantID, items); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	saved, _, err := h.service.GetMenuItems(ctx, restaurantID, model.MenuItemSearchFilter{Page: 1, PageSize: 200})
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(saved)
}

// BatchMenuItems returns menu items for a comma-separated ID list.
// Uses a single batch query (no per-ID lookups), preserving request order.
func (h *MenuHandler) BatchMenuItems(c *fiber.Ctx) error {
	ctx, span := h.startSpan(c.Context(), "BatchMenuItems")
	defer span.End()
	ids := make([]uuid.UUID, 0)
	for _, raw := range splitCSV(c.Query("ids")) {
		if id, err := uuid.Parse(raw); err == nil {
			ids = append(ids, id)
		}
	}
	items := make([]*model.MenuItem, 0, len(ids))
	if len(ids) > 0 {
		byID, err := h.service.GetMenuItemsByIDs(ctx, ids)
		if err != nil {
			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to load menu items"})
		}
		for _, id := range ids {
			if item, ok := byID[id]; ok && item != nil {
				items = append(items, item)
			}
		}
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": items})
}

// CreateMenuItemVariant creates a new menu item variant.
func (h *MenuHandler) CreateMenuItemVariant(c *fiber.Ctx) error {
	var req model.MenuItemVariant
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}
	if req.MenuItemID == uuid.Nil || req.Name == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "menu_item_id and name are required"})
	}

	ctx, span := h.startSpan(c.Context(), "CreateMenuItemVariant")
	defer span.End()

	if err := h.service.CreateMenuItemVariant(ctx, &req); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusCreated).JSON(req)
}

// UpdateMenuItemVariant updates a menu item variant.
func (h *MenuHandler) UpdateMenuItemVariant(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid variant ID"})
	}

	var req model.MenuItemVariant
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}

	req.ID = id

	ctx, span := h.startSpan(c.Context(), "UpdateMenuItemVariant")
	defer span.End()

	if err := h.service.UpdateMenuItemVariant(ctx, &req); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusOK).JSON(req)
}

// DeleteMenuItemVariant deletes a menu item variant.
func (h *MenuHandler) DeleteMenuItemVariant(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid variant ID"})
	}

	ctx, span := h.startSpan(c.Context(), "DeleteMenuItemVariant")
	defer span.End()

	if err := h.service.DeleteMenuItemVariant(ctx, id); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Menu item variant deleted"})
}

// GetCuisineByID returns a cuisine by ID.
func (h *MenuHandler) GetCuisineByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid cuisine ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetCuisineByID")
	defer span.End()
	cuisine, err := h.service.GetCuisineByID(ctx, id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Cuisine not found"})
	}
	return c.Status(http.StatusOK).JSON(cuisine)
}

// GetMenuCategoriesByRestaurant returns menu categories for a restaurant.
func (h *MenuHandler) GetMenuCategoriesByRestaurant(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Query("restaurant_id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetMenuCategoriesByRestaurant")
	defer span.End()
	categories, err := h.service.GetMenuCategoriesByRestaurant(ctx, restaurantID)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": categories})
}
