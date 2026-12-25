package order

import (
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	// pgconn for unique-violation (23505) detection on idempotency races.
	json "github.com/goccy/go-json"
	"github.com/jackc/pgx/v5"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	order_service "github.com/bhukkad/commerce/internal/service/order"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	svc *order_service.Service
}

func New(svc *order_service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(router fiber.Router) {
	orders := router.Group("/orders")
	orders.Post("/", h.CreateOrder)
	orders.Get("/", h.ListOrders)
	orders.Get("/:id", h.GetOrder)
	orders.Get("/:id/details", h.GetOrder)
	orders.Get("/customer/create/jobs/:id", h.GetCreateJob)
	orders.Get("/status/poll", h.PollOrderStatus)
	orders.Patch("/:id/status", h.UpdateOrderStatus)

	// Order timeline routes
	orders.Get("/:id/timeline", h.GetOrderTimeline)
	orders.Post("/:id/timeline", h.AddOrderTimelineEvent)

	// Cart routes
	carts := router.Group("/carts")
	carts.Post("/", h.CreateCart)
	carts.Get("/", h.GetCart)
	carts.Post("/items", h.AddToCart)
	carts.Get("/items", h.GetCartItems)

	// Coupon routes
	coupons := router.Group("/coupons")
	coupons.Post("/", h.CreateCoupon)
	coupons.Get("/active", h.GetActiveCoupons)
	coupons.Get("/validate", h.ValidateCoupon)
	coupons.Get("/:code", h.GetCoupon)
}

type CreateOrderRequest struct {
	CustomerID          int64              `json:"customerId" validate:"required"`
	RestaurantID        int64              `json:"restaurantId"`
	RestaurantUUID      string             `json:"restaurantUuid" validate:"max=36"`
	Items               []OrderItemRequest `json:"items" validate:"required,min=1"`
	DeliveryAddressID   *int64             `json:"deliveryAddressId"`
	SpecialInstructions string             `json:"specialInstructions" validate:"max=1000"`
	ScheduledAt         *string            `json:"scheduledAt"`
	FulfillmentType     string             `json:"fulfillmentType" validate:"max=20"`
	CouponCode          string             `json:"couponCode" validate:"max=50"`
	WalletAmountUsed    float64            `json:"walletAmountUsed"`
	TipAmount           float64            `json:"tipAmount"`
	DeviceID            string             `json:"deviceId" validate:"max=100"`
	GuestPhone          string             `json:"guestPhone" validate:"max=20"`
	GiftMessage         string             `json:"giftMessage" validate:"max=500"`
	RecipientName       string             `json:"recipientName" validate:"max=100"`
	RecipientPhone      string             `json:"recipientPhone" validate:"max=20"`
	IdempotencyKey      string             `json:"idempotencyKey" validate:"max=100"`
}

type OrderItemRequest struct {
	MenuItemID          int64                  `json:"menuItemId"`
	MenuItemUUID        string                 `json:"menuItemUuid" validate:"max=36"`
	ItemName            string                 `json:"name" validate:"required,max=255"`
	UnitPrice           float64                `json:"unitPrice" validate:"required"`
	Quantity            int                    `json:"quantity" validate:"required,min=1"`
	SpecialInstructions string                 `json:"specialInstructions" validate:"max=1000"`
	Customizations      []CustomizationRequest `json:"customizations"`
}

// UnmarshalJSON accepts menuItemId as either a JSON number or a string
// (numeric id or UUID), and the item name under "name" or "item_name".
func (r *OrderItemRequest) UnmarshalJSON(b []byte) error {
	var aux struct {
		MenuItemId            json.RawMessage         `json:"menuItemId"`
		MenuItemUUID          string                 `json:"menuItemUuid"`
		Name                  string                 `json:"name"`
		ItemName              string                 `json:"item_name"`
		UnitPrice             float64                `json:"unitPrice"`
		Quantity              int                    `json:"quantity"`
		SpecialInstructions   string                 `json:"specialInstructions"`
		Customizations        []CustomizationRequest `json:"customizations"`
	}
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}
	if aux.MenuItemUUID != "" {
		r.MenuItemUUID = aux.MenuItemUUID
	}
	if aux.MenuItemId != nil {
		var n json.Number
		if err := json.Unmarshal(aux.MenuItemId, &n); err == nil {
			if i, e := n.Int64(); e == nil {
				r.MenuItemID = i
			}
		} else {
			var s string
			if json.Unmarshal(aux.MenuItemId, &s) == nil {
				if i, e := strconv.ParseInt(s, 10, 64); e == nil {
					r.MenuItemID = i
				} else if r.MenuItemUUID == "" {
					r.MenuItemUUID = s
				}
			}
		}
	}
	if aux.Name != "" {
		r.ItemName = aux.Name
	} else {
		r.ItemName = aux.ItemName
	}
	r.UnitPrice = aux.UnitPrice
	r.Quantity = aux.Quantity
	r.SpecialInstructions = aux.SpecialInstructions
	r.Customizations = aux.Customizations
	return nil
}

