package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"github.com/bhukkad/commerce/internal/service"
)

// writeError writes a standard error envelope.
func writeError(c *fiber.Ctx, status int, code, message string) error {
	return c.Status(status).JSON(fiber.Map{"error": code, "message": message})
}

// CartHandler exposes cart endpoints.
type CartHandler struct {
	cartService *service.CartService
}

// NewCartHandler creates a new CartHandler.
func NewCartHandler(cartService *service.CartService) *CartHandler {
	return &CartHandler{cartService: cartService}
}

// AddToCart handles POST /api/v1/carts/items.
func (h *CartHandler) AddToCart(c *fiber.Ctx) error {
	var req service.AddToCartRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}
	resp, err := h.cartService.AddToCart(c.Context(), req)
	if err != nil {
		return writeError(c, 400, "ADD_FAILED", err.Error())
	}
	return c.Status(201).JSON(fiber.Map{"success": true, "data": resp})
}

// GetCart handles GET /api/v1/carts/:customerID.
func (h *CartHandler) GetCart(c *fiber.Ctx) error {
	resp, err := h.cartService.GetCart(c.Context(), c.Params("customerID"))
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": resp})
}

// RemoveFromCart handles DELETE /api/v1/carts/:customerID/items/:menuItemID.
func (h *CartHandler) RemoveFromCart(c *fiber.Ctx) error {
	menuItemID, _ := strconv.ParseInt(c.Params("menuItemID"), 10, 64)
	if err := h.cartService.RemoveFromCart(c.Context(), c.Params("customerID"), menuItemID); err != nil {
		return writeError(c, 400, "REMOVE_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true})
}

// ClearCart handles DELETE /api/v1/carts/:customerID.
func (h *CartHandler) ClearCart(c *fiber.Ctx) error {
	if err := h.cartService.ClearCart(c.Context(), c.Params("customerID")); err != nil {
		return writeError(c, 400, "CLEAR_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true})
}

// UpdateCartItem handles PUT /api/v1/carts/:customerID/items/:menuItemID.
func (h *CartHandler) UpdateCartItem(c *fiber.Ctx) error {
	menuItemID, err := strconv.ParseInt(c.Params("menuItemID"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid menu item ID")
	}

	var req struct {
		Quantity int `json:"quantity"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	resp, err := h.cartService.UpdateCartItem(c.Context(), c.Params("customerID"), menuItemID, req.Quantity)
	if err != nil {
		return writeError(c, 400, "UPDATE_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": resp})
}

// GetCartSummary handles GET /api/v1/carts/:customerID/summary.
func (h *CartHandler) GetCartSummary(c *fiber.Ctx) error {
	itemCount, total, err := h.cartService.GetCartSummary(c.Context(), c.Params("customerID"))
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"item_count": itemCount,
			"total":      total,
		},
	})
}

// MergeCart handles POST /api/v1/carts/:customerID/merge.
func (h *CartHandler) MergeCart(c *fiber.Ctx) error {
	guestCustomerID := c.Query("guest_customer_id")
	if guestCustomerID == "" {
		return writeError(c, 400, "INVALID_REQUEST", "guest_customer_id query parameter required")
	}

	resp, err := h.cartService.MergeCarts(c.Context(), guestCustomerID, c.Params("customerID"))
	if err != nil {
		return writeError(c, 400, "MERGE_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": resp})
}

// SubscriptionHandler exposes subscription plan endpoints.
type SubscriptionHandler struct {
	subService *service.SubscriptionService
}

// NewSubscriptionHandler creates a new SubscriptionHandler.
func NewSubscriptionHandler(subService *service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{subService: subService}
}

// CreatePlan handles POST /api/v1/subscriptions/plans.
func (h *SubscriptionHandler) CreatePlan(c *fiber.Ctx) error {
	userID, _ := strconv.ParseInt(c.Query("user_id", "0"), 10, 64)
	var req service.SubscriptionPlanRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}
	resp, err := h.subService.CreatePlan(c.Context(), userID, req)
	if err != nil {
		return writeError(c, 400, "CREATE_FAILED", err.Error())
	}
	return c.Status(201).JSON(fiber.Map{"success": true, "data": resp})
}

// ListPlans handles GET /api/v1/subscriptions/plans.
func (h *SubscriptionHandler) ListPlans(c *fiber.Ctx) error {
	userID, _ := strconv.ParseInt(c.Query("user_id", "0"), 10, 64)
	plans, err := h.subService.ListPlans(c.Context(), userID)
	if err != nil {
		return writeError(c, 400, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": plans})
}

// PausePlan handles POST /api/v1/subscriptions/plans/:id/pause.
func (h *SubscriptionHandler) PausePlan(c *fiber.Ctx) error {
	id, _ := strconv.ParseInt(c.Params("id"), 10, 64)
	userID, _ := strconv.ParseInt(c.Query("user_id", "0"), 10, 64)
	resp, err := h.subService.PausePlan(c.Context(), id, userID)
	if err != nil {
		return writeError(c, 400, "PAUSE_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": resp})
}

// ResumePlan handles POST /api/v1/subscriptions/plans/:id/resume.
func (h *SubscriptionHandler) ResumePlan(c *fiber.Ctx) error {
	id, _ := strconv.ParseInt(c.Params("id"), 10, 64)
	userID, _ := strconv.ParseInt(c.Query("user_id", "0"), 10, 64)
	resp, err := h.subService.ResumePlan(c.Context(), id, userID)
	if err != nil {
		return writeError(c, 400, "RESUME_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": resp})
}

// CancelPlan handles POST /api/v1/subscriptions/plans/:id/cancel.
func (h *SubscriptionHandler) CancelPlan(c *fiber.Ctx) error {
	id, _ := strconv.ParseInt(c.Params("id"), 10, 64)
	userID, _ := strconv.ParseInt(c.Query("user_id", "0"), 10, 64)
	resp, err := h.subService.CancelPlan(c.Context(), id, userID)
	if err != nil {
		return writeError(c, 400, "CANCEL_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": resp})
}

// GetPlan handles GET /api/v1/subscriptions/plans/:id.
func (h *SubscriptionHandler) GetPlan(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid plan ID")
	}

	userID, _ := strconv.ParseInt(c.Query("user_id", "0"), 10, 64)
	resp, err := h.subService.GetPlan(c.Context(), id, userID)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": resp})
}

// SkipDelivery handles POST /api/v1/subscriptions/plans/:id/skip.
func (h *SubscriptionHandler) SkipDelivery(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid plan ID")
	}

	userID, _ := strconv.ParseInt(c.Query("user_id", "0"), 10, 64)
	resp, err := h.subService.SkipNextDelivery(c.Context(), id, userID)
	if err != nil {
		return writeError(c, 400, "SKIP_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": resp})
}

// GetPlanHistory handles GET /api/v1/subscriptions/plans/:id/history.
func (h *SubscriptionHandler) GetPlanHistory(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid plan ID")
	}

	userID, _ := strconv.ParseInt(c.Query("user_id", "0"), 10, 64)
	history, err := h.subService.GetPlanHistory(c.Context(), id, userID)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": history})
}

// ChangePlanMenu handles POST /api/v1/subscriptions/plans/:id/menu.
func (h *SubscriptionHandler) ChangePlanMenu(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid plan ID")
	}

	userID, _ := strconv.ParseInt(c.Query("user_id", "0"), 10, 64)

	var req struct {
		ItemsJSON string `json:"items_json"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	resp, err := h.subService.ChangePlanMenu(c.Context(), id, userID, req.ItemsJSON)
	if err != nil {
		return writeError(c, 400, "CHANGE_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": resp})
}

// ChangePlanAddress handles POST /api/v1/subscriptions/plans/:id/address.
func (h *SubscriptionHandler) ChangePlanAddress(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid plan ID")
	}

	userID, _ := strconv.ParseInt(c.Query("user_id", "0"), 10, 64)

	var req struct {
		AddressID int64 `json:"address_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	resp, err := h.subService.ChangePlanAddress(c.Context(), id, userID, req.AddressID)
	if err != nil {
		return writeError(c, 400, "CHANGE_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": resp})
}

// ChangePlanSchedule handles POST /api/v1/subscriptions/plans/:id/schedule.
func (h *SubscriptionHandler) ChangePlanSchedule(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid plan ID")
	}

	userID, _ := strconv.ParseInt(c.Query("user_id", "0"), 10, 64)

	var req struct {
		Weekday     string `json:"weekday"`
		StartDate   string `json:"start_date"`
		DeliveryTime string `json:"delivery_time"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}

	resp, err := h.subService.ChangePlanSchedule(c.Context(), id, userID, req.Weekday, req.StartDate, req.DeliveryTime)
	if err != nil {
		return writeError(c, 400, "CHANGE_FAILED", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": resp})
}

// GetUpcomingDeliveries handles GET /api/v1/subscriptions/plans/:id/upcoming.
func (h *SubscriptionHandler) GetUpcomingDeliveries(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return writeError(c, 400, "INVALID_ID", "invalid plan ID")
	}

	userID, _ := strconv.ParseInt(c.Query("user_id", "0"), 10, 64)
	deliveries, err := h.subService.GetUpcomingDeliveries(c.Context(), id, userID)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}

	return c.JSON(fiber.Map{"success": true, "data": deliveries})
}