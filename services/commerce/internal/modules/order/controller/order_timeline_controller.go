package controller

import (

	"github.com/bhukkad/commerce/internal/modules/order/dto"
	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/bhukkad/commerce/pkg/response"
	"github.com/bhukkad/commerce/pkg/validator"
	"github.com/gofiber/fiber/v2"
)

// GetOrderTimeline retrieves order timeline.
func (h *OrderController) GetOrderTimeline(c *fiber.Ctx) error {
	orderID, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid order ID", nil)
	}

	timeline, err := h.svc.GetOrderTimeline(c.UserContext(), int64(orderID))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, timeline)
}

// AddTimelineEvent adds a timeline event.
func (h *OrderController) AddTimelineEvent(c *fiber.Ctx) error {
	orderID, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid order ID", nil)
	}

	var req struct {
		EventType string  `json:"event_type" validate:"required"`
		Status    string  `json:"status" validate:"required"`
		Message   string  `json:"message" validate:"required"`
		ActorID   *int64  `json:"actor_id,omitempty"`
		ActorRole string  `json:"actor_role,omitempty"`
	}
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.AddTimelineEvent(c.UserContext(), int64(orderID), req.EventType, req.Status, req.Message, req.ActorID, req.ActorRole)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// GetDeliveryProof retrieves delivery proof for an order.
func (h *OrderController) GetDeliveryProof(c *fiber.Ctx) error {
	orderID, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid order ID", nil)
	}

	proof, err := h.svc.GetDeliveryProof(c.UserContext(), int64(orderID))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, proof)
}

// UpdateDeliveryProof updates delivery proof for an order.
func (h *OrderController) UpdateDeliveryProof(c *fiber.Ctx) error {
	orderID, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid order ID", nil)
	}

	var req dto.DeliveryProofUpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.UpdateDeliveryProof(c.UserContext(), int64(orderID), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// GetOrderETAs retrieves ETA snapshots for an order.
func (h *OrderController) GetOrderETAs(c *fiber.Ctx) error {
	orderID, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid order ID", nil)
	}

	etas, err := h.svc.GetOrderETAs(c.UserContext(), int64(orderID))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, etas)
}
