package order

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	order_domain "github.com/bhukkad/commerce-go/internal/domain/order"
	order_repo "github.com/bhukkad/commerce-go/internal/repository/order"
	"github.com/bhukkad/commerce-go/pkg/kafka"
	"github.com/bhukkad/commerce-go/pkg/redis"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Service struct {
	repo   order_repo.RepositoryInterface
	kafka  kafka.ProducerInterface
	redis  redis.ClientInterface
}

func NewService(repo order_repo.RepositoryInterface, kafkaProducer kafka.ProducerInterface, redisClient redis.ClientInterface) *Service {
	return &Service{repo: repo, kafka: kafkaProducer, redis: redisClient}
}

func (s *Service) CreateOrder(ctx context.Context, req *order_domain.OrderCreateRequest) (*order_domain.OrderResponse, error) {
	// Check idempotency
	idempotencyKey := fmt.Sprintf("order:create:%s", req.IdempotencyKey)
	existing, err := s.redis.Get(ctx, idempotencyKey).Result()
	if err == nil && existing != "" {
		var resp order_domain.OrderResponse
		if err := json.Unmarshal([]byte(existing), &resp); err == nil {
			return &resp, nil
		}
	}

	// Generate order number
	orderNumber := fmt.Sprintf("ORD-%d-%s", time.Now().Unix(), uuid.New().String()[:8])

	// Calculate totals
	var subtotal decimal.Decimal
	for _, item := range req.Items {
		subtotal = subtotal.Add(item.UnitPrice.Mul(decimal.NewFromInt(int64(item.Quantity))))
	}

	// Apply coupon if provided
	var discountAmount decimal.Decimal
	var couponID *int64
	if req.CouponCode != "" {
		coupon, err := s.getCoupon(ctx, req.CouponCode)
		if err != nil {
			return nil, err
		}
		if coupon != nil && s.isCouponValid(coupon, subtotal) {
			couponID = &coupon.ID
			discountAmount = s.calculateDiscount(coupon, subtotal)
		}
	}

	// Calculate delivery fee (simplified)
	deliveryFee := decimal.NewFromFloat(30.0)
	if subtotal.GreaterThanOrEqual(decimal.NewFromFloat(299)) {
		deliveryFee = decimal.Zero
	}

	taxAmount := subtotal.Mul(decimal.NewFromFloat(0.18)) // 18% GST
	totalAmount := subtotal.Add(deliveryFee).Add(taxAmount).Sub(discountAmount).Sub(req.WalletAmountUsed).Add(req.TipAmount)

	// Create order
	o := &order_domain.Order{
		CustomerID:           req.CustomerID,
		RestaurantID:         req.RestaurantID,
		Status:               order_domain.OrderStatusCreated,
		TotalAmount:          totalAmount,
		Currency:             "INR",
		OrderNumber:          orderNumber,
		Subtotal:             subtotal,
		DeliveryFee:          deliveryFee,
		TaxAmount:            taxAmount,
		DiscountAmount:       discountAmount,
		WalletAmountUsed:     req.WalletAmountUsed,
		FulfillmentType:      req.FulfillmentType,
		TipAmount:            req.TipAmount,
		DeliveryAddressID:    req.DeliveryAddressID,
		SpecialInstructions:  req.SpecialInstructions,
		ScheduledAt:          req.ScheduledAt,
		DeviceID:             req.DeviceID,
		GuestPhone:           req.GuestPhone,
		GiftMessage:          req.GiftMessage,
		RecipientName:        req.RecipientName,
		RecipientPhone:       req.RecipientPhone,
		CouponID:             couponID,
		Version:              1,
	}

	createdOrder, err := s.repo.CreateOrder(ctx, o)
	if err != nil {
		return nil, fmt.Errorf("create order: %w", err)
	}

	// Create order items
	for _, itemReq := range req.Items {
		item := &order_domain.OrderItem{
			OrderID:            createdOrder.ID,
			MenuItemID:         itemReq.MenuItemID,
			ItemName:           itemReq.ItemName,
			UnitPrice:          itemReq.UnitPrice,
			Quantity:           itemReq.Quantity,
			SpecialInstructions: itemReq.SpecialInstructions,
		}
		if err := s.repo.CreateOrderItem(ctx, item); err != nil {
			return nil, fmt.Errorf("create order item: %w", err)
		}
	}

	// Apply coupon usage if applicable
	if couponID != nil {
		if err := s.repo.UseCoupon(ctx, *couponID, req.CustomerID, &createdOrder.ID); err != nil {
			return nil, fmt.Errorf("use coupon: %w", err)
		}
	}

	// Publish order created event
	event := OrderCreatedEvent{
		OrderID:       createdOrder.ID,
		CustomerID:    req.CustomerID,
		RestaurantID:  req.RestaurantID,
		TotalAmount:   totalAmount,
		OrderNumber:   orderNumber,
		Items:         req.Items,
		ScheduledAt:   req.ScheduledAt,
		FulfillmentType: req.FulfillmentType,
	}
	if err := s.publishEvent(ctx, "order.created", event); err != nil {
		// Log error but don't fail
		fmt.Printf("Failed to publish order.created event: %v\n", err)
	}

	// Cache idempotency result
	resp := s.buildOrderResponse(createdOrder)
	respJSON, _ := json.Marshal(resp)
	s.redis.Set(ctx, idempotencyKey, respJSON, 24*time.Hour)

	return resp, nil
}

