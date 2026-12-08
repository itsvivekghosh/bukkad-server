package controller

import (
	"github.com/bhukkad/commerce/internal/modules/order/dto"
	"github.com/bhukkad/commerce/internal/modules/order/service"
	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/bhukkad/commerce/pkg/response"
	"github.com/bhukkad/commerce/pkg/validator"
	"github.com/gofiber/fiber/v2"
)

// SubscriptionController handles subscription HTTP requests.
type SubscriptionController struct {
	svc service.SubscriptionService
}

// NewSubscriptionController creates a new SubscriptionController.
func NewSubscriptionController(svc service.SubscriptionService) *SubscriptionController {
	return &SubscriptionController{svc: svc}
}

// RegisterRoutes registers subscription routes.
func (h *SubscriptionController) RegisterRoutes(router fiber.Router) {
	plans := router.Group("/subscription-plans")
	plans.Post("/", h.CreateSubscriptionPlan)
	plans.Get("/", h.ListSubscriptionPlans)
	plans.Get("/:id", h.GetSubscriptionPlan)
	plans.Patch("/:id", h.UpdateSubscriptionPlan)
	plans.Delete("/:id", h.DeleteSubscriptionPlan)

	deliveries := router.Group("/subscription-deliveries")
	deliveries.Post("/", h.CreateSubscriptionDelivery)
	deliveries.Get("/", h.ListSubscriptionDeliveries)
	deliveries.Get("/:id", h.GetSubscriptionDelivery)
	deliveries.Patch("/:id", h.UpdateSubscriptionDelivery)
	deliveries.Delete("/:id", h.DeleteSubscriptionDelivery)

	subs := router.Group("/subscriptions")
	subs.Post("/", h.CreateSubscription)
	subs.Get("/", h.ListSubscriptions)
	subs.Get("/:id", h.GetSubscription)
	subs.Patch("/:id", h.UpdateSubscription)
	subs.Delete("/:id", h.DeleteSubscription)
}

// toAppException converts an error to *exception.AppException.
func (h *SubscriptionController) toAppException(err error) *exception.AppException {
	if err == nil {
		return nil
	}
	if appErr, ok := err.(*exception.AppException); ok {
		return appErr
	}
	return exception.NormalizeError(err)
}

// CreateSubscriptionPlan creates a new subscription plan.
func (h *SubscriptionController) CreateSubscriptionPlan(c *fiber.Ctx) error {
	var req dto.SubscriptionPlanRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.CreateSubscriptionPlan(c.UserContext(), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Created(c, resp)
}

// ListSubscriptionPlans lists subscription plans with filtering and pagination.
func (h *SubscriptionController) ListSubscriptionPlans(c *fiber.Ctx) error {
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

	plans, pageResp, err := h.svc.ListSubscriptionPlans(c.UserContext(), filter)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Paginated(c, plans, filter.Page, filter.Size, pageResp.Total)
}

// GetSubscriptionPlan retrieves a subscription plan by ID.
func (h *SubscriptionController) GetSubscriptionPlan(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid plan ID", nil)
	}

	resp, err := h.svc.GetSubscriptionPlan(c.UserContext(), int64(id))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// UpdateSubscriptionPlan updates a subscription plan.
func (h *SubscriptionController) UpdateSubscriptionPlan(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid plan ID", nil)
	}

	var req dto.SubscriptionPlanRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.UpdateSubscriptionPlan(c.UserContext(), int64(id), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// DeleteSubscriptionPlan deletes a subscription plan.
func (h *SubscriptionController) DeleteSubscriptionPlan(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid plan ID", nil)
	}

	if err := h.svc.DeleteSubscriptionPlan(c.UserContext(), int64(id)); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.NoContent(c)
}

