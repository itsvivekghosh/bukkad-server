package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"github.com/bhukkad/commerce/internal/service"
)

// CouponHandler exposes coupon validation endpoints.
type CouponHandler struct {
	couponService *service.CouponService
}

// NewCouponHandler creates a Coupon handler.
func NewCouponHandler(couponService *service.CouponService) *CouponHandler {
	return &CouponHandler{couponService: couponService}
}

// Validate handles POST /api/v1/coupons/validate.
func (h *CouponHandler) Validate(c *fiber.Ctx) error {
	var req struct {
		Code     string  `json:"code"`
		Subtotal float64 `json:"subtotal"`
	}
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}
	coupon, err := h.couponService.Validate(c.Context(), req.Code, req.Subtotal)
	if err != nil {
		return writeError(c, 400, "INVALID_COUPON", err.Error())
	}
	discount := h.couponService.Discount(coupon, req.Subtotal)
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"code": coupon.Code, "discount": discount}})
}

// CustomerOrderHandler exposes customer order endpoints.
type CustomerOrderHandler struct {
	orderService *service.OrderService
}

// NewCustomerOrderHandler creates a CustomerOrder handler.
func NewCustomerOrderHandler(orderService *service.OrderService) *CustomerOrderHandler {
	return &CustomerOrderHandler{orderService: orderService}
}

// ListByCustomer handles GET /api/v1/orders/customer/:customerID.
func (h *CustomerOrderHandler) ListByCustomer(c *fiber.Ctx) error {
	customerID, _ := strconv.ParseInt(c.Params("customerID"), 10, 64)
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	orders, err := h.orderService.ListOrdersByCustomer(c.Context(), customerID, offset, limit)
	if err != nil {
		return writeError(c, 400, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": orders})
}