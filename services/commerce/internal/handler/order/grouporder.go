package order

import (
	"time"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	order_service "github.com/bhukkad/commerce/internal/service/order"
	"github.com/gofiber/fiber/v2"
)

type GroupOrderHandler struct {
	svc *order_service.GroupOrderService
}

func NewGroupOrderHandler(svc *order_service.GroupOrderService) *GroupOrderHandler {
	return &GroupOrderHandler{svc: svc}
}

func (h *GroupOrderHandler) RegisterRoutes(router fiber.Router) {
	groupOrders := router.Group("/group-orders")
	groupOrders.Post("/", h.CreateGroupOrder)
	groupOrders.Get("/:id", h.GetGroupOrder)
	groupOrders.Post("/:id/members", h.AddMember)
	groupOrders.Get("/:id/members", h.GetMembers)
	groupOrders.Post("/:id/place", h.PlaceGroupOrder)

	// Java-path aliases: /customers/{customerId}/group-orders/{id}/...
	customers := router.Group("/customers/:customerId/group-orders")
	customers.Get("/:id/members", h.GetMembers)
	customers.Post("/:id/join", h.AddMember)
}

type CreateGroupOrderRequest struct {
	HostUserID     int64  `json:"host_user_id" validate:"required"`
	RestaurantID   int64  `json:"restaurant_id" validate:"required"`
	Title          string `json:"title" validate:"required"`
	ExpiresAt      string `json:"expires_at" validate:"required"`
	IdempotencyKey string `json:"idempotency_key" validate:"required"`
}

func (h *GroupOrderHandler) CreateGroupOrder(c *fiber.Ctx) error {
	var req CreateGroupOrderRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	_, err := time.Parse(time.RFC3339, req.ExpiresAt)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid expires_at format, use RFC3339"})
	}

	groupOrder := &order_domain.GroupOrder{
		HostUserID:   req.HostUserID,
		RestaurantID: req.RestaurantID,
		Title:        req.Title,
		Status:       "OPEN",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	groupOrder, err = h.svc.CreateGroupOrder(c.Context(), groupOrder)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(groupOrder)
}

func (h *GroupOrderHandler) GetGroupOrder(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid group order ID"})
	}

	groupOrder, err := h.svc.GetGroupOrder(c.Context(), int64(id))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if groupOrder == nil {
		return c.Status(404).JSON(fiber.Map{"error": "Group order not found"})
	}

	return c.JSON(groupOrder)
}

type AddMemberRequest struct {
	CustomerID     int64  `json:"customer_id" validate:"required"`
	IdempotencyKey string `json:"idempotency_key" validate:"required"`
}

func (h *GroupOrderHandler) AddMember(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid group order ID"})
	}

	var req AddMemberRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	member := &order_domain.GroupOrderMember{
		GroupOrderID: int64(id),
		CustomerID:   req.CustomerID,
		Status:       "PENDING",
		CreatedAt:    time.Now(),
	}

	member, err = h.svc.AddMember(c.Context(), member)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(member)
}

func (h *GroupOrderHandler) GetMembers(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid group order ID"})
	}

	members, err := h.svc.GetMembers(c.Context(), int64(id))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(members)
}

func (h *GroupOrderHandler) PlaceGroupOrder(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid group order ID"})
	}

	err = h.svc.PlaceGroupOrder(c.Context(), int64(id))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Group order placed successfully"})
}
