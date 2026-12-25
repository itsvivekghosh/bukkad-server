package handler

import (
	"context"
	"errors"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/platform/authz"
	"github.com/bhukkad/platform/cache"
	"github.com/bhukkad/platform/observability/tracing"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
	"go.opentelemetry.io/otel/trace"
)

// RestaurantServiceInterface defines the subset of CatalogServiceInterface used by RestaurantHandler.
type RestaurantServiceInterface interface {
	SearchRestaurants(ctx context.Context, filter model.RestaurantSearchFilter) ([]*model.Restaurant, int64, error)
	GetRestaurant(ctx context.Context, id uuid.UUID) (*model.Restaurant, error)
	GetNearbyRestaurants(ctx context.Context, lat, lng, radius float64, filter model.RestaurantSearchFilter) ([]*model.Restaurant, int64, error)
	GetCategoriesByRestaurant(ctx context.Context, restaurantID uuid.UUID) ([]*model.Category, error)
	CreateCategory(ctx context.Context, req *model.Category) error
	SetRestaurantCommission(ctx context.Context, id uuid.UUID, rate float64) error
	SetOnboardingStatus(ctx context.Context, id uuid.UUID, status string) error
	GetOnboardingStatus(ctx context.Context, userID string) (map[string]interface{}, error)
	CreateRestaurant(ctx context.Context, restaurant *model.Restaurant) error
	UpdateRestaurant(ctx context.Context, restaurant *model.Restaurant) error
	DeleteRestaurant(ctx context.Context, id uuid.UUID) error
	GetMenuItems(ctx context.Context, restaurantID uuid.UUID, filter model.MenuItemSearchFilter) ([]*model.MenuItem, int64, error)
	GetBestsellers(ctx context.Context, restaurantID uuid.UUID, limit int) ([]*model.MenuItem, error)
	GetRecommended(ctx context.Context, restaurantID uuid.UUID, limit int) ([]*model.MenuItem, error)
}

// RestaurantHandler handles restaurant-related HTTP endpoints.
type RestaurantHandler struct {
	service     RestaurantServiceInterface
	authSvc     AuthServiceInterface
	metrics     interface{}
	tracer      trace.Tracer
	authzEngine *authz.PolicyEngine
	cache       *cache.MultiLevelCache
	sf          *singleflight.Group
}

// NewRestaurantHandler creates a new RestaurantHandler.
func NewRestaurantHandler(svc RestaurantServiceInterface, authSvc AuthServiceInterface, metrics interface{}, tracer trace.Tracer, redisClient redis.UniversalClient) *RestaurantHandler {
	h := &RestaurantHandler{
		service: svc,
		authSvc: authSvc,
		metrics: metrics,
		tracer:  tracer,
		sf:      &singleflight.Group{},
	}
	if redisClient != nil {
		l1 := cache.NewLocalCache(10000, 5*time.Minute, nil)
		l2 := cache.NewRedisCache(redisClient, "catalog:restaurant:", 5*time.Minute)
		h.cache = cache.NewMultiLevelCache(l1, l2)
	}
	return h
}

// SetAuthzEngine sets the ABAC policy engine.
func (h *RestaurantHandler) SetAuthzEngine(e *authz.PolicyEngine) {
	h.authzEngine = e
}

func (h *RestaurantHandler) startSpan(ctx context.Context, name string) (context.Context, trace.Span) {
	return tracing.StartSpan(ctx, name)
}

// SearchRestaurants handles restaurant search.
func (h *RestaurantHandler) SearchRestaurants(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}

	var filter model.RestaurantSearchFilter
	if err := c.QueryParser(&filter); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}
	if filter.PageSize > 100 {
		filter.PageSize = 100
	}

	ctx, span := h.startSpan(c.Context(), "SearchRestaurants")
	defer span.End()

	restaurants, total, err := h.service.SearchRestaurants(ctx, filter)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	if restaurants == nil {
		restaurants = []*model.Restaurant{}
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  restaurants,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

// GetRestaurant returns a restaurant by ID.
func (h *RestaurantHandler) GetRestaurant(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}

	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}

	ctx, span := h.startSpan(c.Context(), "GetRestaurant")
	defer span.End()

	var restaurant *model.Restaurant
	if h.cache != nil {
		// Single-flight stampede protection: only one goroutine loads on cache miss.
		val, err, _ := h.sf.Do(id.String(), func() (interface{}, error) {
			var out *model.Restaurant
			getErr := h.cache.Get(ctx, id.String(), &out, func() (interface{}, error) {
				return h.service.GetRestaurant(ctx, id)
			})
			if getErr != nil {
				return nil, getErr
			}
			return out, nil
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Restaurant not found"})
			}
			return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
		}
		restaurant = val.(*model.Restaurant)
	} else {
		var err error
		restaurant, err = h.service.GetRestaurant(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Restaurant not found"})
			}
			return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
		}
	}
	if restaurant == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Restaurant not found"})
	}

	return c.Status(http.StatusOK).JSON(restaurant)
}

