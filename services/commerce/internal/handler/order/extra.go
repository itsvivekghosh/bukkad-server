package order

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/rs/zerolog/log"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	payment_domain "github.com/bhukkad/commerce/internal/domain/payment"
	order_service "github.com/bhukkad/commerce/internal/service/order"
	payment_service "github.com/bhukkad/commerce/internal/service/payment"
	platformhttp "github.com/bhukkad/platform/http"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
	"golang.org/x/sync/singleflight"
)

type ExtraHandler struct {
	svc     *order_service.Service
	paySvc  *payment_service.Service
	flights singleflight.Group
}

func NewExtraHandler(svc *order_service.Service, paySvc *payment_service.Service) *ExtraHandler {
	return &ExtraHandler{svc: svc, paySvc: paySvc}
}

func (h *ExtraHandler) RegisterRoutes(router fiber.Router) {
	// Order stream (SSE-style endpoints; plain JSON for fiber simplicity)
	stream := router.Group("/orders/stream")
	stream.Get("/kitchen/:restaurantId", h.KitchenStream)
	stream.Get("/customer/:orderId", h.CustomerStream)
	stream.Get("/rider", h.RiderStream)
	stream.Post("/customer/:orderId/tracking-token", h.CreateTrackingToken)

	// Order adjunct (invoice, track, eta, proof)
	orders := router.Group("/orders")
	orders.Get("/:orderId/rider-location", h.GetRiderLocation)
	orders.Get("/:orderId/invoice", h.GetInvoice)
	orders.Get("/:orderId/invoice/pdf", h.GetInvoice)
	orders.Get("/customer/:orderId/track", h.TrackOrder)
	orders.Get("/customer/track/:orderId", h.TrackOrder)
	orders.Get("/restaurant/:restaurantId", h.GetOrdersByRestaurant)
	orders.Get("/customer/scheduled-orders", h.ListScheduledOrders)
	orders.Get("/customer/scheduled-orders/cursor", h.ListScheduledOrders)
	router.Get("/customers/:customerId/orders/:orderId/invoice", h.GetInvoice)
	router.Get("/internal/orders/:orderId/customer", h.GetOrderCustomer)
	customerOrders := router.Group("/customers/:customerId/orders")
	customerOrders.Get("/export/orders", h.ExportOrdersProxy)
	router.Get("/customers/:customerId/cart/subtotal", h.GetCartSubtotal)
	orders.Put("/customer/scheduled-orders/:id/cancel", h.CancelScheduledOrder)
	router.Get("/customers/disputes", h.ListCustomerDisputes)
	router.Post("/customers/:customerId/cart/items", h.AddCartItemAlias)
	router.Get("/deliveries/track/:orderId", h.TrackOrder)
	orders.Get("/delivery-truth/:orderId/eta", h.DeliveryTruthETA)
	orders.Post("/delivery/:orderId/proof/otp", h.SubmitProofOTP)
	orders.Post("/delivery/:orderId/proof/photo/upload-url", h.ProofPhotoUploadURL)
	orders.Post("/delivery/:orderId/proof/photo-url", h.ProofPhotoUploadURL)
	orders.Post("/delivery/:orderId/proof/verify", h.VerifyProof)

	// Order restaurant management routes (Phase 3: missing routes)
	orders.Get("/restaurant/:id/pending", h.GetPendingOrders)
	orders.Get("/restaurant/:id/kitchen-queue", h.GetKitchenQueue)
	orders.Get("/restaurant/:id/cursor", h.GetOrdersCursor)
	orders.Put("/restaurant/:id/accept", h.AcceptOrder)
	orders.Put("/restaurant/:id/ready", h.ReadyOrder)
	orders.Put("/restaurant/:id/assign-delivery", h.AssignDelivery)

	// Order delivery management routes (Phase 3: missing routes)
	orders.Get("/delivery/:id/picked-up", h.GetPickedUp)
	orders.Put("/delivery/:id/delivered", h.DeliveredOrder)

	// Cart management routes (Phase 3: missing routes)
	router.Delete("/cart/clear", h.ClearCart)
	router.Delete("/cart/restaurant/:id", h.ClearRestaurantCart)

	// Order by number (Phase 3: missing route)
	router.Get("/orders/number/:number", h.GetOrderByNumber)

	// Combined order + payment (atomic with compensation)
	orders.Post("/with-payment", h.CreateOrderWithPayment)

	// Order growth (timeline, status)
	orders.Get("/:orderId/timeline", h.GetTimeline)
	orders.Get("/:orderId", h.LegacyGetOrder)
	orders.Post("/:orderId/status/:status", h.SetStatus)

	// Order assist (reorder)
	customers := router.Group("/customers")
	customers.Post("/:customerId/reorder/:pastOrderId", h.Reorder)

	// Internal payment
	internalPay := router.Group("/internal/payments")
	internalPay.Post("/charge", h.InternalCharge)
	internalPay.Post("/:paymentId/refund", h.InternalRefund)

	// Internal recommendation
	internalRec := router.Group("/internal/recommendations")
	internalRec.Get("/customers/:customerId/item-frequencies", h.ItemFrequencies)
	internalRec.Get("/customers/:customerId/restaurant-affinities", h.RestaurantAffinities)
	internalRec.Post("/customers/:customerId/co-ordered", h.CoOrdered)

	// Legacy cart compat
	legacyCart := router.Group("/cart")
	legacyCart.Post("/add", h.LegacyAddToCart)
	legacyCart.Get("", h.LegacyGetCart)
	legacyCart.Post("/clear", h.LegacyClearCart)
	legacyCart.Post("/apply-coupon", h.LegacyApplyCoupon)

	// Legacy order compat
	legacyOrder := router.Group("/orders/customer")
	legacyOrder.Post("/create", h.LegacyCreateOrder)
	legacyOrder.Get("/my-orders", h.MyOrders)
	legacyOrder.Get("/my-orders/cursor", h.MyOrders)
	legacyOrder.Get("/:orderId", h.LegacyGetOrder)
	legacyOrder.Post("/:orderId/cancel", h.LegacyCancelOrder)
	legacyOrder.Put("/:orderId/cancel", h.LegacyCancelOrder)

	// Delivery truth alias
	router.Get("/delivery-truth/orders/:orderId/eta", h.DeliveryTruthETA)

	// Social self compat (gift cards + group orders)
	router.Post("/gift-cards/purchase", h.PurchaseGiftCard)
	router.Get("/gift-cards/my-cards", h.MyGiftCards)
	router.Get("/gift-cards", h.MyGiftCards)
	router.Get("/gift-cards/received", h.ReceivedGiftCards)
	groupOrders := router.Group("/customers/group-orders")
	groupOrders.Post("", h.CreateGroupOrder)
	groupOrders.Get("/:groupOrderId", h.GetGroupOrder)
	groupOrders.Post("/:groupOrderId/invite", h.InviteGroupOrder)
	groupOrders.Post("/:groupOrderId/place", h.PlaceGroupOrder)

	// DLQ replay endpoints
	dlq := router.Group("/dlq")
	dlq.Get("", h.ListFailedOutboxEvents)
	dlq.Post("/:id/replay", h.ReplayOutboxEvent)
}

