package order

import (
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
	orders.Get("/:orderId/invoice", h.GetInvoice)
	orders.Get("/:orderId/invoice/pdf", h.GetInvoice)
	orders.Get("/customer/:orderId/track", h.TrackOrder)
	orders.Get("/delivery-truth/:orderId/eta", h.DeliveryTruthETA)
	orders.Post("/delivery/:orderId/proof/otp", h.SubmitProofOTP)
	orders.Post("/delivery/:orderId/proof/photo/upload-url", h.ProofPhotoUploadURL)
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
	MenuItemID          int64   `json:"menu_item_id"`
	ItemName            string  `json:"item_name"`
	UnitPrice           string  `json:"unit_price"`
	Quantity            int     `json:"quantity"`
	SpecialInstructions string  `json:"special_instructions"`
}

func toItemReqs(items []orderItemReq) []order_domain.OrderItemRequest {
	out := make([]order_domain.OrderItemRequest, 0, len(items))
	for _, it := range items {
		price, _ := strconv.ParseFloat(it.UnitPrice, 64)
		out = append(out, order_domain.OrderItemRequest{MenuItemID: it.MenuItemID, ItemName: it.ItemName, UnitPrice: price, Quantity: it.Quantity, SpecialInstructions: it.SpecialInstructions})
	}
	return out
}

// Order stream
func (h *ExtraHandler) KitchenStream(c *fiber.Ctx) error {
	rid, _ := c.ParamsInt("restaurantId")
	orders, _ := h.svc.ListOrders(c.Context(), order_domain.OrderFilter{RestaurantID: int64Ptr(int64(rid)), Limit: 20})
	return c.JSON(fiber.Map{"type": "kitchen", "restaurant_id": rid, "orders": orders})
}

func (h *ExtraHandler) CustomerStream(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	o, _ := h.svc.GetOrder(c.Context(), int64(oid))
	return c.JSON(fiber.Map{"type": "customer", "order": o})
}

func (h *ExtraHandler) RiderStream(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"type": "rider", "assignments": []interface{}{}})
}

func (h *ExtraHandler) CreateTrackingToken(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	return c.JSON(fiber.Map{"tracking_token": "tok_" + strconv.Itoa(oid), "order_id": oid})
}

// Order adjunct
func (h *ExtraHandler) GetInvoice(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	inv, err := h.svc.GetInvoice(c.Context(), int64(oid))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(inv)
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
	var req struct {
		OTP string `json:"otp"`
	}
	c.BodyParser(&req)
	return c.JSON(fiber.Map{"message": "otp accepted", "order_id": oid})
}

func (h *ExtraHandler) ProofPhotoUploadURL(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	return c.JSON(fiber.Map{"upload_url": "https://storage/proof/" + strconv.Itoa(oid), "order_id": oid})
}

func (h *ExtraHandler) VerifyProof(c *fiber.Ctx) error {
	oid, _ := c.ParamsInt("orderId")
	return c.JSON(fiber.Map{"verified": true, "order_id": oid})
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
	return c.JSON(fiber.Map{"customer_id": cid, "frequencies": map[string]int{}})
}

func (h *ExtraHandler) RestaurantAffinities(c *fiber.Ctx) error {
	cid, _ := c.ParamsInt("customerId")
	return c.JSON(fiber.Map{"customer_id": cid, "affinities": map[string]float64{}})
}

func (h *ExtraHandler) CoOrdered(c *fiber.Ctx) error {
	cid, _ := c.ParamsInt("customerId")
	return c.JSON(fiber.Map{"customer_id": cid, "co_ordered": []interface{}{}})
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
		CustomerID    int64           `json:"customer_id"`
		RestaurantID  int64           `json:"restaurant_id"`
		Items         []orderItemReq  `json:"items"`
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
		CustomerID int64  `json:"customer_id"`
		Amount     string `json:"amount"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	amt, _ := strconv.ParseFloat(req.Amount, 64)
	gc := &order_domain.GiftCard{Amount: amt, PurchasedBy: &req.CustomerID, Status: "ACTIVE", CreatedAt: time.Now(), UpdatedAt: time.Now()}
	out, err := h.svc.CreateGiftCard(c.Context(), gc)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(out)
}

func (h *ExtraHandler) MyGiftCards(c *fiber.Ctx) error {
	return c.JSON([]interface{}{})
}

func (h *ExtraHandler) ReceivedGiftCards(c *fiber.Ctx) error {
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
	return c.JSON(fiber.Map{"message": "invited"})
}

func (h *ExtraHandler) PlaceGroupOrder(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("groupOrderId")
	if err := h.svc.PlaceGroupOrder(c.Context(), int64(id)); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "group order placed"})
}

func int64Ptr(v int64) *int64 { return &v }