func (s *Service) GetOrder(ctx context.Context, id int64) (*order_domain.OrderResponse, error) {
	o, err := s.repo.GetOrderByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if o == nil {
		return nil, fmt.Errorf("order not found")
	}

	items, err := s.repo.GetOrderItems(ctx, id)
	if err != nil {
		return nil, err
	}

	itemResponses := make([]order_domain.OrderItemResponse, len(items))
	for i, item := range items {
		itemResponses[i] = order_domain.OrderItemResponse{
			OrderItem:      item,
			Customizations: nil,
		}
	}

	timeline, err := s.repo.GetOrderTimeline(ctx, id)
	if err != nil {
		return nil, err
	}

	return &order_domain.OrderResponse{
		Order:     o,
		Items:     itemResponses,
		Timeline:  timeline,
	}, nil
}

func (s *Service) ListOrders(ctx context.Context, filter order_domain.OrderFilter) ([]*order_domain.OrderResponse, error) {
	orders, err := s.repo.ListOrders(ctx, filter)
	if err != nil {
		return nil, err
	}

	var responses []*order_domain.OrderResponse
	for _, o := range orders {
		items, _ := s.repo.GetOrderItems(ctx, o.ID)
		itemResponses := make([]order_domain.OrderItemResponse, len(items))
		for i, item := range items {
			itemResponses[i] = order_domain.OrderItemResponse{
				OrderItem:      item,
				Customizations: nil,
			}
		}
		responses = append(responses, &order_domain.OrderResponse{Order: o, Items: itemResponses})
	}

	return responses, nil
}

func (s *Service) UpdateOrder(ctx context.Context, id int64, req *UpdateOrderRequest) error {
	o, err := s.repo.GetOrderByID(ctx, id)
	if err != nil {
		return err
	}
	if o == nil {
		return fmt.Errorf("order not found")
	}

	if req.Status != nil {
		o.Status = order_domain.OrderStatus(*req.Status)
	}
	if req.SpecialInstructions != nil {
		o.SpecialInstructions = *req.SpecialInstructions
	}
	if req.ScheduledAt != nil {
		o.ScheduledAt = req.ScheduledAt
	}
	if req.DeliveryAddressID != nil {
		o.DeliveryAddressID = req.DeliveryAddressID
	}
	if req.TipAmount != nil {
		o.TipAmount = *req.TipAmount
	}

	if err := s.repo.UpdateOrder(ctx, o); err != nil {
		return err
	}

	// Publish event
	event := OrderStatusChangedEvent{
		OrderID:  id,
		OldStatus: string(o.Status),
		NewStatus: string(*req.Status),
	}
	s.publishEvent(ctx, "order.status_changed", event)

	return nil
}

func (s *Service) DeleteOrder(ctx context.Context, id int64) error {
	return s.repo.DeleteOrder(ctx, id)
}

func (s *Service) CancelOrder(ctx context.Context, id int64, reason, cancelledBy string) error {
	o, err := s.repo.GetOrderByID(ctx, id)
	if err != nil {
		return err
	}
	if o == nil {
		return fmt.Errorf("order not found")
	}

	o.Status = order_domain.OrderStatusCancelled
	o.CancellationReason = reason
	o.CancelledBy = cancelledBy
	return s.repo.UpdateOrder(ctx, o)
}

func (s *Service) ConfirmOrder(ctx context.Context, id int64) error {
	o, err := s.repo.GetOrderByID(ctx, id)
	if err != nil {
		return err
	}
	if o == nil {
		return fmt.Errorf("order not found")
	}

	o.Status = order_domain.OrderStatusConfirmed
	return s.repo.UpdateOrder(ctx, o)
}

// Cart methods
func (s *Service) CreateCart(ctx context.Context, customerID int64) (*order_domain.Cart, error) {
	c := &order_domain.Cart{
		CustomerID: customerID,
		Status:     "ACTIVE",
	}
	return s.repo.CreateCart(ctx, c)
}

func (s *Service) GetCart(ctx context.Context, customerID int64) (*order_domain.Cart, error) {
	return s.repo.GetCart(ctx, customerID)
}

func (s *Service) AddToCart(ctx context.Context, customerID int64, item *order_domain.CartItem) error {
	cart, err := s.repo.GetCart(ctx, customerID)
	if err != nil {
		return err
	}
	if cart == nil {
		cart, _ = s.CreateCart(ctx, customerID)
	}

	item.CartID = cart.ID
	_, err = s.repo.CreateCartItem(ctx, item)
	return err
}

