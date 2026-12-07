package order

import (
	"net/http"
	"time"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	order_service "github.com/bhukkad/commerce/internal/service/order"
	"github.com/gofiber/fiber/v2"
)

type Controller struct {
	svc *order_service.Service
}

func NewController(svc *order_service.Service) *Controller {
	return &Controller{svc: svc}
}

func (h *Controller) RegisterRoutes(router fiber.Router) {
	orders := router.Group("/orders")
	orders.Post("/", h.CreateOrder)
	orders.Get("/", h.ListOrders)
	orders.Get("/:id", h.GetOrder)
	orders.Patch("/:id", h.UpdateOrder)
	orders.Post("/:id/cancel", h.CancelOrder)
	orders.Post("/:id/confirm", h.ConfirmOrder)

	// Cart routes
	carts := router.Group("/carts")
	carts.Post("/", h.CreateCart)
	carts.Get("/", h.GetCart)
	carts.Post("/items", h.AddToCart)
	carts.Patch("/items/:id", h.UpdateCartItem)
	carts.Delete("/items/:id", h.RemoveFromCart)
	carts.Delete("/", h.ClearCart)
	carts.Post("/coupon", h.ApplyCoupon)

	// Coupon routes
	coupons := router.Group("/coupons")
	coupons.Post("/", h.CreateCoupon)
	coupons.Get("/", h.ListCoupons)
	coupons.Get("/:code", h.GetCoupon)
	coupons.Patch("/:id", h.UpdateCoupon)
	coupons.Delete("/:id", h.DeleteCoupon)

	// Gift Card routes
	giftCards := router.Group("/gift-cards")
	giftCards.Post("/", h.CreateGiftCard)
	giftCards.Post("/purchase", h.PurchaseGiftCard)

	// Group Order routes
	groupOrders := router.Group("/group-orders")
	groupOrders.Post("/", h.CreateGroupOrder)
	groupOrders.Get("/:id", h.GetGroupOrder)
	groupOrders.Post("/:id/place", h.PlaceGroupOrder)
}

func (h *Controller) CreateOrder(c *fiber.Ctx) error {
	var req order_domain.OrderCreateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Parse decimal fields (WalletAmountUsed and TipAmount are already float64 in domain)
	walletAmount := req.WalletAmountUsed

	tipAmount := req.TipAmount

	var scheduledAt *time.Time
	if req.ScheduledAt != nil {
		scheduledAt = req.ScheduledAt
	}

	items := make([]order_domain.OrderItemRequest, len(req.Items))
	for i, item := range req.Items {
		items[i] = order_domain.OrderItemRequest{
			MenuItemID:           item.MenuItemID,
			ItemName:             item.ItemName,
			UnitPrice:            item.UnitPrice,
			Quantity:             item.Quantity,
			SpecialInstructions:  item.SpecialInstructions,
		}
	}

	orderReq := &order_domain.OrderCreateRequest{
		CustomerID:        req.CustomerID,
		RestaurantID:      req.RestaurantID,
		Items:             items,
		DeliveryAddressID: req.DeliveryAddressID,
		SpecialInstructions: req.SpecialInstructions,
		ScheduledAt:       scheduledAt,
		FulfillmentType:   order_domain.FulfillmentType(req.FulfillmentType),
		CouponCode:        req.CouponCode,
		WalletAmountUsed:  walletAmount,
		TipAmount:         tipAmount,
		DeviceID:          req.DeviceID,
		GuestPhone:        req.GuestPhone,
		GiftMessage:       req.GiftMessage,
		RecipientName:     req.RecipientName,
		RecipientPhone:    req.RecipientPhone,
		IdempotencyKey:    req.IdempotencyKey,
	}

	resp, err := h.svc.CreateOrder(c.Context(), orderReq)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(resp)
}

func (h *Controller) GetOrder(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid order ID"})
	}

	resp, err := h.svc.GetOrder(c.Context(), int64(id))
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if resp == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Order not found"})
	}

	return c.JSON(resp)
}

