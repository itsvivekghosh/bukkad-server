package order

import (
	"context"
	"fmt"
	json "github.com/goccy/go-json"
	"math"
	"sync"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	order_repo "github.com/bhukkad/commerce/internal/repository/order"
	"github.com/bhukkad/commerce/pkg/kafka"
	"github.com/bhukkad/commerce/pkg/redis"
	"github.com/google/uuid"
)

// CircuitBreakerState mirrors the package-level state for the service layer
type CircuitBreakerState int

const (
	CircuitBreakerClosed CircuitBreakerState = iota
	CircuitBreakerOpen
	CircuitBreakerHalfOpen
)

// CircuitBreaker implements a simple circuit breaker pattern for service-level dependencies
type CircuitBreaker struct {
	mu            sync.RWMutex
	state         CircuitBreakerState
	failures      int
	maxFailures   int
	timeout       time.Duration
	lastFailure   time.Time
	halfOpenCalls int
}

func NewCircuitBreaker(maxFailures int, timeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		state:       CircuitBreakerClosed,
		maxFailures: maxFailures,
		timeout:     timeout,
	}
}

func (cb *CircuitBreaker) Allow() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case CircuitBreakerClosed:
		return true
	case CircuitBreakerOpen:
		if time.Since(cb.lastFailure) > cb.timeout {
			cb.state = CircuitBreakerHalfOpen
			cb.halfOpenCalls = 0
			return true
		}
		return false
	case CircuitBreakerHalfOpen:
		cb.halfOpenCalls++
		return cb.halfOpenCalls <= 1
	}
	return false
}

func (cb *CircuitBreaker) RecordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if cb.state == CircuitBreakerHalfOpen {
		cb.state = CircuitBreakerClosed
		cb.failures = 0
	}
}

func (cb *CircuitBreaker) RecordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failures++
	cb.lastFailure = time.Now()

	if cb.state == CircuitBreakerHalfOpen {
		cb.state = CircuitBreakerOpen
		return
	}

	if cb.failures >= cb.maxFailures {
		cb.state = CircuitBreakerOpen
	}
}

// Bulkhead limits concurrent executions of a dependency
type Bulkhead struct {
	semaphore chan struct{}
	queue     chan func()
	done      chan struct{}
	once      sync.Once
}

func NewBulkhead(maxConcurrent, maxQueue int) *Bulkhead {
	if maxConcurrent <= 0 {
		maxConcurrent = 100
	}
	if maxQueue <= 0 {
		maxQueue = 1000
	}

	b := &Bulkhead{
		semaphore: make(chan struct{}, maxConcurrent),
		queue:     make(chan func(), maxQueue),
		done:      make(chan struct{}),
	}

	for i := 0; i < maxConcurrent; i++ {
		go b.worker()
	}

	return b
}

func (b *Bulkhead) worker() {
	for fn := range b.queue {
		b.semaphore <- struct{}{}
		fn()
		<-b.semaphore
	}
}

