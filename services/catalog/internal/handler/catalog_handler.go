package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"

	"com.bhukkad/catalog/internal/service"
)

// HealthHandler handles health check requests.
type HealthHandler struct{}

// NewHealthHandler creates a HealthHandler.
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// Health handles GET /health.
func (h *HealthHandler) Health(c *fiber.Ctx) error {
	return c.Status(http.StatusOK).JSON(fiber.Map{"status": "UP", "service": "catalog", "timestamp": time.Now().Unix()})
}

// writeError writes a JSON error response.
func writeError(c *fiber.Ctx, status int, code, message string) error {
	return c.Status(status).JSON(fiber.Map{
		"code":    code,
		"message": message,
	})
}

// CuisineHandler handles cuisine HTTP requests.
type CuisineHandler struct {
	cuisineService *service.CuisineService
}

// NewCuisineHandler creates a CuisineHandler.
func NewCuisineHandler(cuisineService *service.CuisineService) *CuisineHandler {
	return &CuisineHandler{cuisineService: cuisineService}
}

// Create handles POST /api/v1/cuisines.
func (h *CuisineHandler) Create(c *fiber.Ctx) error {
	var req service.CreateCuisineRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	}
	if req.Name == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "cuisine name is required",
		})
	}

	cuisine, err := h.cuisineService.Create(c.Context(), &req)
	if err != nil {
		return writeError(c, http.StatusBadRequest, "CREATE_FAILED", err.Error())
	}
	return c.Status(http.StatusCreated).JSON(fiber.Map{"success": true, "data": cuisine})
}

// All handles GET /api/v1/cuisines.
func (h *CuisineHandler) All(c *fiber.Ctx) error {
	cuisines, err := h.cuisineService.All(c.Context())
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": cuisines})
}

// MenuCategoryHandler handles menu category HTTP requests.
type MenuCategoryHandler struct {
	menuCategoryService *service.MenuCategoryService
}

// NewMenuCategoryHandler creates a MenuCategoryHandler.
func NewMenuCategoryHandler(menuCategoryService *service.MenuCategoryService) *MenuCategoryHandler {
	return &MenuCategoryHandler{menuCategoryService: menuCategoryService}
}

// ListByRestaurant handles GET /api/v1/menu/categories/restaurant/:restaurantID.
func (h *MenuCategoryHandler) ListByRestaurant(c *fiber.Ctx) error {
	restaurantIDStr := c.Params("restaurantID")
	restaurantID, err := strconv.ParseInt(restaurantIDStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid restaurant ID",
		})
	}

	categories, err := h.menuCategoryService.ListByRestaurant(c.Context(), restaurantID)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": categories})
}

// Create handles POST /api/v1/menu/categories.
func (h *MenuCategoryHandler) Create(c *fiber.Ctx) error {
	var req struct {
		RestaurantID int64  `json:"restaurant_id"`
		Name         string `json:"name"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_BODY", err.Error())
	}
	cat, err := h.menuCategoryService.Create(c.Context(), req.RestaurantID, req.Name)
	if err != nil {
		return writeError(c, http.StatusBadRequest, "CREATE_FAILED", err.Error())
	}
	return c.Status(http.StatusCreated).JSON(fiber.Map{"success": true, "data": cat})
}

// GetByID handles GET /api/v1/menu/categories/:id.
func (h *MenuCategoryHandler) GetByID(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid category ID",
		})
	}

	cat, err := h.menuCategoryService.GetByID(c.Context(), id)
	if err != nil {
		return writeError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": cat})
}

// Update handles PUT /api/v1/menu/categories/:id.
func (h *MenuCategoryHandler) Update(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid category ID",
		})
	}

	var req struct {
		Name string `json:"name"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_BODY", err.Error())
	}

	cat, err := h.menuCategoryService.Update(c.Context(), id, req.Name)
	if err != nil {
		return writeError(c, http.StatusBadRequest, "UPDATE_FAILED", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": cat})
}

// ListAll handles GET /api/v1/menu/categories.
func (h *MenuCategoryHandler) ListAll(c *fiber.Ctx) error {
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 50)

	categories, err := h.menuCategoryService.ListAll(c.Context(), offset, limit)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": categories})
}

// Delete handles DELETE /api/v1/menu/categories/:id.
func (h *MenuCategoryHandler) Delete(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid category ID",
		})
	}

	if err := h.menuCategoryService.Delete(c.Context(), id); err != nil {
		return writeError(c, http.StatusInternalServerError, "DELETE_FAILED", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "message": "category deleted"})
}

