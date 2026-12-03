package controller

import (
	"strconv"

	"github.com/bhukkad/commerce/internal/modules/order/dto"
	"github.com/bhukkad/commerce/internal/modules/order/service"
	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/bhukkad/commerce/pkg/response"
	"github.com/bhukkad/commerce/pkg/validator"
	"github.com/gofiber/fiber/v2"
	"github.com/shopspring/decimal"
)

// CouponController handles coupon HTTP requests.
type CouponController struct {
	svc service.OrderService
}

// NewCouponController creates a new CouponController.
func NewCouponController(svc service.OrderService) *CouponController {
	return &CouponController{svc: svc}
}

// RegisterRoutes registers coupon routes.
func (h *CouponController) RegisterRoutes(router fiber.Router) {
	coupons := router.Group("/coupons")
	coupons.Post("/", h.CreateCoupon)
	coupons.Get("/", h.ListCoupons)
	coupons.Get("/:id", h.GetCoupon)
	coupons.Patch("/:id", h.UpdateCoupon)
	coupons.Delete("/:id", h.DeleteCoupon)
	coupons.Post("/validate", h.ValidateCoupon)
}

// toAppException converts an error to *exception.AppException.
func (h *CouponController) toAppException(err error) *exception.AppException {
	if err == nil {
		return nil
	}
	if appErr, ok := err.(*exception.AppException); ok {
		return appErr
	}
	return exception.NormalizeError(err)
}

// CreateCoupon creates a new coupon.
func (h *CouponController) CreateCoupon(c *fiber.Ctx) error {
	var req dto.CouponCreateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.CreateCoupon(c.UserContext(), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Created(c, resp)
}

// ListCoupons lists coupons with filtering and pagination.
func (h *CouponController) ListCoupons(c *fiber.Ctx) error {
	var filter dto.CouponFilter
	if err := c.QueryParser(&filter); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid query parameters", nil)
	}

	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Size < 1 || filter.Size > 100 {
		filter.Size = 20
	}

	coupons, pageResp, err := h.svc.ListCoupons(c.UserContext(), filter)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Paginated(c, coupons, filter.Page, filter.Size, pageResp.Total)
}

// GetCoupon retrieves a coupon by ID.
func (h *CouponController) GetCoupon(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid coupon ID", nil)
	}

	resp, err := h.svc.GetCoupon(c.UserContext(), int64(id))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// UpdateCoupon updates a coupon.
func (h *CouponController) UpdateCoupon(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid coupon ID", nil)
	}

	var req dto.CouponUpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.UpdateCoupon(c.UserContext(), int64(id), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// DeleteCoupon deletes a coupon.
func (h *CouponController) DeleteCoupon(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid coupon ID", nil)
	}

	if err := h.svc.DeleteCoupon(c.UserContext(), int64(id)); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.NoContent(c)
}

// ValidateCoupon validates a coupon code.
func (h *CouponController) ValidateCoupon(c *fiber.Ctx) error {
	var req struct {
		Code     string          `json:"code" validate:"required"`
		Subtotal decimal.Decimal `json:"subtotal" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.ValidateCoupon(c.UserContext(), req.Code, req.Subtotal)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// parseUintParam parses a uint64 parameter from the URL.
func parseUintParam(c *fiber.Ctx, param string) (uint64, error) {
	idStr := c.Params(param)
	if idStr == "" {
		return 0, fiber.ErrBadRequest
	}
	return strconv.ParseUint(idStr, 10, 64)
}