func (h *Controller) ListOrders(c *fiber.Ctx) error {
	filter := order_domain.OrderFilter{}
	if customerID := c.QueryInt("customer_id"); customerID > 0 {
		cid := int64(customerID)
		filter.CustomerID = &cid
	}
	if restaurantID := c.QueryInt("restaurant_id"); restaurantID > 0 {
		rid := int64(restaurantID)
		filter.RestaurantID = &rid
	}
	if status := c.Query("status"); status != "" {
		filter.Status = &status
	}
	filter.Limit = c.QueryInt("limit", 20)
	filter.Offset = c.QueryInt("offset", 0)

	orders, err := h.svc.ListOrders(c.Context(), filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(orders)
}

func (h *Controller) UpdateOrder(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid order ID"})
	}

	type StatusRequest struct {
		Status string `json:"status" validate:"required"`
	}
	var req StatusRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	if err := h.svc.UpdateOrderStatus(c.Context(), int64(id), order_domain.OrderStatus(req.Status)); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Status updated"})
}

func (h *Controller) CancelOrder(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid order ID"})
	}

	type CancelRequest struct {
		Reason      string `json:"reason"`
		CancelledBy string `json:"cancelled_by"`
	}
	var req CancelRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	if err := h.svc.CancelOrder(c.Context(), int64(id), req.Reason, req.CancelledBy); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Order cancelled successfully"})
}

func (h *Controller) ConfirmOrder(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid order ID"})
	}

	if _, err := h.svc.ConfirmOrder(c.Context(), int64(id)); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Order confirmed successfully"})
}

// Cart handlers
func (h *Controller) CreateCart(c *fiber.Ctx) error {
	type CartRequest struct {
		CustomerID int64 `json:"customer_id" validate:"required"`
	}
	var req CartRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	cart, err := h.svc.CreateCart(c.Context(), &order_domain.Cart{CustomerID: req.CustomerID, Status: "ACTIVE"})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(cart)
}

func (h *Controller) GetCart(c *fiber.Ctx) error {
	customerID := c.QueryInt("customer_id")
	if customerID == 0 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "customer_id required"})
	}

	cart, err := h.svc.GetCart(c.Context(), int64(customerID))
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(cart)
}

func (h *Controller) AddToCart(c *fiber.Ctx) error {
	type AddToCartRequest struct {
		CustomerID int64 `json:"customer_id" validate:"required"`
		MenuItemID int64  `json:"menu_item_id" validate:"required"`
		Quantity   int   `json:"quantity" validate:"required,min=1"`
	}
	var req AddToCartRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	item := &order_domain.CartItem{
		MenuItemID: req.MenuItemID,
		Quantity:   req.Quantity,
	}

	if _, err := h.svc.AddToCart(c.Context(), req.CustomerID, item); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{"message": "Item added to cart"})
}

func (h *Controller) UpdateCartItem(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid item ID"})
	}

	type UpdateCartItemRequest struct {
		CustomerID int64 `json:"customer_id" validate:"required"`
		Quantity   int   `json:"quantity" validate:"required,min=1"`
	}
	var req UpdateCartItemRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	if err := h.svc.UpdateCartItem(c.Context(), req.CustomerID, int64(id), req.Quantity); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Cart item updated"})
}

func (h *Controller) RemoveFromCart(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid item ID"})
	}

	type RemoveFromCartRequest struct {
		CustomerID int64 `json:"customer_id" validate:"required"`
	}
	var req RemoveFromCartRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	if err := h.svc.RemoveFromCart(c.Context(), req.CustomerID, int64(id)); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Item removed from cart"})
}

func (h *Controller) ClearCart(c *fiber.Ctx) error {
	customerID := c.QueryInt("customer_id")
	if customerID == 0 {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "customer_id required"})
	}

	if err := h.svc.ClearCart(c.Context(), int64(customerID)); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Cart cleared"})
}

