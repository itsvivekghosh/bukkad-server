package controller

import (
	"github.com/bhukkad/commerce/internal/modules/order/dto"
	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/bhukkad/commerce/pkg/response"
	"github.com/bhukkad/commerce/pkg/validator"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// CreateSubscription creates a new subscription.
func (h *SubscriptionController) CreateSubscription(c *fiber.Ctx) error {
	var req dto.SubscriptionRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.CreateSubscription(c.UserContext(), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Created(c, resp)
}

// ListSubscriptions lists subscriptions with filtering and pagination.
func (h *SubscriptionController) ListSubscriptions(c *fiber.Ctx) error {
	var filter dto.SubscriptionFilter
	if err := c.QueryParser(&filter); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid query parameters", nil)
	}

	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Size < 1 || filter.Size > 100 {
		filter.Size = 20
	}

	subs, pageResp, err := h.svc.ListSubscriptions(c.UserContext(), filter)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Paginated(c, subs, filter.Page, filter.Size, pageResp.Total)
}

// GetSubscription retrieves a subscription by ID.
func (h *SubscriptionController) GetSubscription(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid subscription ID", nil)
	}

	resp, err := h.svc.GetSubscription(c.UserContext(), id)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// UpdateSubscription updates a subscription.
func (h *SubscriptionController) UpdateSubscription(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid subscription ID", nil)
	}

	var req dto.SubscriptionRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.UpdateSubscription(c.UserContext(), id, &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// DeleteSubscription deletes a subscription.
func (h *SubscriptionController) DeleteSubscription(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid subscription ID", nil)
	}

	if err := h.svc.DeleteSubscription(c.UserContext(), id); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.NoContent(c)
}
