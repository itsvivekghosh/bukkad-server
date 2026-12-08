package controller

import (

	"github.com/bhukkad/commerce/internal/modules/order/dto"
	"github.com/bhukkad/commerce/internal/modules/order/service"
	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/bhukkad/commerce/pkg/response"
	"github.com/bhukkad/commerce/pkg/validator"
	"github.com/gofiber/fiber/v2"
)

// GiftController handles gift card and gift order HTTP requests.
type GiftController struct {
	svc service.GiftService
}

// NewGiftController creates a new GiftController.
func NewGiftController(svc service.GiftService) *GiftController {
	return &GiftController{svc: svc}
}

// RegisterRoutes registers gift routes.
func (h *GiftController) RegisterRoutes(router fiber.Router) {
	cards := router.Group("/gift-cards")
	cards.Post("/", h.CreateGiftCard)
	cards.Get("/", h.ListGiftCards)
	cards.Get("/:id", h.GetGiftCard)
	cards.Get("/code/:code", h.GetGiftCardByCode)
	cards.Patch("/:id", h.UpdateGiftCard)
	cards.Delete("/:id", h.DeleteGiftCard)
}

// toAppException converts an error to *exception.AppException.
func (h *GiftController) toAppException(err error) *exception.AppException {
	if err == nil {
		return nil
	}
	if appErr, ok := err.(*exception.AppException); ok {
		return appErr
	}
	return exception.NormalizeError(err)
}

// CreateGiftCard creates a new gift card.
func (h *GiftController) CreateGiftCard(c *fiber.Ctx) error {
	var req dto.GiftCardCreateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.CreateGiftCard(c.UserContext(), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Created(c, resp)
}

// ListGiftCards lists gift cards with filtering and pagination.
func (h *GiftController) ListGiftCards(c *fiber.Ctx) error {
	var filter dto.GiftCardFilter
	if err := c.QueryParser(&filter); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid query parameters", nil)
	}

	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Size < 1 || filter.Size > 100 {
		filter.Size = 20
	}

	cards, pageResp, err := h.svc.ListGiftCards(c.UserContext(), filter)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Paginated(c, cards, filter.Page, filter.Size, pageResp.Total)
}

// GetGiftCard retrieves a gift card by ID.
func (h *GiftController) GetGiftCard(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid gift card ID", nil)
	}

	resp, err := h.svc.GetGiftCard(c.UserContext(), int64(id))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// GetGiftCardByCode retrieves a gift card by code.
func (h *GiftController) GetGiftCardByCode(c *fiber.Ctx) error {
	code := c.Params("code")
	if code == "" {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid gift card code", nil)
	}

	resp, err := h.svc.GetGiftCardByCode(c.UserContext(), code)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// UpdateGiftCard updates a gift card.
func (h *GiftController) UpdateGiftCard(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid gift card ID", nil)
	}

	var req dto.GiftCardUpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.UpdateGiftCard(c.UserContext(), int64(id), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// DeleteGiftCard deletes a gift card.
func (h *GiftController) DeleteGiftCard(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid gift card ID", nil)
	}

	if err := h.svc.DeleteGiftCard(c.UserContext(), int64(id)); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.NoContent(c)
}