func (h *Controller) ApplyCoupon(c *fiber.Ctx) error {
	type ApplyCouponRequest struct {
		CustomerID int64  `json:"customer_id" validate:"required"`
		CouponCode string `json:"coupon_code" validate:"required"`
	}
	var req ApplyCouponRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	if err := h.svc.ApplyCoupon(c.Context(), req.CouponCode, req.CustomerID, nil); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Coupon applied successfully"})
}

func (h *Controller) CreateCoupon(c *fiber.Ctx) error {
	var req struct {
		Code                  string          `json:"code" validate:"required"`
		Description           string          `json:"description"`
		DiscountType          string          `json:"discount_type" validate:"required,oneof=PERCENTAGE FLAT"`
		DiscountValue         float64          `json:"discount_value" validate:"required"`
		MinimumOrderAmount    *float64         `json:"minimum_order_amount"`
		MaximumDiscountAmount *float64         `json:"maximum_discount_amount"`
		ValidFrom             string          `json:"valid_from" validate:"required"`
		ValidUntil            string          `json:"valid_until" validate:"required"`
		UsageLimit            *int            `json:"usage_limit"`
		PerUserLimit          *int            `json:"per_user_limit"`
		Active                bool            `json:"active"`
		RestaurantID          *int64          `json:"restaurant_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	validFrom, _ := time.Parse(time.RFC3339, req.ValidFrom)
	validUntil, _ := time.Parse(time.RFC3339, req.ValidUntil)

	coupon := &order_domain.Coupon{
		Code:                  req.Code,
		Description:           req.Description,
		DiscountType:          req.DiscountType,
		DiscountValue:         req.DiscountValue,
		MinimumOrderAmount:    req.MinimumOrderAmount,
		MaximumDiscountAmount: req.MaximumDiscountAmount,
		ValidFrom:             validFrom,
		ValidUntil:            validUntil,
		UsageLimit:            req.UsageLimit,
		UsedCount:             0,
		PerUserLimit:          req.PerUserLimit,
		Active:                req.Active,
		RestaurantID:          req.RestaurantID,
	}

	coupon, err := h.svc.CreateCoupon(c.Context(), coupon)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(coupon)
}

func (h *Controller) ListCoupons(c *fiber.Ctx) error {
	filter := order_domain.CouponFilter{}
	if restaurantID := c.QueryInt("restaurant_id"); restaurantID > 0 {
		rid := int64(restaurantID)
		filter.RestaurantID = &rid
	}
	if active := c.QueryBool("active", true); active {
		activeTrue := true
		filter.Active = &activeTrue
	} else {
		activeFalse := false
		filter.Active = &activeFalse
	}
	if code := c.Query("code"); code != "" {
		filter.Code = &code
	}
	filter.Limit = c.QueryInt("limit", 20)
	filter.Offset = c.QueryInt("offset", 0)

	coupons, err := h.svc.ListCoupons(c.Context(), filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"coupons": coupons,
	})
}

func (h *Controller) GetCoupon(c *fiber.Ctx) error {
	code := c.Params("code")
	coupon, err := h.svc.GetCoupon(c.Context(), code)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if coupon == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Coupon not found"})
	}

	return c.JSON(coupon)
}

func (h *Controller) UpdateCoupon(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid coupon ID"})
	}

	var req struct {
		Description           *string          `json:"description"`
		DiscountType          *string          `json:"discount_type"`
		DiscountValue         *float64         `json:"discount_value"`
		MinimumOrderAmount    *float64         `json:"minimum_order_amount"`
		MaximumDiscountAmount *float64         `json:"maximum_discount_amount"`
		ValidFrom             *string          `json:"valid_from"`
		ValidUntil            *string          `json:"valid_until"`
		UsageLimit            *int             `json:"usage_limit"`
		PerUserLimit          *int             `json:"per_user_limit"`
		Active                *bool            `json:"active"`
		RestaurantID          *int64           `json:"restaurant_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	coupon := &order_domain.Coupon{ID: int64(id)}
	if req.Description != nil {
		coupon.Description = *req.Description
	}
	if req.DiscountType != nil {
		coupon.DiscountType = *req.DiscountType
	}
	if req.DiscountValue != nil {
		coupon.DiscountValue = *req.DiscountValue
	}
	if req.MinimumOrderAmount != nil {
		coupon.MinimumOrderAmount = req.MinimumOrderAmount
	}
	if req.MaximumDiscountAmount != nil {
		coupon.MaximumDiscountAmount = req.MaximumDiscountAmount
	}
	if req.ValidFrom != nil {
		t, _ := time.Parse(time.RFC3339, *req.ValidFrom)
		coupon.ValidFrom = t
	}
	if req.ValidUntil != nil {
		t, _ := time.Parse(time.RFC3339, *req.ValidUntil)
		coupon.ValidUntil = t
	}
	if req.UsageLimit != nil {
		coupon.UsageLimit = req.UsageLimit
	}
	if req.PerUserLimit != nil {
		coupon.PerUserLimit = req.PerUserLimit
	}
	if req.Active != nil {
		coupon.Active = *req.Active
	}
	if req.RestaurantID != nil {
		coupon.RestaurantID = req.RestaurantID
	}

	if err := h.svc.UpdateCoupon(c.Context(), coupon); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Coupon updated successfully"})
}

func (h *Controller) DeleteCoupon(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid coupon ID"})
	}

	if err := h.svc.DeleteCoupon(c.Context(), int64(id)); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Coupon deleted successfully"})
}

