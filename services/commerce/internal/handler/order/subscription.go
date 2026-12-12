package order

import (
	"encoding/json"
	"time"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	order_service "github.com/bhukkad/commerce/internal/service/order"
	"github.com/gofiber/fiber/v2"
)

type SubscriptionHandler struct {
	svc *order_service.SubscriptionService
}

func NewSubscriptionHandler(svc *order_service.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{svc: svc}
}

func (h *SubscriptionHandler) RegisterRoutes(router fiber.Router) {
	subscriptions := router.Group("/subscriptions")
	router.Post("/subscriptions", h.CreatePlan)
	subscriptions.Post("/plans", h.CreatePlan)
	subscriptions.Get("/plans", h.ListPlans)
	subscriptions.Get("/plans/:id", h.GetPlan)
	subscriptions.Patch("/plans/:id", h.UpdatePlan)
	subscriptions.Patch("/plans/:id/pause", h.PausePlan)
	subscriptions.Patch("/plans/:id/resume", h.ResumePlan)
	subscriptions.Patch("/plans/:id/cancel", h.CancelPlan)

	// Java-path aliases: /customers/subscriptions
	customers := router.Group("/customers/subscriptions")
	customers.Get("/", h.ListPlans)
	customers.Post("/", h.CreatePlan)
}

type CreatePlanRequest struct {
	UserID            int64                     `json:"user_id" validate:"required"`
	RestaurantID      int64                     `json:"restaurant_id" validate:"required"`
	Title             string                    `json:"title" validate:"required"`
	Items             []SubscriptionItemRequest `json:"items" validate:"required,min=1"`
	Weekday           string                    `json:"weekday" validate:"required"`
	DeliveryTime      string                    `json:"delivery_time" validate:"required"`
	DeliveryAddressID int64                     `json:"delivery_address_id" validate:"required"`
	PaymentMethod     string                    `json:"payment_method" validate:"required"`
	StartDate         string                    `json:"start_date" validate:"required"`
	IdempotencyKey    string                    `json:"idempotency_key" validate:"required"`
}

type SubscriptionItemRequest struct {
	MenuItemID int64 `json:"menu_item_id" validate:"required"`
	Quantity   int   `json:"quantity" validate:"required,min=1"`
}

func (h *SubscriptionHandler) CreatePlan(c *fiber.Ctx) error {
	var req CreatePlanRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	startDate, err := time.Parse(time.RFC3339, req.StartDate)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid start_date format, use RFC3339"})
	}

	itemsBytes, err := json.Marshal(req.Items)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid items"})
	}
	itemsJSON := string(itemsBytes)

	plan := &order_domain.SubscriptionPlan{
		UserID:            req.UserID,
		RestaurantID:      req.RestaurantID,
		Title:             req.Title,
		ItemsJSON:         itemsJSON,
		Weekday:           req.Weekday,
		DeliveryTime:      req.DeliveryTime,
		DeliveryAddressID: req.DeliveryAddressID,
		PaymentMethod:     req.PaymentMethod,
		Status:            "ACTIVE",
		StartDate:         startDate,
		CreatedAt:         time.Now(),
	}

	plan, err = h.svc.CreatePlan(c.Context(), plan)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(plan)
}

func (h *SubscriptionHandler) ListPlans(c *fiber.Ctx) error {
	userID := c.QueryInt("user_id")
	if userID == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "user_id query parameter is required"})
	}

	plans, err := h.svc.ListPlans(c.Context(), int64(userID))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(plans)
}

func (h *SubscriptionHandler) GetPlan(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid plan ID"})
	}

	plan, err := h.svc.GetPlan(c.Context(), int64(id))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if plan == nil {
		return c.Status(404).JSON(fiber.Map{"error": "Plan not found"})
	}

	return c.JSON(plan)
}

type UpdatePlanRequest struct {
	Title        string `json:"title"`
	Weekday      string `json:"weekday"`
	DeliveryTime string `json:"delivery_time"`
	Status       string `json:"status"`
}

func (h *SubscriptionHandler) UpdatePlan(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid plan ID"})
	}

	var req UpdatePlanRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	plan, err := h.svc.GetPlan(c.Context(), int64(id))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if plan == nil {
		return c.Status(404).JSON(fiber.Map{"error": "Plan not found"})
	}

	if req.Title != "" {
		plan.Title = req.Title
	}
	if req.Weekday != "" {
		plan.Weekday = req.Weekday
	}
	if req.DeliveryTime != "" {
		plan.DeliveryTime = req.DeliveryTime
	}
	if req.Status != "" {
		plan.Status = req.Status
	}

	err = h.svc.UpdatePlan(c.Context(), plan)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(plan)
}

func (h *SubscriptionHandler) PausePlan(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid plan ID"})
	}

	err = h.svc.PausePlan(c.Context(), int64(id))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Plan paused successfully"})
}

func (h *SubscriptionHandler) ResumePlan(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid plan ID"})
	}

	err = h.svc.ResumePlan(c.Context(), int64(id))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Plan resumed successfully"})
}

func (h *SubscriptionHandler) CancelPlan(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid plan ID"})
	}

	err = h.svc.CancelPlan(c.Context(), int64(id))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Plan cancelled successfully"})
}
