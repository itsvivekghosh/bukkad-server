package controller

import (
	"github.com/bhukkad/commerce/internal/modules/order/dto"
	"github.com/bhukkad/commerce/internal/modules/order/service"
	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/bhukkad/commerce/pkg/response"
	"github.com/bhukkad/commerce/pkg/validator"
	"github.com/gofiber/fiber/v2"
)

// SettlementController handles settlement HTTP requests.
type SettlementController struct {
	svc service.SettlementService
}

// NewSettlementController creates a new SettlementController.
func NewSettlementController(svc service.SettlementService) *SettlementController {
	return &SettlementController{svc: svc}
}

// RegisterRoutes registers settlement routes.
func (h *SettlementController) RegisterRoutes(router fiber.Router) {
	settlements := router.Group("/settlements")
	settlements.Post("/", h.CreateSettlement)
	settlements.Get("/", h.ListSettlements)
	settlements.Get("/:id", h.GetSettlement)
	settlements.Patch("/:id", h.UpdateSettlement)
	settlements.Delete("/:id", h.DeleteSettlement)
	settlements.Post("/:id/process", h.ProcessSettlement)
	settlements.Post("/:id/paid", h.MarkSettlementPaid)
}

// toAppException converts an error to *exception.AppException.
func (h *SettlementController) toAppException(err error) *exception.AppException {
	if err == nil {
		return nil
	}
	if appErr, ok := err.(*exception.AppException); ok {
		return appErr
	}
	return exception.NormalizeError(err)
}

// CreateSettlement creates a new settlement.
func (h *SettlementController) CreateSettlement(c *fiber.Ctx) error {
	var req dto.SettlementCreateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.CreateSettlement(c.UserContext(), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Created(c, resp)
}

// ListSettlements lists settlements with filtering and pagination.
func (h *SettlementController) ListSettlements(c *fiber.Ctx) error {
	var filter dto.SettlementFilter
	if err := c.QueryParser(&filter); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid query parameters", nil)
	}

	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Size < 1 || filter.Size > 100 {
		filter.Size = 20
	}

	settlements, pageResp, err := h.svc.ListSettlements(c.UserContext(), filter)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Paginated(c, settlements, filter.Page, filter.Size, pageResp.Total)
}

// GetSettlement retrieves a settlement by ID.
func (h *SettlementController) GetSettlement(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid settlement ID", nil)
	}

	resp, err := h.svc.GetSettlement(c.UserContext(), int64(id))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// UpdateSettlement updates a settlement.
func (h *SettlementController) UpdateSettlement(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid settlement ID", nil)
	}

	var req dto.SettlementUpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.UpdateSettlement(c.UserContext(), int64(id), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// DeleteSettlement deletes a settlement.
func (h *SettlementController) DeleteSettlement(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid settlement ID", nil)
	}

	if err := h.svc.DeleteSettlement(c.UserContext(), int64(id)); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.NoContent(c)
}

// ProcessSettlement processes a settlement.
func (h *SettlementController) ProcessSettlement(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid settlement ID", nil)
	}

	if err := h.svc.ProcessSettlement(c.UserContext(), int64(id)); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, fiber.Map{"message": "settlement processed successfully"})
}

// MarkSettlementPaid marks a settlement as paid.
func (h *SettlementController) MarkSettlementPaid(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid settlement ID", nil)
	}

	if err := h.svc.MarkSettlementPaid(c.UserContext(), int64(id)); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, fiber.Map{"message": "settlement marked as paid"})
}