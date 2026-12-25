package order

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	// pgconn for unique-violation (23505) detection on idempotency races.
	json "github.com/goccy/go-json"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/shopspring/decimal"
	"sync"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	order_repo "github.com/bhukkad/commerce/internal/repository/order"
	"github.com/bhukkad/commerce/pkg/kafka"
	"github.com/bhukkad/commerce/pkg/redis"
	"github.com/bhukkad/platform/middleware"
	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
)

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
	brokerOnce    sync.Once
	broker        *OrderEventBroker
	repo          order_repo.RepositoryInterface
	kafka         kafka.ProducerInterface
	redis         redis.ClientInterface
	logger        *zerolog.Logger
	kafkaCB       *middleware.AtomicCircuitBreaker
	redisCB       *middleware.AtomicCircuitBreaker
	dbCB          *middleware.AtomicCircuitBreaker
	catalogCB     *middleware.AtomicCircuitBreaker // Circuit breaker for catalog price lookups
	kafkaBulkhead *Bulkhead
	redisBulkhead *Bulkhead
	dbBulkhead    *Bulkhead
	responsePool  *sync.Pool
	stateMachine  *order_domain.StateMachine
}

func NewService(repo order_repo.RepositoryInterface, kafkaProducer kafka.ProducerInterface, redisClient redis.ClientInterface) *Service {
	s := &Service{
		repo:          repo,
		kafka:         kafkaProducer,
		redis:         redisClient,
		kafkaCB:       middleware.NewAtomicCircuitBreaker(5, 30*time.Second),
		redisCB:       middleware.NewAtomicCircuitBreaker(5, 30*time.Second),
		dbCB:          middleware.NewAtomicCircuitBreaker(10, 30*time.Second),
		catalogCB:     middleware.NewAtomicCircuitBreaker(5, 30*time.Second),
		kafkaBulkhead: NewBulkhead(50, 500),
		redisBulkhead: NewBulkhead(100, 1000),
		dbBulkhead:    NewBulkhead(150, 1500),
		stateMachine:  order_domain.NewStateMachine(),
	}
	s.responsePool = &sync.Pool{
		New: func() interface{} {
			return &order_domain.OrderResponse{}
		},
	}
	return s
}

// ErrInvalidOrderRequest marks client-side validation failures so handlers
// can map them to 400 instead of 500.
var (
	ErrOrderNotFound       = fmt.Errorf("order not found")
	ErrOrderNotCancellable = fmt.Errorf("order not cancellable")
)
var ErrInvalidOrderRequest = fmt.Errorf("invalid order request")

// ResolveCustomerID maps a JWT subject (UUID from identity service, or a
// legacy numeric id) to the BIGINT customer id commerce data is keyed by.
func (s *Service) ResolveCustomerID(ctx context.Context, sub string) (int64, error) {
	return s.repo.ResolveLegacyCustomerID(ctx, sub)
}

