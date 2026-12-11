package order

import (
	"bufio"
	"encoding/json"
	"strconv"
	"time"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	payment_domain "github.com/bhukkad/commerce/internal/domain/payment"
	order_service "github.com/bhukkad/commerce/internal/service/order"
	payment_service "github.com/bhukkad/commerce/internal/service/payment"
	"github.com/gofiber/fiber/v2"
	"github.com/shopspring/decimal"
)

type ExtraHandler struct {
	svc    *order_service.Service
	paySvc *payment_service.Service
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

// streamOrders polls fetch every 2s and emits SSE events whenever the
// serialized payload changes (or a heartbeat interval elapses).
func (h *ExtraHandler) streamOrders(c *fiber.Ctx, fetch func() (interface{}, bool, error)) error {
	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("X-Accel-Buffering", "no")

	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		var last string
		emit := func() bool {
			payload, terminal, err := fetch()
			if err != nil {
				return true
			}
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
			select {
			case <-c.Context().Done():
				return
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
	return h.streamOrders(c, func() (interface{}, bool, error) {
		orders, err := h.svc.ListOrders(c.Context(), order_domain.OrderFilter{RestaurantID: int64Ptr(int64(rid)), Limit: 100})
		return fiber.Map{"type": "kitchen", "restaurant_id": rid, "orders": orders}, false, err
	})
}

func (h *ExtraHandler) CustomerStream(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	return h.streamOrders(c, func() (interface{}, bool, error) {
		o, err := h.svc.GetOrder(c.Context(), int64(oid))
		terminal := err == nil && o != nil && (o.Status == order_domain.OrderStatusDelivered || o.Status == order_domain.OrderStatusCancelled)
		return fiber.Map{"type": "customer", "order": o}, terminal, err
	})
}

func (h *ExtraHandler) RiderStream(c *fiber.Ctx) error {
	return h.streamOrders(c, func() (interface{}, bool, error) {
		status := string(order_domain.OrderStatusReady)
		orders, err := h.svc.ListOrders(c.Context(), order_domain.OrderFilter{Status: &status, Limit: 100})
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
	o, err := h.svc.GetOrder(c.Context(), int64(oid))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"order_id": oid, "status": o.Status, "fulfillment": o.FulfillmentType})
}

func (h *ExtraHandler) DeliveryTruthETA(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	eta, err := h.svc.GetOrderETA(c.Context(), int64(oid))
	if err != nil {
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
	if _, err := h.svc.AddToCart(c.Context(), req.CustomerID, &order_domain.CartItem{
		MenuItemID: req.MenuItemID, Quantity: req.Quantity,
	}); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(fiber.Map{"message": "item added", "menu_item_id": req.MenuItemID})
}

func (h *ExtraHandler) LegacyGetCart(c *fiber.Ctx) error {
	cid := c.QueryInt("customer_id")
	cart, err := h.svc.GetCart(c.Context(), int64(cid))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(cart)
}

func (h *ExtraHandler) LegacyClearCart(c *fiber.Ctx) error {
	cid := c.QueryInt("customer_id")
	if err := h.svc.ClearCart(c.Context(), int64(cid)); err != nil {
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
	if err := h.svc.ApplyCoupon(c.Context(), req.CouponCode, req.CustomerID, nil); err != nil {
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
		CustomerID: req.CustomerID, RestaurantID: req.RestaurantID,
		Items: toItemReqs(req.Items), IdempotencyKey: req.IdempotencyKey,
	})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(resp)
}

func (h *ExtraHandler) MyOrders(c *fiber.Ctx) error {
	cid := c.QueryInt("customer_id")
	orders, err := h.svc.ListOrders(c.Context(), order_domain.OrderFilter{CustomerID: int64Ptr(int64(cid)), Limit: 20})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(orders)
}

func (h *ExtraHandler) LegacyGetOrder(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	o, err := h.svc.GetOrder(c.Context(), int64(oid))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(o)
}

func (h *ExtraHandler) LegacyCancelOrder(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	if err := h.svc.CancelOrder(c.Context(), int64(oid), "customer request", "customer"); err != nil {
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
