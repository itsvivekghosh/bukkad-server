package order

import (
	"errors"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"github.com/jackc/pgx/v5"
	"strings"
	"time"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	order_service "github.com/bhukkad/commerce/internal/service/order"
	"github.com/gofiber/fiber/v2"
	"github.com/shopspring/decimal"
)

// ExtendedHandler wires coupon CRUD, cart mutations, invoice, ETA, and order mutations.
type ExtendedHandler struct {
	svc *order_service.Service
}

func NewExtendedHandler(svc *order_service.Service) *ExtendedHandler {
	return &ExtendedHandler{svc: svc}
}

func (h *ExtendedHandler) RegisterRoutes(router fiber.Router) {
	// Coupon CRUD (admin)
	coupons := router.Group("/coupons")
	coupons.Post("", h.CreateCoupon)
	coupons.Get("", h.ListCoupons)
	coupons.Get("/validate", h.ValidateCoupon)
	coupons.Get("/:code", h.GetCoupon)
	coupons.Put("/:id", h.UpdateCoupon)
	coupons.Delete("/:id", h.DeleteCoupon)
	coupons.Post("/apply", h.ApplyCoupon)

	// Cart mutations
	carts := router.Group("/carts")
	carts.Put("/items", h.UpdateCartItem)
	carts.Delete("/items/:itemId", h.RemoveFromCart)
	carts.Delete("", h.ClearCart)

	// Cart aliases (singular /cart with item in path)
	cart := router.Group("/cart")
	cart.Put("/items/:itemId", h.UpdateCartItemByParam)
	cart.Delete("/items/:itemId", h.RemoveFromCart)
	cart.Delete("/restaurant/:restaurantId", h.ClearCart)
	cart.Delete("/clear", h.ClearCart)

	// Order mutations + invoice + ETA
	orders := router.Group("/orders")
	orders.Put("/:id", h.UpdateOrder)
	orders.Post("/:id/cancel", h.CancelOrder)
	orders.Delete("/:id", h.CancelOrder)
	orders.Post("/:id/confirm", h.ConfirmOrder)
	orders.Get("/:id/invoice", h.GetInvoice)
	orders.Post("/:id/invoice", h.GenerateInvoice)
	orders.Get("/:id/eta", h.GetOrderETA)
	orders.Post("/:id/eta/calculate", h.CalculateETA)
}

func (h *ExtendedHandler) CreateCoupon(c *fiber.Ctx) error {
	var cp order_domain.Coupon
	if err := c.BodyParser(&cp); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}
	if cp.Code == "" {
		return c.Status(400).JSON(fiber.Map{"error": "code is required"})
	}
	if cp.DiscountType == "" {
		return c.Status(400).JSON(fiber.Map{"error": "discount_type is required"})
	}
	out, err := h.svc.CreateCoupon(c.Context(), &cp)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.Status(201).JSON(out)
}

func (h *ExtendedHandler) ListCoupons(c *fiber.Ctx) error {
	coupons, err := h.svc.ListCoupons(c.Context(), order_domain.CouponFilter{
		Limit:  c.QueryInt("limit", 20),
		Offset: c.QueryInt("offset", 0),
	})
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"data": coupons})
}

func (h *ExtendedHandler) GetCoupon(c *fiber.Ctx) error {
	cp, err := h.svc.GetCoupon(c.Context(), c.Params("code"))
	if err != nil {
		return pmiddleware.RespondError(c, 404, err)
	}
	return c.JSON(cp)
}

// ValidateCoupon handles GET /coupons/validate?code=X&subtotal=N&restaurantId=N
// and returns the standard success envelope (or 404/400 with an error envelope).
func (h *ExtendedHandler) ValidateCoupon(c *fiber.Ctx) error {
	code := c.Query("code")
	if code == "" {
		return c.Status(400).JSON(fiber.Map{"success": false, "error": "coupon code is required", "timestamp": time.Now().UTC().Format(time.RFC3339)})
	}
	cp, err := h.svc.GetCoupon(c.Context(), code)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"success": false, "error": "coupon not found", "timestamp": time.Now().UTC().Format(time.RFC3339)})
	}
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"coupon": cp}, "timestamp": time.Now().UTC().Format(time.RFC3339)})
}

func (h *ExtendedHandler) UpdateCoupon(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}
	var cp order_domain.Coupon
	if err := c.BodyParser(&cp); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}
	cp.ID = int64(id)
	if err := h.svc.UpdateCoupon(c.Context(), &cp); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(cp)
}

