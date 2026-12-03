package controller

import (
	"github.com/bhukkad/commerce/internal/modules/order/dto"
	"github.com/bhukkad/commerce/internal/modules/order/service"
	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/bhukkad/commerce/pkg/response"
	"github.com/bhukkad/commerce/pkg/validator"
	"github.com/gofiber/fiber/v2"
)

// DisputeController handles dispute HTTP requests.
type DisputeController struct {
	svc service.DisputeService
}

// NewDisputeController creates a new DisputeController.
func NewDisputeController(svc service.DisputeService) *DisputeController {
	return &DisputeController{svc: svc}
}

// RegisterRoutes registers dispute routes.
func (h *DisputeController) RegisterRoutes(router fiber.Router) {
	disputes := router.Group("/disputes")
	disputes.Post("/", h.CreateDispute)
	disputes.Get("/", h.ListDisputes)
	disputes.Get("/:id", h.GetDispute)
	disputes.Get("/payment/:paymentId", h.GetDisputesByPaymentID)
	disputes.Get("/customer/:customerId", h.GetDisputesByCustomerID)
	disputes.Patch("/:id", h.UpdateDispute)
	disputes.Delete("/:id", h.DeleteDispute)
}

// toAppException converts an error to *exception.AppException.
func (h *DisputeController) toAppException(err error) *exception.AppException {
	if err == nil {
		return nil
	}
	if appErr, ok := err.(*exception.AppException); ok {
		return appErr
	}
	return exception.NormalizeError(err)
}

// CreateDispute creates a new dispute.
func (h *DisputeController) CreateDispute(c *fiber.Ctx) error {
	var req dto.DisputeCreateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.CreateDispute(c.UserContext(), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Created(c, resp)
}

// ListDisputes lists disputes with filtering and pagination.
func (h *DisputeController) ListDisputes(c *fiber.Ctx) error {
	var filter dto.DisputeFilter
	if err := c.QueryParser(&filter); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid query parameters", nil)
	}

	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Size < 1 || filter.Size > 100 {
		filter.Size = 20
	}

	disputes, pageResp, err := h.svc.ListDisputes(c.UserContext(), filter)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Paginated(c, disputes, filter.Page, filter.Size, pageResp.Total)
}

// GetDispute retrieves a dispute by ID.
func (h *DisputeController) GetDispute(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid dispute ID", nil)
	}

	resp, err := h.svc.GetDispute(c.UserContext(), int64(id))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// GetDisputesByPaymentID retrieves disputes by payment ID.
func (h *DisputeController) GetDisputesByPaymentID(c *fiber.Ctx) error {
	paymentID, err := ParseUintParam(c, "paymentId")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid payment ID", nil)
	}

	disputes, err := h.svc.GetDisputesByPaymentID(c.UserContext(), int64(paymentID))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, disputes)
}

// GetDisputesByCustomerID retrieves disputes by customer ID.
func (h *DisputeController) GetDisputesByCustomerID(c *fiber.Ctx) error {
	customerID, err := ParseUintParam(c, "customerId")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid customer ID", nil)
	}

	disputes, err := h.svc.GetDisputesByCustomerID(c.UserContext(), int64(customerID))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, disputes)
}

// UpdateDispute updates a dispute.
func (h *DisputeController) UpdateDispute(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid dispute ID", nil)
	}

	var req dto.DisputeUpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.UpdateDispute(c.UserContext(), int64(id), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// DeleteDispute deletes a dispute.
func (h *DisputeController) DeleteDispute(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid dispute ID", nil)
	}

	if err := h.svc.DeleteDispute(c.UserContext(), int64(id)); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.NoContent(c)
}