func (s *Service) CreateOrder(ctx context.Context, req *order_domain.OrderCreateRequest) (*order_domain.OrderResponse, error) {
	// Input validation (previously missing: empty/zero-qty orders reached
	// the database and surfaced as 500s).
	if req == nil {
		return nil, fmt.Errorf("%w: request is required", ErrInvalidOrderRequest)
	}
	if req.CustomerID <= 0 && req.GuestPhone == "" {
		return nil, fmt.Errorf("%w: customer_id is required", ErrInvalidOrderRequest)
	}
	if req.RestaurantID <= 0 && req.RestaurantUUID == "" {
		return nil, fmt.Errorf("%w: restaurant_id is required", ErrInvalidOrderRequest)
	}
	if len(req.Items) == 0 {
		return nil, fmt.Errorf("%w: at least one item is required", ErrInvalidOrderRequest)
	}
	for _, item := range req.Items {
		if item.Quantity <= 0 {
			return nil, fmt.Errorf("%w: item quantity must be positive", ErrInvalidOrderRequest)
		}
		if item.UnitPrice.LessThan(decimal.Zero) {
			return nil, fmt.Errorf("%w: item unit_price must not be negative", ErrInvalidOrderRequest)
		}
		if item.MenuItemID <= 0 && item.MenuItemUUID == "" {
			return nil, fmt.Errorf("%w: item menu_item_id or menu_item_uuid is required", ErrInvalidOrderRequest)
		}
	}
	if req.RestaurantID < 0 {
		return nil, fmt.Errorf("%w: restaurant_id must not be negative", ErrInvalidOrderRequest)
	}

	// Validate optional catalog restaurant UUID (dual-identity write).
	var restaurantUUIDPtr *string
	if req.RestaurantUUID != "" {
		if _, err := uuid.Parse(req.RestaurantUUID); err != nil {
			return nil, fmt.Errorf("invalid restaurant_uuid: %w", err)
		}
		u := req.RestaurantUUID
		restaurantUUIDPtr = &u
	}

	// Check idempotency with atomic Lua script (single Redis round-trip).
	// BUG FIX: previously ran unconditionally, so requests without an
	// idempotency key all collided on the shared cache key "order:create:"
	// and every subsequent keyless order returned the FIRST cached order.
	idempotencyKey := fmt.Sprintf("order:create:%s", req.IdempotencyKey)
	if req.IdempotencyKey != "" {
		// Circuit breaker: fail-open if Redis is unhealthy
		if s.redisCB.Allow() {
			cached, hit, err := s.redis.CheckAndSetIdempotency(ctx, idempotencyKey, nil, 24*time.Hour)
			if err != nil {
				s.redisCB.RecordFailure()
				log.Error().Err(err).Str("idempotency_key", idempotencyKey).Msg("idempotency check failed")
			} else {
				s.redisCB.RecordSuccess()
				if hit && len(cached) > 0 {
					var resp order_domain.OrderResponse
					if unmarshalErr := json.Unmarshal(cached, &resp); unmarshalErr == nil {
						log.Debug().Str("idempotency_key", idempotencyKey).Int64("order_id", resp.ID).Msg("returning cached order response")
						return &resp, nil
					}
				}
			}
		}
	}

	// Generate order number
	orderNumber := fmt.Sprintf("ORD-%d-%s", time.Now().Unix(), uuid.New().String()[:8])

	// Server-side price + inventory validation for UUID-identified items.
	// Client-supplied prices are overridden with catalog-authoritative ones.
	var inventoryReserves []order_repo.InventoryReserve
	{
		// Clients that identify the restaurant by catalog UUID must also
		// identify every item by UUID so prices/inventory are validated
		// server-side; mixing a trusted restaurant UUID with legacy
		// client-priced numeric items is rejected.
		if req.RestaurantUUID != "" {
			for _, it := range req.Items {
				if it.MenuItemUUID == "" {
					return nil, fmt.Errorf("%w: menu_item_uuid is required for all items when restaurant_uuid is specified", ErrInvalidOrderRequest)
				}
			}
		}
		var uuids []string
		for _, it := range req.Items {
			if it.MenuItemUUID != "" {
				uuids = append(uuids, it.MenuItemUUID)
			}
		}
		if len(uuids) > 0 {
			prices, circuitOpen, err := s.getMenuItemPrices(ctx, uuids)
			if err != nil && !circuitOpen {
				return nil, err
			}
			if circuitOpen {
				// Circuit breaker open: fall back to client-supplied prices
				log.Warn().Strs("uuids", uuids).Msg("Catalog circuit breaker open, using client-supplied prices")
				for i := range req.Items {
					u := req.Items[i].MenuItemUUID
					if u == "" {
						continue
					}
					inventoryReserves = append(inventoryReserves, order_repo.InventoryReserve{MenuItemUUID: u, Quantity: req.Items[i].Quantity})
				}
			} else {
				for i := range req.Items {
					u := req.Items[i].MenuItemUUID
					if u == "" {
						continue
					}
					mp, ok := prices[u]
					if !ok {
						return nil, fmt.Errorf("%w: menu item not found: %s", ErrInvalidOrderRequest, u)
					}
					if req.RestaurantUUID != "" && mp.RestaurantID != req.RestaurantUUID {
						return nil, fmt.Errorf("%w: menu item %s does not belong to restaurant %s", ErrInvalidOrderRequest, u, req.RestaurantUUID)
					}
					req.Items[i].UnitPrice = mp.Price
					req.Items[i].ItemName = mp.Name
					inventoryReserves = append(inventoryReserves, order_repo.InventoryReserve{MenuItemUUID: u, Quantity: req.Items[i].Quantity})
				}
			}
		}
	}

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
	deliveryFee := decimal.Zero
	if subtotal.LessThan(decimal.NewFromInt(299)) {
		deliveryFee = decimal.NewFromInt(30)
	}

	taxAmount := subtotal.Mul(decimal.NewFromFloat(0.18)) // 18% GST
	totalAmount := subtotal.Add(deliveryFee).Add(taxAmount).Sub(discountAmount).Sub(req.WalletAmountUsed).Add(req.TipAmount)

	// Create order
	o := &order_domain.Order{
		CustomerID:          req.CustomerID,
		RestaurantID:        req.RestaurantID,
		RestaurantUUID:      restaurantUUIDPtr,
		Status:              order_domain.OrderStatusCreated,
		TotalAmount:         totalAmount,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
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
		IdempotencyKey: func() *string {
			if req.IdempotencyKey != "" {
				k := req.IdempotencyKey
				return &k
			}
			return nil
		}(),
	}

	items := make([]*order_domain.OrderItem, 0, len(req.Items))
	for _, itemReq := range req.Items {
		var itemUUID *string
		if itemReq.MenuItemUUID != "" {
			u := itemReq.MenuItemUUID
			itemUUID = &u
		}
		items = append(items, &order_domain.OrderItem{
			MenuItemID:          itemReq.MenuItemID,
			MenuItemUUID:        itemUUID,
			ItemName:            itemReq.ItemName,
			UnitPrice:           itemReq.UnitPrice,
			Quantity:            itemReq.Quantity,
			SpecialInstructions: itemReq.SpecialInstructions,
		})
	}

	// Single transaction: order + items + coupon usage + inventory reserves
	// + outbox event (durable; relay publishes to Kafka asynchronously).
	if !s.dbCB.Allow() {
		return nil, fmt.Errorf("database circuit breaker is open")
	}
	createdOrder, err := s.repo.CreateOrderWithItems(ctx, o, items, couponID, req.CustomerID, inventoryReserves, req.WalletAmountUsed.InexactFloat64(), subtotal.InexactFloat64(), "order.created", func(created *order_domain.Order) interface{} {
		return OrderCreatedEvent{
			OrderID:         created.ID,
			CustomerID:      req.CustomerID,
			RestaurantID:    req.RestaurantID,
			TotalAmount:     totalAmount,
			OrderNumber:     orderNumber,
			Items:           req.Items,
			ScheduledAt:     req.ScheduledAt,
			FulfillmentType: req.FulfillmentType,
		}
	})
	if err != nil {
		s.dbCB.RecordFailure()
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && req.IdempotencyKey != "" {
			if existingOrder, gerr := s.repo.GetOrderByIdempotencyKey(ctx, req.IdempotencyKey); gerr == nil && existingOrder != nil {
				log.Info().Str("idempotency_key", req.IdempotencyKey).Int64("order_id", existingOrder.ID).Msg("duplicate create collapsed onto existing order via DB idempotency key")
				return s.buildOrderResponse(existingOrder), nil
			}
		}
		return nil, fmt.Errorf("create order: %w", err)
	}
	s.dbCB.RecordSuccess()

	// order.created is durably enqueued in the outbox within the creation
	// transaction; the outbox relay publishes it to Kafka asynchronously.
	s.publishOrderBrokerEvent(createdOrder, string(createdOrder.Status))

	resp := s.buildOrderResponse(createdOrder)
	respJSON, marshalErr := json.Marshal(resp)
	if marshalErr != nil {
		log.Error().Err(marshalErr).Int64("order_id", createdOrder.ID).Msg("failed to marshal order response")
		return nil, fmt.Errorf("marshal order response: %w", marshalErr)
	}
	if req.IdempotencyKey != "" {
		// Atomic check-and-set: only sets if key doesn't exist
		if s.redisCB.Allow() {
			if _, _, err := s.redis.CheckAndSetIdempotency(ctx, idempotencyKey, respJSON, 24*time.Hour); err != nil {
				s.redisCB.RecordFailure()
				log.Warn().Err(err).Int64("order_id", createdOrder.ID).Str("idempotency_key", idempotencyKey).Msg("failed to cache order response in redis")
			} else {
				s.redisCB.RecordSuccess()
			}
		}
	}

	log.Info().Int64("order_id", createdOrder.ID).Str("order_number", orderNumber).Str("customer_id", fmt.Sprintf("%d", req.CustomerID)).Str("restaurant_id", fmt.Sprintf("%d", req.RestaurantID)).Str("total_amount", totalAmount.String()).Msg("order created successfully")

	return resp, nil
}