type CustomizationRequest struct {
	CustomizationChoiceID int64   `json:"customizationChoiceId" validate:"required"`
	AdditionalPrice       float64 `json:"additionalPrice"`
}

// resolveCustomerID returns current when > 0, otherwise derives the legacy
// numeric customer id from the authenticated JWT subject (UUID or numeric)
// via the identity mapping. Returns 0 when no identity is available.
func resolveCustomerID(c *fiber.Ctx, svc *order_service.Service, current int64) int64 {
	if current > 0 {
		return current
	}
	sub := ""
	if v := c.Locals("user_id"); v != nil {
		sub = fmt.Sprint(v)
	}
	if sub == "" {
		sub = extractUserIDFromBearer(c)
	}
	if sub == "" {
		return 0
	}
	id, err := svc.ResolveCustomerID(c.Context(), sub)
	if err != nil {
		return 0
	}
	return id
}

// extractUserIDFromBearer parses the "Authorization: Bearer <jwt>" header and
// returns the user id claim without re-verifying the signature (the gateway
// is the trust boundary and already validated the token). It prefers the
// "user_id" claim and falls back to the JWT "sub" subject.
func extractUserIDFromBearer(c *fiber.Ctx) string {
	auth := c.Get("Authorization")
	if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
		return ""
	}
	parts := strings.SplitN(strings.TrimPrefix(auth, "Bearer "), ".", 3)
	if len(parts) < 2 {
		return ""
	}
	// JWT payload is the second segment, base64url-encoded JSON.
	payload := parts[1]
	if decoded, err := base64.RawURLEncoding.DecodeString(payload); err == nil {
		var claims map[string]interface{}
		if err := json.Unmarshal(decoded, &claims); err == nil {
			if uid, ok := claims["user_id"]; ok {
				if s, ok := uid.(string); ok && s != "" {
					return s
				}
			}
			if sub, ok := claims["sub"]; ok {
				if s, ok := sub.(string); ok && s != "" {
					return s
				}
			}
		}
	}
	return ""
}