// GetNearbyRestaurants returns nearby restaurants.
func (h *RestaurantHandler) GetNearbyRestaurants(c *fiber.Ctx) error {
	latStr := c.Query("latitude")
	if latStr == "" {
		latStr = c.Query("lat")
	}
	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid latitude"})
	}
	lngStr := c.Query("longitude")
	if lngStr == "" {
		lngStr = c.Query("lng")
	}
	lng, err := strconv.ParseFloat(lngStr, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid longitude"})
	}
	radius := 5.0
	if raw := c.Query("radiusKm"); raw != "" {
		if parsed, err := strconv.ParseFloat(raw, 64); err == nil && parsed > 0 {
			radius = parsed
		}
	}

	ctx, span := h.startSpan(c.Context(), "GetNearbyRestaurants")
	defer span.End()

	restaurants, _, err := h.service.GetNearbyRestaurants(ctx, lat, lng, radius, model.RestaurantSearchFilter{Page: 1, PageSize: 50})
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": restaurants})
}

// CreateRestaurant creates a new restaurant.
func (h *RestaurantHandler) CreateRestaurant(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}

	var req model.Restaurant
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}

	ctx, span := h.startSpan(c.Context(), "CreateRestaurant")
	defer span.End()

	if err := h.service.CreateRestaurant(ctx, &req); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusCreated).JSON(req)
}

// UpdateRestaurant updates a restaurant.
func (h *RestaurantHandler) UpdateRestaurant(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}

	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}

	var req model.Restaurant
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}

	req.ID = id

	ctx, span := h.startSpan(c.Context(), "UpdateRestaurant")
	defer span.End()

	if err := h.service.UpdateRestaurant(ctx, &req); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	if h.cache != nil {
		h.cache.Delete(ctx, id.String())
	}
	return c.Status(http.StatusOK).JSON(req)
}

// DeleteRestaurant deletes a restaurant.
func (h *RestaurantHandler) DeleteRestaurant(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}

	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}

	ctx, span := h.startSpan(c.Context(), "DeleteRestaurant")
	defer span.End()

	if err := h.service.DeleteRestaurant(ctx, id); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	if h.cache != nil {
		h.cache.Delete(ctx, id.String())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Restaurant deleted successfully"})
}

// GetRestaurantMenu returns menu items for a restaurant.
func (h *RestaurantHandler) GetRestaurantMenu(c *fiber.Ctx) error {
	restaurantIDStr := c.Params("restaurantId")
	if restaurantIDStr == "" {
		restaurantIDStr = c.Params("id")
	}
	restaurantID, err := uuid.Parse(restaurantIDStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid restaurant ID"})
	}

	ctx := c.Context()
	available := true
	items, _, err := h.service.GetMenuItems(ctx, restaurantID, model.MenuItemSearchFilter{Page: 1, PageSize: 100, IsAvailable: &available})
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.JSON(fiber.Map{"data": items})
}

// CreateCategory creates a new category.
func (h *RestaurantHandler) CreateCategory(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}

	var req model.Category
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}

	ctx, span := h.startSpan(c.Context(), "CreateCategory")
	defer span.End()

	if err := h.service.CreateCategory(ctx, &req); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusCreated).JSON(req)
}

// GetCategories returns categories for a restaurant.
func (h *RestaurantHandler) GetCategories(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}

	idStr := c.Params("restaurant_id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}

	ctx, span := h.startSpan(c.Context(), "GetCategories")
	defer span.End()

	categories, err := h.service.GetCategoriesByRestaurant(ctx, id)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}

	return c.Status(http.StatusOK).JSON(categories)
}

// ListAdminRestaurants handles GET /admin/restaurants (admin list for the
// admin panel). Previously only POST/PUT/DELETE existed, so the admin
// restaurant list page 404/405'd on every service.
func (h *RestaurantHandler) ListAdminRestaurants(c *fiber.Ctx) error {
	if h.service == nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{"error": "service unavailable"})
	}
	var filter model.RestaurantSearchFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid query parameters"})
	}
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}
	ctx, span := h.startSpan(c.Context(), "ListAdminRestaurants")
	defer span.End()

	restaurants, total, err := h.service.SearchRestaurants(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to list restaurants"})
	}
	if restaurants == nil {
		restaurants = []*model.Restaurant{}
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  restaurants,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

// ApproveRestaurant handles PUT /admin/restaurants/:id/approve.
func (h *RestaurantHandler) ApproveRestaurant(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "ApproveRestaurant")
	defer span.End()
	restaurant, err := h.service.GetRestaurant(ctx, id)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	if restaurant == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Restaurant not found"})
	}
	restaurant.IsActive = true
	restaurant.IsOpen = true
	if err := h.service.UpdateRestaurant(ctx, restaurant); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.JSON(restaurant)
}