// ReviewHandler handles review HTTP requests.
type ReviewHandler struct {
	reviewService *service.ReviewService
}

// NewReviewHandler creates a ReviewHandler.
func NewReviewHandler(reviewService *service.ReviewService) *ReviewHandler {
	return &ReviewHandler{reviewService: reviewService}
}

// Submit handles POST /api/v1/reviews.
func (h *ReviewHandler) Submit(c *fiber.Ctx) error {
	var req service.CreateReviewRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	}
	if req.RestaurantID <= 0 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "restaurant ID is required",
		})
	}
	if req.CustomerID == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "customer ID is required",
		})
	}
	if req.Rating < 1 || req.Rating > 5 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "rating must be between 1 and 5",
		})
	}

	review, err := h.reviewService.Submit(c.Context(), &req)
	if err != nil {
		return writeError(c, http.StatusBadRequest, "CREATE_FAILED", err.Error())
	}
	return c.Status(http.StatusCreated).JSON(fiber.Map{"success": true, "data": review})
}

// ByRestaurant handles GET /api/v1/restaurants/:restaurantID/reviews.
func (h *ReviewHandler) ByRestaurant(c *fiber.Ctx) error {
	restaurantIDStr := c.Params("restaurantID")
	restaurantID, err := strconv.ParseInt(restaurantIDStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid restaurant ID",
		})
	}
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	reviews, err := h.reviewService.AllByRestaurant(c.Context(), restaurantID, offset, limit)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": reviews})
}

// Moderate handles POST /api/v1/reviews/:reviewID/moderate.
func (h *ReviewHandler) Moderate(c *fiber.Ctx) error {
	reviewIDStr := c.Params("reviewID")
	reviewID, err := strconv.ParseInt(reviewIDStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid review ID",
		})
	}

	var req service.ModifyReviewRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	}

	if err := h.reviewService.Moderate(c.Context(), reviewID, req.Status); err != nil {
		return writeError(c, http.StatusBadRequest, "MODERATE_FAILED", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true})
}

// DeleteReview handles DELETE /api/v1/reviews/:reviewID.
func (h *ReviewHandler) DeleteReview(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid review ID",
		})
	}
	if err := h.reviewService.DeleteReview(c.Context(), id); err != nil {
		return writeError(c, http.StatusInternalServerError, "DELETE_FAILED", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "message": "review deleted"})
}

// RestaurantHandler handles restaurant HTTP requests.
type RestaurantHandler struct {
	restaurantService *service.RestaurantService
	busyService       *service.RestaurantBusyService
	menuItemService   *service.MenuItemService
}

// NewRestaurantHandler creates a RestaurantHandler.
func NewRestaurantHandler(restaurantService *service.RestaurantService, busyService *service.RestaurantBusyService, menuItemService *service.MenuItemService) *RestaurantHandler {
	return &RestaurantHandler{
		restaurantService: restaurantService,
		busyService:       busyService,
		menuItemService:   menuItemService,
	}
}

// Create handles POST /api/v1/restaurants.
func (h *RestaurantHandler) Create(c *fiber.Ctx) error {
	var req service.CreateRestaurantRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	}

	r, err := h.restaurantService.Create(c.Context(), &req)
	if err != nil {
		return writeError(c, http.StatusBadRequest, "CREATE_FAILED", err.Error())
	}
	return c.Status(http.StatusCreated).JSON(fiber.Map{"success": true, "data": r})
}

// GetByID handles GET /api/v1/restaurants/:id.
func (h *RestaurantHandler) GetByID(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid restaurant ID",
		})
	}

	r, err := h.restaurantService.GetByID(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"code":    "NOT_FOUND",
			"message": "restaurant not found",
		})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": r})
}

// ListByCuisine handles GET /api/v1/restaurants/cuisines/:cuisineID.
func (h *RestaurantHandler) ListByCuisine(c *fiber.Ctx) error {
	cuisineIDStr := c.Params("cuisineID")
	cuisineID, err := strconv.ParseInt(cuisineIDStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid cuisine ID",
		})
	}
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	restaurants, err := h.restaurantService.ListByCuisine(c.Context(), cuisineID, offset, limit)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": restaurants})
}

// FindActiveAndOpen handles GET /api/v1/restaurants/active-open.
func (h *RestaurantHandler) FindActiveAndOpen(c *fiber.Ctx) error {
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	restaurants, err := h.restaurantService.FindActiveAndOpen(c.Context(), offset, limit)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": restaurants})
}