func (h *Handler) CreateOrder(c *fiber.Ctx) error {
	var req CreateOrderRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Parse decimal fields
	walletAmount := req.WalletAmountUsed

	tipAmount := req.TipAmount

	var scheduledAt *time.Time
	if req.ScheduledAt != nil {
		t, err := time.Parse(time.RFC3339, *req.ScheduledAt)
		if err == nil {
			scheduledAt = &t
		}
	}

	items := make([]order_domain.OrderItemRequest, len(req.Items))
	for i, item := range req.Items {
		items[i] = order_domain.OrderItemRequest{
			MenuItemID:          item.MenuItemID,
			MenuItemUUID:        item.MenuItemUUID,
			ItemName:            item.ItemName,
			UnitPrice:           decimal.NewFromFloat(item.UnitPrice),
			Quantity:            item.Quantity,
			SpecialInstructions: item.SpecialInstructions,
		}
	}

	orderReq := &order_domain.OrderCreateRequest{
		CustomerID:          resolveCustomerID(c, h.svc, req.CustomerID),
		RestaurantID:        req.RestaurantID,
		RestaurantUUID:      req.RestaurantUUID,
		Items:               items,
		DeliveryAddressID:   req.DeliveryAddressID,
		SpecialInstructions: req.SpecialInstructions,
		ScheduledAt:         scheduledAt,
		FulfillmentType:     order_domain.FulfillmentType(req.FulfillmentType),
		CouponCode:          req.CouponCode,
		WalletAmountUsed:    decimal.NewFromFloat(walletAmount),
		TipAmount:           decimal.NewFromFloat(tipAmount),
		DeviceID:            req.DeviceID,
		GuestPhone:          req.GuestPhone,
		GiftMessage:         req.GiftMessage,
		RecipientName:       req.RecipientName,
		RecipientPhone:      req.RecipientPhone,
		IdempotencyKey:      req.IdempotencyKey,
	}

	resp, err := h.svc.CreateOrder(c.Context(), orderReq)
	if err != nil {
		if errors.Is(err, order_service.ErrInvalidOrderRequest) {
			return pmiddleware.RespondError(c, 400, err)
		}
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.Status(201).JSON(resp)
}

func (h *Handler) PollOrderStatus(c *fiber.Ctx) error {
	key := c.Query("key")
	if key == "" {
		return c.Status(400).JSON(fiber.Map{"error": "key query parameter is required"})
	}

	resp, err := h.svc.PollOrderStatus(c.Context(), key)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if resp == nil {
		return c.Status(202).JSON(fiber.Map{
			"status":   "processing",
			"message":  "order is still being created",
			"idempotency_key": key,
		})
	}

	return c.JSON(fiber.Map{
		"status":   resp.Status,
		"order_id": resp.ID,
		"order_number": resp.OrderNumber,
		"order":    resp,
	})
}

func (h *Handler) GetOrder(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid order ID"})
	}

	resp, err := h.svc.GetOrder(c.Context(), int64(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Order not found"})
	}

	// Field selection: ?fields=id,status,total_amount,customer_id
	if fields := c.Query("fields"); fields != "" {
		data, err := marshalOrderFields(resp, fields)
		if err != nil {
			return pmiddleware.RespondError(c, 500, err)
		}
		c.Set("Content-Type", "application/json")
		return c.Status(200).Send(data)
	}

	return c.JSON(resp)
}

// marshalOrderFields serializes only the requested fields of an order response to
// reduce payload size for large responses.
func marshalOrderFields(resp *order_domain.OrderResponse, fieldsParam string) ([]byte, error) {
	requested := make(map[string]bool, 8)
	for _, f := range strings.Split(fieldsParam, ",") {
		f = strings.TrimSpace(f)
		if f != "" {
			requested[f] = true
		}
	}

	out := fiber.Map{}
	if len(requested) == 0 {
		return json.Marshal(out)
	}

	o := resp.Order

	get := func(name string, v interface{}) {
		if requested[name] {
			out[name] = v
		}
	}

	get("id", o.ID)
	get("customer_id", o.CustomerID)
	get("restaurant_id", o.RestaurantID)
	get("status", o.Status)
	get("total_amount", o.TotalAmount)
	get("currency", o.Currency)
	get("order_number", o.OrderNumber)
	get("subtotal", o.Subtotal)
	get("delivery_fee", o.DeliveryFee)
	get("tax_amount", o.TaxAmount)
	get("discount_amount", o.DiscountAmount)
	get("wallet_amount_used", o.WalletAmountUsed)
	get("tip_amount", o.TipAmount)
	get("created_at", o.CreatedAt)
	get("updated_at", o.UpdatedAt)
	get("version", o.Version)

	if requested["items"] {
		out["items"] = resp.Items
	}
	if requested["timeline"] {
		out["timeline"] = resp.Timeline
	}

	return json.Marshal(out)
}

func (h *Handler) ListOrders(c *fiber.Ctx) error {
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
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(orders)
}

func (h *Handler) UpdateOrderStatus(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid order ID"})
	}

	type StatusRequest struct {
		Status string `json:"status" validate:"required"`
	}
	var req StatusRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	if err := h.svc.UpdateOrderStatus(c.Context(), int64(id), order_domain.OrderStatus(req.Status)); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(fiber.Map{"message": "Status updated"})
}