func (b *Bulkhead) Execute(ctx context.Context, fn func() error) error {
	done := make(chan error, 1)

	select {
	case b.queue <- func() { done <- fn() }:
		return <-done
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (b *Bulkhead) Close() {
	b.once.Do(func() {
		close(b.queue)
		close(b.done)
	})
}

type Service struct {
	repo          order_repo.RepositoryInterface
	kafka         kafka.ProducerInterface
	redis         redis.ClientInterface
	logger        *zerolog.Logger
	kafkaCB       *CircuitBreaker
	redisCB       *CircuitBreaker
	dbCB          *CircuitBreaker
	kafkaBulkhead *Bulkhead
	redisBulkhead *Bulkhead
	dbBulkhead    *Bulkhead
}

func NewService(repo order_repo.RepositoryInterface, kafkaProducer kafka.ProducerInterface, redisClient redis.ClientInterface) *Service {
	return &Service{
		repo:          repo,
		kafka:         kafkaProducer,
		redis:         redisClient,
		kafkaCB:       NewCircuitBreaker(5, 30*time.Second),
		redisCB:       NewCircuitBreaker(5, 30*time.Second),
		dbCB:          NewCircuitBreaker(10, 30*time.Second),
		kafkaBulkhead: NewBulkhead(50, 500),
		redisBulkhead: NewBulkhead(100, 1000),
		dbBulkhead:    NewBulkhead(150, 1500),
	}
}

func (s *Service) CreateOrder(ctx context.Context, req *order_domain.OrderCreateRequest) (*order_domain.OrderResponse, error) {
	// Validate optional catalog restaurant UUID (dual-identity write).
	var restaurantUUIDPtr *string
	if req.RestaurantUUID != "" {
		if _, err := uuid.Parse(req.RestaurantUUID); err != nil {
			return nil, fmt.Errorf("invalid restaurant_uuid: %w", err)
		}
		u := req.RestaurantUUID
		restaurantUUIDPtr = &u
	}

	// Check idempotency with circuit breaker protection
	idempotencyKey := fmt.Sprintf("order:create:%s", req.IdempotencyKey)
	existing, err := s.redis.GetWithCircuitBreaker(ctx, idempotencyKey)
	if err != nil {
		log.Error().Err(err).Str("idempotency_key", idempotencyKey).Msg("idempotency check failed")
	} else if existing != nil {
		val, resErr := existing.Result()
		if resErr == nil && val != "" {
			var resp order_domain.OrderResponse
			if unmarshalErr := json.Unmarshal([]byte(val), &resp); unmarshalErr == nil {
				log.Debug().Str("idempotency_key", idempotencyKey).Int64("order_id", resp.ID).Msg("returning cached order response")
				return &resp, nil
			}
		}
	}

	// Generate order number
	orderNumber := fmt.Sprintf("ORD-%d-%s", time.Now().Unix(), uuid.New().String()[:8])

	// Calculate totals
	var subtotal float64
	for _, item := range req.Items {
		subtotal += item.UnitPrice * float64(item.Quantity)
	}

	// Apply coupon if provided
	var discountAmount float64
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
	deliveryFee := float64(0)
	if subtotal < 299 {
		deliveryFee = 30.0
	}

	taxAmount := subtotal * 0.18 // 18% GST
	totalAmount := subtotal + deliveryFee + taxAmount - discountAmount - req.WalletAmountUsed + req.TipAmount

	// Create order
	o := &order_domain.Order{
		CustomerID:          req.CustomerID,
		RestaurantID:        req.RestaurantID,
		RestaurantUUID:      restaurantUUIDPtr,
		Status:              order_domain.OrderStatusCreated,
		TotalAmount:         totalAmount,
		Currency:            "INR",
		OrderNumber:         orderNumber,
		Subtotal:            subtotal,
		DeliveryFee:         deliveryFee,
		TaxAmount:           taxAmount,
		DiscountAmount:      discountAmount,
		WalletAmountUsed:    req.WalletAmountUsed,
		FulfillmentType:     req.FulfillmentType,
		TipAmount:           req.TipAmount,
		DeliveryAddressID:   req.DeliveryAddressID,
		SpecialInstructions: req.SpecialInstructions,
		ScheduledAt:         req.ScheduledAt,
		DeviceID:            req.DeviceID,
		GuestPhone:          req.GuestPhone,
		GiftMessage:         req.GiftMessage,
		RecipientName:       req.RecipientName,
		RecipientPhone:      req.RecipientPhone,
		CouponID:            couponID,
		Version:             1,
	}

	createdOrder, err := s.repo.CreateOrder(ctx, o)
	if err != nil {
		return nil, fmt.Errorf("create order: %w", err)
	}

	// Create order items
	for _, itemReq := range req.Items {
		item := &order_domain.OrderItem{
			OrderID:             createdOrder.ID,
			MenuItemID:          itemReq.MenuItemID,
			ItemName:            itemReq.ItemName,
			UnitPrice:           itemReq.UnitPrice,
			Quantity:            itemReq.Quantity,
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

	// Publish order created event with circuit breaker and bulkhead protection
	event := OrderCreatedEvent{
		OrderID:         createdOrder.ID,
		CustomerID:      req.CustomerID,
		RestaurantID:    req.RestaurantID,
		TotalAmount:     totalAmount,
		OrderNumber:     orderNumber,
		Items:           req.Items,
		ScheduledAt:     req.ScheduledAt,
		FulfillmentType: req.FulfillmentType,
	}
	publishErr := s.kafkaBulkhead.Execute(ctx, func() error {
		return s.publishEvent(ctx, "order.created", event)
	})
	if publishErr != nil {
		log.Error().Err(publishErr).Int64("order_id", createdOrder.ID).Str("order_number", orderNumber).Msg("failed to publish order.created event (bulkhead/circuit breaker)")
	}

	resp := s.buildOrderResponse(createdOrder)
	respJSON, marshalErr := json.Marshal(resp)
	if marshalErr != nil {
		log.Error().Err(marshalErr).Int64("order_id", createdOrder.ID).Msg("failed to marshal order response")
		return nil, fmt.Errorf("marshal order response: %w", marshalErr)
	}
	if _, setErr := s.redis.SetWithCircuitBreaker(ctx, idempotencyKey, respJSON, 24*time.Hour); setErr != nil {
		log.Warn().Err(setErr).Int64("order_id", createdOrder.ID).Str("idempotency_key", idempotencyKey).Msg("failed to cache order response in redis")
	}

	log.Info().Int64("order_id", createdOrder.ID).Str("order_number", orderNumber).Str("customer_id", fmt.Sprintf("%d", req.CustomerID)).Str("restaurant_id", fmt.Sprintf("%d", req.RestaurantID)).Float64("total_amount", totalAmount).Msg("order created successfully")

	return resp, nil
}

func (s *Service) GetOrder(ctx context.Context, id int64) (*order_domain.OrderResponse, error) {
	o, items, err := s.repo.GetOrderWithItems(ctx, id)
	if err != nil {
		return nil, err
	}
	if o == nil {
		return nil, fmt.Errorf("order not found")
	}

	timeline, err := s.repo.GetOrderTimeline(ctx, id)
	if err != nil {
		return nil, err
	}

	payments, err := s.repo.GetPaymentsByOrderID(ctx, id)
	if err != nil {
		return nil, err
	}

	return s.buildOrderResponseWithItems(o, items, timeline, payments), nil
}

// GetOrderWithItems fetches a single order and its items in one JOIN query (no N+1).
func (s *Service) GetOrderWithItems(ctx context.Context, id int64) (*order_domain.Order, []*order_domain.OrderItem, error) {
	return s.repo.GetOrderWithItems(ctx, id)
}

// ListOrdersByCustomerOptimized lists a customer's orders using the optimized
// customer_id + created_at access path backed by a composite index.
func (s *Service) ListOrdersByCustomerOptimized(ctx context.Context, customerID int64, offset, limit int) ([]*order_domain.OrderResponse, error) {
	orders, err := s.repo.ListOrdersByCustomerOptimized(ctx, customerID, offset, limit)
	if err != nil {
		return nil, err
	}

	responses := make([]*order_domain.OrderResponse, len(orders))
	for i, o := range orders {
		responses[i] = s.buildOrderResponse(o)
	}
	return responses, nil
}

func (s *Service) GetOrderByNumber(ctx context.Context, orderNumber string) (*order_domain.OrderResponse, error) {
	o, err := s.repo.GetOrderByNumber(ctx, orderNumber)
	if err != nil {
		return nil, err
	}
	if o == nil {
		return nil, fmt.Errorf("order not found")
	}
	return s.GetOrder(ctx, o.ID)
}

func (s *Service) UpdateOrderStatus(ctx context.Context, id int64, status order_domain.OrderStatus) error {
	return s.repo.UpdateOrderStatus(ctx, id, status)
}

func (s *Service) CancelOrder(ctx context.Context, id int64, reason string, cancelledBy string) error {
	o, err := s.repo.GetOrderByID(ctx, id)
	if err != nil {
		return err
	}
	if o == nil {
		return fmt.Errorf("order not found")
	}

	if !o.CanCancel() {
		return fmt.Errorf("order cannot be cancelled in current status: %s", o.Status)
	}

	o.Status = order_domain.OrderStatusCancelled
	o.CancellationReason = reason
	o.CancelledBy = cancelledBy

	if err := s.repo.UpdateOrder(ctx, o); err != nil {
		return err
	}

	event := OrderCancelledEvent{
		OrderID:      o.ID,
		CustomerID:   o.CustomerID,
		RestaurantID: o.RestaurantID,
		Reason:       reason,
		CancelledBy:  cancelledBy,
		RefundAmount: o.TotalAmount,
	}
	if err := s.kafkaBulkhead.Execute(ctx, func() error {
		return s.publishEvent(ctx, "order.cancelled", event)
	}); err != nil {
		log.Error().Err(err).Int64("order_id", o.ID).Msg("failed to publish order.cancelled event")
	}

	return nil
}

func (s *Service) ListOrders(ctx context.Context, filter order_domain.OrderFilter) ([]*order_domain.OrderResponse, error) {
	orders, err := s.repo.ListOrders(ctx, filter)
	if err != nil {
		return nil, err
	}

	responses := make([]*order_domain.OrderResponse, len(orders))
	for i, o := range orders {
		responses[i] = s.buildOrderResponse(o)
	}
	return responses, nil
}

func (s *Service) GetCustomerOrders(ctx context.Context, customerID int64, filter order_domain.OrderFilter) ([]*order_domain.OrderResponse, error) {
	filter.CustomerID = &customerID
	return s.ListOrders(ctx, filter)
}

func (s *Service) GetRestaurantOrders(ctx context.Context, restaurantID int64, filter order_domain.OrderFilter) ([]*order_domain.OrderResponse, error) {
	filter.RestaurantID = &restaurantID
	return s.ListOrders(ctx, filter)
}

func (s *Service) buildOrderResponse(o *order_domain.Order) *order_domain.OrderResponse {
	resp := &order_domain.OrderResponse{Order: o}
	resp.ID = o.ID
	resp.CustomerID = o.CustomerID
	resp.RestaurantID = o.RestaurantID
	resp.Status = o.Status
	resp.TotalAmount = o.TotalAmount
	resp.Currency = o.Currency
	resp.OrderNumber = o.OrderNumber
	resp.Subtotal = o.Subtotal
	resp.DeliveryFee = o.DeliveryFee
	resp.TaxAmount = o.TaxAmount
	resp.DiscountAmount = o.DiscountAmount
	resp.WalletAmountUsed = o.WalletAmountUsed
	resp.FulfillmentType = o.FulfillmentType
	resp.TipAmount = o.TipAmount
	resp.DeliveryAddressID = o.DeliveryAddressID
	resp.SpecialInstructions = o.SpecialInstructions
	resp.ScheduledAt = o.ScheduledAt
	resp.CreatedAt = o.CreatedAt
	resp.UpdatedAt = o.UpdatedAt
	resp.Version = o.Version
	return resp
}

func (s *Service) buildOrderResponseWithItems(o *order_domain.Order, items []*order_domain.OrderItem, timeline []*order_domain.OrderTimelineEvent, payments []*order_domain.Payment) *order_domain.OrderResponse {
	resp := s.buildOrderResponse(o)
	resp.Items = make([]order_domain.OrderItemResponse, len(items))
	for i, item := range items {
		resp.Items[i] = order_domain.OrderItemResponse{
			OrderItem: item,
		}
	}
	resp.Timeline = timeline
	return resp
}

func (s *Service) getCoupon(ctx context.Context, code string) (*order_domain.Coupon, error) {
	return s.repo.GetCouponByCode(ctx, code)
}

func (s *Service) isCouponValid(coupon *order_domain.Coupon, subtotal float64) bool {
	if !coupon.Active {
		return false
	}
	if coupon.ValidFrom.After(time.Now()) || coupon.ValidUntil.Before(time.Now()) {
		return false
	}
	if coupon.UsageLimit != nil && coupon.UsedCount >= *coupon.UsageLimit {
		return false
	}
	if coupon.MinimumOrderAmount != nil && subtotal < *coupon.MinimumOrderAmount {
		return false
	}
	return true
}

func (s *Service) calculateDiscount(coupon *order_domain.Coupon, subtotal float64) float64 {
	switch coupon.DiscountType {
	case "PERCENTAGE":
		return subtotal * coupon.DiscountValue / 100
	case "FIXED":
		return float64(math.Min(coupon.DiscountValue, subtotal))
	default:
		return 0
	}
}

func (s *Service) publishEvent(ctx context.Context, eventType string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return s.kafka.Write(ctx, []byte(eventType), data)
}

type OrderCreatedEvent struct {
	OrderID         int64                           `json:"order_id"`
	CustomerID      int64                           `json:"customer_id"`
	RestaurantID    int64                           `json:"restaurant_id"`
	TotalAmount     float64                         `json:"total_amount"`
	OrderNumber     string                          `json:"order_number"`
	Items           []order_domain.OrderItemRequest `json:"items"`
	ScheduledAt     *time.Time                      `json:"scheduled_at,omitempty"`
	FulfillmentType order_domain.FulfillmentType    `json:"fulfillment_type"`
}

type OrderCancelledEvent struct {
	OrderID      int64   `json:"order_id"`
	CustomerID   int64   `json:"customer_id"`
	RestaurantID int64   `json:"restaurant_id"`
	Reason       string  `json:"reason"`
	CancelledBy  string  `json:"cancelled_by"`
	RefundAmount float64 `json:"refund_amount"`
}

type OrderStatusChangedEvent struct {
	OrderID   int64  `json:"order_id"`
	OldStatus string `json:"old_status"`
	NewStatus string `json:"new_status"`
}

func (s *Service) Reorder(ctx context.Context, customerID int64, pastOrderID int64, idempotencyKey string) (*order_domain.OrderResponse, error) {
	pastOrder, err := s.repo.GetOrderByID(ctx, pastOrderID)
	if err != nil {
		return nil, err
	}
	if pastOrder == nil {
		return nil, fmt.Errorf("past order not found")
	}

	req := &order_domain.OrderCreateRequest{
		CustomerID:   customerID,
		RestaurantID: pastOrder.RestaurantID,
		RestaurantUUID: func() string {
			if pastOrder.RestaurantUUID != nil {
				return *pastOrder.RestaurantUUID
			}
			return ""
		}(),
		Items:               nil,
		DeliveryAddressID:   pastOrder.DeliveryAddressID,
		SpecialInstructions: pastOrder.SpecialInstructions,
		ScheduledAt:         pastOrder.ScheduledAt,
		FulfillmentType:     pastOrder.FulfillmentType,
		CouponCode:          "",
		WalletAmountUsed:    0,
		TipAmount:           0,
		DeviceID:            pastOrder.DeviceID,
		GuestPhone:          pastOrder.GuestPhone,
		GiftMessage:         pastOrder.GiftMessage,
		RecipientName:       pastOrder.RecipientName,
		RecipientPhone:      pastOrder.RecipientPhone,
		IdempotencyKey:      fmt.Sprintf("reorder:%d:%d", customerID, pastOrderID),
	}

	items, err := s.repo.GetOrderItems(ctx, pastOrderID)
	if err != nil {
		return nil, err
	}

	for _, item := range items {
		req.Items = append(req.Items, order_domain.OrderItemRequest{
			MenuItemID:          item.MenuItemID,
			ItemName:            item.ItemName,
			UnitPrice:           item.UnitPrice,
			Quantity:            item.Quantity,
			SpecialInstructions: item.SpecialInstructions,
		})
	}

	return s.CreateOrder(ctx, req)
}

func (s *Service) CreateCoupon(ctx context.Context, c *order_domain.Coupon) (*order_domain.Coupon, error) {
	return s.repo.CreateCoupon(ctx, c)
}

func (s *Service) ListCoupons(ctx context.Context, filter order_domain.CouponFilter) ([]*order_domain.Coupon, error) {
	coupons, _, err := s.repo.ListCoupons(ctx, filter)
	return coupons, err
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

func (s *Service) ApplyCoupon(ctx context.Context, couponCode string, customerID int64, orderID *int64) error {
	coupon, err := s.repo.GetCouponByCode(ctx, couponCode)
	if err != nil {
		return err
	}
	if coupon == nil {
		return fmt.Errorf("coupon not found")
	}
	return s.repo.UseCoupon(ctx, coupon.ID, customerID, orderID)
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
	return s.repo.DeleteCartItem(ctx, itemID)
}

func (s *Service) ClearCart(ctx context.Context, customerID int64) error {
	cart, err := s.repo.GetCart(ctx, customerID)
	if err != nil || cart == nil {
		return fmt.Errorf("cart not found")
	}
	return s.repo.ClearCart(ctx, cart.ID)
}

func (s *Service) UpdateOrder(ctx context.Context, id int64, req *order_domain.OrderUpdateRequest) (*order_domain.OrderResponse, error) {
	o, err := s.repo.GetOrderByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if o == nil {
		return nil, fmt.Errorf("order not found")
	}

	if req.Status != nil {
		o.Status = *req.Status
	}
	if req.RestaurantID != nil {
		o.RestaurantID = *req.RestaurantID
	}
	if req.TotalAmount != nil {
		o.TotalAmount = *req.TotalAmount
	}
	if req.SpecialInstructions != nil {
		o.SpecialInstructions = *req.SpecialInstructions
	}

	if err := s.repo.UpdateOrder(ctx, o); err != nil {
		return nil, err
	}

	return s.buildOrderResponse(o), nil
}

func (s *Service) ConfirmOrder(ctx context.Context, id int64) (*order_domain.OrderResponse, error) {
	o, err := s.repo.GetOrderByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if o == nil {
		return nil, fmt.Errorf("order not found")
	}

	o.Status = order_domain.OrderStatusConfirmed
	if err := s.repo.UpdateOrder(ctx, o); err != nil {
		return nil, err
	}

	return s.buildOrderResponse(o), nil
}

func (s *Service) GetInvoice(ctx context.Context, orderID int64) (*order_domain.OrderInvoice, error) {
	return s.repo.GetOrderInvoice(ctx, orderID)
}

func (s *Service) GenerateInvoice(ctx context.Context, orderID int64) (*order_domain.OrderInvoice, error) {
	o, err := s.repo.GetOrderByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if o == nil {
		return nil, fmt.Errorf("order not found")
	}

	inv := &order_domain.OrderInvoice{
		OrderID:        o.ID,
		OrderNumber:    o.OrderNumber,
		Currency:       o.Currency,
		CustomerID:     o.CustomerID,
		RestaurantID:   o.RestaurantID,
		Subtotal:       o.Subtotal,
		DeliveryFee:    o.DeliveryFee,
		TaxAmount:      o.TaxAmount,
		DiscountAmount: o.DiscountAmount,
		TotalAmount:    o.TotalAmount,
		CreatedAt:      time.Now(),
	}

	return s.repo.CreateOrderInvoice(ctx, inv)
}

func (s *Service) GetOrderETA(ctx context.Context, orderID int64) (*order_domain.OrderETA, error) {
	return s.repo.GetOrderETA(ctx, orderID)
}

func (s *Service) CalculateETA(ctx context.Context, restaurantID int64) (*order_domain.OrderETA, error) {
	return &order_domain.OrderETA{
		RestaurantID: restaurantID,
		ETAMinutes:   30,
		CreatedAt:    time.Now(),
	}, nil
}

func (s *Service) GetOrderTimeline(ctx context.Context, orderID int64) ([]*order_domain.OrderTimelineEvent, error) {
	return s.repo.GetOrderTimeline(ctx, orderID)
}

func (s *Service) AddToCart(ctx context.Context, customerID int64, item *order_domain.CartItem) (*order_domain.CartItem, error) {
	cart, err := s.repo.GetCart(ctx, customerID)
	if err != nil || cart == nil {
		cart, _ = s.repo.CreateCart(ctx, &order_domain.Cart{CustomerID: customerID, Status: "ACTIVE"})
	}
	item.CartID = cart.ID
	return s.repo.CreateCartItem(ctx, item)
}

func (s *Service) GetCart(ctx context.Context, customerID int64) (*order_domain.Cart, error) {
	return s.repo.GetCart(ctx, customerID)
}

func (s *Service) CreateGiftCard(ctx context.Context, g *order_domain.GiftCard) (*order_domain.GiftCard, error) {
	return s.repo.CreateGiftCard(ctx, g)
}

func (s *Service) CreateGroupOrder(ctx context.Context, g *order_domain.GroupOrder) (*order_domain.GroupOrder, error) {
	return s.repo.CreateGroupOrder(ctx, g)
}

func (s *Service) GetGroupOrder(ctx context.Context, id int64) (*order_domain.GroupOrder, error) {
	return s.repo.GetGroupOrder(ctx, id)
}

func (s *Service) PlaceGroupOrder(ctx context.Context, groupOrderID int64) error {
	return s.repo.PlaceGroupOrder(ctx, groupOrderID)
}

func (s *Service) CreateCart(ctx context.Context, c *order_domain.Cart) (*order_domain.Cart, error) {
	return s.repo.CreateCart(ctx, c)
}

func (s *Service) GetCartItems(ctx context.Context, cartID int64) ([]*order_domain.CartItem, error) {
	return s.repo.GetCartItems(ctx, cartID)
}

func (s *Service) AddOrderTimelineEvent(ctx context.Context, event *order_domain.OrderTimelineEvent) (*order_domain.OrderTimelineEvent, error) {
	return s.repo.CreateOrderTimelineEvent(ctx, event)
}