type orderItemReq struct {
	MenuItemID          int64  `json:"menu_item_id" form:"menu_item_id" query:"menu_item_id"`
	ItemName            string `json:"item_name" form:"item_name" query:"item_name"`
	UnitPrice           string `json:"unit_price" form:"unit_price" query:"unit_price"`
	Quantity            int    `json:"quantity" form:"quantity" query:"quantity"`
	SpecialInstructions string `json:"special_instructions" form:"special_instructions" query:"special_instructions"`
}

func toItemReqs(items []orderItemReq) []order_domain.OrderItemRequest {
	out := make([]order_domain.OrderItemRequest, 0, len(items))
	for _, it := range items {
		price, _ := strconv.ParseFloat(it.UnitPrice, 64)
		out = append(out, order_domain.OrderItemRequest{MenuItemID: it.MenuItemID, ItemName: it.ItemName, UnitPrice: decimal.NewFromFloat(price), Quantity: it.Quantity, SpecialInstructions: it.SpecialInstructions})
	}
	return out
}

type streamFetchResult struct {
	payload  interface{}
	terminal bool
}

// streamOrders emits SSE events driven by the order event broker
// (in-process + Redis Pub/Sub fan-out) with a 30s reconciliation poll as
// a safety net, instead of per-connection DB polling.
func (h *ExtraHandler) streamOrders(c *fiber.Ctx, topics []string, fetch func() (interface{}, bool, error)) error {
	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("X-Accel-Buffering", "no")

	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		events, cancel := h.svc.OrderBroker().Subscribe(topics...)
		defer cancel()
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		var last string
		flightKey := strings.Join(topics, "|")
		emit := func() bool {
			// Coalesce concurrent fetches for the same topic set across
			// subscribers (e.g. many kitchen screens for one restaurant).
			v, ferr, _ := h.flights.Do(flightKey, func() (interface{}, error) {
				payload, terminal, err := fetch()
				if err != nil {
					return nil, err
				}
				return streamFetchResult{payload: payload, terminal: terminal}, nil
			})
			if ferr != nil {
				return true
			}
			res := v.(streamFetchResult)
			payload, terminal := res.payload, res.terminal
			encoded, _ := json.Marshal(payload)
			if string(encoded) != last {
				last = string(encoded)
				if _, err := w.WriteString("data: " + string(encoded) + "\n\n"); err != nil {
					return false
				}
				if err := w.Flush(); err != nil {
					return false
				}
			}
			return !terminal
		}
		if !emit() {
			return
		}
		for {
			// NOTE: do not select on c.Context().Done() here — the fasthttp
			// RequestCtx is pooled and released while the stream writer runs
			// in its own goroutine; dereferencing it panics (observed in E2E:
			// SSE client disconnect crashed the whole commerce process).
			// Disconnect is detected via write errors in emit().
			select {
			case <-events:
				if !emit() {
					return
				}
			case <-ticker.C:
				if !emit() {
					return
				}
			}
		}
	})
	return nil
}

// Order stream
func (h *ExtraHandler) KitchenStream(c *fiber.Ctx) error {
	rid, _ := c.ParamsInt("restaurantId")
	return h.streamOrders(c, []string{fmt.Sprintf("restaurant:%d", rid)}, func() (interface{}, bool, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		orders, err := h.svc.ListOrders(ctx, order_domain.OrderFilter{RestaurantID: int64Ptr(int64(rid)), Limit: 100})
		return fiber.Map{"type": "kitchen", "restaurant_id": rid, "orders": orders}, false, err
	})
}

func (h *ExtraHandler) CustomerStream(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	return h.streamOrders(c, []string{fmt.Sprintf("order:%d", oid)}, func() (interface{}, bool, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		o, err := h.svc.GetOrder(ctx, int64(oid))
		terminal := err == nil && o != nil && (o.Status == order_domain.OrderStatusDelivered || o.Status == order_domain.OrderStatusCancelled)
		return fiber.Map{"type": "customer", "order": o}, terminal, err
	})
}