// CreateOrderAsync creates an order asynchronously, returning 202 Accepted immediately.
// The order is created in the background; clients poll the PollURL for status.
func (s *Service) CreateOrderAsync(ctx context.Context, req *order_domain.OrderCreateRequest) (*order_domain.OrderCreateAsyncResponse, error) {
	// Fast validation (same as CreateOrder but without external calls)
	if err := s.validateCreateRequest(req); err != nil {
		return nil, err
	}

	// Atomic idempotency check (Lua)
	idempotencyKey := fmt.Sprintf("order:create:%s", req.IdempotencyKey)
	if req.IdempotencyKey != "" {
		// Circuit breaker: fail-open if Redis is unhealthy
		if s.redisCB.Allow() {
			cached, hit, err := s.redis.CheckAndSetIdempotency(ctx, idempotencyKey, nil, 24*time.Hour)
			if err != nil {
				s.redisCB.RecordFailure()
				log.Warn().Err(err).Str("idempotency_key", idempotencyKey).Msg("idempotency check failed")
			} else {
				s.redisCB.RecordSuccess()
				if hit && len(cached) > 0 {
					var resp order_domain.OrderResponse
					if unmarshalErr := json.Unmarshal(cached, &resp); unmarshalErr == nil {
						return &order_domain.OrderCreateAsyncResponse{
							OrderID:     resp.ID,
							OrderNumber: resp.OrderNumber,
							Status:      string(resp.Status),
							PollURL:     fmt.Sprintf("/api/v1/orders/%d/status", resp.ID),
						}, nil
					}
				}
			}
		}
	}

	// Parallel validation (local cache for catalog prices)
	prices, reserves, valErr := s.validateItemsParallel(ctx, req)
	if valErr != nil {
		return nil, valErr
	}

	// Calculate totals
	subtotal, discountAmount, deliveryFee, taxAmount, totalAmount, couponID := s.calculateTotals(req, prices)

	// Single optimized transaction (fire-and-forget post-processing)
	go s.createOrderAsync(ctx, req, prices, reserves, subtotal, discountAmount, deliveryFee, taxAmount, totalAmount, couponID)

	// Return 202 Accepted immediately
	return &order_domain.OrderCreateAsyncResponse{
		OrderID:     0, // Will be set when order is created
		OrderNumber: fmt.Sprintf("ORD-%d-%s", time.Now().Unix(), uuid.New().String()[:8]),
		Status:      string(order_domain.OrderStatusCreated),
		PollURL:     fmt.Sprintf("/api/v1/orders/status/poll?key=%s", req.IdempotencyKey),
	}, nil
}

