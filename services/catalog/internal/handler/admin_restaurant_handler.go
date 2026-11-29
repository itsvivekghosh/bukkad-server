package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"com.bhukkad/catalog/internal/service"
)

// AdminRestaurantHandler handles admin restaurant operations.
type AdminRestaurantHandler struct {
	restaurantService *service.RestaurantService
	reviewService     *service.ReviewService
}

// NewAdminRestaurantHandler creates a new AdminRestaurantHandler.
func NewAdminRestaurantHandler(restaurantService *service.RestaurantService, reviewService *service.ReviewService) *AdminRestaurantHandler {
	return &AdminRestaurantHandler{restaurantService: restaurantService, reviewService: reviewService}
}

// Create handles POST /api/v1/admin/restaurants.
func (h *AdminRestaurantHandler) Create(c *fiber.Ctx) error {
	var req service.CreateRestaurantRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}
	r, err := h.restaurantService.Create(c.Context(), &req)
	if err != nil {
		return writeError(c, 400, "CREATE_FAILED", err.Error())
	}
	return c.Status(201).JSON(fiber.Map{"success": true, "data": r})
}

// GetByID handles GET /api/v1/admin/restaurants/:id.
func (h *AdminRestaurantHandler) GetByID(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid restaurant ID")
	}
	r, err := h.restaurantService.GetByID(c.Context(), id)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": r})
}

// ListAll handles GET /api/v1/admin/restaurants.
func (h *AdminRestaurantHandler) ListAll(c *fiber.Ctx) error {
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	list, err := h.restaurantService.ListAll(c.Context(), offset, limit)
	if err != nil {
		return writeError(c, 500, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": list})
}

// Update handles PUT /api/v1/admin/restaurants/:id.
func (h *AdminRestaurantHandler) Update(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid restaurant ID")
	}
	var req service.UpdateRestaurantRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}
	r, err := h.restaurantService.Update(c.Context(), id, &req)
	if err != nil {
		return writeError(c, 400, "UPDATE_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": r})
}

// Deactivate handles POST /api/v1/admin/restaurants/:id/deactivate.
func (h *AdminRestaurantHandler) Deactivate(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid restaurant ID")
	}
	if err := h.restaurantService.Deactivate(c.Context(), id); err != nil {
		return writeError(c, 400, "DEACTIVATE_FAILED", err.Error())
	}
	r, _ := h.restaurantService.GetByID(c.Context(), id)
	return c.JSON(fiber.Map{"success": true, "data": r})
}

// Activate handles POST /api/v1/admin/restaurants/:id/activate.
func (h *AdminRestaurantHandler) Activate(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid restaurant ID")
	}
	if err := h.restaurantService.Activate(c.Context(), id); err != nil {
		return writeError(c, 400, "ACTIVATE_FAILED", err.Error())
	}
	r, _ := h.restaurantService.GetByID(c.Context(), id)
	return c.JSON(fiber.Map{"success": true, "data": r})
}

// Approve handles PUT /api/v1/admin/restaurants/:id/approve.
func (h *AdminRestaurantHandler) Approve(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid restaurant ID")
	}
	if err := h.restaurantService.Approve(c.Context(), id); err != nil {
		return writeError(c, 400, "APPROVE_FAILED", err.Error())
	}
	r, _ := h.restaurantService.GetByID(c.Context(), id)
	return c.JSON(fiber.Map{"success": true, "data": r})
}

// Suspend handles PUT /api/v1/admin/restaurants/:id/suspend.
func (h *AdminRestaurantHandler) Suspend(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid restaurant ID")
	}
	if err := h.restaurantService.Suspend(c.Context(), id); err != nil {
		return writeError(c, 400, "SUSPEND_FAILED", err.Error())
	}
	r, _ := h.restaurantService.GetByID(c.Context(), id)
	return c.JSON(fiber.Map{"success": true, "data": r})
}

// UpdateOnboardingStatus handles PUT /api/v1/admin/restaurants/:id/onboarding.
func (h *AdminRestaurantHandler) UpdateOnboardingStatus(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid restaurant ID")
	}

	var req struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.restaurantService.UpdateOnboardingStatus(c.Context(), id, req.Status); err != nil {
		return writeError(c, 400, "UPDATE_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true})
}

// UpdateCommission handles PUT /api/v1/admin/restaurants/:id/commission.
func (h *AdminRestaurantHandler) UpdateCommission(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid restaurant ID")
	}

	var req struct {
		CommissionPercent float64 `json:"commission_percent"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	if err := h.restaurantService.UpdateCommission(c.Context(), id, req.CommissionPercent); err != nil {
		return writeError(c, 400, "UPDATE_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true})
}

// SettlePayouts handles PUT /api/v1/admin/restaurants/:id/settle-payouts.
func (h *AdminRestaurantHandler) SettlePayouts(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid restaurant ID")
	}

	if err := h.restaurantService.SettlePayouts(c.Context(), id); err != nil {
		return writeError(c, 400, "SETTLE_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true})
}

// ListReviewsForModeration handles GET /api/v1/admin/reviews/moderation.
func (h *AdminRestaurantHandler) ListReviewsForModeration(c *fiber.Ctx) error {
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))

	reviews, err := h.reviewService.ListReviewsForModeration(c.Context(), offset, limit)
	if err != nil {
		return writeError(c, 500, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": reviews})
}

// ApproveReview handles PUT /api/v1/admin/reviews/:id/approve.
func (h *AdminRestaurantHandler) ApproveReview(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid review ID")
	}

	if err := h.reviewService.ApproveReview(c.Context(), id); err != nil {
		return writeError(c, 400, "APPROVE_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true})
}