func (h *ExtraHandler) RiderStream(c *fiber.Ctx) error {
	return h.streamOrders(c, []string{"ready"}, func() (interface{}, bool, error) {
		status := string(order_domain.OrderStatusReady)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		orders, err := h.svc.ListOrders(ctx, order_domain.OrderFilter{Status: &status, Limit: 100})
		return fiber.Map{"type": "rider", "assignments": orders}, false, err
	})
}

func (h *ExtraHandler) CreateTrackingToken(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	token, err := h.svc.GenerateTrackingToken(c.Context(), int64(oid))
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"token": token, "expiresIn": 3600, "order_id": oid})
}

// Order adjunct
func (h *ExtraHandler) GetRiderLocation(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	location, err := h.svc.GetRiderLocation(c.Context(), int64(oid))
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if location == nil {
		return c.Status(404).JSON(fiber.Map{"error": "Rider location not available"})
	}
	return c.JSON(location)
}

func (h *ExtraHandler) GetInvoice(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	inv, err := h.svc.GetInvoice(c.Context(), int64(oid))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) || strings.Contains(err.Error(), "no rows") {
			return c.Status(404).JSON(fiber.Map{"error": "invoice not found"})
		}
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(inv)
}

// GetOrdersByRestaurant handles GET /orders/restaurant/:restaurantId.
func (h *ExtraHandler) GetOrdersByRestaurant(c *fiber.Ctx) error {
	restaurantID, err := c.ParamsInt("restaurantId")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	rid := int64(restaurantID)
	filter := order_domain.OrderFilter{
		RestaurantID: &rid,
		Limit:        c.QueryInt("limit", 20),
		Offset:       c.QueryInt("offset", 0),
	}
	if status := c.Query("status"); status != "" {
		filter.Status = &status
	}
	orders, err := h.svc.ListOrders(c.Context(), filter)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(orders)
}

func (h *ExtraHandler) TrackOrder(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	if oid <= 0 {
		return c.Status(400).JSON(fiber.Map{"error": "invalid order ID"})
	}
	o, err := h.svc.GetOrder(c.Context(), int64(oid))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) || strings.Contains(err.Error(), "not found") {
			return c.Status(404).JSON(fiber.Map{"error": "order not found"})
		}
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"order_id": oid, "status": o.Status, "fulfillment": o.FulfillmentType})
}

func (h *ExtraHandler) DeliveryTruthETA(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	eta, err := h.svc.GetOrderETA(c.Context(), int64(oid))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) || strings.Contains(err.Error(), "no rows") {
			return c.Status(404).JSON(fiber.Map{"error": "eta not found"})
		}
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(eta)
}

func (h *ExtraHandler) SubmitProofOTP(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	expiresIn, err := h.svc.IssueDeliveryOTP(c.Context(), int64(oid))
	if err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}
	return c.JSON(fiber.Map{"orderId": oid, "expiresIn": expiresIn})
}

func (h *ExtraHandler) ProofPhotoUploadURL(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	var req struct {
		ContentType string `json:"contentType"`
	}
	_ = c.BodyParser(&req)
	url, err := h.svc.DeliveryProofPhotoUploadPath(c.Context(), int64(oid), req.ContentType)
	if err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}
	return c.JSON(fiber.Map{"uploadUrl": url, "expiresIn": 900, "contentType": req.ContentType})
}

func (h *ExtraHandler) VerifyProof(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	otp := c.Query("otp")
	if otp == "" {
		var req struct {
			OTP string `json:"otp"`
		}
		_ = c.BodyParser(&req)
		otp = req.OTP
	}
	if err := h.svc.VerifyDeliveryOTP(c.Context(), int64(oid), otp); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}
	return c.JSON(fiber.Map{"orderId": oid, "verified": true})
}

// Order growth
func (h *ExtraHandler) GetTimeline(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	events, err := h.svc.GetOrderTimeline(c.Context(), int64(oid))
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(events)
}

func (h *ExtraHandler) SetStatus(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	status := c.Params("status")
	if err := h.svc.UpdateOrderStatus(c.Context(), int64(oid), order_domain.OrderStatus(status)); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"message": "status updated", "status": status})
}

// Order assist
func (h *ExtraHandler) Reorder(c *fiber.Ctx) error {
	past, err := c.ParamsInt("pastOrderId")
	if err != nil || past == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid past order ID"})
	}
	cid, err := c.ParamsInt("customerId")
	if err != nil || cid == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid customer ID"})
	}
	resp, err := h.svc.Reorder(c.Context(), int64(cid), int64(past), fmt.Sprintf("reorder:%d:%d", cid, past))
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return c.Status(404).JSON(fiber.Map{"error": "past order not found"})
		}
		if strings.Contains(err.Error(), "at least one item is required") ||
			strings.Contains(err.Error(), "invalid order request") {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.Status(201).JSON(resp)
}

// Internal payment
func (h *ExtraHandler) InternalCharge(c *fiber.Ctx) error {
	var req struct {
		CustomerID int64  `json:"customer_id"`
		Amount     string `json:"amount"`
		Currency   string `json:"currency"`
	}
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}
	amt, _ := strconv.ParseFloat(req.Amount, 64)
	p, err := h.paySvc.CreatePayment(c.Context(), &payment_domain.PaymentCreateRequest{
		CustomerID: req.CustomerID, Amount: decimal.NewFromFloat(amt), Currency: req.Currency,
	})
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.Status(201).JSON(p)
}