// Search handles GET /api/v1/restaurants/search.
func (h *RestaurantHandler) Search(c *fiber.Ctx) error {
	query := c.Query("q")
	if query == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "query parameter is required",
		})
	}
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	restaurants, err := h.restaurantService.Search(c.Context(), query, offset, limit)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": restaurants})
}

// Update handles PUT /api/v1/restaurants/:id.
func (h *RestaurantHandler) Update(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid restaurant ID",
		})
	}

	var req service.UpdateRestaurantRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	}

	r, err := h.restaurantService.Update(c.Context(), id, &req)
	if err != nil {
		return writeError(c, http.StatusBadRequest, "UPDATE_FAILED", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": r})
}

// ListAll handles GET /api/v1/restaurants.
func (h *RestaurantHandler) ListAll(c *fiber.Ctx) error {
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	restaurants, err := h.restaurantService.ListAll(c.Context(), offset, limit)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": restaurants})
}

// GetMenu handles GET /api/v1/restaurants/:id/menu.
func (h *RestaurantHandler) GetMenu(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid restaurant ID",
		})
	}

	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 50)

	items, err := h.menuItemService.ListAvailableByRestaurant(c.Context(), id, offset, limit)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": items})
}

// SetBusyMode handles PUT /api/v1/restaurants/owner/:id/busy-mode.
func (h *RestaurantHandler) SetBusyMode(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid restaurant ID",
		})
	}

	var req struct {
		ExtraPrepMinutes int `json:"extra_prep_minutes"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	}

	if err := h.busyService.Enable(c.Context(), id, req.ExtraPrepMinutes); err != nil {
		return writeError(c, http.StatusBadRequest, "BUSY_MODE_FAILED", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "message": "busy mode enabled"})
}

// ClearBusyMode handles DELETE /api/v1/restaurants/owner/:id/busy-mode.
func (h *RestaurantHandler) ClearBusyMode(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid restaurant ID",
		})
	}

	if err := h.busyService.Disable(c.Context(), id); err != nil {
		return writeError(c, http.StatusBadRequest, "BUSY_MODE_FAILED", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "message": "busy mode disabled"})
}

// GetDashboard handles GET /api/v1/restaurants/owner/:id/dashboard.
func (h *RestaurantHandler) GetDashboard(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid restaurant ID",
		})
	}

	// Return basic dashboard stats
	dashboard := map[string]interface{}{
		"restaurant_id": id,
		"status":        "active",
		"orders":        0,
		"revenue":       0.0,
		"avg_rating":    0.0,
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": dashboard})
}

// CreateOwnerRestaurant handles POST /api/v1/restaurants/owner.
func (h *RestaurantHandler) CreateOwnerRestaurant(c *fiber.Ctx) error {
	var req service.CreateRestaurantRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	}

	r, err := h.restaurantService.Create(c.Context(), &req)
	if err != nil {
		return writeError(c, http.StatusBadRequest, "CREATE_FAILED", err.Error())
	}
	return c.Status(http.StatusCreated).JSON(fiber.Map{"success": true, "data": r})
}

// ListMyRestaurants handles GET /api/v1/restaurants/owner/my-restaurants.
func (h *RestaurantHandler) ListMyRestaurants(c *fiber.Ctx) error {
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	restaurants, err := h.restaurantService.ListAll(c.Context(), offset, limit)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": restaurants})
}

// UpdateOwnerRestaurant handles PUT /api/v1/restaurants/owner/:id.
func (h *RestaurantHandler) UpdateOwnerRestaurant(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid restaurant ID",
		})
	}

	var req service.UpdateRestaurantRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	}

	r, err := h.restaurantService.Update(c.Context(), id, &req)
	if err != nil {
		return writeError(c, http.StatusBadRequest, "UPDATE_FAILED", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": r})
}

// GetOwnerAnalytics handles GET /api/v1/restaurants/owner/:id/analytics.
func (h *RestaurantHandler) GetOwnerAnalytics(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"code": "INVALID_REQUEST", "message": "invalid restaurant ID"})
	}
	if _, err := h.restaurantService.GetByID(c.Context(), id); err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"code": "NOT_FOUND", "message": "restaurant not found"})
	}
	analytics := map[string]interface{}{
		"restaurant_id": id,
		"orders":        0,
		"revenue":       0.0,
		"avg_rating":    0.0,
		"total_reviews": 0,
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": analytics})
}

// GetOwnerSettlements handles GET /api/v1/restaurants/owner/:id/settlements.
func (h *RestaurantHandler) GetOwnerSettlements(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"code": "INVALID_REQUEST", "message": "invalid restaurant ID"})
	}
	if _, err := h.restaurantService.GetByID(c.Context(), id); err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"code": "NOT_FOUND", "message": "restaurant not found"})
	}
	settlements := map[string]interface{}{
		"restaurant_id": id,
		"settlements":   []interface{}{},
		"total_payout":  0.0,
		"pending":       0.0,
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": settlements})
}

// GetOwnerSettlementsCursor handles GET /api/v1/restaurants/owner/:id/settlements/cursor.
func (h *RestaurantHandler) GetOwnerSettlementsCursor(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"code": "INVALID_REQUEST", "message": "invalid restaurant ID"})
	}
	cursor := c.Query("cursor", "")
	settlements := map[string]interface{}{
		"restaurant_id": id,
		"settlements":   []interface{}{},
		"next_cursor":   cursor,
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": settlements})
}

// RespondToReview handles POST /api/v1/restaurants/owner/reviews/:id/response.
func (h *RestaurantHandler) RespondToReview(c *fiber.Ctx) error {
	idStr := c.Params("id")
	_, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"code": "INVALID_REQUEST", "message": "invalid review ID"})
	}
	var req struct {
		Response string `json:"response"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "message": "response submitted"})
}