func (h *Handler) CreateCart(c *fiber.Ctx) error {
	type CartRequest struct {
		CustomerID   string `json:"customer_id" validate:"required"`
		RestaurantID int64  `json:"restaurant_id"`
	}
	var req CartRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	var customerID int64
	if req.CustomerID != "" {
		if parsed, err := uuid.Parse(req.CustomerID); err == nil {
			// Convert UUID to int64 for backward compatibility with cart service
			customerID = int64(binary.BigEndian.Uint64(parsed[:8]))
		} else if parsed, err := strconv.ParseInt(req.CustomerID, 10, 64); err == nil {
			customerID = parsed
		}
	}

	if customerID == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "customer_id is required and must be a valid UUID or numeric ID"})
	}

	cart, err := h.svc.CreateCart(c.Context(), &order_domain.Cart{CustomerID: customerID, Status: "ACTIVE"})
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.Status(201).JSON(cart)
}

func (h *Handler) GetCart(c *fiber.Ctx) error {
	customerIDStr := c.Query("customer_id")
	var customerID int64
	if customerIDStr != "" {
		if parsed, err := uuid.Parse(customerIDStr); err == nil {
			customerID = int64(binary.BigEndian.Uint64(parsed[:8]))
		} else if parsed, err := strconv.ParseInt(customerIDStr, 10, 64); err == nil {
			customerID = parsed
		}
	}
	if customerID == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "customer_id required"})
	}

	cart, err := h.svc.GetCart(c.Context(), customerID)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if cart == nil {
		return c.JSON(fiber.Map{"customer_id": customerID, "status": "ACTIVE", "items": []interface{}{}})
	}

	return c.JSON(cart)
}

func (h *Handler) AddToCart(c *fiber.Ctx) error {
	type AddToCartRequest struct {
		CustomerID int64 `json:"customer_id" validate:"required" form:"customer_id" query:"customer_id"`
		MenuItemID int64 `json:"menu_item_id" validate:"required" form:"menu_item_id" query:"menu_item_id"`
		Quantity   int   `json:"quantity" validate:"required,min=1" form:"quantity" query:"quantity"`
	}
	var req AddToCartRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	item := &order_domain.CartItem{
		MenuItemID: req.MenuItemID,
		Quantity:   req.Quantity,
	}

	_, err := h.svc.AddToCart(c.Context(), req.CustomerID, item)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.Status(201).JSON(fiber.Map{"message": "Item added to cart"})
}

func (h *Handler) GetCartItems(c *fiber.Ctx) error {
	customerID := c.QueryInt("customer_id")
	if customerID == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "customer_id required"})
	}

	items, err := h.svc.GetCartItems(c.Context(), int64(customerID))
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(items)
}

// ClearCart clears all items from a customer's cart
func (h *Handler) ClearCart(c *fiber.Ctx) error {
	customerID, err := strconv.ParseInt(c.Params("customerId"), 10, 64)
	if err != nil {
		// Try query param fallback
		customerID = int64(c.QueryInt("customer_id"))
		if customerID == 0 {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid customer ID"})
		}
	}

	if err := h.svc.ClearCart(c.Context(), customerID); err != nil {
		if errors.Is(err, order_domain.ErrCartNotFound) {
			return c.Status(404).JSON(fiber.Map{"error": "cart not found"})
		}
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(fiber.Map{"message": "Cart cleared"})
}

func (h *Handler) CreateCoupon(c *fiber.Ctx) error {
	var req order_domain.Coupon
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}
	if req.Code == "" {
		return c.Status(400).JSON(fiber.Map{"error": "code is required"})
	}
	if req.DiscountType == "" {
		return c.Status(400).JSON(fiber.Map{"error": "discount_type is required"})
	}

	coupon, err := h.svc.CreateCoupon(c.Context(), &req)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.Status(201).JSON(coupon)
}