// validateCreateRequest performs input validation without external calls.
func (s *Service) validateCreateRequest(req *order_domain.OrderCreateRequest) error {
	if req == nil {
		return fmt.Errorf("%w: request is required", ErrInvalidOrderRequest)
	}
	if req.CustomerID <= 0 && req.GuestPhone == "" {
		return fmt.Errorf("%w: customer_id is required", ErrInvalidOrderRequest)
	}
	if req.RestaurantID <= 0 && req.RestaurantUUID == "" {
		return fmt.Errorf("%w: restaurant_id is required", ErrInvalidOrderRequest)
	}
	if len(req.Items) == 0 {
		return fmt.Errorf("%w: at least one item is required", ErrInvalidOrderRequest)
	}
	for _, item := range req.Items {
		if item.Quantity <= 0 {
			return fmt.Errorf("%w: item quantity must be positive", ErrInvalidOrderRequest)
		}
		if item.UnitPrice.LessThan(decimal.Zero) {
			return fmt.Errorf("%w: item unit_price must not be negative", ErrInvalidOrderRequest)
		}
		if item.MenuItemID <= 0 {
			return fmt.Errorf("%w: item menu_item_id is required", ErrInvalidOrderRequest)
		}
	}
	if req.RestaurantID < 0 {
		return fmt.Errorf("%w: restaurant_id must not be negative", ErrInvalidOrderRequest)
	}
	return nil
}

