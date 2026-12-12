package order

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	json "github.com/goccy/go-json"
	"time"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	order_service "github.com/bhukkad/commerce/internal/service/order"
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
	coupons.Get("/:code", h.GetCoupon)
}

type CreateOrderRequest struct {
	CustomerID          int64              `json:"customer_id" validate:"required"`
	RestaurantID        int64              `json:"restaurant_id"`
	RestaurantUUID      string             `json:"restaurant_uuid"`
	Items               []OrderItemRequest `json:"items" validate:"required,min=1"`
	DeliveryAddressID   *int64             `json:"delivery_address_id"`
	SpecialInstructions string             `json:"special_instructions"`
	ScheduledAt         *string            `json:"scheduled_at"`
	FulfillmentType     string             `json:"fulfillment_type"`
	CouponCode          string             `json:"coupon_code"`
	WalletAmountUsed    float64            `json:"wallet_amount_used"`
	TipAmount           float64            `json:"tip_amount"`
	DeviceID            string             `json:"device_id"`
	GuestPhone          string             `json:"guest_phone"`
	GiftMessage         string             `json:"gift_message"`
	RecipientName       string             `json:"recipient_name"`
	RecipientPhone      string             `json:"recipient_phone"`
	IdempotencyKey      string             `json:"idempotency_key" validate:"required"`
}

type OrderItemRequest struct {
	MenuItemID          int64                  `json:"menu_item_id"`
	MenuItemUUID        string                 `json:"menu_item_uuid"`
	ItemName            string                 `json:"item_name" validate:"required"`
	UnitPrice           float64                `json:"unit_price" validate:"required"`
	Quantity            int                    `json:"quantity" validate:"required,min=1"`
	SpecialInstructions string                 `json:"special_instructions"`
	Customizations      []CustomizationRequest `json:"customizations"`
}

type CustomizationRequest struct {
	CustomizationChoiceID int64   `json:"customization_choice_id" validate:"required"`
	AdditionalPrice       float64 `json:"additional_price"`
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
		return 0
	}
	id, err := svc.ResolveCustomerID(c.Context(), sub)
	if err != nil {
		return 0
	}
	return id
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
		unitPrice := item.UnitPrice
		items[i] = order_domain.OrderItemRequest{
			MenuItemID:          item.MenuItemID,
			MenuItemUUID:        item.MenuItemUUID,
			ItemName:            item.ItemName,
			UnitPrice:           unitPrice,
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
		WalletAmountUsed:    walletAmount,
		TipAmount:           tipAmount,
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
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(resp)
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
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Status updated"})
}

func (h *Handler) CreateCart(c *fiber.Ctx) error {
	type CartRequest struct {
		CustomerID int64 `json:"customer_id" validate:"required"`
	}
	var req CartRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	cart, err := h.svc.CreateCart(c.Context(), &order_domain.Cart{CustomerID: req.CustomerID, Status: "ACTIVE"})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(cart)
}

func (h *Handler) GetCart(c *fiber.Ctx) error {
	customerID := resolveCustomerID(c, h.svc, int64(c.QueryInt("customer_id")))
	if customerID == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "customer_id required"})
	}

	cart, err := h.svc.GetCart(c.Context(), customerID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if cart == nil {
		return c.JSON(fiber.Map{"customer_id": customerID, "status": "ACTIVE", "items": []interface{}{}})
	}

	return c.JSON(cart)
}

func (h *Handler) AddToCart(c *fiber.Ctx) error {
	type AddToCartRequest struct {
		CustomerID int64 `json:"customer_id" validate:"required"`
		MenuItemID int64 `json:"menu_item_id" validate:"required"`
		Quantity   int   `json:"quantity" validate:"required,min=1"`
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "Cart cleared"})
}

func (h *Handler) CreateCoupon(c *fiber.Ctx) error {
	var req order_domain.Coupon
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	if req.Code == "" {
		return c.Status(400).JSON(fiber.Map{"error": "code is required"})
	}
	if req.DiscountType == "" {
		return c.Status(400).JSON(fiber.Map{"error": "discount_type is required"})
	}

	coupon, err := h.svc.CreateCoupon(c.Context(), &req)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(event)
}