func (h *Handler) GetCoupon(c *fiber.Ctx) error {
	code := c.Params("code")
	coupon, err := h.svc.GetCoupon(c.Context(), code)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "coupon not found"})
	}

	return c.JSON(coupon)
}

// GetActiveCoupons handles GET /coupons/active - returns all active coupons.
func (h *Handler) GetActiveCoupons(c *fiber.Ctx) error {
	active := true
	coupons, err := h.svc.ListCoupons(c.Context(), order_domain.CouponFilter{Active: &active, Limit: 100})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if coupons == nil {
		coupons = []*order_domain.Coupon{}
	}
	return c.JSON(coupons)
}

// ValidateCoupon handles GET /coupons/validate - validates a coupon code.
// Query params: code (required), subtotal (optional), customer_id (optional)
func (h *Handler) ValidateCoupon(c *fiber.Ctx) error {
	code := c.Query("code")
	if code == "" {
		return c.Status(400).JSON(fiber.Map{"error": "code is required"})
	}
	coupon, err := h.svc.GetCoupon(c.Context(), code)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
			return c.Status(404).JSON(fiber.Map{"error": "coupon not found"})
		}
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if coupon == nil {
		return c.Status(404).JSON(fiber.Map{"error": "coupon not found"})
	}
	if !coupon.Active {
		return c.Status(400).JSON(fiber.Map{"error": "coupon is not active"})
	}
	now := time.Now()
	if now.Before(coupon.ValidFrom) || now.After(coupon.ValidUntil) {
		return c.Status(400).JSON(fiber.Map{"error": "coupon has expired or not yet valid"})
	}
	if coupon.MinimumOrderAmount != nil {
		subtotal := c.QueryFloat("subtotal", 0)
		if decimal.NewFromFloat(subtotal).LessThan(*coupon.MinimumOrderAmount) {
			return c.Status(400).JSON(fiber.Map{"error": "minimum order amount not met"})
		}
	}
	if coupon.UsageLimit != nil && coupon.UsedCount >= *coupon.UsageLimit {
		return c.Status(400).JSON(fiber.Map{"error": "coupon usage limit reached"})
	}
	return c.JSON(fiber.Map{"valid": true, "coupon": coupon})
}

// GetOrderTimeline returns the timeline/events for an order
// GetCreateJob handles GET /orders/customer/create/jobs/:id by returning
// the created order (the async create job is the order it produced).
func (h *Handler) GetCreateJob(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid job ID"})
	}
	resp, err := h.svc.GetOrder(c.Context(), int64(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Job not found"})
	}
	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"job_id":   int64(id),
			"order_id": resp.Order.ID,
			"status":   resp.Order.Status,
			"order":    resp.Order,
		},
	})
}

func (h *Handler) GetOrderTimeline(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid order ID"})
	}

	events, err := h.svc.GetOrderTimeline(c.Context(), int64(id))
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.JSON(events)
}

// AddOrderTimelineEvent adds a timeline event to an order (admin/internal use)
func (h *Handler) AddOrderTimelineEvent(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid order ID"})
	}

	var req struct {
		EventType string `json:"event_type" validate:"required"`
		Status    string `json:"status" validate:"required"`
		Message   string `json:"message" validate:"required"`
		ActorID   *int64 `json:"actor_id"`
		ActorRole string `json:"actor_role"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	event := &order_domain.OrderTimelineEvent{
		OrderID:   int64(id),
		EventType: req.EventType,
		Status:    req.Status,
		Message:   req.Message,
		ActorID:   req.ActorID,
		ActorRole: req.ActorRole,
		CreatedAt: time.Now(),
	}

	event, err = h.svc.AddOrderTimelineEvent(c.Context(), event)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.Status(201).JSON(event)
}