// validateItemsParallel validates items using local cache for catalog prices.
func (s *Service) validateItemsParallel(ctx context.Context, req *order_domain.OrderCreateRequest) (map[string]order_repo.MenuItemPrice, []order_repo.InventoryReserve, error) {
	// Validate optional catalog restaurant UUID (dual-identity write).
	if req.RestaurantUUID != "" {
		if _, err := uuid.Parse(req.RestaurantUUID); err != nil {
			return nil, nil, fmt.Errorf("invalid restaurant_uuid: %w", err)
		}
	}

	var uuids []string
	for _, it := range req.Items {
		if it.MenuItemUUID != "" {
			uuids = append(uuids, it.MenuItemUUID)
		}
	}

	// If no UUIDs, no catalog validation needed
	if len(uuids) == 0 {
		return nil, nil, nil
	}

	// Check local cache first (TODO: implement LocalCatalogClient)
	prices, circuitOpen, err := s.getMenuItemPrices(ctx, uuids)
	if err != nil && !circuitOpen {
		return nil, nil, err
	}

	var reserves []order_repo.InventoryReserve
	for i := range req.Items {
		u := req.Items[i].MenuItemUUID
		if u == "" {
			continue
		}
		if circuitOpen {
			// Circuit open: keep client-supplied price, just reserve inventory
			reserves = append(reserves, order_repo.InventoryReserve{MenuItemUUID: u, Quantity: req.Items[i].Quantity})
			continue
		}
		mp, ok := prices[u]
		if !ok {
			return nil, nil, fmt.Errorf("%w: menu item not found: %s", ErrInvalidOrderRequest, u)
		}
		if req.RestaurantUUID != "" && mp.RestaurantID != req.RestaurantUUID {
			return nil, nil, fmt.Errorf("%w: menu item %s does not belong to restaurant %s", ErrInvalidOrderRequest, u, req.RestaurantUUID)
		}
		req.Items[i].UnitPrice = mp.Price
		req.Items[i].ItemName = mp.Name
		reserves = append(reserves, order_repo.InventoryReserve{MenuItemUUID: u, Quantity: req.Items[i].Quantity})
	}

	// Return nil prices when circuit is open (caller uses client-supplied prices)
	if circuitOpen {
		prices = nil
	}

	return prices, reserves, nil
}

// calculateTotals computes order totals.
func (s *Service) calculateTotals(req *order_domain.OrderCreateRequest, prices map[string]order_repo.MenuItemPrice) (decimal.Decimal, decimal.Decimal, decimal.Decimal, decimal.Decimal, decimal.Decimal, *int64) {
	var st decimal.Decimal
	for _, item := range req.Items {
		st = st.Add(item.UnitPrice.Mul(decimal.NewFromInt(int64(item.Quantity))))
	}
	subtotal := st
	var couponID *int64
	var discountAmount, deliveryFee, taxAmount, totalAmount decimal.Decimal

	if req.CouponCode != "" {
		coupon, err := s.getCoupon(context.Background(), req.CouponCode)
		if err == nil && coupon != nil && s.isCouponValid(coupon, subtotal) {
			couponID = &coupon.ID
			discountAmount = s.calculateDiscount(coupon, subtotal)
		}
	}

	if subtotal.LessThan(decimal.NewFromInt(299)) {
		deliveryFee = decimal.NewFromInt(30)
	}
	taxAmount = subtotal.Mul(decimal.NewFromFloat(0.18))
	totalAmount = subtotal.Add(deliveryFee).Add(taxAmount).Sub(discountAmount).Sub(req.WalletAmountUsed).Add(req.TipAmount)

	return subtotal, discountAmount, deliveryFee, taxAmount, totalAmount, couponID
}

// createOrderAsync performs the actual order creation in background.
func (s *Service) createOrderAsync(ctx context.Context, req *order_domain.OrderCreateRequest, prices map[string]order_repo.MenuItemPrice, reserves []order_repo.InventoryReserve, subtotal, discountAmount, deliveryFee, taxAmount, totalAmount decimal.Decimal, couponID *int64) {
	// Generate order number
	orderNumber := fmt.Sprintf("ORD-%d-%s", time.Now().Unix(), uuid.New().String()[:8])

	var restaurantUUIDPtr *string
	if req.RestaurantUUID != "" {
		u := req.RestaurantUUID
		restaurantUUIDPtr = &u
	}

	o := &order_domain.Order{
		CustomerID:          req.CustomerID,
		RestaurantID:        req.RestaurantID,
		RestaurantUUID:      restaurantUUIDPtr,
		Status:              order_domain.OrderStatusCreated,
		TotalAmount:         totalAmount,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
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
		IdempotencyKey: func() *string {
			if req.IdempotencyKey != "" {
				k := req.IdempotencyKey
				return &k
			}
			return nil
		}(),
	}

	items := make([]*order_domain.OrderItem, 0, len(req.Items))
	for _, itemReq := range req.Items {
		var itemUUID *string
		if itemReq.MenuItemUUID != "" {
			u := itemReq.MenuItemUUID
			itemUUID = &u
		}
		items = append(items, &order_domain.OrderItem{
			MenuItemID:          itemReq.MenuItemID,
			MenuItemUUID:        itemUUID,
			ItemName:            itemReq.ItemName,
			UnitPrice:           itemReq.UnitPrice,
			Quantity:            itemReq.Quantity,
			SpecialInstructions: itemReq.SpecialInstructions,
		})
	}

	// Single transaction: order + items + coupon + inventory + outbox
	createdOrder, err := s.repo.CreateOrderWithItems(ctx, o, items, couponID, req.CustomerID, reserves, req.WalletAmountUsed.InexactFloat64(), subtotal.InexactFloat64(), "order.created", func(created *order_domain.Order) interface{} {
		return OrderCreatedEvent{
			OrderID:         created.ID,
			CustomerID:      req.CustomerID,
			RestaurantID:    req.RestaurantID,
			TotalAmount:     totalAmount,
			OrderNumber:     orderNumber,
			Items:           req.Items,
			ScheduledAt:     req.ScheduledAt,
			FulfillmentType: req.FulfillmentType,
		}
	})
	if err != nil {
		log.Error().Err(err).Str("idempotency_key", req.IdempotencyKey).Msg("async order creation failed")
		return
	}

	// order.created is durably enqueued in the outbox
	s.publishOrderBrokerEvent(createdOrder, string(createdOrder.Status))

	// Cache response for idempotency
	resp := s.buildOrderResponse(createdOrder)
	respJSON, _ := json.Marshal(resp)
	if req.IdempotencyKey != "" {
		// Circuit breaker: fail-open if Redis is unhealthy
		if s.redisCB.Allow() {
			if _, _, err := s.redis.CheckAndSetIdempotency(ctx, fmt.Sprintf("order:create:%s", req.IdempotencyKey), respJSON, 24*time.Hour); err != nil {
				s.redisCB.RecordFailure()
				log.Warn().Err(err).Int64("order_id", createdOrder.ID).Str("idempotency_key", req.IdempotencyKey).Msg("failed to cache order response in redis")
			} else {
				s.redisCB.RecordSuccess()
			}
		}
	}

	log.Info().Int64("order_id", createdOrder.ID).Str("order_number", orderNumber).Msg("async order created successfully")
}