func (h *ExtendedHandler) DeleteCoupon(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}
	if err := h.svc.DeleteCoupon(c.Context(), int64(id)); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"message": "coupon deleted"})
}

func (h *ExtendedHandler) ApplyCoupon(c *fiber.Ctx) error {
	var req struct {
		CustomerID int64  `json:"customer_id" binding:"required"`
		CouponCode string `json:"coupon_code" binding:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}
	if err := h.svc.ApplyCoupon(c.Context(), req.CouponCode, req.CustomerID, nil); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}
	return c.JSON(fiber.Map{"message": "coupon applied"})
}

func (h *ExtendedHandler) UpdateCartItem(c *fiber.Ctx) error {
	var req struct {
		CustomerID int64 `json:"customer_id" binding:"required"`
		ItemID     int64 `json:"item_id" binding:"required"`
		Quantity   int   `json:"quantity" binding:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}
	if err := h.svc.UpdateCartItem(c.Context(), req.CustomerID, req.ItemID, req.Quantity); err != nil {
		if strings.Contains(err.Error(), "item not found") {
			return pmiddleware.RespondError(c, 404, err)
		}
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"message": "cart updated"})
}

// UpdateCartItemByParam handles PUT /cart/items/:itemId (item from path).
func (h *ExtendedHandler) UpdateCartItemByParam(c *fiber.Ctx) error {
	itemID, err := c.ParamsInt("itemId")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid item id"})
	}
	var req struct {
		CustomerID int64 `json:"customer_id"`
		Quantity   int   `json:"quantity" binding:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}
	customerID := req.CustomerID
	if customerID == 0 {
		customerID = int64(c.QueryInt("customer_id"))
	}
	if customerID == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "customer_id required"})
	}
	if err := h.svc.UpdateCartItem(c.Context(), customerID, int64(itemID), req.Quantity); err != nil {
		if strings.Contains(err.Error(), "item not found") {
			return pmiddleware.RespondError(c, 404, err)
		}
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"message": "cart updated"})
}

func (h *ExtendedHandler) RemoveFromCart(c *fiber.Ctx) error {
	customerID := c.QueryInt("customer_id")
	itemID, err := c.ParamsInt("itemId")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid item id"})
	}
	if err := h.svc.RemoveFromCart(c.Context(), int64(customerID), int64(itemID)); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"message": "item removed"})
}

func (h *ExtendedHandler) ClearCart(c *fiber.Ctx) error {
	customerID := c.QueryInt("customer_id")
	if err := h.svc.ClearCart(c.Context(), int64(customerID)); err != nil {
		if errors.Is(err, order_domain.ErrCartNotFound) {
			return c.Status(404).JSON(fiber.Map{"error": "cart not found"})
		}
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"message": "cart cleared"})
}

func (h *ExtendedHandler) UpdateOrder(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}
	var req order_domain.OrderUpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}
	if _, err := h.svc.UpdateOrder(c.Context(), int64(id), &req); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"message": "order updated"})
}

func (h *ExtendedHandler) CancelOrder(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}
	var req struct {
		Reason      string `json:"reason"`
		CancelledBy string `json:"cancelled_by"`
	}
	c.BodyParser(&req)
	if err := h.svc.CancelOrder(c.Context(), int64(id), req.Reason, req.CancelledBy); err != nil {
		if errors.Is(err, order_service.ErrOrderNotFound) {
			return c.Status(404).JSON(fiber.Map{"error": "order not found"})
		}
		if errors.Is(err, order_service.ErrOrderNotCancellable) {
			return pmiddleware.RespondError(c, 409, err)
		}
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"message": "order cancelled"})
}

func (h *ExtendedHandler) ConfirmOrder(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}
	if _, err := h.svc.ConfirmOrder(c.Context(), int64(id)); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"message": "order confirmed"})
}

func (h *ExtendedHandler) GetInvoice(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}
	inv, err := h.svc.GetInvoice(c.Context(), int64(id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || strings.Contains(err.Error(), "no rows") {
			return c.Status(404).JSON(fiber.Map{"error": "invoice not found"})
		}
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(inv)
}

func (h *ExtendedHandler) GenerateInvoice(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}
	inv, err := h.svc.GenerateInvoice(c.Context(), int64(id))
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.Status(201).JSON(inv)
}

func (h *ExtendedHandler) GetOrderETA(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}
	eta, err := h.svc.GetOrderETA(c.Context(), int64(id))
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(eta)
}

func (h *ExtendedHandler) CalculateETA(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid id"})
	}
	eta, err := h.svc.CalculateETA(c.Context(), int64(id))
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(eta)
}

var _ = time.Now
var _ = decimal.Zero
