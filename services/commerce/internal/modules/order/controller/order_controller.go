package controller

import (
	"github.com/bhukkad/commerce/internal/modules/order/dto"
	"github.com/bhukkad/commerce/internal/modules/order/service"
	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/bhukkad/commerce/pkg/response"
	"github.com/bhukkad/commerce/pkg/validator"
	"github.com/gofiber/fiber/v2"
)

// OrderController handles order HTTP requests.
type OrderController struct {
	svc service.OrderService
}

// NewOrderController creates a new OrderController.
func NewOrderController(svc service.OrderService) *OrderController {
	return &OrderController{svc: svc}
}

// RegisterRoutes registers order routes.
func (h *OrderController) RegisterRoutes(router fiber.Router) {
	orders := router.Group("/orders")
	orders.Post("/", h.CreateOrder)
	orders.Get("/", h.ListOrders)
	orders.Get("/:id", h.GetOrder)
	orders.Patch("/:id", h.UpdateOrder)
	orders.Delete("/:id", h.DeleteOrder)

	// Order items
	items := router.Group("/orders/:id/items")
	items.Get("/", h.GetOrderItems)

	// Timeline
	timeline := router.Group("/orders/:id/timeline")
	timeline.Get("/", h.GetOrderTimeline)
	timeline.Post("/", h.AddTimelineEvent)

	// Delivery proof
	proof := router.Group("/orders/:id/proof")
	proof.Get("/", h.GetDeliveryProof)
	proof.Patch("/", h.UpdateDeliveryProof)

	// ETA
	eta := router.Group("/orders/:id/eta")
	eta.Get("/", h.GetOrderETAs)
}

// toAppException converts an error to *exception.AppException.
func (h *OrderController) toAppException(err error) *exception.AppException {
	if err == nil {
		return nil
	}
	if appErr, ok := err.(*exception.AppException); ok {
		return appErr
	}
	return exception.NormalizeError(err)
}

// CreateOrder creates a new order.
func (h *OrderController) CreateOrder(c *fiber.Ctx) error {
	var req dto.OrderCreateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.CreateOrder(c.UserContext(), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Created(c, resp)
}

// GetOrder retrieves an order by ID.
func (h *OrderController) GetOrder(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid order ID", nil)
	}

	resp, err := h.svc.GetOrder(c.UserContext(), int64(id))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// ListOrders lists orders with filtering and pagination.
func (h *OrderController) ListOrders(c *fiber.Ctx) error {
	var filter dto.OrderFilter
	if err := c.QueryParser(&filter); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid query parameters", nil)
	}

	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Size < 1 || filter.Size > 100 {
		filter.Size = 20
	}

	orders, pageResp, err := h.svc.ListOrders(c.UserContext(), filter)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Paginated(c, orders, filter.Page, filter.Size, pageResp.Total)
}

// UpdateOrder updates an order.
func (h *OrderController) UpdateOrder(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid order ID", nil)
	}

	var req dto.OrderUpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.UpdateOrder(c.UserContext(), int64(id), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// DeleteOrder deletes an order.
func (h *OrderController) DeleteOrder(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid order ID", nil)
	}

	if err := h.svc.DeleteOrder(c.UserContext(), int64(id)); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.NoContent(c)
}

// GetOrderItems retrieves order items.
func (h *OrderController) GetOrderItems(c *fiber.Ctx) error {
	orderID, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid order ID", nil)
	}

	items, err := h.svc.GetOrderItems(c.UserContext(), int64(orderID))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, items)
}