// ToggleOwnerRestaurantStatus handles PUT /api/v1/restaurants/owner/:id/toggle-status.
func (h *RestaurantHandler) ToggleOwnerRestaurantStatus(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"code": "INVALID_REQUEST", "message": "invalid restaurant ID"})
	}
	var req struct {
		IsActive bool `json:"is_active"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	}
	if req.IsActive {
		err = h.restaurantService.Activate(c.Context(), id)
	} else {
		err = h.restaurantService.Deactivate(c.Context(), id)
	}
	if err != nil {
		return writeError(c, http.StatusBadRequest, "TOGGLE_FAILED", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "message": "status toggled"})
}

// MenuItemHandler handles menu item HTTP requests.
type MenuItemHandler struct {
	menuItemService *service.MenuItemService
}

// NewMenuItemHandler creates a MenuItemHandler.
func NewMenuItemHandler(menuItemService *service.MenuItemService) *MenuItemHandler {
	return &MenuItemHandler{menuItemService: menuItemService}
}

// Create handles POST /api/v1/menu-items.
func (h *MenuItemHandler) Create(c *fiber.Ctx) error {
	var req service.CreateMenuItemRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	}

	item, err := h.menuItemService.Create(c.Context(), &req)
	if err != nil {
		return writeError(c, http.StatusBadRequest, "CREATE_FAILED", err.Error())
	}
	return c.Status(http.StatusCreated).JSON(fiber.Map{"success": true, "data": item})
}

// GetByID handles GET /api/v1/menu-items/:id.
func (h *MenuItemHandler) GetByID(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid menu item ID",
		})
	}

	item, err := h.menuItemService.GetByID(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"code":    "NOT_FOUND",
			"message": "menu item not found",
		})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": item})
}

// ListByRestaurant handles GET /api/v1/restaurants/:restaurantID/menu-items.
func (h *MenuItemHandler) ListByRestaurant(c *fiber.Ctx) error {
	restaurantIDStr := c.Params("restaurantID")
	restaurantID, err := strconv.ParseInt(restaurantIDStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid restaurant ID",
		})
	}
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	items, err := h.menuItemService.ListByRestaurant(c.Context(), restaurantID, offset, limit)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": items})
}

// ListAvailableByRestaurant handles GET /api/v1/restaurants/:restaurantID/menu-items/available.
func (h *MenuItemHandler) ListAvailableByRestaurant(c *fiber.Ctx) error {
	restaurantIDStr := c.Params("restaurantID")
	restaurantID, err := strconv.ParseInt(restaurantIDStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid restaurant ID",
		})
	}
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	items, err := h.menuItemService.ListAvailableByRestaurant(c.Context(), restaurantID, offset, limit)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": items})
}

// Update handles PUT /api/v1/menu-items/:id.
func (h *MenuItemHandler) Update(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid menu item ID",
		})
	}

	var req service.UpdateMenuItemRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	}

	item, err := h.menuItemService.Update(c.Context(), id, &req)
	if err != nil {
		return writeError(c, http.StatusBadRequest, "UPDATE_FAILED", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": item})
}

// Delete handles DELETE /api/v1/menu-items/:id.
func (h *MenuItemHandler) Delete(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid menu item ID",
		})
	}

	if err := h.menuItemService.Delete(c.Context(), id); err != nil {
		return writeError(c, http.StatusInternalServerError, "DELETE_FAILED", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": fiber.Map{"id": id, "deleted": true}})
}

// MenuVersionHandler handles menu version HTTP requests.
type MenuVersionHandler struct {
	menuVersionService *service.MenuVersionService
}

// NewMenuVersionHandler creates a MenuVersionHandler.
func NewMenuVersionHandler(menuVersionService *service.MenuVersionService) *MenuVersionHandler {
	return &MenuVersionHandler{menuVersionService: menuVersionService}
}

// Create handles POST /api/v1/menu-versions.
func (h *MenuVersionHandler) Create(c *fiber.Ctx) error {
	var req service.CreateMenuVersionRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	}

	mv, err := h.menuVersionService.Create(c.Context(), &req)
	if err != nil {
		return writeError(c, http.StatusBadRequest, "CREATE_FAILED", err.Error())
	}
	return c.Status(http.StatusCreated).JSON(fiber.Map{"success": true, "data": mv})
}

// GetByID handles GET /api/v1/menu-versions/:id.
func (h *MenuVersionHandler) GetByID(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid menu version ID",
		})
	}

	mv, err := h.menuVersionService.GetByID(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"code":    "NOT_FOUND",
			"message": "menu version not found",
		})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": mv})
}

// ListByRestaurant handles GET /api/v1/restaurants/:restaurantID/menu-versions.
func (h *MenuVersionHandler) ListByRestaurant(c *fiber.Ctx) error {
	restaurantIDStr := c.Params("restaurantID")
	restaurantID, err := strconv.ParseInt(restaurantIDStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid restaurant ID",
		})
	}
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	versions, err := h.menuVersionService.FindByRestaurantID(c.Context(), restaurantID, offset, limit)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": versions})
}

// Publish handles POST /api/v1/menu-versions/:id/publish.
func (h *MenuVersionHandler) Publish(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid menu version ID",
		})
	}

	if err := h.menuVersionService.Publish(c.Context(), id); err != nil {
		return writeError(c, http.StatusInternalServerError, "PUBLISH_FAILED", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true})
}

// Preview handles GET /api/v1/menu-versions/:id/preview.
func (h *MenuVersionHandler) Preview(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid menu version ID",
		})
	}

	mv, err := h.menuVersionService.Preview(c.Context(), id)
	if err != nil {
		return writeError(c, http.StatusNotFound, "NOT_FOUND", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": mv})
}

// ListAll handles GET /api/v1/menu-versions.
func (h *MenuVersionHandler) ListAll(c *fiber.Ctx) error {
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	versions, err := h.menuVersionService.ListAll(c.Context(), offset, limit)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": versions})
}

// PromotionCampaignHandler handles promotion campaign HTTP requests.
type PromotionCampaignHandler struct {
	promotionCampaignService *service.PromotionCampaignService
}

// NewPromotionCampaignHandler creates a PromotionCampaignHandler.
func NewPromotionCampaignHandler(promotionCampaignService *service.PromotionCampaignService) *PromotionCampaignHandler {
	return &PromotionCampaignHandler{promotionCampaignService: promotionCampaignService}
}

// Create handles POST /api/v1/promotion-campaigns.
func (h *PromotionCampaignHandler) Create(c *fiber.Ctx) error {
	var req service.CreatePromotionCampaignRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	}

	pc, err := h.promotionCampaignService.Create(c.Context(), &req)
	if err != nil {
		return writeError(c, http.StatusBadRequest, "CREATE_FAILED", err.Error())
	}
	return c.Status(http.StatusCreated).JSON(fiber.Map{"success": true, "data": pc})
}

// GetByID handles GET /api/v1/promotion-campaigns/:id.
func (h *PromotionCampaignHandler) GetByID(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid promotion campaign ID",
		})
	}

	pc, err := h.promotionCampaignService.GetByID(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"code":    "NOT_FOUND",
			"message": "promotion campaign not found",
		})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": pc})
}

// ListActive handles GET /api/v1/promotion-campaigns/active.
func (h *PromotionCampaignHandler) ListActive(c *fiber.Ctx) error {
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	campaigns, err := h.promotionCampaignService.ListActive(c.Context(), offset, limit)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": campaigns})
}

// ListByRestaurant handles GET /api/v1/restaurants/:restaurantID/promotion-campaigns.
func (h *PromotionCampaignHandler) ListByRestaurant(c *fiber.Ctx) error {
	restaurantIDStr := c.Params("restaurantID")
	restaurantID, err := strconv.ParseInt(restaurantIDStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid restaurant ID",
		})
	}
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	campaigns, err := h.promotionCampaignService.FindByRestaurantID(c.Context(), restaurantID, offset, limit)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": campaigns})
}

// Update handles PUT /api/v1/promotion-campaigns/:id.
func (h *PromotionCampaignHandler) Update(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid promotion campaign ID",
		})
	}

	var req service.UpdatePromotionCampaignRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	}

	pc, err := h.promotionCampaignService.Update(c.Context(), id, &req)
	if err != nil {
		return writeError(c, http.StatusBadRequest, "UPDATE_FAILED", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": pc})
}

// InventoryAlertHandler handles inventory alert HTTP requests.
type InventoryAlertHandler struct {
	inventoryAlertService *service.InventoryAlertService
}

// NewInventoryAlertHandler creates an InventoryAlertHandler.
func NewInventoryAlertHandler(inventoryAlertService *service.InventoryAlertService) *InventoryAlertHandler {
	return &InventoryAlertHandler{inventoryAlertService: inventoryAlertService}
}

// Create handles POST /api/v1/inventory-alerts.
func (h *InventoryAlertHandler) Create(c *fiber.Ctx) error {
	var req service.CreateInventoryAlertRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	}

	ia, err := h.inventoryAlertService.Create(c.Context(), req)
	if err != nil {
		return writeError(c, http.StatusBadRequest, "CREATE_FAILED", err.Error())
	}
	return c.Status(http.StatusCreated).JSON(fiber.Map{"success": true, "data": ia})
}

// GetByID handles GET /api/v1/inventory-alerts/:id.
func (h *InventoryAlertHandler) GetByID(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid inventory alert ID",
		})
	}

	ia, err := h.inventoryAlertService.GetByID(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"code":    "NOT_FOUND",
			"message": "inventory alert not found",
		})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": ia})
}

// FindByMenuItemID handles GET /api/v1/menu-items/:menuItemID/inventory-alerts.
func (h *InventoryAlertHandler) FindByMenuItemID(c *fiber.Ctx) error {
	menuItemIDStr := c.Params("menuItemID")
	menuItemID, err := strconv.ParseInt(menuItemIDStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid menu item ID",
		})
	}

	ia, err := h.inventoryAlertService.FindByMenuItemID(c.Context(), menuItemID)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": ia})
}

// FindActiveAlerts handles GET /api/v1/inventory-alerts/active.
func (h *InventoryAlertHandler) FindActiveAlerts(c *fiber.Ctx) error {
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	alerts, err := h.inventoryAlertService.FindActiveAlerts(c.Context(), offset, limit)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": alerts})
}

// FindAll handles GET /api/v1/inventory-alerts (and /api/v1/inventory/alerts).
func (h *InventoryAlertHandler) FindAll(c *fiber.Ctx) error {
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	alerts, err := h.inventoryAlertService.FindAll(c.Context(), offset, limit)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": alerts})
}

// Delete handles DELETE /api/v1/inventory-alerts/:id.
func (h *InventoryAlertHandler) Delete(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid inventory alert ID",
		})
	}

	if err := h.inventoryAlertService.Resolve(c.Context(), id); err != nil {
		return writeError(c, http.StatusInternalServerError, "DELETE_FAILED", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true})
}

// DynamicPricingHandler handles dynamic pricing rule HTTP requests.
type DynamicPricingHandler struct {
	dynamicPricingService *service.DynamicPricingService
}

// NewDynamicPricingHandler creates a DynamicPricingHandler.
func NewDynamicPricingHandler(dps *service.DynamicPricingService) *DynamicPricingHandler {
	return &DynamicPricingHandler{dynamicPricingService: dps}
}

// Create handles POST /api/v1/dynamic-pricing-rules.
func (h *DynamicPricingHandler) Create(c *fiber.Ctx) error {
	var req service.CreateDynamicPricingRuleRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	}

	dpr, err := h.dynamicPricingService.Create(c.Context(), &req)
	if err != nil {
		return writeError(c, http.StatusBadRequest, "CREATE_FAILED", err.Error())
	}
	return c.Status(http.StatusCreated).JSON(fiber.Map{"success": true, "data": dpr})
}

// GetByID handles GET /api/v1/dynamic-pricing-rules/:id.
func (h *DynamicPricingHandler) GetByID(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid dynamic pricing rule ID",
		})
	}

	dpr, err := h.dynamicPricingService.GetByID(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"code":    "NOT_FOUND",
			"message": "dynamic pricing rule not found",
		})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": dpr})
}

// FindByRestaurantID handles GET /api/v1/restaurants/:restaurantID/dynamic-pricing-rules.
func (h *DynamicPricingHandler) FindByRestaurantID(c *fiber.Ctx) error {
	restaurantIDStr := c.Params("restaurantID")
	restaurantID, err := strconv.ParseInt(restaurantIDStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid restaurant ID",
		})
	}

	activeOnly := c.QueryBool("activeOnly", true)

	dprs, err := h.dynamicPricingService.FindByRestaurantID(c.Context(), restaurantID, activeOnly)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": dprs})
}

// Update handles PUT /api/v1/dynamic-pricing-rules/:id.
func (h *DynamicPricingHandler) Update(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid dynamic pricing rule ID",
		})
	}

	var req service.UpdateDynamicPricingRuleRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	}

	dpr, err := h.dynamicPricingService.Update(c.Context(), id, &req)
	if err != nil {
		return writeError(c, http.StatusBadRequest, "UPDATE_FAILED", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": dpr})
}

// Delete handles DELETE /api/v1/dynamic-pricing-rules/:id.
func (h *DynamicPricingHandler) Delete(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid dynamic pricing rule ID",
		})
	}

	if err := h.dynamicPricingService.Delete(c.Context(), id); err != nil {
		return writeError(c, http.StatusInternalServerError, "DELETE_FAILED", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": fiber.Map{"id": id, "deleted": true}})
}

// GetHappyHour handles GET /api/v1/pricing/restaurants/:restaurantID/happy-hour.
func (h *DynamicPricingHandler) GetHappyHour(c *fiber.Ctx) error {
	_, err := strconv.ParseInt(c.Params("restaurantID"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid restaurant ID",
		})
	}

	// In a real implementation, this would query for happy hour pricing rules
	// For now, return empty array
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"success": true,
		"data":    []interface{}{},
	})
}

// ExperimentExposureHandler handles experiment exposure HTTP requests.
type ExperimentExposureHandler struct {
	experimentExposureService *service.ExperimentExposureService
}

// NewExperimentExposureHandler creates an ExperimentExposureHandler.
func NewExperimentExposureHandler(experimentExposureService *service.ExperimentExposureService) *ExperimentExposureHandler {
	return &ExperimentExposureHandler{experimentExposureService: experimentExposureService}
}

// Create handles POST /api/v1/experiment-exposures.
func (h *ExperimentExposureHandler) Create(c *fiber.Ctx) error {
	var req service.CreateExperimentExposureRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	}

	event, err := h.experimentExposureService.Create(c.Context(), &req)
	if err != nil {
		return writeError(c, http.StatusBadRequest, "CREATE_FAILED", err.Error())
	}
	return c.Status(http.StatusCreated).JSON(fiber.Map{"success": true, "data": event})
}

// GetByID handles GET /api/v1/experiment-exposures/:id.
func (h *ExperimentExposureHandler) GetByID(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid experiment exposure ID",
		})
	}

	event, err := h.experimentExposureService.GetByID(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"code":    "NOT_FOUND",
			"message": "experiment exposure not found",
		})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": event})
}

// FindByExperiment handles GET /api/v1/experiment-exposures/experiment/:experimentKey.
func (h *ExperimentExposureHandler) FindByExperiment(c *fiber.Ctx) error {
	experimentKey := c.Params("experimentKey")
	if experimentKey == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "experiment key is required",
		})
	}
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	exposures, err := h.experimentExposureService.FindByExperiment(c.Context(), experimentKey, offset, limit)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": exposures})
}

// FindByUser handles GET /api/v1/experiment-exposures/user/:userID.
func (h *ExperimentExposureHandler) FindByUser(c *fiber.Ctx) error {
	userIDStr := c.Params("userID")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid user ID",
		})
	}
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	exposures, err := h.experimentExposureService.FindByUser(c.Context(), userID, offset, limit)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": exposures})
}

// CampaignUsageHandler handles campaign usage HTTP requests.
type CampaignUsageHandler struct {
	campaignUsageService *service.CampaignUsageService
}

// NewCampaignUsageHandler creates a CampaignUsageHandler.
func NewCampaignUsageHandler(campaignUsageService *service.CampaignUsageService) *CampaignUsageHandler {
	return &CampaignUsageHandler{campaignUsageService: campaignUsageService}
}

// Create handles POST /api/v1/campaign-usages.
func (h *CampaignUsageHandler) Create(c *fiber.Ctx) error {
	var req service.CreateCampaignUsageRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	}

	cu, err := h.campaignUsageService.Create(c.Context(), &req)
	if err != nil {
		return writeError(c, http.StatusBadRequest, "CREATE_FAILED", err.Error())
	}
	return c.Status(http.StatusCreated).JSON(fiber.Map{"success": true, "data": cu})
}

// GetByID handles GET /api/v1/campaign-usages/:id.
func (h *CampaignUsageHandler) GetByID(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid campaign usage ID",
		})
	}

	cu, err := h.campaignUsageService.GetByID(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"code":    "NOT_FOUND",
			"message": "campaign usage not found",
		})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": cu})
}

// FindByCampaignID handles GET /api/v1/campaigns/:campaignID/usages.
func (h *CampaignUsageHandler) FindByCampaignID(c *fiber.Ctx) error {
	campaignIDStr := c.Params("campaignID")
	campaignID, err := strconv.ParseInt(campaignIDStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid campaign ID",
		})
	}
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	usages, err := h.campaignUsageService.FindByCampaignID(c.Context(), campaignID, offset, limit)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": usages})
}

// FindByCustomerID handles GET /api/v1/customers/:customerID/campaign-usages.
func (h *CampaignUsageHandler) FindByCustomerID(c *fiber.Ctx) error {
	customerIDStr := c.Params("customerID")
	customerID, err := strconv.ParseInt(customerIDStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid customer ID",
		})
	}
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	usages, err := h.campaignUsageService.FindByCustomerID(c.Context(), customerID, offset, limit)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": usages})
}

// MenuItemRatingHandler handles menu item rating HTTP requests.
type MenuItemRatingHandler struct {
	menuItemRatingService *service.MenuItemRatingService
}

// NewMenuItemRatingHandler creates a MenuItemRatingHandler.
func NewMenuItemRatingHandler(menuItemRatingService *service.MenuItemRatingService) *MenuItemRatingHandler {
	return &MenuItemRatingHandler{menuItemRatingService: menuItemRatingService}
}

// Create handles POST /api/v1/menu-item-ratings.
func (h *MenuItemRatingHandler) Create(c *fiber.Ctx) error {
	var req service.CreateMenuItemRatingRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
	}

	mir, err := h.menuItemRatingService.Create(c.Context(), &req)
	if err != nil {
		return writeError(c, http.StatusBadRequest, "CREATE_FAILED", err.Error())
	}
	return c.Status(http.StatusCreated).JSON(fiber.Map{"success": true, "data": mir})
}

// GetByID handles GET /api/v1/menu-item-ratings/:id.
func (h *MenuItemRatingHandler) GetByID(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid review ID",
		})
	}

	mir, err := h.menuItemRatingService.GetByID(c.Context(), id)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"code":    "NOT_FOUND",
			"message": "menu item rating not found",
		})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": mir})
}

// FindByMenuItemID handles GET /api/v1/menu-items/:menuItemID/menu-item-ratings.
func (h *MenuItemRatingHandler) FindByMenuItemID(c *fiber.Ctx) error {
	menuItemIDStr := c.Params("menuItemID")
	menuItemID, err := strconv.ParseInt(menuItemIDStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid menu item ID",
		})
	}
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	ratings, err := h.menuItemRatingService.FindByMenuItemID(c.Context(), menuItemID, offset, limit)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": ratings})
}

// FindByCustomerID handles GET /api/v1/customers/:customerID/menu-item-ratings.
func (h *MenuItemRatingHandler) FindByCustomerID(c *fiber.Ctx) error {
	userIDStr := c.Params("customerID")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"code":    "INVALID_REQUEST",
			"message": "invalid customer ID",
		})
	}
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)

	ratings, err := h.menuItemRatingService.FindByCustomerID(c.Context(), userID, offset, limit)
	if err != nil {
		return writeError(c, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"success": true, "data": ratings})
}