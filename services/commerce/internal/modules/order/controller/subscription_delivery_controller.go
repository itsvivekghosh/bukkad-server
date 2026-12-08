package controller

import (
	"github.com/bhukkad/commerce/internal/modules/order/dto"
	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/bhukkad/commerce/pkg/response"
	"github.com/bhukkad/commerce/pkg/validator"
	"github.com/gofiber/fiber/v2"
)

// CreateSubscriptionDelivery creates a new subscription delivery.
func (h *SubscriptionController) CreateSubscriptionDelivery(c *fiber.Ctx) error {
	var req dto.SubscriptionDeliveryRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.CreateSubscriptionDelivery(c.UserContext(), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Created(c, resp)
}

// ListSubscriptionDeliveries lists subscription deliveries with filtering and pagination.
func (h *SubscriptionController) ListSubscriptionDeliveries(c *fiber.Ctx) error {
	var filter dto.SubscriptionDeliveryFilter
	if err := c.QueryParser(&filter); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid query parameters", nil)
	}

	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Size < 1 || filter.Size > 100 {
		filter.Size = 20
	}

	// Get all deliveries for the plan and paginate manually
	allDeliveries, err := h.svc.GetSubscriptionDeliveriesByPlanID(c.UserContext(), *filter.SubscriptionPlanID)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	// Apply pagination manually
	page := filter.Page
	if page < 1 {
		page = 1
	}
	size := filter.Size
	if size < 1 || size > 100 {
		size = 20
	}
	offset := (page - 1) * size
	total := int64(len(allDeliveries))

	// Apply pagination
	end := offset + size
	if end > len(allDeliveries) {
		end = len(allDeliveries)
	}
	deliveries := allDeliveries[offset:end]

	return response.Paginated(c, deliveries, page, size, total)
}

// GetSubscriptionDelivery retrieves a subscription delivery by ID.
func (h *SubscriptionController) GetSubscriptionDelivery(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid delivery ID", nil)
	}

	resp, err := h.svc.GetSubscriptionDelivery(c.UserContext(), int64(id))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// UpdateSubscriptionDelivery updates a subscription delivery.
func (h *SubscriptionController) UpdateSubscriptionDelivery(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid delivery ID", nil)
	}

	var req dto.SubscriptionDeliveryRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.UpdateSubscriptionDelivery(c.UserContext(), int64(id), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// DeleteSubscriptionDelivery deletes a subscription delivery.
func (h *SubscriptionController) DeleteSubscriptionDelivery(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid delivery ID", nil)
	}

	if err := h.svc.DeleteSubscriptionDelivery(c.UserContext(), int64(id)); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.NoContent(c)
}

