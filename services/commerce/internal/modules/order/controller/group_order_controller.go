package controller

import (
	"github.com/bhukkad/commerce/internal/modules/order/dto"
	"github.com/bhukkad/commerce/internal/modules/order/service"
	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/bhukkad/commerce/pkg/response"
	"github.com/bhukkad/commerce/pkg/validator"
	"github.com/gofiber/fiber/v2"
)

// GroupOrderController handles group order HTTP requests.
type GroupOrderController struct {
	svc service.GroupOrderService
}

// NewGroupOrderController creates a new GroupOrderController.
func NewGroupOrderController(svc service.GroupOrderService) *GroupOrderController {
	return &GroupOrderController{svc: svc}
}

// RegisterRoutes registers group order routes.
func (h *GroupOrderController) RegisterRoutes(router fiber.Router) {
	groups := router.Group("/group-orders")
	groups.Post("/", h.CreateGroupOrder)
	groups.Get("/", h.ListGroupOrders)
	groups.Get("/:id", h.GetGroupOrder)
	groups.Patch("/:id", h.UpdateGroupOrder)
	groups.Delete("/:id", h.DeleteGroupOrder)

	members := router.Group("/group-orders/:id/members")
	members.Post("/", h.CreateGroupOrderMember)
	members.Get("/", h.GetGroupOrderMembers)
	members.Get("/:memberId", h.GetGroupOrderMember)
	members.Patch("/:memberId", h.UpdateGroupOrderMember)
	members.Delete("/:memberId", h.DeleteGroupOrderMember)
}

// toAppException converts an error to *exception.AppException.
func (h *GroupOrderController) toAppException(err error) *exception.AppException {
	if err == nil {
		return nil
	}
	if appErr, ok := err.(*exception.AppException); ok {
		return appErr
	}
	return exception.NormalizeError(err)
}

// CreateGroupOrder creates a new group order.
func (h *GroupOrderController) CreateGroupOrder(c *fiber.Ctx) error {
	var req dto.GroupOrderCreateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.CreateGroupOrder(c.UserContext(), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Created(c, resp)
}

// ListGroupOrders lists group orders with filtering and pagination.
func (h *GroupOrderController) ListGroupOrders(c *fiber.Ctx) error {
	var filter dto.GroupOrderFilter
	if err := c.QueryParser(&filter); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid query parameters", nil)
	}

	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Size < 1 || filter.Size > 100 {
		filter.Size = 20
	}

	orders, pageResp, err := h.svc.ListGroupOrders(c.UserContext(), filter)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Paginated(c, orders, filter.Page, filter.Size, pageResp.Total)
}

// GetGroupOrder retrieves a group order by ID.
func (h *GroupOrderController) GetGroupOrder(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid group order ID", nil)
	}

	resp, err := h.svc.GetGroupOrder(c.UserContext(), int64(id))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// UpdateGroupOrder updates a group order.
func (h *GroupOrderController) UpdateGroupOrder(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid group order ID", nil)
	}

	var req dto.GroupOrderUpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.UpdateGroupOrder(c.UserContext(), int64(id), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// DeleteGroupOrder deletes a group order.
func (h *GroupOrderController) DeleteGroupOrder(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid group order ID", nil)
	}

	if err := h.svc.DeleteGroupOrder(c.UserContext(), int64(id)); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.NoContent(c)
}

