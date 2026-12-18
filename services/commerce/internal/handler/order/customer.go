package order

import (
	pmiddleware "github.com/bhukkad/platform/middleware"
	"strconv"
	"time"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	order_service "github.com/bhukkad/commerce/internal/service/order"
	"github.com/gofiber/fiber/v2"
)

// CustomerHandler exposes customer-facing order history and reorder endpoints.
type CustomerHandler struct {
	svc *order_service.Service
}

func NewCustomerHandler(svc *order_service.Service) *CustomerHandler {
	return &CustomerHandler{svc: svc}
}

func (h *CustomerHandler) RegisterRoutes(router fiber.Router) {
	customers := router.Group("/customers")
	customers.Get("/orders", h.ListCustomerOrders)
	customers.Get("/orders/:id", h.GetCustomerOrder)
	customers.Post("/orders/:id/reorder", h.ReorderOrder)
}

func (h *CustomerHandler) ListCustomerOrders(c *fiber.Ctx) error {
	customerID := c.QueryInt("customer_id")
	if customerID == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "customer_id required"})
	}
	status := c.Query("status")
	limit := c.QueryInt("limit", 20)
	offset := c.QueryInt("offset", 0)

	cid := int64(customerID)
	filter := order_domain.OrderFilter{CustomerID: &cid, Limit: limit, Offset: offset}
	if status != "" {
		filter.Status = &status
	}

	orders, err := h.svc.ListOrders(c.Context(), filter)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"data": orders, "count": len(orders)})
}

func (h *CustomerHandler) GetCustomerOrder(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid order id"})
	}
	customerID := c.QueryInt("customer_id")
	if customerID == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "customer_id required"})
	}
	order, err := h.svc.GetOrder(c.Context(), int64(id))
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if order == nil {
		return c.Status(404).JSON(fiber.Map{"error": "order not found"})
	}
	if order.CustomerID != int64(customerID) {
		return c.Status(403).JSON(fiber.Map{"error": "forbidden"})
	}
	return c.JSON(order)
}

func (h *CustomerHandler) ReorderOrder(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid order id"})
	}
	customerID := c.QueryInt("customer_id")
	if customerID == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "customer_id required"})
	}
	idempotencyKey := c.Get("Idempotency-Key")
	if idempotencyKey == "" {
		idempotencyKey = "reorder:" + strconv.Itoa(id) + ":" + strconv.FormatInt(time.Now().Unix(), 10)
	}
	resp, err := h.svc.Reorder(c.Context(), int64(id), int64(customerID), idempotencyKey)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.Status(201).JSON(resp)
}