// CreateOrderWithPayment creates an order and processes payment atomically.
// If payment fails, the order is cancelled (compensation) to maintain consistency.
type CreateOrderWithPaymentRequest struct {
	CustomerID          int64              `json:"customer_id" validate:"required"`
	RestaurantID        int64              `json:"restaurant_id"`
	RestaurantUUID      string             `json:"restaurant_uuid"`
	Items               []OrderItemRequest `json:"items" validate:"required,min=1"`
	DeliveryAddressID   *int64             `json:"delivery_address_id"`
	SpecialInstructions string             `json:"special_instructions"`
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
	// Payment fields
	PaymentAmount   string `json:"payment_amount" validate:"required"`
	PaymentCurrency string `json:"payment_currency"`
	PaymentMethod   string `json:"payment_method" validate:"required"`
}

func (h *ExtraHandler) CreateOrderWithPayment(c *fiber.Ctx) error {
	var req CreateOrderWithPaymentRequest
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}

	amt, err := strconv.ParseFloat(req.PaymentAmount, 64)
	if err != nil || amt <= 0 {
		return c.Status(400).JSON(fiber.Map{"error": "invalid payment amount"})
	}

	paymentCurrency := req.PaymentCurrency
	if paymentCurrency == "" {
		paymentCurrency = "INR"
	}

	// Build order request with item type conversion
	orderItems := make([]order_domain.OrderItemRequest, len(req.Items))
	for i, item := range req.Items {
		orderItems[i] = order_domain.OrderItemRequest{
			MenuItemID:          item.MenuItemID,
			MenuItemUUID:        item.MenuItemUUID,
			ItemName:            item.ItemName,
			UnitPrice:           decimal.NewFromFloat(item.UnitPrice),
			Quantity:            item.Quantity,
			SpecialInstructions: item.SpecialInstructions,
		}
	}

	orderReq := &order_domain.OrderCreateRequest{
		CustomerID:          req.CustomerID,
		RestaurantID:        req.RestaurantID,
		RestaurantUUID:      req.RestaurantUUID,
		Items:               orderItems,
		DeliveryAddressID:   req.DeliveryAddressID,
		SpecialInstructions: req.SpecialInstructions,
		FulfillmentType:     order_domain.FulfillmentType(req.FulfillmentType),
		CouponCode:          req.CouponCode,
		WalletAmountUsed:    decimal.NewFromFloat(req.WalletAmountUsed),
		TipAmount:           decimal.NewFromFloat(req.TipAmount),
		DeviceID:            req.DeviceID,
		GuestPhone:          req.GuestPhone,
		GiftMessage:         req.GiftMessage,
		RecipientName:       req.RecipientName,
		RecipientPhone:      req.RecipientPhone,
		IdempotencyKey:      req.IdempotencyKey,
	}

	// Step 1: Create order (transactional internally)
	orderResp, err := h.svc.CreateOrder(c.Context(), orderReq)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}

	// Step 2: Create payment
	paymentResp, err := h.paySvc.CreatePayment(c.Context(), &payment_domain.PaymentCreateRequest{
		OrderID:        orderResp.ID,
		CustomerID:     req.CustomerID,
		Amount:         decimal.NewFromFloat(amt),
		Currency:       paymentCurrency,
		Purpose:        payment_domain.PaymentPurposeOrder,
		PaymentMethod:  payment_domain.PaymentMethod(req.PaymentMethod),
		IdempotencyKey: fmt.Sprintf("PAYMENT:%d:%s", orderResp.ID, req.IdempotencyKey),
	})
	if err != nil {
		// Compensation: cancel the order since payment failed
		if cancelErr := h.svc.CancelOrder(c.Context(), orderResp.ID, "payment failed", "system"); cancelErr != nil {
			log.Error().Err(cancelErr).Int64("order_id", orderResp.ID).Msg("failed to cancel order after payment failure")
		}
		return pmiddleware.RespondError(c, 500, err)
	}

	return c.Status(201).JSON(fiber.Map{
		"order":    orderResp,
		"payment":  paymentResp,
		"status":   "created",
	})
}

func (h *ExtraHandler) InternalRefund(c *fiber.Ctx) error {
	pid, _ := c.ParamsInt("paymentId")
	var req struct {
		Amount string `json:"amount"`
		Reason string `json:"reason"`
	}
	c.BodyParser(&req)
	amt, _ := decimal.NewFromString(req.Amount)
	resp, err := h.paySvc.RefundPayment(c.Context(), int64(pid), amt, req.Reason)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(resp)
}

// Internal recommendation
func (h *ExtraHandler) ItemFrequencies(c *fiber.Ctx) error {
	cid, _ := c.ParamsInt("customerId")
	frequencies, err := h.svc.ItemFrequencies(c.Context(), int64(cid), c.QueryInt("limit", 10))
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(frequencies)
}

func (h *ExtraHandler) RestaurantAffinities(c *fiber.Ctx) error {
	cid, _ := c.ParamsInt("customerId")
	affinities, err := h.svc.RestaurantAffinities(c.Context(), int64(cid), c.QueryInt("limit", 10))
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(affinities)
}

func (h *ExtraHandler) CoOrdered(c *fiber.Ctx) error {
	cid, _ := c.ParamsInt("customerId")
	var req struct {
		ItemIDs []int64 `json:"itemIds"`
		IDsAlt  []int64 `json:"item_ids"`
	}
	_ = c.BodyParser(&req)
	itemIDs := req.ItemIDs
	if len(itemIDs) == 0 {
		itemIDs = req.IDsAlt
	}
	items, err := h.svc.CoOrdered(c.Context(), int64(cid), itemIDs, c.QueryInt("limit", 10))
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"items": items})
}

