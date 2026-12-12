package order

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	payment_domain "github.com/bhukkad/commerce/internal/domain/payment"
	order_service "github.com/bhukkad/commerce/internal/service/order"
	payment_service "github.com/bhukkad/commerce/internal/service/payment"
	"github.com/gofiber/fiber/v2"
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

	// Order growth (timeline, status)
	orders.Get("/:orderId/timeline", h.GetTimeline)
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

	// Delivery truth alias
	router.Get("/delivery-truth/orders/:orderId/eta", h.DeliveryTruthETA)

	// Social self compat (gift cards + group orders)
	router.Post("/gift-cards/purchase", h.PurchaseGiftCard)
	router.Get("/gift-cards/my-cards", h.MyGiftCards)
	router.Get("/gift-cards/received", h.ReceivedGiftCards)
	groupOrders := router.Group("/customers/group-orders")
	groupOrders.Post("", h.CreateGroupOrder)
	groupOrders.Get("/:groupOrderId", h.GetGroupOrder)
	groupOrders.Post("/:groupOrderId/invite", h.InviteGroupOrder)
	groupOrders.Post("/:groupOrderId/place", h.PlaceGroupOrder)
}

type orderItemReq struct {
	MenuItemID          int64  `json:"menu_item_id"`
	ItemName            string `json:"item_name"`
	UnitPrice           string `json:"unit_price"`
	Quantity            int    `json:"quantity"`
	SpecialInstructions string `json:"special_instructions"`
}

func toItemReqs(items []orderItemReq) []order_domain.OrderItemRequest {
	out := make([]order_domain.OrderItemRequest, 0, len(items))
	for _, it := range items {
		price, _ := strconv.ParseFloat(it.UnitPrice, 64)
		out = append(out, order_domain.OrderItemRequest{MenuItemID: it.MenuItemID, ItemName: it.ItemName, UnitPrice: price, Quantity: it.Quantity, SpecialInstructions: it.SpecialInstructions})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"token": token, "expiresIn": 3600, "order_id": oid})
}

// Order adjunct
func (h *ExtraHandler) GetRiderLocation(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	location, err := h.svc.GetRiderLocation(c.Context(), int64(oid))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(eta)
}

func (h *ExtraHandler) SubmitProofOTP(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	expiresIn, err := h.svc.IssueDeliveryOTP(c.Context(), int64(oid))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"orderId": oid, "verified": true})
}

// Order growth
func (h *ExtraHandler) GetTimeline(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	events, err := h.svc.GetOrderTimeline(c.Context(), int64(oid))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(events)
}

func (h *ExtraHandler) SetStatus(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	status := c.Params("status")
	if err := h.svc.UpdateOrderStatus(c.Context(), int64(oid), order_domain.OrderStatus(status)); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "status updated", "status": status})
}

// Order assist
func (h *ExtraHandler) Reorder(c *fiber.Ctx) error {
	past, _ := c.ParamsInt("pastOrderId")
	cid, _ := c.ParamsInt("customerId")
	resp, err := h.svc.Reorder(c.Context(), int64(past), int64(cid), "reorder:"+strconv.Itoa(past))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	amt, _ := strconv.ParseFloat(req.Amount, 64)
	p, err := h.paySvc.CreatePayment(c.Context(), &payment_domain.PaymentCreateRequest{
		CustomerID: req.CustomerID, Amount: decimal.NewFromFloat(amt), Currency: req.Currency,
	})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(p)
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(resp)
}

// Internal recommendation
func (h *ExtraHandler) ItemFrequencies(c *fiber.Ctx) error {
	cid, _ := c.ParamsInt("customerId")
	frequencies, err := h.svc.ItemFrequencies(c.Context(), int64(cid), c.QueryInt("limit", 10))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(frequencies)
}

func (h *ExtraHandler) RestaurantAffinities(c *fiber.Ctx) error {
	cid, _ := c.ParamsInt("customerId")
	affinities, err := h.svc.RestaurantAffinities(c.Context(), int64(cid), c.QueryInt("limit", 10))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"items": items})
}