func (s *Service) UpdateCartItem(ctx context.Context, customerID int64, itemID int64, quantity int) error {
	cart, err := s.repo.GetCart(ctx, customerID)
	if err != nil || cart == nil {
		return fmt.Errorf("cart not found")
	}

	items, err := s.repo.GetCartItems(ctx, cart.ID)
	if err != nil {
		return err
	}

	for _, item := range items {
		if item.ID == itemID {
			item.Quantity = quantity
			return s.repo.UpdateCartItem(ctx, item)
		}
	}
	return fmt.Errorf("item not found in cart")
}

func (s *Service) RemoveFromCart(ctx context.Context, customerID int64, itemID int64) error {
	cart, err := s.repo.GetCart(ctx, customerID)
	if err != nil || cart == nil {
		return fmt.Errorf("cart not found")
	}

	items, err := s.repo.GetCartItems(ctx, cart.ID)
	if err != nil {
		return err
	}

	found := false
	for _, item := range items {
		if item.ID == itemID {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("item not found in cart")
	}

	return s.repo.DeleteCartItem(ctx, itemID)
}

func (s *Service) ClearCart(ctx context.Context, customerID int64) error {
	cart, err := s.repo.GetCart(ctx, customerID)
	if err != nil || cart == nil {
		return fmt.Errorf("cart not found")
	}

	return s.repo.ClearCart(ctx, cart.ID)
}

func (s *Service) ApplyCoupon(ctx context.Context, customerID int64, couponCode string) error {
	cart, err := s.repo.GetCart(ctx, customerID)
	if err != nil || cart == nil {
		return fmt.Errorf("cart not found")
	}

	coupon, err := s.repo.GetCouponByCode(ctx, couponCode)
	if err != nil {
		return err
	}
	if coupon == nil {
		return fmt.Errorf("coupon not found")
	}

	if !coupon.Active {
		return fmt.Errorf("coupon is not active")
	}

	items, err := s.repo.GetCartItems(ctx, cart.ID)
	if err != nil {
		return err
	}

	var subtotal decimal.Decimal
	for _, item := range items {
		subtotal = subtotal.Add(item.UnitPrice.Mul(decimal.NewFromInt(int64(item.Quantity))))
	}

	if coupon.MinimumOrderAmount != nil && subtotal.LessThan(*coupon.MinimumOrderAmount) {
		return fmt.Errorf("minimum order amount not met")
	}

	cart.CouponCode = couponCode
	return s.repo.UpdateCart(ctx, &order_domain.Cart{ID: cart.ID, CouponCode: couponCode})
}

func (s *Service) RemoveCoupon(ctx context.Context, customerID int64) error {
	cart, err := s.repo.GetCart(ctx, customerID)
	if err != nil || cart == nil {
		return fmt.Errorf("cart not found")
	}

	cart.CouponCode = ""
	return s.repo.UpdateCart(ctx, cart)
}

func (s *Service) CreateCoupon(ctx context.Context, c *order_domain.Coupon) (*order_domain.Coupon, error) {
	return s.repo.CreateCoupon(ctx, c)
}

func (s *Service) ListCoupons(ctx context.Context, filter order_domain.CouponFilter) ([]*order_domain.Coupon, int64, error) {
	return s.repo.ListCoupons(ctx, filter)
}

func (s *Service) GetCoupon(ctx context.Context, code string) (*order_domain.Coupon, error) {
	return s.repo.GetCouponByCode(ctx, code)
}

func (s *Service) UpdateCoupon(ctx context.Context, c *order_domain.Coupon) error {
	return s.repo.UpdateCoupon(ctx, c)
}

func (s *Service) DeleteCoupon(ctx context.Context, id int64) error {
	return s.repo.DeleteCoupon(ctx, id)
}

func (s *Service) getCoupon(ctx context.Context, code string) (*order_domain.Coupon, error) {
	return s.repo.GetCouponByCode(ctx, code)
}

func (s *Service) isCouponValid(c *order_domain.Coupon, subtotal decimal.Decimal) bool {
	if !c.Active {
		return false
	}
	now := time.Now()
	if now.Before(c.ValidFrom) || now.After(c.ValidUntil) {
		return false
	}
	if c.MinimumOrderAmount != nil && subtotal.LessThan(*c.MinimumOrderAmount) {
		return false
	}
	if c.UsageLimit != nil && c.UsedCount >= *c.UsageLimit {
		return false
	}
	return true
}

func (s *Service) calculateDiscount(c *order_domain.Coupon, subtotal decimal.Decimal) decimal.Decimal {
	switch c.DiscountType {
	case "PERCENTAGE":
		discount := subtotal.Mul(c.DiscountValue).Div(decimal.NewFromInt(100))
		if c.MaximumDiscountAmount != nil && discount.GreaterThan(*c.MaximumDiscountAmount) {
			return *c.MaximumDiscountAmount
		}
		return discount
	case "FLAT":
		return c.DiscountValue
	}
	return decimal.Zero
}

func (s *Service) publishEvent(ctx context.Context, eventType string, payload interface{}) error {
	data, _ := json.Marshal(payload)
	return s.kafka.Write(ctx, []byte(eventType), data)
}

func (s *Service) buildOrderResponse(o *order_domain.Order) *order_domain.OrderResponse {
	return &order_domain.OrderResponse{
		Order: o,
	}
}

func (s *Service) UpdateOrderStatus(ctx context.Context, id int64, status order_domain.OrderStatus) error {
	o, err := s.repo.GetOrderByID(ctx, id)
	if err != nil {
		return err
	}
	if o == nil {
		return fmt.Errorf("order not found")
	}

	o.Status = status
	if status == order_domain.OrderStatusDelivered {
		now := time.Now()
		o.DeliveredAt = &now
	}

	if err := s.repo.UpdateOrder(ctx, o); err != nil {
		return err
	}

	// Publish event
	event := OrderStatusChangedEvent{
		OrderID:  id,
		OldStatus: string(o.Status),
		NewStatus: string(status),
	}
	s.publishEvent(ctx, "order.status_changed", event)

	return nil
}

func (s *Service) GetCartItems(ctx context.Context, customerID int64) ([]*order_domain.CartItem, error) {
	cart, err := s.repo.GetCart(ctx, customerID)
	if err != nil || cart == nil {
		return nil, nil
	}
	return s.repo.GetCartItems(ctx, cart.ID)
}

type UpdateOrderRequest struct {
	Status              *string          `json:"status"`
	SpecialInstructions *string          `json:"special_instructions"`
	ScheduledAt         *time.Time       `json:"scheduled_at"`
	DeliveryAddressID   *int64           `json:"delivery_address_id"`
	TipAmount           *decimal.Decimal `json:"tip_amount"`
}

type OrderCreatedEvent struct {
	OrderID        int64                       `json:"order_id"`
	CustomerID     int64                       `json:"customer_id"`
	RestaurantID   int64                       `json:"restaurant_id"`
	TotalAmount    decimal.Decimal             `json:"total_amount"`
	OrderNumber    string                      `json:"order_number"`
	Items          []order_domain.OrderItemRequest `json:"items"`
	ScheduledAt    *time.Time                  `json:"scheduled_at,omitempty"`
	FulfillmentType order_domain.FulfillmentType `json:"fulfillment_type"`
}

type OrderStatusChangedEvent struct {
	OrderID   int64  `json:"order_id"`
	OldStatus string `json:"old_status"`
	NewStatus string `json:"new_status"`
}

func (s *Service) CreateGiftCard(ctx context.Context, g *order_domain.GiftCard) (*order_domain.GiftCard, error) {
	g.ID = 0 // Will be set by DB
	g.Code = generateGiftCardCode()
	g.Status = "ACTIVE"
	g.CreatedAt = time.Now()
	g.UpdatedAt = time.Now()
	return s.repo.CreateGiftCard(ctx, g)
}

func generateGiftCardCode() string {
	return fmt.Sprintf("GC-%d-%s", time.Now().Unix(), uuid.New().String()[:8])
}

func (s *Service) GetGiftCard(ctx context.Context, code string) (*order_domain.GiftCard, error) {
	return s.repo.GetGiftCardByCode(ctx, code)
}

func (s *Service) RedeemGiftCard(ctx context.Context, code string, customerID int64) (*order_domain.GiftCard, error) {
	return s.repo.RedeemGiftCard(ctx, code, customerID)
}

func (s *Service) CreateSubscriptionPlan(ctx context.Context, p *order_domain.SubscriptionPlan) (*order_domain.SubscriptionPlan, error) {
	return s.repo.CreateSubscriptionPlan(ctx, p)
}

func (s *Service) ListSubscriptionPlans(ctx context.Context, userID int64) ([]*order_domain.SubscriptionPlan, error) {
	return s.repo.ListSubscriptionPlans(ctx, userID)
}

func (s *Service) GetSubscriptionPlan(ctx context.Context, id int64) (*order_domain.SubscriptionPlan, error) {
	return s.repo.GetSubscriptionPlan(ctx, id)
}

func (s *Service) UpdateSubscriptionPlan(ctx context.Context, p *order_domain.SubscriptionPlan) error {
	return s.repo.UpdateSubscriptionPlan(ctx, p)
}

func (s *Service) PauseSubscriptionPlan(ctx context.Context, id int64) error {
	p, err := s.repo.GetSubscriptionPlan(ctx, id)
	if err != nil {
		return err
	}
	if p == nil {
		return fmt.Errorf("plan not found")
	}

	p.Status = "PAUSED"
	return s.repo.UpdateSubscriptionPlan(ctx, p)
}

func (s *Service) ResumeSubscriptionPlan(ctx context.Context, id int64) error {
	p, err := s.repo.GetSubscriptionPlan(ctx, id)
	if err != nil {
		return err
	}
	if p == nil {
		return fmt.Errorf("plan not found")
	}

	p.Status = "ACTIVE"
	return s.repo.UpdateSubscriptionPlan(ctx, p)
}

func (s *Service) CancelSubscriptionPlan(ctx context.Context, id int64) error {
	p, err := s.repo.GetSubscriptionPlan(ctx, id)
	if err != nil {
		return err
	}
	if p == nil {
		return fmt.Errorf("plan not found")
	}

	p.Status = "CANCELLED"
	return s.repo.UpdateSubscriptionPlan(ctx, p)
}

func (s *Service) ListSubscriptionDeliveries(ctx context.Context, planID int64) ([]*order_domain.SubscriptionDelivery, error) {
	return s.repo.GetSubscriptionDeliveries(ctx, planID)
}

func (s *Service) CreateSubscriptionDelivery(ctx context.Context, d *order_domain.SubscriptionDelivery) (*order_domain.SubscriptionDelivery, error) {
	return s.repo.CreateSubscriptionDelivery(ctx, d)
}

func (s *Service) CreateGroupOrder(ctx context.Context, g *order_domain.GroupOrder) (*order_domain.GroupOrder, error) {
	g.ID = 0 // Will be set by DB
	g.Status = "ACTIVE"
	g.CreatedAt = time.Now()
	g.UpdatedAt = time.Now()
	return s.repo.CreateGroupOrder(ctx, g)
}

func (s *Service) GetGroupOrder(ctx context.Context, id int64) (*order_domain.GroupOrder, error) {
	return s.repo.GetGroupOrder(ctx, id)
}

func (s *Service) UpdateGroupOrder(ctx context.Context, g *order_domain.GroupOrder) error {
	return s.repo.UpdateGroupOrder(ctx, g)
}

func (s *Service) AddGroupOrderMember(ctx context.Context, m *order_domain.GroupOrderMember) (*order_domain.GroupOrderMember, error) {
	return s.repo.CreateGroupOrderMember(ctx, m)
}

func (s *Service) ListGroupOrderMembers(ctx context.Context, groupOrderID int64) ([]*order_domain.GroupOrderMember, error) {
	return s.repo.GetGroupOrderMembers(ctx, groupOrderID)
}

func (s *Service) UpdateGroupOrderMember(ctx context.Context, m *order_domain.GroupOrderMember) error {
	return s.repo.UpdateGroupOrderMember(ctx, m)
}

func (s *Service) PlaceGroupOrder(ctx context.Context, groupOrderID int64) error {
	return s.repo.PlaceGroupOrder(ctx, groupOrderID)
}

func (s *Service) CancelGroupOrder(ctx context.Context, groupOrderID int64) error {
	g, err := s.repo.GetGroupOrder(ctx, groupOrderID)
	if err != nil {
		return err
	}
	if g == nil {
		return fmt.Errorf("group order not found")
	}

	g.Status = "CANCELLED"
	return s.repo.UpdateGroupOrder(ctx, g)
}

func (s *Service) GetGroupOrderMember(ctx context.Context, id int64) (*order_domain.GroupOrderMember, error) {
	return s.repo.GetGroupOrderMember(ctx, id)
}

// ============================================================================
// Gift Orders
// ============================================================================

func (s *Service) CreateGiftOrder(ctx context.Context, g *order_domain.GiftOrder) (*order_domain.GiftOrder, error) {
	g.CreatedAt = time.Now()
	g.UpdatedAt = time.Now()
	return s.repo.CreateGiftOrder(ctx, g)
}

func (s *Service) GetGiftOrder(ctx context.Context, id int64) (*order_domain.GiftOrder, error) {
	return s.repo.GetGiftOrder(ctx, id)
}

func (s *Service) UpdateGiftOrder(ctx context.Context, g *order_domain.GiftOrder) error {
	g.UpdatedAt = time.Now()
	return s.repo.UpdateGiftOrder(ctx, g)
}

func (s *Service) ListGiftOrders(ctx context.Context, customerID int64) ([]*order_domain.GiftOrder, error) {
	return s.repo.ListGiftOrders(ctx, customerID)
}

// ============================================================================
// Scheduled Orders
// ============================================================================

func (s *Service) CreateScheduledOrder(ctx context.Context, o *order_domain.ScheduledOrder) (*order_domain.ScheduledOrder, error) {
	o.CreatedAt = time.Now()
	o.UpdatedAt = time.Now()
	return s.repo.CreateScheduledOrder(ctx, o)
}

func (s *Service) GetScheduledOrder(ctx context.Context, id uuid.UUID) (*order_domain.ScheduledOrder, error) {
	return s.repo.GetScheduledOrder(ctx, id)
}

func (s *Service) UpdateScheduledOrder(ctx context.Context, o *order_domain.ScheduledOrder) error {
	o.UpdatedAt = time.Now()
	return s.repo.UpdateScheduledOrder(ctx, o)
}

func (s *Service) ListScheduledOrders(ctx context.Context, customerID int64) ([]*order_domain.ScheduledOrder, error) {
	return s.repo.ListScheduledOrders(ctx, customerID)
}

func (s *Service) ProcessScheduledOrders(ctx context.Context) error {
	// This would be called by a scheduler (e.g., cron job)
	scheduledOrders, err := s.repo.GetDueScheduledOrders(ctx)
	if err != nil {
		return err
	}

	for _, so := range scheduledOrders {
		// Create the actual order from the scheduled order
		orderReq := &order_domain.OrderCreateRequest{
			CustomerID:         so.CustomerID,
			RestaurantID:       so.RestaurantID,
			IdempotencyKey:     fmt.Sprintf("scheduled:%s:%d", so.ID.String(), time.Now().Unix()),
			Items:              so.Items,
			FulfillmentType:    so.FulfillmentType,
			ScheduledAt:        so.ScheduledAt,
			DeliveryAddressID:  so.DeliveryAddressID,
			SpecialInstructions: so.SpecialInstructions,
		}

		_, err := s.CreateOrder(ctx, orderReq)
		if err != nil {
			// Log error but continue with other scheduled orders
			fmt.Printf("Failed to create order from scheduled order %s: %v\n", so.ID.String(), err)
			continue
		}

		// Mark scheduled order as processed
		so.Status = "PROCESSED"
		s.repo.UpdateScheduledOrder(ctx, so)
	}

	return nil
}

// ============================================================================
// Order Reorder
// ============================================================================

func (s *Service) Reorder(ctx context.Context, orderID int64, customerID int64, idempotencyKey string) (*order_domain.OrderResponse, error) {
	// Get the original order
	originalOrder, err := s.repo.GetOrderByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if originalOrder == nil {
		return nil, fmt.Errorf("order not found")
	}

	// Verify ownership
	if originalOrder.CustomerID != customerID {
		return nil, fmt.Errorf("order does not belong to customer")
	}

	// Get order items
	items, err := s.repo.GetOrderItems(ctx, orderID)
	if err != nil {
		return nil, err
	}

	// Convert to order item requests
	var itemReqs []order_domain.OrderItemRequest
	for _, item := range items {
		itemReqs = append(itemReqs, order_domain.OrderItemRequest{
			MenuItemID:           item.MenuItemID,
			ItemName:             item.ItemName,
			UnitPrice:            item.UnitPrice,
			Quantity:             item.Quantity,
			SpecialInstructions:  item.SpecialInstructions,
		})
	}

	// Create new order request
	orderReq := &order_domain.OrderCreateRequest{
		CustomerID:         customerID,
		RestaurantID:       originalOrder.RestaurantID,
		Items:              itemReqs,
		FulfillmentType:    originalOrder.FulfillmentType,
		DeliveryAddressID:  originalOrder.DeliveryAddressID,
		SpecialInstructions: originalOrder.SpecialInstructions,
		IdempotencyKey:     idempotencyKey,
	}

	// Create the new order
	return s.CreateOrder(ctx, orderReq)
}

// ReorderFromHistory allows reordering from order history with modifications
func (s *Service) ReorderWithModifications(ctx context.Context, orderID int64, customerID int64, idempotencyKey string, modifications *ReorderModifications) (*order_domain.OrderResponse, error) {
	originalOrder, err := s.repo.GetOrderByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if originalOrder == nil {
		return nil, fmt.Errorf("order not found")
	}

	if originalOrder.CustomerID != customerID {
		return nil, fmt.Errorf("order does not belong to customer")
	}

	items, err := s.repo.GetOrderItems(ctx, orderID)
	if err != nil {
		return nil, err
	}

	var itemReqs []order_domain.OrderItemRequest
	for _, item := range items {
		itemReqs = append(itemReqs, order_domain.OrderItemRequest{
			MenuItemID:           item.MenuItemID,
			ItemName:             item.ItemName,
			UnitPrice:            item.UnitPrice,
			Quantity:             item.Quantity,
			SpecialInstructions:  item.SpecialInstructions,
		})
	}

	// Apply modifications if provided
	if modifications != nil {
		// Handle item quantity changes
		if modifications.ItemQuantityChanges != nil {
			for _, change := range modifications.ItemQuantityChanges {
				for i := range itemReqs {
					if itemReqs[i].MenuItemID == change.MenuItemID {
						itemReqs[i].Quantity = change.NewQuantity
						break
					}
				}
			}
		}
		// Handle item removals
		if modifications.RemoveItemIDs != nil {
			newItems := make([]order_domain.OrderItemRequest, 0)
			for _, item := range itemReqs {
				found := false
				for _, removeID := range modifications.RemoveItemIDs {
					if item.MenuItemID == removeID {
						found = true
						break
					}
				}
				if !found {
					newItems = append(newItems, item)
				}
			}
			itemReqs = newItems
		}
		// Handle item additions
		if modifications.AddItems != nil {
			for _, newItem := range modifications.AddItems {
				itemReqs = append(itemReqs, order_domain.OrderItemRequest{
					MenuItemID:          newItem.MenuItemID,
					ItemName:            newItem.ItemName,
					UnitPrice:           newItem.UnitPrice,
					Quantity:            newItem.Quantity,
					SpecialInstructions: newItem.SpecialInstructions,
				})
			}
		}
	}

	orderReq := &order_domain.OrderCreateRequest{
		CustomerID:          customerID,
		RestaurantID:        originalOrder.RestaurantID,
		Items:               itemReqs,
		FulfillmentType:     originalOrder.FulfillmentType,
		DeliveryAddressID:   modifications.DeliveryAddressID,
		SpecialInstructions: "",
		IdempotencyKey:      idempotencyKey,
	}
	if modifications.SpecialInstructions != nil {
		orderReq.SpecialInstructions = *modifications.SpecialInstructions
	}

	return s.CreateOrder(ctx, orderReq)
}

type ReorderModifications struct {
	DeliveryAddressID     *int64
	SpecialInstructions   *string
	ItemQuantityChanges   []ItemQuantityChange
	RemoveItemIDs         []int64
	AddItems              []order_domain.OrderItemRequest
}

type ItemQuantityChange struct {
	MenuItemID int64
	NewQuantity int
}

// ============================================================================
// Gift Orders (Additional Methods)
// ============================================================================

func (s *Service) GetGiftCardByCode(ctx context.Context, code string) (*order_domain.GiftCard, error) {
	return s.repo.GetGiftCardByCode(ctx, code)
}

// ============================================================================
// Subscription Plans (Additional Methods)
// ============================================================================

func (s *Service) GetNextDelivery(ctx context.Context, planID int64) (*order_domain.SubscriptionDelivery, error) {
	deliveries, err := s.repo.GetSubscriptionDeliveries(ctx, planID)
	if err != nil {
		return nil, err
	}
	for _, d := range deliveries {
		if d.Status == "PENDING" && (d.ScheduledDate.After(time.Now()) || d.ScheduledDate.Equal(time.Now())) {
			return d, nil
		}
	}
	return nil, fmt.Errorf("no pending delivery found")
}

func (s *Service) ProcessSubscriptionDeliveries(ctx context.Context) error {
	plans, err := s.repo.ListSubscriptionPlans(ctx, 0) // 0 means all
	if err != nil {
		return err
	}

	for _, plan := range plans {
		if plan.Status != "ACTIVE" {
			continue
		}

		nextDelivery, err := s.GetNextDelivery(ctx, plan.ID)
		if err != nil {
			continue
		}

		if nextDelivery.ScheduledDate.Before(time.Now()) || nextDelivery.ScheduledDate.Equal(time.Now()) {
			// Parse items from JSON
			var items []order_domain.SubscriptionItemRequest
			if plan.ItemsJSON != "" {
				if err := json.Unmarshal([]byte(plan.ItemsJSON), &items); err != nil {
					fmt.Printf("Failed to parse subscription plan items: %v\n", err)
					continue
				}
			}

			// Convert to order item requests
			var itemReqs []order_domain.OrderItemRequest
			for _, item := range items {
				itemReqs = append(itemReqs, order_domain.OrderItemRequest{
					MenuItemID: item.MenuItemID,
					Quantity:   item.Quantity,
				})
			}

			if len(itemReqs) == 0 {
				continue
			}

			// Create the order for this delivery
			orderReq := &order_domain.OrderCreateRequest{
				CustomerID:         plan.UserID,
				RestaurantID:       plan.RestaurantID,
				IdempotencyKey:     fmt.Sprintf("subscription:%d:%d", plan.ID, time.Now().Unix()),
				Items:              itemReqs,
				FulfillmentType:    "DELIVERY", // Default to delivery
				ScheduledAt:        &nextDelivery.ScheduledDate,
				DeliveryAddressID:  &plan.DeliveryAddressID,
				SpecialInstructions: "",
			}

			resp, err := s.CreateOrder(ctx, orderReq)
			if err != nil {
				fmt.Printf("Failed to create order from subscription plan %d: %v\n", plan.ID, err)
				continue
			}

			// Mark delivery as processed
			nextDelivery.Status = "PROCESSED"
			nextDelivery.OrderID = &resp.Order.ID
			s.repo.UpdateSubscriptionDelivery(ctx, nextDelivery)
		}
	}

	return nil
}

// ============================================================================
// Order Timeline/Events

func (s *Service) AddOrderTimelineEvent(ctx context.Context, e *order_domain.OrderTimelineEvent) (*order_domain.OrderTimelineEvent, error) {
	e.CreatedAt = time.Now()
	return s.repo.CreateOrderTimelineEvent(ctx, e)
}

func (s *Service) GetOrderTimeline(ctx context.Context, orderID int64) ([]*order_domain.OrderTimelineEvent, error) {
	return s.repo.GetOrderTimeline(ctx, orderID)
}

// ============================================================================
// Saga/Outbox Integration
// ============================================================================

func (s *Service) CreateOrderWithSaga(ctx context.Context, req *order_domain.OrderCreateRequest) (*order_domain.OrderResponse, error) {
	// This method creates an order and initiates the saga orchestration
	// The saga will handle: order creation -> payment -> delivery assignment
	
	// Create order first
	resp, err := s.CreateOrder(ctx, req)
	if err != nil {
		return nil, err
	}

	// Publish order created event to trigger saga
	event := OrderCreatedEvent{
		OrderID:        resp.Order.ID,
		CustomerID:     req.CustomerID,
		RestaurantID:   req.RestaurantID,
		TotalAmount:    resp.Order.TotalAmount,
		OrderNumber:    resp.Order.OrderNumber,
		Items:          req.Items,
		ScheduledAt:    req.ScheduledAt,
		FulfillmentType: req.FulfillmentType,
	}
	s.publishEvent(ctx, "order.created", event)

	return resp, nil
}

func (s *Service) CompensateOrder(ctx context.Context, orderID int64, reason string) error {
	// Compensation logic for saga rollback
	// 1. Cancel order
	// 2. Refund payment if needed
	// 3. Cancel delivery assignment if exists
	
	o, err := s.repo.GetOrderByID(ctx, orderID)
	if err != nil {
		return err
	}
	if o == nil {
		return fmt.Errorf("order not found")
	}

	// Cancel order
	o.Status = order_domain.OrderStatusCancelled
	o.CancellationReason = reason
	o.CancelledBy = "SAGA_COMPENSATION"
	if err := s.repo.UpdateOrder(ctx, o); err != nil {
		return err
	}

	// Publish compensation event
	event := map[string]interface{}{
		"order_id":   orderID,
		"reason":     reason,
		"compensated_by": "SAGA",
		"timestamp": time.Now().UTC(),
	}
	s.publishEvent(ctx, "order.compensated", event)

	return nil
}

// ============================================================================
// Order Invoice
// ============================================================================

func (s *Service) GenerateInvoice(ctx context.Context, orderID int64) (*order_domain.OrderInvoice, error) {
	o, err := s.repo.GetOrderByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if o == nil {
		return nil, fmt.Errorf("order not found")
	}

	invoice := &order_domain.OrderInvoice{
		OrderID:       orderID,
		InvoiceNumber: fmt.Sprintf("INV-%d-%d", orderID, time.Now().Unix()),
		Subtotal:      o.Subtotal,
		DeliveryFee:   o.DeliveryFee,
		TaxAmount:     o.TaxAmount,
		CGSTAmount:    o.TaxAmount.Div(decimal.NewFromInt(2)),
		SGSTAmount:    o.TaxAmount.Div(decimal.NewFromInt(2)),
		DiscountAmount: o.DiscountAmount,
		TotalAmount:   o.TotalAmount,
		RestaurantGSTIN: "", // Would be fetched from restaurant
		IssuedAt:      time.Now(),
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if _, err := s.repo.CreateOrderInvoice(ctx, invoice); err != nil {
		return nil, err
	}

	return invoice, nil
}

func (s *Service) GetInvoice(ctx context.Context, orderID int64) (*order_domain.OrderInvoice, error) {
	return s.repo.GetOrderInvoice(ctx, orderID)
}

// ============================================================================
// Order ETA
// ============================================================================

func (s *Service) CalculateETA(ctx context.Context, orderID int64) (*order_domain.OrderETA, error) {
	o, err := s.repo.GetOrderByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if o == nil {
		return nil, fmt.Errorf("order not found")
	}

	// This would integrate with the ETA service
	// For now, return a basic ETA
	eta := &order_domain.OrderETA{
		OrderID:       orderID,
		ETAMinutes:    30,
		ConfidenceLow: 25,
		ConfidenceHigh: 35,
		CalculatedAt:  time.Now(),
		Factors:       "preparation:15,delivery:15,traffic:1.0,surge:1.0",
	}

	if _, err := s.repo.CreateOrderETA(ctx, eta); err != nil {
		return nil, err
	}

	return eta, nil
}

func (s *Service) GetOrderETA(ctx context.Context, orderID int64) (*order_domain.OrderETA, error) {
	return s.repo.GetOrderETA(ctx, orderID)
}

// ============================================================================
// Delivery Proof
// ============================================================================

func (s *Service) CreateDeliveryProof(ctx context.Context, dp *order_domain.OrderDeliveryProof) (*order_domain.OrderDeliveryProof, error) {
	dp.CreatedAt = time.Now()
	dp.UpdatedAt = time.Now()
	dp.Status = "PENDING"
	return s.repo.CreateOrderDeliveryProof(ctx, dp)
}

func (s *Service) GetDeliveryProof(ctx context.Context, orderID int64) (*order_domain.OrderDeliveryProof, error) {
	return s.repo.GetDeliveryProofByOrderID(ctx, orderID)
}

func (s *Service) VerifyDeliveryProof(ctx context.Context, orderID int64, otpCode string) error {
	dp, err := s.repo.GetDeliveryProofByOrderID(ctx, orderID)
	if err != nil {
		return err
	}
	if dp == nil {
		return fmt.Errorf("delivery proof not found")
	}

	if dp.OTPCodeHash != hashOTP(otpCode) {
		dp.OTPAttempts++
		if dp.OTPAttempts >= 3 {
			dp.Status = "FAILED"
		}
		// s.repo.UpdateOrderDeliveryProof(ctx, dp) // Not implemented in interface
		return fmt.Errorf("invalid OTP")
	}

	dp.Status = "VERIFIED"
	verifiedAt := time.Now()
	dp.VerifiedAt = &verifiedAt
	// s.repo.UpdateOrderDeliveryProof(ctx, dp) // Not implemented in interface
	return nil
}

func hashOTP(otp string) string {
	// Simple hash for OTP - in production use proper hashing
	return fmt.Sprintf("%x", []byte(otp))
}