// getMenuItemPrices fetches catalog prices with circuit breaker protection.
// Returns (prices, circuitOpen, error). When circuit is open, circuitOpen=true
// and callers should fall back to client-supplied prices.
func (s *Service) getMenuItemPrices(ctx context.Context, uuids []string) (map[string]order_repo.MenuItemPrice, bool, error) {
	if !s.catalogCB.Allow() {
		return nil, true, fmt.Errorf("catalog circuit breaker is open")
	}
	prices, err := s.repo.GetMenuItemPricesByUUIDs(ctx, uuids)
	if err != nil {
		s.catalogCB.RecordFailure()
		return nil, false, err
	}
	s.catalogCB.RecordSuccess()
	return prices, false, nil
}

func (s *Service) GetOrder(ctx context.Context, id int64) (*order_domain.OrderResponse, error) {
	// Check Redis cache first for read-heavy order lookups
	cacheKey := fmt.Sprintf("order:read:%d", id)
	if s.redisCB.Allow() {
		cached := s.redis.Get(ctx, cacheKey)
		if cached.Err() == nil && cached.Val() != "" {
			var resp order_domain.OrderResponse
			if unmarshalErr := json.Unmarshal([]byte(cached.Val()), &resp); unmarshalErr == nil {
				s.redisCB.RecordSuccess()
				return &resp, nil
			}
		}
		s.redisCB.RecordFailure()
	}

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

	resp := s.buildOrderResponseWithItems(o, items, timeline, payments)

	// Cache the response for 30 seconds
	if s.redisCB.Allow() {
		respJSON, marshalErr := json.Marshal(resp)
		if marshalErr == nil {
			_ = s.redis.Set(ctx, cacheKey, respJSON, 30*time.Second)
			s.redisCB.RecordSuccess()
		} else {
			s.redisCB.RecordFailure()
		}
	}

	return resp, nil
}

// PollOrderStatus returns the order status by idempotency key for async order tracking.
func (s *Service) PollOrderStatus(ctx context.Context, idempotencyKey string) (*order_domain.OrderResponse, error) {
	if idempotencyKey == "" {
		return nil, fmt.Errorf("idempotency key is required")
	}
	o, err := s.repo.GetOrderByIdempotencyKey(ctx, idempotencyKey)
	if err != nil {
		return nil, err
	}
	if o == nil {
		return nil, nil // Order not yet created
	}
	return s.buildOrderResponse(o), nil
}

// GetOrderWithItems fetches a single order and its items in one JOIN query (no N+1).
func (s *Service) GetOrderWithItems(ctx context.Context, id int64) (*order_domain.Order, []*order_domain.OrderItem, error) {
	return s.repo.GetOrderWithItems(ctx, id)
}

