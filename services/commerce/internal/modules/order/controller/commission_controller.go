package controller

import (
	"github.com/bhukkad/commerce/internal/modules/order/dto"
	"github.com/bhukkad/commerce/internal/modules/order/service"
	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/bhukkad/commerce/pkg/response"
	"github.com/bhukkad/commerce/pkg/validator"
	"github.com/gofiber/fiber/v2"
)

// CommissionController handles commission HTTP requests.
type CommissionController struct {
	svc service.CommissionService
}

// NewCommissionController creates a new CommissionController.
func NewCommissionController(svc service.CommissionService) *CommissionController {
	return &CommissionController{svc: svc}
}

// RegisterRoutes registers commission routes.
func (h *CommissionController) RegisterRoutes(router fiber.Router) {
	commissions := router.Group("/commissions")
	commissions.Post("/", h.CreateCommission)
	commissions.Get("/", h.ListCommissions)
	commissions.Get("/:id", h.GetCommission)
	commissions.Get("/restaurant/:restaurantId", h.GetCommissionsByRestaurantID)
	commissions.Get("/order/:orderId", h.GetCommissionsByOrderID)
	commissions.Patch("/:id", h.UpdateCommission)
	commissions.Delete("/:id", h.DeleteCommission)
}

// toAppException converts an error to *exception.AppException.
func (h *CommissionController) toAppException(err error) *exception.AppException {
	if err == nil {
		return nil
	}
	if appErr, ok := err.(*exception.AppException); ok {
		return appErr
	}
	return exception.NormalizeError(err)
}

// CreateCommission creates a new commission.
func (h *CommissionController) CreateCommission(c *fiber.Ctx) error {
	var req dto.CommissionCreateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.CreateCommission(c.UserContext(), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Created(c, resp)
}

// ListCommissions lists commissions with filtering and pagination.
func (h *CommissionController) ListCommissions(c *fiber.Ctx) error {
	var filter dto.CommissionFilter
	if err := c.QueryParser(&filter); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid query parameters", nil)
	}

	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Size < 1 || filter.Size > 100 {
		filter.Size = 20
	}

	commissions, pageResp, err := h.svc.ListCommissions(c.UserContext(), filter)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Paginated(c, commissions, filter.Page, filter.Size, pageResp.Total)
}

// GetCommission retrieves a commission by ID.
func (h *CommissionController) GetCommission(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid commission ID", nil)
	}

	resp, err := h.svc.GetCommission(c.UserContext(), int64(id))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// GetCommissionsByRestaurantID retrieves commissions by restaurant ID.
func (h *CommissionController) GetCommissionsByRestaurantID(c *fiber.Ctx) error {
	restaurantID, err := ParseUintParam(c, "restaurantId")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid restaurant ID", nil)
	}

	commissions, err := h.svc.GetCommissionsByRestaurantID(c.UserContext(), int64(restaurantID))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, commissions)
}

// GetCommissionsByOrderID retrieves commissions by order ID.
func (h *CommissionController) GetCommissionsByOrderID(c *fiber.Ctx) error {
	orderID, err := ParseUintParam(c, "orderId")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid order ID", nil)
	}

	commissions, err := h.svc.GetCommissionsByOrderID(c.UserContext(), int64(orderID))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, commissions)
}

// UpdateCommission updates a commission.
func (h *CommissionController) UpdateCommission(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid commission ID", nil)
	}

	var req dto.CommissionUpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.UpdateCommission(c.UserContext(), int64(id), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// DeleteCommission deletes a commission.
func (h *CommissionController) DeleteCommission(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid commission ID", nil)
	}

	if err := h.svc.DeleteCommission(c.UserContext(), int64(id)); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.NoContent(c)
}