package controller

import (
	"github.com/bhukkad/commerce/internal/modules/order/dto"
	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/bhukkad/commerce/pkg/response"
	"github.com/bhukkad/commerce/pkg/validator"
	"github.com/gofiber/fiber/v2"
)

// CreateGiftOrder creates a new gift order.
func (h *GiftController) CreateGiftOrder(c *fiber.Ctx) error {
	var req dto.GiftOrderCreateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.CreateGiftOrder(c.UserContext(), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Created(c, resp)
}

// GetGiftOrder retrieves a gift order by ID.
func (h *GiftController) GetGiftOrder(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid gift order ID", nil)
	}

	resp, err := h.svc.GetGiftOrder(c.UserContext(), int64(id))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// GetGiftOrdersByOrderID retrieves gift orders by order ID.
func (h *GiftController) GetGiftOrdersByOrderID(c *fiber.Ctx) error {
	orderID, err := ParseUintParam(c, "orderId")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid order ID", nil)
	}

	orders, err := h.svc.GetGiftOrdersByOrderID(c.UserContext(), int64(orderID))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, orders)
}