// ListScheduledOrders returns the customer's SCHEDULED orders.
func (s *Service) ListScheduledOrders(ctx context.Context, customerID int64) ([]*order_domain.Order, error) {
	responses, err := s.ListOrdersByCustomerOptimized(ctx, customerID, 0, 100)
	if err != nil {
		return nil, err
	}
	out := make([]*order_domain.Order, 0)
	for _, resp := range responses {
		if resp != nil && resp.Order != nil && resp.Order.Status == order_domain.OrderStatusScheduled {
			out = append(out, resp.Order)
		}
	}
	return out, nil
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

// OrderBroker returns the lazily-initialized SSE event broker, attaching
// the Redis Pub/Sub bridge when a go-redis client is available.
func (s *Service) OrderBroker() *OrderEventBroker {
	s.brokerOnce.Do(func() {
		s.broker = NewOrderEventBroker()
		if s.redis != nil {
			if rc, ok := s.redis.GetUnderlyingClient().(*goredis.Client); ok && rc != nil {
				s.broker.AttachRedis(rc)
			}
		}
	})
	return s.broker
}

func (s *Service) publishOrderBrokerEvent(order *order_domain.Order, status string) {
	if order == nil {
		return
	}
	s.OrderBroker().PublishOrderEvent(order.ID, order.RestaurantID, status, map[string]interface{}{
		"order_id":      order.ID,
		"restaurant_id": order.RestaurantID,
		"status":        status,
		"order_number":  order.OrderNumber,
	})
}

func (s *Service) UpdateOrderStatus(ctx context.Context, id int64, status order_domain.OrderStatus) error {
	existing, err := s.repo.GetOrderByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w", ErrOrderNotFound)
		}
		return err
	}
	if existing == nil {
		return fmt.Errorf("%w", ErrOrderNotFound)
	}

	// Validate state transition
	if err := s.stateMachine.CanTransition(existing.Status, status); err != nil {
		return fmt.Errorf("invalid order status transition: %w", err)
	}

	consume := status == order_domain.OrderStatusDelivered
	if consume {
		if err := s.repo.UpdateOrderStatusWithInventory(ctx, id, status, true); err != nil {
			return err
		}
	} else if err := s.repo.UpdateOrderStatus(ctx, id, status); err != nil {
		return err
	}

	// Record transition history
	if existing.Status != status {
		transition := order_domain.OrderStatusTransition{
			OrderID:    id,
			FromStatus: existing.Status,
			ToStatus:   status,
			ChangedAt:  time.Now(),
		}
		if existing.TransitionHistory != nil {
			existing.TransitionHistory.Add(transition)
		}
		existing.Status = status
		s.publishOrderBrokerEvent(existing, string(status))
	}
	return nil
}

func (s *Service) CancelOrder(ctx context.Context, id int64, reason string, cancelledBy string) error {
	o, err := s.repo.GetOrderByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w", ErrOrderNotFound)
		}
		return err
	}
	if o == nil {
		return fmt.Errorf("%w", ErrOrderNotFound)
	}

	if !o.CanCancel() {
		return fmt.Errorf("%w: order cannot be cancelled in current status: %s", ErrOrderNotCancellable, o.Status)
	}

	o.Status = order_domain.OrderStatusCancelled
	o.CancellationReason = reason
	o.CancelledBy = cancelledBy

	event := OrderCancelledEvent{
		OrderID:      o.ID,
		CustomerID:   o.CustomerID,
		RestaurantID: o.RestaurantID,
		Reason:       reason,
		CancelledBy:  cancelledBy,
		RefundAmount: o.TotalAmount,
	}
	if err := s.repo.CancelOrderWithOutbox(ctx, o, event); err != nil {
		return err
	}
	s.publishOrderBrokerEvent(o, string(order_domain.OrderStatusCancelled))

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
	resp := s.responsePool.Get().(*order_domain.OrderResponse)
	resp.Order = o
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
	resp.Items = nil
	resp.Timeline = nil
	resp.DeliveryProof = nil
	resp.Invoice = nil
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

func (s *Service) isCouponValid(coupon *order_domain.Coupon, subtotal decimal.Decimal) bool {
	if !coupon.Active {
		return false
	}
	if coupon.ValidFrom.After(time.Now()) || coupon.ValidUntil.Before(time.Now()) {
		return false
	}
	if coupon.UsageLimit != nil && coupon.UsedCount >= *coupon.UsageLimit {
		return false
	}
	if coupon.MinimumOrderAmount != nil && subtotal.LessThan(*coupon.MinimumOrderAmount) {
		return false
	}
	return true
}