// SuspendRestaurant handles PUT /admin/restaurants/:id/suspend.
func (h *RestaurantHandler) SuspendRestaurant(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "SuspendRestaurant")
	defer span.End()
	restaurant, err := h.service.GetRestaurant(ctx, id)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	if restaurant == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Restaurant not found"})
	}
	restaurant.IsActive = false
	restaurant.IsOpen = false
	if err := h.service.UpdateRestaurant(ctx, restaurant); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.JSON(restaurant)
}

// SetRestaurantCommission handles PUT /admin/restaurants/:id/commission.
func (h *RestaurantHandler) SetRestaurantCommission(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	var req struct {
		CommissionRate float64 `json:"commission_rate"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if req.CommissionRate < 0 || req.CommissionRate > 100 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "commission_rate must be between 0 and 100"})
	}
	ctx, span := h.startSpan(c.Context(), "SetRestaurantCommission")
	defer span.End()
	if err := h.service.SetRestaurantCommission(ctx, id, req.CommissionRate); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Restaurant not found"})
		}
		// Do not leak raw DB errors (SQLSTATE text etc.) to clients.
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "failed to set commission"})
	}
	return c.JSON(fiber.Map{"id": id, "commission_rate": req.CommissionRate})
}

// SetOnboardingStatus handles PUT /admin/restaurants/:id/onboarding.
func (h *RestaurantHandler) SetOnboardingStatus(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil || req.Status == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "status is required"})
	}
	ctx, span := h.startSpan(c.Context(), "SetOnboardingStatus")
	defer span.End()
	if err := h.service.SetOnboardingStatus(ctx, id, req.Status); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.JSON(fiber.Map{"id": id, "onboarding_status": req.Status})
}

// GetOnboardingStatus handles GET /restaurants/onboarding/status.
func (h *RestaurantHandler) GetOnboardingStatus(c *fiber.Ctx) error {
	userID, _ := c.Locals("user_id").(string)
	if userID == "" {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "authenticated owner required"})
	}
	roles, _ := c.Locals("roles").([]string)
	allowed := false
	for _, r := range roles {
		if strings.EqualFold(r, "admin") || strings.EqualFold(r, "restaurant_owner") || strings.EqualFold(r, "manager") {
			allowed = true
			break
		}
	}
	if !allowed {
		return c.Status(http.StatusForbidden).JSON(fiber.Map{"error": "restaurant owner access required"})
	}
	ctx, span := h.startSpan(c.Context(), "GetOnboardingStatus")
	defer span.End()
	status, err := h.service.GetOnboardingStatus(ctx, userID)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.JSON(status)
}

// OnboardingSignup handles POST /restaurants/onboarding/signup.
func (h *RestaurantHandler) OnboardingSignup(c *fiber.Ctx) error {
	var req struct {
		BusinessName string `json:"business_name"`
		Name         string `json:"name"`
		FSSAINumber  string `json:"fssai_number"`
		Email        string `json:"email"`
		Phone        string `json:"phone"`
		City         string `json:"city"`
		Address      string `json:"address"`
		State        string `json:"state"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	name := req.Name
	if name == "" {
		name = req.BusinessName
	}
	if name == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "business_name is required"})
	}
	ownerIDStr, _ := c.Locals("user_id").(string)
	restaurant := &model.Restaurant{
		Name: name, City: req.City,
		Address: req.Address, State: req.State,
	}
	if req.Email != "" {
		restaurant.Email = &req.Email
	}
	if req.Phone != "" {
		restaurant.Phone = &req.Phone
	}
	ctx, span := h.startSpan(c.Context(), "OnboardingSignup")
	defer span.End()
	if err := h.service.CreateRestaurant(ctx, restaurant); err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	_ = h.service.SetOnboardingStatus(ctx, restaurant.ID, "PENDING_VERIFICATION")
	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"owner_id":      ownerIDStr,
		"business_name": name,
		"fssai_number":  req.FSSAINumber,
		"restaurant_id": restaurant.ID.String(),
		"status":        "PENDING_VERIFICATION",
		"message":       "restaurant onboarding submitted",
	})
}

// GetBestsellers returns bestseller menu items for a restaurant.
func (h *RestaurantHandler) GetBestsellers(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetBestsellers")
	defer span.End()
	items, err := h.service.GetBestsellers(ctx, restaurantID, 20)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": items})
}

// GetRecommended returns recommended menu items for a restaurant.
func (h *RestaurantHandler) GetRecommended(c *fiber.Ctx) error {
	restaurantID, err := uuid.Parse(c.Params("restaurantId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	ctx, span := h.startSpan(c.Context(), "GetRecommended")
	defer span.End()
	items, err := h.service.GetRecommended(ctx, restaurantID, 20)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": items})
}

// StockReservationEnabled reports whether stock reservation is enabled.
func (h *RestaurantHandler) StockReservationEnabled(c *fiber.Ctx) error {
	return c.Status(http.StatusOK).JSON(fiber.Map{"enabled": true})
}