// Legacy cart compat
func (h *ExtraHandler) LegacyAddToCart(c *fiber.Ctx) error {
	var req struct {
		CustomerID int64 `json:"customer_id"`
		MenuItemID int64 `json:"menu_item_id"`
		Quantity   int   `json:"quantity"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	if _, err := h.svc.AddToCart(c.Context(), resolveCustomerID(c, h.svc, req.CustomerID), &order_domain.CartItem{
		MenuItemID: req.MenuItemID, Quantity: req.Quantity,
	}); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(fiber.Map{"message": "item added", "menu_item_id": req.MenuItemID})
}

func (h *ExtraHandler) LegacyGetCart(c *fiber.Ctx) error {
	cid := resolveCustomerID(c, h.svc, int64(c.QueryInt("customer_id")))
	cart, err := h.svc.GetCart(c.Context(), cid)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(cart)
}

func (h *ExtraHandler) LegacyClearCart(c *fiber.Ctx) error {
	cid := resolveCustomerID(c, h.svc, int64(c.QueryInt("customer_id")))
	if err := h.svc.ClearCart(c.Context(), cid); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "cart cleared"})
}

func (h *ExtraHandler) LegacyApplyCoupon(c *fiber.Ctx) error {
	var req struct {
		CustomerID int64  `json:"customer_id"`
		CouponCode string `json:"coupon_code"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	if err := h.svc.ApplyCoupon(c.Context(), req.CouponCode, resolveCustomerID(c, h.svc, req.CustomerID), nil); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "coupon applied"})
}

// Legacy order compat
func (h *ExtraHandler) LegacyCreateOrder(c *fiber.Ctx) error {
	var req struct {
		CustomerID     int64          `json:"customer_id"`
		RestaurantID   int64          `json:"restaurant_id"`
		Items          []orderItemReq `json:"items"`
		IdempotencyKey string         `json:"idempotency_key"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	resp, err := h.svc.CreateOrder(c.Context(), &order_domain.OrderCreateRequest{
		CustomerID: resolveCustomerID(c, h.svc, req.CustomerID), RestaurantID: req.RestaurantID,
		Items: toItemReqs(req.Items), IdempotencyKey: req.IdempotencyKey,
	})
	if err != nil {
		if errors.Is(err, order_service.ErrInvalidOrderRequest) {
			return c.Status(400).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(resp)
}

func (h *ExtraHandler) MyOrders(c *fiber.Ctx) error {
	cid := resolveCustomerID(c, h.svc, int64(c.QueryInt("customer_id")))
	orders, err := h.svc.ListOrders(c.Context(), order_domain.OrderFilter{CustomerID: int64Ptr(cid), Limit: 20})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
			return c.Status(409).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	amt, _ := strconv.ParseFloat(req.Amount, 64)
	out, err := h.svc.IssueGiftCard(c.Context(), req.CustomerID, amt, req.RecipientEmail, req.RecipientName, req.Message)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(out)
}

func (h *ExtraHandler) MyGiftCards(c *fiber.Ctx) error {
	cid := c.QueryInt("customer_id")
	if cid == 0 {
		cid = c.QueryInt("customerId")
	}
	cards, err := h.svc.ListGiftCards(c.Context(), int64(cid))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	go_ := &order_domain.GroupOrder{HostUserID: req.InitiatorID, RestaurantID: req.RestaurantID, Status: "OPEN", CreatedAt: time.Now(), UpdatedAt: time.Now()}
	out, err := h.svc.CreateGroupOrder(c.Context(), go_)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(out)
}

func (h *ExtraHandler) GetGroupOrder(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("groupOrderId")
	g, err := h.svc.GetGroupOrder(c.Context(), int64(id))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(member)
}

func (h *ExtraHandler) PlaceGroupOrder(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("groupOrderId")
	if err := h.svc.PlaceGroupOrder(c.Context(), int64(id)); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "group order placed"})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
	url := strings.TrimRight(base, "/") + "/api/v1/admin/export/orders?customer_id=" + c.Params("customerId")
	req, err := http.NewRequestWithContext(c.Context(), http.MethodGet, url, nil)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if authz := c.Get("Authorization"); authz != "" {
		req.Header.Set("Authorization", authz)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return c.Status(502).JSON(fiber.Map{"error": err.Error()})
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	c.Set("Content-Type", resp.Header.Get("Content-Type"))
	c.Set("Content-Disposition", resp.Header.Get("Content-Disposition"))
	return c.Status(resp.StatusCode).Send(body)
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	if items == nil {
		items = []*order_domain.CartItem{}
	}
	var subtotal float64
	for _, item := range items {
		if item != nil {
			subtotal += item.UnitPrice * float64(item.Quantity)
		}
	}
	return c.JSON(fiber.Map{"customer_id": customerID, "cart_id": cart.ID, "subtotal": subtotal, "items": items})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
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