func (s *Service) calculateDiscount(coupon *order_domain.Coupon, subtotal decimal.Decimal) decimal.Decimal {
	switch coupon.DiscountType {
	case "PERCENTAGE":
		return subtotal.Mul(coupon.DiscountValue).Div(decimal.NewFromInt(100))
	case "FIXED":
		if coupon.DiscountValue.LessThan(subtotal) {
			return coupon.DiscountValue
		}
		return subtotal
	default:
		return decimal.Zero
	}
}

func (s *Service) publishEvent(ctx context.Context, eventType string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	if !s.kafkaCB.Allow() {
		return fmt.Errorf("kafka circuit breaker is open")
	}
	if err := s.kafka.Write(ctx, []byte(eventType), data); err != nil {
		s.kafkaCB.RecordFailure()
		return err
	}
	s.kafkaCB.RecordSuccess()
	return nil
}

type OrderCreatedEvent struct {
	OrderID         int64                           `json:"order_id"`
	CustomerID      int64                           `json:"customer_id"`
	RestaurantID    int64                           `json:"restaurant_id"`
	TotalAmount     decimal.Decimal                 `json:"total_amount"`
	OrderNumber     string                          `json:"order_number"`
	Items           []order_domain.OrderItemRequest `json:"items"`
	ScheduledAt     *time.Time                      `json:"scheduled_at,omitempty"`
	FulfillmentType order_domain.FulfillmentType    `json:"fulfillment_type"`
}

type OrderCancelledEvent struct {
	OrderID      int64             `json:"order_id"`
	CustomerID   int64             `json:"customer_id"`
	RestaurantID int64             `json:"restaurant_id"`
	Reason       string            `json:"reason"`
	CancelledBy  string            `json:"cancelled_by"`
	RefundAmount decimal.Decimal   `json:"refund_amount"`
}

type OrderStatusChangedEvent struct {
	OrderID   int64  `json:"order_id"`
	OldStatus string `json:"old_status"`
	NewStatus string `json:"new_status"`
}

func (s *Service) Reorder(ctx context.Context, customerID int64, pastOrderID int64, idempotencyKey string) (*order_domain.OrderResponse, error) {
	pastOrder, err := s.repo.GetOrderByID(ctx, pastOrderID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("past order not found")
		}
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
		WalletAmountUsed:    decimal.Zero,
		TipAmount:           decimal.Zero,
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
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("coupon not found")
		}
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
		return order_domain.ErrCartNotFound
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
		return order_domain.ErrCartNotFound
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

	// Check modification window - orders cannot be modified after confirmation
	if !o.CanModify() {
		return nil, fmt.Errorf("order %d cannot be modified after modification window closed", id)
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
	if inv.InvoiceNumber == "" {
		inv.InvoiceNumber = "INV-" + o.OrderNumber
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
		cart, err = s.repo.CreateCart(ctx, &order_domain.Cart{CustomerID: customerID, Status: "ACTIVE"})
		if err != nil || cart == nil {
			return nil, fmt.Errorf("failed to create cart: %w", err)
		}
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

// ValidateMenuUUIDs ensures the given menu item UUIDs exist in the catalog.
func (s *Service) ValidateMenuUUIDs(ctx context.Context, uuids []string) error {
	if len(uuids) == 0 {
		return nil
	}
	prices, err := s.repo.GetMenuItemPricesByUUIDs(ctx, uuids)
	if err != nil {
		return err
	}
	for _, u := range uuids {
		if _, ok := prices[u]; !ok {
			return fmt.Errorf("menu item not found: %s", u)
		}
	}
	return nil
}

func (s *Service) GetCartItems(ctx context.Context, cartID int64) ([]*order_domain.CartItem, error) {
	return s.repo.GetCartItems(ctx, cartID)
}

func (s *Service) AddOrderTimelineEvent(ctx context.Context, event *order_domain.OrderTimelineEvent) (*order_domain.OrderTimelineEvent, error) {
	return s.repo.CreateOrderTimelineEvent(ctx, event)
}

// ListFailedOutboxEvents lists failed outbox events for DLQ replay.
func (s *Service) ListFailedOutboxEvents(ctx context.Context, limit int) ([]*order_repo.FailedOutboxEvent, error) {
	return s.repo.ListFailedOutboxEvents(ctx, limit)
}

// ReplayOutboxEvent resets a failed outbox event to PENDING for reprocessing.
func (s *Service) ReplayOutboxEvent(ctx context.Context, id int64) error {
	return s.repo.ReplayOutboxEvent(ctx, id)
}