// Legacy cart compat
func (h *ExtraHandler) LegacyAddToCart(c *fiber.Ctx) error {
	var req struct {
		CustomerID   int64  `json:"customer_id" form:"customer_id" query:"customer_id"`
		MenuItemID   int64  `json:"menu_item_id" form:"menu_item_id" query:"menu_item_id"`
		MenuItemUUID string `json:"menuItemId" form:"menuItemId" query:"menuItemId"`
		Quantity     int    `json:"quantity" form:"quantity" query:"quantity"`
	}
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}
	if req.Quantity < 1 || req.Quantity > 1000 {
		return pmiddleware.RespondError(c, 400, fmt.Errorf("quantity must be between 1 and 1000"))
	}

	menuUUID := uuid.UUID{}
	menuID := req.MenuItemID
	if req.MenuItemUUID != "" {
		parsed, err := uuid.Parse(req.MenuItemUUID)
		if err != nil {
			if n, err := strconv.ParseInt(req.MenuItemUUID, 10, 64); err == nil {
				menuID = n
			} else {
				return pmiddleware.RespondError(c, 400, fmt.Errorf("invalid menuItemId"))
			}
		} else {
			menuUUID = parsed
		}
	}
	if menuUUID == (uuid.UUID{}) && menuID == 0 {
		return pmiddleware.RespondError(c, 400, fmt.Errorf("menu_item_id or menuItemId is required"))
	}
	if menuUUID != (uuid.UUID{}) {
		if err := h.svc.ValidateMenuUUIDs(c.Context(), []string{menuUUID.String()}); err != nil {
			return pmiddleware.RespondError(c, 404, err)
		}
	} else {
		// Legacy int64 menu ids are not present in the UUID-keyed catalog.
		return pmiddleware.RespondError(c, 400, fmt.Errorf("menuItemId (UUID) is required"))
	}

	item, err := h.svc.AddToCart(c.Context(), resolveCustomerID(c, h.svc, req.CustomerID), &order_domain.CartItem{
		MenuItemID: menuID, MenuUUID: menuUUID, Quantity: req.Quantity,
	})
	if err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}
	return c.Status(201).JSON(fiber.Map{"message": "item added", "item": item, "menu_item_uuid": menuUUID.String()})
}

func (h *ExtraHandler) LegacyGetCart(c *fiber.Ctx) error {
	cid := resolveCustomerID(c, h.svc, int64(c.QueryInt("customer_id")))
	cart, err := h.svc.GetCart(c.Context(), cid)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(cart)
}

func (h *ExtraHandler) LegacyClearCart(c *fiber.Ctx) error {
	cid := resolveCustomerID(c, h.svc, int64(c.QueryInt("customer_id")))
	if err := h.svc.ClearCart(c.Context(), cid); err != nil {
		if errors.Is(err, order_domain.ErrCartNotFound) {
			return c.Status(404).JSON(fiber.Map{"error": "cart not found"})
		}
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"message": "cart cleared"})
}

func (h *ExtraHandler) LegacyApplyCoupon(c *fiber.Ctx) error {
	var req struct {
		CustomerID int64  `json:"customer_id" form:"customer_id" query:"customer_id"`
		CouponCode string `json:"coupon_code" form:"coupon_code" query:"couponCode"`
	}
	if err := c.BodyParser(&req); err != nil {
		// Try query params if body parsing fails
		req.CouponCode = c.Query("couponCode")
	}
	if err := h.svc.ApplyCoupon(c.Context(), req.CouponCode, resolveCustomerID(c, h.svc, req.CustomerID), nil); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}
	return c.JSON(fiber.Map{"message": "coupon applied"})
}

// Legacy order compat
func (h *ExtraHandler) LegacyCreateOrder(c *fiber.Ctx) error {
	var req struct {
		CustomerID     int64          `json:"customer_id" form:"customer_id" query:"customer_id"`
		RestaurantID   int64          `json:"restaurant_id" form:"restaurant_id" query:"restaurant_id"`
		Items          []orderItemReq `json:"items" form:"items" query:"items"`
		IdempotencyKey string         `json:"idempotency_key" form:"idempotency_key" query:"idempotency_key"`
	}
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}
	resp, err := h.svc.CreateOrder(c.Context(), &order_domain.OrderCreateRequest{
		CustomerID: resolveCustomerID(c, h.svc, req.CustomerID), RestaurantID: req.RestaurantID,
		Items: toItemReqs(req.Items), IdempotencyKey: req.IdempotencyKey,
	})
	if err != nil {
		if errors.Is(err, order_service.ErrInvalidOrderRequest) {
			return pmiddleware.RespondError(c, 400, err)
		}
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.Status(201).JSON(resp)
}

func (h *ExtraHandler) MyOrders(c *fiber.Ctx) error {
	cid := resolveCustomerID(c, h.svc, int64(c.QueryInt("customer_id")))
	orders, err := h.svc.ListOrders(c.Context(), order_domain.OrderFilter{CustomerID: int64Ptr(cid), Limit: 20})
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(orders)
}

func (h *ExtraHandler) LegacyGetOrder(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	if oid <= 0 {
		return c.Status(400).JSON(fiber.Map{"error": "invalid order ID"})
	}
	o, err := h.svc.GetOrder(c.Context(), int64(oid))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) || strings.Contains(err.Error(), "not found") {
			return c.Status(404).JSON(fiber.Map{"error": "order not found"})
		}
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(o)
}