// Gift Card handlers
func (h *Controller) CreateGiftCard(c *fiber.Ctx) error {
	var req struct {
		Amount         float64   `json:"amount" validate:"required,gt=0"`
		RecipientEmail string    `json:"recipient_email" validate:"required,email"`
		RecipientName  string    `json:"recipient_name" validate:"required"`
		Message        string    `json:"message"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	giftCard := &order_domain.GiftCard{
		Amount:         req.Amount,
		Balance:        req.Amount,
		Status:         "ACTIVE",
		RecipientEmail: req.RecipientEmail,
		RecipientName:  req.RecipientName,
		Message:        req.Message,
	}

	giftCard, err := h.svc.CreateGiftCard(c.Context(), giftCard)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(giftCard)
}

func (h *Controller) PurchaseGiftCard(c *fiber.Ctx) error {
	var req struct {
		Amount         float64   `json:"amount" validate:"required,gt=0"`
		RecipientEmail string    `json:"recipient_email" validate:"required,email"`
		RecipientName  string    `json:"recipient_name" validate:"required"`
		Message        string    `json:"message"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	giftCard := &order_domain.GiftCard{
		Amount:         req.Amount,
		Balance:        req.Amount,
		Status:         "ACTIVE",
		RecipientEmail: req.RecipientEmail,
		RecipientName:  req.RecipientName,
		Message:        req.Message,
	}

	giftCard, err := h.svc.CreateGiftCard(c.Context(), giftCard)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(giftCard)
}

// Group Order handlers
func (h *Controller) CreateGroupOrder(c *fiber.Ctx) error {
	var req struct {
		HostUserId   int64  `json:"host_user_id" validate:"required"`
		RestaurantId int64  `json:"restaurant_id" validate:"required"`
		Title        string `json:"title" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	groupOrder := &order_domain.GroupOrder{
		HostUserID:   req.HostUserId,
		RestaurantID: req.RestaurantId,
		Status:       "OPEN",
		Title:        req.Title,
	}

	groupOrder, err := h.svc.CreateGroupOrder(c.Context(), groupOrder)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(groupOrder)
}

func (h *Controller) GetGroupOrder(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid group order ID"})
	}

	groupOrder, err := h.svc.GetGroupOrder(c.Context(), int64(id))
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if groupOrder == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Group order not found"})
	}

	return c.JSON(groupOrder)
}

func (h *Controller) PlaceGroupOrder(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid group order ID"})
	}

	if err := h.svc.PlaceGroupOrder(c.Context(), int64(id)); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Group order placed successfully"})
}
