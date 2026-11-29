package handler

import (
	"strconv"
	"sync"

	"github.com/gofiber/fiber/v2"

	"com.bhukkad/catalog/internal/service"
)

// PromotionEvaluateHandler handles promotion evaluation endpoints.
type PromotionEvaluateHandler struct {
	promoService *service.PromotionCampaignService
}

// NewPromotionEvaluateHandler creates a PromotionEvaluateHandler.
func NewPromotionEvaluateHandler(promoService *service.PromotionCampaignService) *PromotionEvaluateHandler {
	return &PromotionEvaluateHandler{promoService: promoService}
}

// Evaluate handles POST /api/v1/promotions/evaluate.
func (h *PromotionEvaluateHandler) Evaluate(c *fiber.Ctx) error {
	var req struct {
		RestaurantID int64   `json:"restaurant_id"`
		CustomerID   int64   `json:"customer_id"`
		Subtotal     float64 `json:"subtotal"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_REQUEST", "invalid request body")
	}

	campaigns, err := h.promoService.ListActive(c.Context(), 0, 50)
	if err != nil {
		return writeError(c, 500, "EVALUATE_FAILED", err.Error())
	}

	// Return eligible promotions (simplified evaluation)
	eligible := []interface{}{}
	for _, camp := range campaigns {
		if camp.RestaurantID == req.RestaurantID || camp.RestaurantID == 0 {
			eligible = append(eligible, camp)
		}
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"eligible": eligible,
			"count":    len(eligible),
		},
	})
}

// CommissionHandler handles commission tier endpoints.
type CommissionHandler struct {
	restaurantService *service.RestaurantService
}

// NewCommissionHandler creates a CommissionHandler.
func NewCommissionHandler(restaurantService *service.RestaurantService) *CommissionHandler {
	return &CommissionHandler{restaurantService: restaurantService}
}

// ListTiers handles GET /api/v1/commission/tiers.
func (h *CommissionHandler) ListTiers(c *fiber.Ctx) error {
	tiers := []fiber.Map{
		{"tier": "BRONZE", "min_orders": 0, "max_orders": 100, "commission_percent": 20.0},
		{"tier": "SILVER", "min_orders": 101, "max_orders": 500, "commission_percent": 15.0},
		{"tier": "GOLD", "min_orders": 501, "max_orders": 1000, "commission_percent": 10.0},
		{"tier": "PLATINUM", "min_orders": 1001, "max_orders": 0, "commission_percent": 5.0},
	}
	return c.JSON(fiber.Map{"success": true, "data": tiers})
}

// GetRestaurantCommission handles GET /api/v1/commission/restaurants/:id.
func (h *CommissionHandler) GetRestaurantCommission(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid restaurant ID")
	}

	r, err := h.restaurantService.GetByID(c.Context(), id)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"restaurant_id":      r.ID,
			"commission_percent": r.CommissionPercent,
		},
	})
}

// OnboardingHandler handles restaurant onboarding endpoints.
type OnboardingHandler struct {
	restaurantService *service.RestaurantService
}

// NewOnboardingHandler creates an OnboardingHandler.
func NewOnboardingHandler(restaurantService *service.RestaurantService) *OnboardingHandler {
	return &OnboardingHandler{restaurantService: restaurantService}
}

// Signup handles POST /api/v1/restaurants/onboarding/signup.
func (h *OnboardingHandler) Signup(c *fiber.Ctx) error {
	var req service.CreateRestaurantRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_REQUEST", "invalid request body")
	}

	r, err := h.restaurantService.Create(c.Context(), &req)
	if err != nil {
		return writeError(c, 400, "SIGNUP_FAILED", err.Error())
	}
	return c.Status(201).JSON(fiber.Map{"success": true, "data": r})
}

// Status handles GET /api/v1/restaurants/onboarding/status.
func (h *OnboardingHandler) Status(c *fiber.Ctx) error {
	restaurantID, _ := strconv.ParseInt(c.Query("restaurant_id", "0"), 10, 64)
	if restaurantID == 0 {
		return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"status": "NOT_STARTED"}})
	}

	r, err := h.restaurantService.GetByID(c.Context(), restaurantID)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"restaurant_id":     r.ID,
			"onboarding_status": r.OnboardingStatus,
			"is_active":         r.IsActive,
		},
	})
}

// CatalogTenantHandler handles admin tenant endpoints for catalog.
type CatalogTenantHandler struct {
	mu     sync.RWMutex
	tenants map[int64]map[string]interface{}
	nextID int64
}

// NewCatalogTenantHandler creates a CatalogTenantHandler.
func NewCatalogTenantHandler() *CatalogTenantHandler {
	return &CatalogTenantHandler{tenants: make(map[int64]map[string]interface{}), nextID: 1}
}

// List handles GET /api/v1/admin/tenants.
func (h *CatalogTenantHandler) List(c *fiber.Ctx) error {
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := make([]map[string]interface{}, 0, len(h.tenants))
	for _, t := range h.tenants {
		out = append(out, t)
	}
	return c.JSON(fiber.Map{"success": true, "data": out})
}

// Create handles POST /api/v1/admin/tenants.
func (h *CatalogTenantHandler) Create(c *fiber.Ctx) error {
	var req map[string]interface{}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_REQUEST", "invalid request body")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	id := h.nextID
	h.nextID++
	req["id"] = id
	h.tenants[id] = req
	return c.Status(201).JSON(fiber.Map{"success": true, "data": req})
}

// Update handles PUT /api/v1/admin/tenants/:id.
func (h *CatalogTenantHandler) Update(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid tenant ID")
	}
	var req map[string]interface{}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_REQUEST", "invalid request body")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.tenants[id]; !ok {
		return writeError(c, 404, "NOT_FOUND", "tenant not found")
	}
	req["id"] = id
	h.tenants[id] = req
	return c.JSON(fiber.Map{"success": true, "data": req})
}

// Delete handles DELETE /api/v1/admin/tenants/:id.
func (h *CatalogTenantHandler) Delete(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid tenant ID")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.tenants[id]; !ok {
		return writeError(c, 404, "NOT_FOUND", "tenant not found")
	}
	delete(h.tenants, id)
	return c.JSON(fiber.Map{"success": true})
}

// InternalRestaurantHandler handles internal restaurant endpoints.
type InternalRestaurantHandler struct {
	restaurantService *service.RestaurantService
}

// NewInternalRestaurantHandler creates an InternalRestaurantHandler.
func NewInternalRestaurantHandler(restaurantService *service.RestaurantService) *InternalRestaurantHandler {
	return &InternalRestaurantHandler{restaurantService: restaurantService}
}

// GetOwner handles GET /api/v1/internal/restaurants/:id/owner.
func (h *InternalRestaurantHandler) GetOwner(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid restaurant ID")
	}

	r, err := h.restaurantService.GetByID(c.Context(), id)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"restaurant_id": r.ID,
			"owner_id":      r.OwnerID,
		},
	})
}