func (h *ExtraHandler) LegacyCancelOrder(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	if err := h.svc.CancelOrder(c.Context(), int64(oid), "customer request", "customer"); err != nil {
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

// Social self compat (gift cards + group orders)
func (h *ExtraHandler) PurchaseGiftCard(c *fiber.Ctx) error {
	var req struct {
		CustomerID     int64  `json:"customer_id"`
		Amount         string `json:"amount"`
		RecipientEmail string `json:"recipientEmail"`
		RecipientName  string `json:"recipientName"`
		Message        string `json:"message"`
	}
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}
	amt, _ := strconv.ParseFloat(req.Amount, 64)
	out, err := h.svc.IssueGiftCard(c.Context(), req.CustomerID, decimal.NewFromFloat(amt), req.RecipientEmail, req.RecipientName, req.Message)
	if err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}
	return c.Status(201).JSON(out)
}

func (h *ExtraHandler) MyGiftCards(c *fiber.Ctx) error {
	cid := int64(c.QueryInt("customer_id"))
	if cid == 0 {
		cid = int64(c.QueryInt("customerId"))
	}
	if cid == 0 {
		cid = resolveCustomerID(c, h.svc, 0)
	}
	cards, err := h.svc.ListGiftCards(c.Context(), cid)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if cards == nil {
		cards = []*order_domain.GiftCard{}
	}
	return c.JSON(cards)
}

func (h *ExtraHandler) ReceivedGiftCards(c *fiber.Ctx) error {
	// Java parity: the received view is empty because commerce has no
	// customer-email read model; purchase responses carry the redeemable code.
	return c.JSON([]interface{}{})
}

func (h *ExtraHandler) CreateGroupOrder(c *fiber.Ctx) error {
	var req struct {
		InitiatorID  int64 `json:"initiator_id"`
		RestaurantID int64 `json:"restaurant_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, 400, err)
	}
	go_ := &order_domain.GroupOrder{HostUserID: req.InitiatorID, RestaurantID: req.RestaurantID, Status: "OPEN", CreatedAt: time.Now(), UpdatedAt: time.Now()}
	out, err := h.svc.CreateGroupOrder(c.Context(), go_)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.Status(201).JSON(out)
}

func (h *ExtraHandler) GetGroupOrder(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("groupOrderId")
	g, err := h.svc.GetGroupOrder(c.Context(), int64(id))
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(g)
}

func (h *ExtraHandler) InviteGroupOrder(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("groupOrderId")
	var req struct {
		Phone string `json:"phone"`
	}
	_ = c.BodyParser(&req)
	member, err := h.svc.InviteGroupMember(c.Context(), int64(id), req.Phone)
	if err != nil {
		if strings.Contains(err.Error(), "no rows") {
			return c.Status(404).JSON(fiber.Map{"error": "group order not found"})
		}
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(member)
}

func (h *ExtraHandler) PlaceGroupOrder(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("groupOrderId")
	if err := h.svc.PlaceGroupOrder(c.Context(), int64(id)); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"message": "group order placed"})
}

// GetPendingOrders handles GET /orders/restaurant/:id/pending.
func (h *ExtraHandler) GetPendingOrders(c *fiber.Ctx) error {
	rid, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	status := string(order_domain.OrderStatusCreated)
	orders, err := h.svc.ListOrders(c.Context(), order_domain.OrderFilter{
		RestaurantID: int64Ptr(int64(rid)),
		Status:       &status,
		Limit:        c.QueryInt("limit", 20),
		Offset:       c.QueryInt("offset", 0),
	})
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if orders == nil {
	orders = []*order_domain.OrderResponse{}
	}
	return c.JSON(orders)
}

// GetKitchenQueue handles GET /orders/restaurant/:id/kitchen-queue.
func (h *ExtraHandler) GetKitchenQueue(c *fiber.Ctx) error {
	rid, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	status := string(order_domain.OrderStatusConfirmed)
	orders, err := h.svc.ListOrders(c.Context(), order_domain.OrderFilter{
		RestaurantID: int64Ptr(int64(rid)),
		Status:       &status,
		Limit:        c.QueryInt("limit", 20),
		Offset:       c.QueryInt("offset", 0),
	})
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if orders == nil {
	orders = []*order_domain.OrderResponse{}
	}
	return c.JSON(orders)
}

// GetOrdersCursor handles GET /orders/restaurant/:id/cursor.
func (h *ExtraHandler) GetOrdersCursor(c *fiber.Ctx) error {
	rid, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	cursor := int64(c.QueryInt("cursor", 0))
	orders, err := h.svc.ListOrders(c.Context(), order_domain.OrderFilter{
		RestaurantID: int64Ptr(int64(rid)),
		CursorID:     cursor,
		Limit:        c.QueryInt("limit", 20),
	})
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if orders == nil {
	orders = []*order_domain.OrderResponse{}
	}
	var nextCursor int64
	if len(orders) > 0 {
		nextCursor = orders[len(orders)-1].ID
	}
	return c.JSON(fiber.Map{"items": orders, "next_cursor": nextCursor, "has_next": nextCursor != 0})
}

// AcceptOrder handles PUT /orders/restaurant/:id/accept.
func (h *ExtraHandler) AcceptOrder(c *fiber.Ctx) error {
	oid, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid order ID"})
	}
	if err := h.svc.UpdateOrderStatus(c.Context(), int64(oid), order_domain.OrderStatusConfirmed); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"message": "order accepted", "order_id": oid, "status": order_domain.OrderStatusConfirmed})
}

// ReadyOrder handles PUT /orders/restaurant/:id/ready.
func (h *ExtraHandler) ReadyOrder(c *fiber.Ctx) error {
	oid, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid order ID"})
	}
	if err := h.svc.UpdateOrderStatus(c.Context(), int64(oid), order_domain.OrderStatusReady); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"message": "order ready", "order_id": oid, "status": order_domain.OrderStatusReady})
}

// AssignDelivery handles PUT /orders/restaurant/:id/assign-delivery.
func (h *ExtraHandler) AssignDelivery(c *fiber.Ctx) error {
	oid, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid order ID"})
	}
	if err := h.svc.UpdateOrderStatus(c.Context(), int64(oid), order_domain.OrderStatusConfirmed); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"message": "delivery assigned", "order_id": oid})
}

// GetPickedUp handles GET /orders/delivery/:id/picked-up.
func (h *ExtraHandler) GetPickedUp(c *fiber.Ctx) error {
	oid, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid order ID"})
	}
	o, err := h.svc.GetOrder(c.Context(), int64(oid))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) || strings.Contains(err.Error(), "not found") {
			return c.Status(404).JSON(fiber.Map{"error": "order not found"})
		}
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"order_id": oid, "status": o.Status, "picked_up": o.Status == order_domain.OrderStatusPickedUp})
}

// DeliveredOrder handles PUT /orders/delivery/:id/delivered.
func (h *ExtraHandler) DeliveredOrder(c *fiber.Ctx) error {
	oid, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid order ID"})
	}
	if err := h.svc.UpdateOrderStatus(c.Context(), int64(oid), order_domain.OrderStatusDelivered); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"message": "order delivered", "order_id": oid, "status": order_domain.OrderStatusDelivered})
}

// ClearCart handles DELETE /cart/clear.
func (h *ExtraHandler) ClearCart(c *fiber.Ctx) error {
	customerIDStr := c.Query("customer_id")
	if customerIDStr == "" {
		if v, ok := c.Locals("user_id").(string); ok {
			customerIDStr = v
		}
	}
	customerID, err := strconv.ParseInt(customerIDStr, 10, 64)
	if err != nil || customerID == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "customer_id required"})
	}
	if err := h.svc.ClearCart(c.Context(), customerID); err != nil {
		if errors.Is(err, order_domain.ErrCartNotFound) {
			return c.JSON(fiber.Map{"message": "cart not found or already empty", "customer_id": customerID})
		}
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"message": "cart cleared", "customer_id": customerID})
}

// ClearRestaurantCart handles DELETE /cart/restaurant/:id.
func (h *ExtraHandler) ClearRestaurantCart(c *fiber.Ctx) error {
	rid, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid restaurant ID"})
	}
	customerIDStr := c.Query("customer_id")
	if customerIDStr == "" {
		return c.Status(400).JSON(fiber.Map{"error": "customer_id required"})
	}
	customerID, err := strconv.ParseInt(customerIDStr, 10, 64)
	if err != nil || customerID == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "invalid customer_id"})
	}
	// Clear the entire cart (no per-restaurant item filtering available
	// without catalog integration; this removes all cart items).
	if err := h.svc.ClearCart(c.Context(), customerID); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"message": "restaurant cart cleared", "restaurant_id": rid, "customer_id": customerID})
}

// GetOrderByNumber handles GET /orders/number/:number.
func (h *ExtraHandler) GetOrderByNumber(c *fiber.Ctx) error {
	number := c.Params("number")
	if number == "" {
		return c.Status(400).JSON(fiber.Map{"error": "order number is required"})
	}
	order, err := h.svc.GetOrderByNumber(c.Context(), number)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) ||
			errors.Is(err, order_service.ErrOrderNotFound) || strings.Contains(err.Error(), "not found") {
			return c.Status(404).JSON(fiber.Map{"error": "order not found"})
		}
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(order)
}

func int64Ptr(v int64) *int64 { return &v }

// ListScheduledOrders handles GET /orders/customer/scheduled-orders[/cursor].
func (h *ExtraHandler) ListScheduledOrders(c *fiber.Ctx) error {
	customerID := int64(c.QueryInt("customer_id"))
	if customerID == 0 {
		if v, ok := c.Locals("user_id").(string); ok {
			if parsed, err := strconv.ParseInt(v, 10, 64); err == nil {
				customerID = parsed
			}
		}
	}
	if customerID == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "customer_id required"})
	}
	orders, err := h.svc.ListScheduledOrders(c.Context(), customerID)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if orders == nil {
		orders = []*order_domain.Order{}
	}
	return c.JSON(orders)
}

// GetOrderCustomer handles GET /internal/orders/:orderId/customer.
func (h *ExtraHandler) GetOrderCustomer(c *fiber.Ctx) error {
	orderID, err := c.ParamsInt("orderId")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid order ID"})
	}
	resp, err := h.svc.GetOrder(c.Context(), int64(orderID))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "order not found"})
	}
	return c.JSON(fiber.Map{"order_id": resp.Order.ID, "customer_id": resp.Order.CustomerID})
}

// ExportOrdersProxy handles GET /customers/:customerId/orders/export/orders
// by delegating to the admin analytics export (Java parity path).
func (h *ExtraHandler) ExportOrdersProxy(c *fiber.Ctx) error {
	base := os.Getenv("ADMIN_SERVICE_URL")
	if base == "" {
		base = "http://admin-service:8102"
	}
	u := strings.TrimRight(base, "/") + "/api/v1/admin/export/orders?" + url.Values{"customer_id": {c.Params("customerId")}}.Encode()
	req, err := http.NewRequestWithContext(c.Context(), http.MethodGet, u, nil)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if h := platformhttp.ServiceAuthHeader("ADMIN_SERVICE_TOKEN", c.Get("Authorization")); h != "" {
		req.Header.Set("Authorization", h)
		if fp := c.Get("X-Device-Fingerprint"); fp != "" {
			req.Header.Set("X-Device-Fingerprint", fp)
		}
	}
	body, status, header, err := platformhttp.DoBounded(c.Context(), req, 30*time.Second, 16<<20)
	if err != nil {
		return c.Status(502).JSON(fiber.Map{"error": "export service unavailable"})
	}
	c.Set("Content-Type", header.Get("Content-Type"))
	c.Set("Content-Disposition", header.Get("Content-Disposition"))
	return c.Status(status).Send(body)
}

// GetCartSubtotal handles GET /customers/:customerId/cart/subtotal.
func (h *ExtraHandler) GetCartSubtotal(c *fiber.Ctx) error {
	customerID, err := c.ParamsInt("customerId")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid customer ID"})
	}
	cart, err := h.svc.GetCart(c.Context(), int64(customerID))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "cart not found"})
	}
	if cart == nil {
		return c.JSON(fiber.Map{"customer_id": customerID, "subtotal": 0.0, "items": []*order_domain.CartItem{}})
	}
	items, err := h.svc.GetCartItems(c.Context(), cart.ID)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if items == nil {
		items = []*order_domain.CartItem{}
	}
	var subtotal decimal.Decimal
	for _, item := range items {
		if item != nil {
			subtotal = subtotal.Add(item.UnitPrice.Mul(decimal.NewFromInt(int64(item.Quantity))))
		}
	}
	return c.JSON(fiber.Map{"customer_id": customerID, "cart_id": cart.ID, "subtotal": subtotal.String(), "items": items})
}

// CancelScheduledOrder handles PUT /orders/customer/scheduled-orders/:id/cancel.
func (h *ExtraHandler) CancelScheduledOrder(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid order ID"})
	}
	customerID := int64(c.QueryInt("customer_id"))
	if customerID == 0 {
		if v, ok := c.Locals("user_id").(string); ok {
			if parsed, perr := strconv.ParseInt(v, 10, 64); perr == nil {
				customerID = parsed
			}
		}
	}
	existing, err := h.svc.GetOrder(c.Context(), int64(id))
	if err != nil || existing == nil || existing.Order == nil {
		return c.Status(404).JSON(fiber.Map{"error": "order not found"})
	}
	if customerID != 0 && existing.Order.CustomerID != customerID {
		return c.Status(403).JSON(fiber.Map{"error": "order does not belong to customer"})
	}
	if existing.Order.Status != order_domain.OrderStatusScheduled {
		return c.Status(400).JSON(fiber.Map{"error": "order is not scheduled"})
	}
	if err := h.svc.CancelOrder(c.Context(), int64(id), "", "customer"); err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"message": "scheduled order cancelled", "order_id": id})
}

// ListCustomerDisputes handles GET /customers/disputes (Java parity alias).
func (h *ExtraHandler) ListCustomerDisputes(c *fiber.Ctx) error {
	customerID := int64(c.QueryInt("customer_id"))
	if customerID == 0 {
		if v, ok := c.Locals("user_id").(string); ok {
			if parsed, err := strconv.ParseInt(v, 10, 64); err == nil {
				customerID = parsed
			}
		}
	}
	if customerID == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "customer_id required"})
	}
	disputes, err := h.paySvc.ListDisputes(c.Context(), customerID, c.QueryInt("limit", 20), c.QueryInt("offset", 0))
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	if disputes == nil {
		return c.JSON([]interface{}{})
	}
	return c.JSON(disputes)
}

// AddCartItemAlias handles POST /customers/:customerId/cart/items by
// injecting the path customer id into the legacy add-to-cart body.
func (h *ExtraHandler) AddCartItemAlias(c *fiber.Ctx) error {
	var body map[string]interface{}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if body == nil {
		body = map[string]interface{}{}
	}
	if cid, perr := strconv.ParseInt(c.Params("customerId"), 10, 64); perr == nil {
		body["customer_id"] = cid
	} else {
		body["customer_id"] = c.Params("customerId")
	}
	raw, _ := json.Marshal(body)
	c.Context().Request.SetBodyRaw(raw)
	c.Context().Request.Header.SetContentType("application/json")
	return h.LegacyAddToCart(c)
}

// ListFailedOutboxEvents lists failed outbox events for DLQ replay.
// @Summary List failed outbox events
// @Description Returns a list of failed outbox events that can be replayed
// @Tags dlq
// @Accept json
// @Produce json
// @Param limit query int false "Maximum number of events to return (default 50)"
// @Success 200 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /dlq [get]
func (h *ExtraHandler) ListFailedOutboxEvents(c *fiber.Ctx) error {
	limit := 50
	if v := c.Query("limit"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	events, err := h.svc.ListFailedOutboxEvents(c.Context(), limit)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "failed to list DLQ events",
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"events": events,
		"count":  len(events),
	})
}

// ReplayOutboxEvent resets a failed outbox event to PENDING for reprocessing.
// @Summary Replay a failed outbox event
// @Description Resets a failed outbox event to PENDING status so it can be reprocessed by the outbox relay
// @Tags dlq
// @Accept json
// @Produce json
// @Param id path int true "Outbox event ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /dlq/{id}/replay [post]
func (h *ExtraHandler) ReplayOutboxEvent(c *fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid event ID",
			"message": err.Error(),
		})
	}

	if err := h.svc.ReplayOutboxEvent(c.Context(), id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error":   "failed to replay DLQ event",
			"message": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"id":      id,
		"status":  "replayed",
		"message": "Event reset to PENDING for reprocessing",
	})
}
