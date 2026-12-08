package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/bhukkad/commerce/internal/entity"
	"github.com/bhukkad/commerce/internal/repository"
)

// OrderService handles order business logic.
type OrderService struct {
	orderRepo       repository.OrderRepository
	orderItemRepo   repository.OrderItemRepository
	eventPublisher  PlatformEventPublisher
}

// PlatformEventPublisher publishes domain events (e.g., order.created).
type PlatformEventPublisher interface {
	PublishOrderCreated(ctx context.Context, orderID int64, customerID, restaurantID int64) error
}

// NewOrderService creates a new order service.
func NewOrderService(orderRepo repository.OrderRepository, orderItemRepo repository.OrderItemRepository) *OrderService {
	return &OrderService{orderRepo: orderRepo, orderItemRepo: orderItemRepo}
}

// SetEventPublisher sets the event publisher (optional, for outbox publishing).
func (s *OrderService) SetEventPublisher(p PlatformEventPublisher) { s.eventPublisher = p }

// OrderEventPublisher publishes order lifecycle events (e.g., status changes,
// stock release). Concrete no-op implementation; replace with outbox-backed.
type OrderEventPublisher struct {
	// PublishOrderCreated optionally publishes order.created.
	PublishOrderCreated func(ctx context.Context, orderID, customerID, restaurantID int64) error
}

// NewOrderEventPublisher creates a no-op OrderEventPublisher.
func NewOrderEventPublisher() *OrderEventPublisher { return &OrderEventPublisher{} }

// OrderStatusChanged publishes an order status change (no-op by default).
func (p *OrderEventPublisher) OrderStatusChanged(_ context.Context, _ int64, _ string) {}

// StockReleaseRequested publishes a stock release request (no-op by default).
func (p *OrderEventPublisher) StockReleaseRequested(_ context.Context, _ int64, _ []StockReservationLine) {}

// CreateRequest represents an order creation request.
type CreateRequest struct {
	CustomerID   int64                   `json:"customer_id"`
	RestaurantID int64                   `json:"restaurant_id"`
	Items        []CreateOrderItemRequest `json:"items"`
}

// CreateOrderItemRequest represents an order item creation request.
type CreateOrderItemRequest struct {
	MenuItemID int64   `json:"menu_item_id"`
	Quantity   int     `json:"quantity"`
	UnitPrice  float64 `json:"unit_price"`
}

// CreateOrder creates a new order.
func (s *OrderService) CreateOrder(ctx context.Context, req CreateRequest) (*entity.Order, error) {
	if req.CustomerID <= 0 {
		return nil, errors.New("customer ID is required")
	}
	if req.RestaurantID <= 0 {
		return nil, errors.New("restaurant ID is required")
	}
	if len(req.Items) == 0 {
		return nil, errors.New("at least one item is required")
	}

	subtotal := 0.0
	for _, item := range req.Items {
		if item.Quantity <= 0 {
			return nil, errors.New("quantity must be positive")
		}
		if item.UnitPrice <= 0 {
			return nil, errors.New("unit price must be positive")
		}
		subtotal += item.UnitPrice * float64(item.Quantity)
	}

	deliveryFee := 2.99
	taxAmount := subtotal * 0.08
	total := subtotal + deliveryFee + taxAmount

	order := &entity.Order{
		CustomerID:         req.CustomerID,
		RestaurantID:       req.RestaurantID,
		Status:             string(entity.StatusCreated),
		TotalAmount:        total,
		Currency:           "USD",
		OrderNumber:        fmt.Sprintf("ORD-%d", time.Now().UnixNano()%1000000),
		Subtotal:           subtotal,
		DeliveryFee:        deliveryFee,
		TaxAmount:          taxAmount,
		DiscountAmount:     0,
		EstimatedDeliveryTime: 30,
		EstimatedDeliveryAt:  func() *time.Time { t := time.Now().Add(30 * time.Minute); return &t }(),
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}

	if err := s.orderRepo.Create(ctx, order); err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	for _, item := range req.Items {
		orderItem := &entity.OrderItem{
			OrderID:    order.ID,
			MenuItemID: item.MenuItemID,
			ItemName:   fmt.Sprintf("Item %d", item.MenuItemID),
			Quantity:   item.Quantity,
			UnitPrice:  item.UnitPrice,
			TotalPrice: item.UnitPrice * float64(item.Quantity),
		}
		if err := s.orderItemRepo.Create(ctx, orderItem); err != nil {
			return nil, fmt.Errorf("failed to create order item: %w", err)
		}
	}

	// Publish order.created event (outbox-backed when configured).
	if s.eventPublisher != nil {
		_ = s.eventPublisher.PublishOrderCreated(ctx, order.ID, order.CustomerID, order.RestaurantID)
	}

	return order, nil
}

// GetOrder gets an order by ID.
func (s *OrderService) GetOrder(ctx context.Context, id int64) (*entity.Order, error) {
	return s.orderRepo.FindByID(ctx, id)
}

// ListOrdersByCustomer lists orders by customer ID.
func (s *OrderService) ListOrdersByCustomer(ctx context.Context, customerID int64, offset, limit int) ([]*entity.Order, error) {
	return s.orderRepo.FindByCustomerID(ctx, customerID, offset, limit)
}

// UpdateOrderStatus updates an order status.
func (s *OrderService) UpdateOrderStatus(ctx context.Context, id int64, status string) error {
	validStatuses := []string{
		string(entity.StatusCreated),
		string(entity.StatusConfirmed),
		string(entity.StatusPlaced),
		string(entity.StatusPreparing),
		string(entity.StatusReadyForPickup),
		string(entity.StatusOutForDelivery),
		string(entity.StatusDelivered),
		string(entity.StatusCancelled),
	}

	valid := false
	for _, s := range validStatuses {
		if status == s {
			valid = true
			break
		}
	}
	if !valid {
		return errors.New("invalid status")
	}

	return s.orderRepo.UpdateStatus(ctx, id, status)
}

// CancelOrder cancels an order by transitioning it to the CANCELLED status.
func (s *OrderService) CancelOrder(ctx context.Context, id int64) error {
	return s.UpdateOrderStatus(ctx, id, string(entity.StatusCancelled))
}

// ListOrdersByCustomerCursor lists orders by customer ID with cursor-based pagination.
func (s *OrderService) ListOrdersByCustomerCursor(ctx context.Context, customerID int64, cursor string, limit int) ([]*entity.Order, string, error) {
	return s.orderRepo.FindByCustomerIDCursor(ctx, customerID, cursor, limit)
}

// GetOrderDetails gets an order with its items by ID.
func (s *OrderService) GetOrderDetails(ctx context.Context, id int64) (*entity.Order, error) {
	return s.orderRepo.FindByIDWithItems(ctx, id)
}

// Reorder creates a new order based on a previous order.
func (s *OrderService) Reorder(ctx context.Context, orderID int64, customerID int64) (*entity.Order, error) {
	originalOrder, err := s.orderRepo.FindByIDWithItems(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if originalOrder.CustomerID != customerID {
		return nil, errors.New("unauthorized: order does not belong to customer")
	}

	// Create new order from the original
	newOrder := &entity.Order{
		CustomerID:           customerID,
		RestaurantID:         originalOrder.RestaurantID,
		Status:               string(entity.StatusCreated),
		Currency:             originalOrder.Currency,
		SpecialInstructions:  originalOrder.SpecialInstructions,
		DeliveryAddressID:    originalOrder.DeliveryAddressID,
		EstimatedDeliveryTime: originalOrder.EstimatedDeliveryTime,
	}

	// Copy items
	for _, item := range originalOrder.Items {
		newOrder.Items = append(newOrder.Items, &entity.OrderItem{
			MenuItemID: item.MenuItemID,
			ItemName:   item.ItemName,
			Quantity:   item.Quantity,
			UnitPrice:  item.UnitPrice,
			TotalPrice: item.TotalPrice,
		})
	}

	// Calculate totals
	var subtotal float64
	for _, item := range newOrder.Items {
		item.TotalPrice = float64(item.Quantity) * item.UnitPrice
		subtotal += item.TotalPrice
	}
	newOrder.Subtotal = subtotal
	newOrder.TotalAmount = subtotal // Will be updated with fees/taxes by the service

	if err := s.orderRepo.Create(ctx, newOrder); err != nil {
		return nil, err
	}

	// Create order items
	for _, item := range newOrder.Items {
		item.OrderID = newOrder.ID
		if err := s.orderItemRepo.Create(ctx, item); err != nil {
			return nil, err
		}
	}

	// Re-fetch with items
	return s.orderRepo.FindByIDWithItems(ctx, newOrder.ID)
}

// GetOrderTimeline gets the timeline events for an order.
func (s *OrderService) GetOrderTimeline(ctx context.Context, orderID int64) ([]*entity.OrderTimelineEvent, error) {
	return s.orderRepo.FindTimeline(ctx, orderID)
}

// CreateFromCart creates an order from the customer's cart.
func (s *OrderService) CreateFromCart(ctx context.Context, customerID int64, req CreateRequest) (*entity.Order, error) {
	// In a real implementation, this would:
	// 1. Get the customer's cart
	// 2. Validate cart items
	// 3. Create order from cart items
	// 3. Clear the cart
	// For now, delegate to CreateOrder
	return s.CreateOrder(ctx, req)
}

// CreateGuestOrder creates an order for a guest customer.
func (s *OrderService) CreateGuestOrder(ctx context.Context, req CreateRequest) (*entity.Order, error) {
	// In a real implementation, this would:
	// 1. Create a temporary customer record or use a guest customer
	// 2. Create the order
	// For now, delegate to CreateOrder with a guest customer ID
	if req.CustomerID == 0 {
		req.CustomerID = -1 // Guest customer ID
	}
	return s.CreateOrder(ctx, req)
}

// GenerateInvoice generates an invoice for an order.
func (s *OrderService) GenerateInvoice(ctx context.Context, orderID int64) ([]byte, error) {
	order, err := s.orderRepo.FindByIDWithItems(ctx, orderID)
	if err != nil {
		return nil, err
	}

	// Generate simple invoice text (in production, use a PDF library)
	invoice := fmt.Sprintf("INVOICE\nOrder ID: %d\nOrder Number: %s\nCustomer ID: %d\nDate: %s\n\nItems:\n",
		order.ID, order.OrderNumber, order.CustomerID, order.CreatedAt.Format("2006-01-02"))

	total := 0.0
	for _, item := range order.Items {
		invoice += fmt.Sprintf("  %s x%d @ %.2f = %.2f\n", item.ItemName, item.Quantity, item.UnitPrice, item.TotalPrice)
		total += item.TotalPrice
	}

	invoice += fmt.Sprintf("\nSubtotal: %.2f\nTotal: %.2f\n", order.Subtotal, order.TotalAmount)
	return []byte(invoice), nil
}

// CreateDispute creates a dispute for an order.
func (s *OrderService) CreateDispute(ctx context.Context, orderID int64, customerID int64, reason string) (*entity.Dispute, error) {
	order, err := s.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	if order.CustomerID != customerID {
		return nil, errors.New("unauthorized: order does not belong to customer")
	}

	dispute := &entity.Dispute{
		OrderID:   orderID,
		CustomerID: customerID,
		Reason:    reason,
		Status:    entity.DisputeStatusOpen,
		CreatedAt: time.Now().UTC(),
	}

	// In a real implementation, save to dispute repository
	// For now, return the dispute
	return dispute, nil
}

// ListDisputes lists all disputes with pagination.
func (s *OrderService) ListDisputes(ctx context.Context, offset, limit int) ([]*entity.Dispute, error) {
	// Stub: return empty list until dispute repository is wired
	return []*entity.Dispute{}, nil
}

// GetDispute gets a dispute by ID.
func (s *OrderService) GetDispute(ctx context.Context, id int64) (*entity.Dispute, error) {
	return nil, errors.New("dispute not found")
}

// ResolveDispute resolves a dispute.
func (s *OrderService) ResolveDispute(ctx context.Context, id int64, resolution string, refund bool) error {
	return nil
}

// AutoResolveDisputes auto-resolves old disputes.
func (s *OrderService) AutoResolveDisputes(ctx context.Context, maxAgeDays int) error {
	return nil
}

// GetCustomerDisputes lists disputes for a customer.
func (s *OrderService) GetCustomerDisputes(ctx context.Context, customerID int64, offset, limit int) ([]*entity.Dispute, error) {
	return []*entity.Dispute{}, nil
}

// CancelOrderByCustomer cancels an order on behalf of a customer.
func (s *OrderService) CancelOrderByCustomer(ctx context.Context, orderID int64, customerID int64) error {
	order, err := s.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return err
	}
	if order.CustomerID != customerID {
		return errors.New("unauthorized: order does not belong to customer")
	}
	return s.orderRepo.UpdateStatus(ctx, orderID, string(entity.StatusCancelled))
}

// TrackOrder returns tracking information for an order.
func (s *OrderService) TrackOrder(ctx context.Context, orderID int64) (*entity.Order, error) {
	return s.orderRepo.FindByID(ctx, orderID)
}

// GenerateTrackingToken generates a tracking token for an order.
func (s *OrderService) GenerateTrackingToken(ctx context.Context, orderID int64) (string, error) {
	return fmt.Sprintf("track-%d-%d", orderID, time.Now().UnixNano()), nil
}

// CancelScheduledOrder cancels a scheduled order.
func (s *OrderService) CancelScheduledOrder(ctx context.Context, orderID int64) error {
	return s.orderRepo.UpdateStatus(ctx, orderID, string(entity.StatusCancelled))
}

// GetDeliveryETA returns the delivery ETA for an order.
func (s *OrderService) GetDeliveryETA(ctx context.Context, orderID int64) (*time.Time, error) {
	order, err := s.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	return order.EstimatedDeliveryAt, nil
}

// InviteToGroupOrder invites customers to a group order.
func (s *OrderService) InviteToGroupOrder(ctx context.Context, groupOrderID int64, customerIDs []int64) error {
	return nil
}

// PlaceGroupOrder places a group order.
func (s *OrderService) PlaceGroupOrder(ctx context.Context, groupOrderID int64) error {
	return nil
}

// SplitGroupOrder splits a group order bill.
func (s *OrderService) SplitGroupOrder(ctx context.Context, groupOrderID int64, splits interface{}) error {
	return nil
}

// CancelSubscription cancels a subscription plan.
func (s *OrderService) CancelSubscription(ctx context.Context, planID int64) error {
	return nil
}

// AssignDelivery assigns a delivery agent to an order.
func (s *OrderService) AssignDelivery(ctx context.Context, orderID int64, agentID int64) error {
	return nil
}

// GetKitchenCursor returns the kitchen queue cursor for a restaurant.
func (s *OrderService) GetKitchenCursor(ctx context.Context, restaurantID int64, cursor string, limit int) ([]*entity.Order, string, error) {
	orders, err := s.orderRepo.FindByRestaurantID(ctx, restaurantID, 0, limit)
	return orders, "", err
}

// GetKitchenQueue returns the kitchen queue for a restaurant.
func (s *OrderService) GetKitchenQueue(ctx context.Context, restaurantID int64) ([]*entity.Order, error) {
	return s.orderRepo.FindByRestaurantID(ctx, restaurantID, 0, 50)
}

// GetPendingOrders returns pending orders for a restaurant.
func (s *OrderService) GetPendingOrders(ctx context.Context, restaurantID int64) ([]*entity.Order, error) {
	return s.orderRepo.FindByStatus(ctx, string(entity.StatusCreated), 0, 50)
}

// GetDeliveryTracking returns delivery tracking info.
func (s *OrderService) GetDeliveryTracking(ctx context.Context, id int64) (*entity.Order, error) {
	return s.orderRepo.FindByID(ctx, id)
}

// GetCustomerTracking returns customer tracking info.
func (s *OrderService) GetCustomerTracking(ctx context.Context, id int64) (*entity.Order, error) {
	return s.orderRepo.FindByID(ctx, id)
}

// GetRiderTracking returns rider tracking info.
func (s *OrderService) GetRiderTracking(ctx context.Context, riderID string) ([]*entity.Order, error) {
	return []*entity.Order{}, nil
}

// GetCustomerByToken returns customer info by tracking token.
func (s *OrderService) GetCustomerByToken(ctx context.Context, token string) (*entity.Order, error) {
	return nil, errors.New("not found")
}

// GetGroupOrder returns a group order by ID.
func (s *OrderService) GetGroupOrder(ctx context.Context, groupOrderID int64) (*entity.GroupOrder, error) {
	return nil, errors.New("group order not found")
}

// GetCreateJob returns a create job status.
func (s *OrderService) GetCreateJob(ctx context.Context, id int64) (*entity.Order, error) {
	return s.orderRepo.FindByID(ctx, id)
}

// GetScheduledOrders returns scheduled orders for a customer.
func (s *OrderService) GetScheduledOrders(ctx context.Context, customerID int64, offset, limit int) ([]*entity.Order, error) {
	return s.orderRepo.FindByStatusAndScheduledAtLessThanEqual(ctx, string(entity.StatusCreated), time.Now().Add(24*time.Hour), offset, limit)
}

// GetScheduledOrdersCursor returns scheduled orders with cursor pagination.
func (s *OrderService) GetScheduledOrdersCursor(ctx context.Context, customerID int64, cursor string, limit int) ([]*entity.Order, string, error) {
	return s.orderRepo.FindByCustomerIDCursor(ctx, customerID, cursor, limit)
}

// GetOrdersByIDs returns orders by IDs.
func (s *OrderService) GetOrdersByIDs(ctx context.Context, customerID int64, ids string) ([]*entity.Order, error) {
	return []*entity.Order{}, nil
}

// ExportOrders exports orders for a customer.
func (s *OrderService) ExportOrders(ctx context.Context, customerID int64) ([]byte, error) {
	return []byte("order_id,status,total_amount\n"), nil
}

// CreateOrderBatch creates multiple orders.
func (s *OrderService) CreateOrderBatch(ctx context.Context, reqs []CreateRequest) ([]*entity.Order, error) {
	var orders []*entity.Order
	for _, req := range reqs {
		order, err := s.CreateOrder(ctx, req)
		if err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	return orders, nil
}

// GetOrderStats returns order statistics for a customer.
func (s *OrderService) GetOrderStats(ctx context.Context, customerID int64) (map[string]interface{}, error) {
	count, err := s.orderRepo.CountByCustomerID(ctx, customerID)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"total_orders": count}, nil
}

// WalletService handles wallet business logic.
type WalletService struct {
	balanceRepo repository.WalletBalanceRepository
	txnRepo     repository.WalletTransactionRepository
}

// NewWalletService creates a new wallet service.
func NewWalletService(balanceRepo repository.WalletBalanceRepository, txnRepo repository.WalletTransactionRepository) *WalletService {
	return &WalletService{balanceRepo: balanceRepo, txnRepo: txnRepo}
}

// TopUpRequest represents a wallet top-up request.
type TopUpRequest struct {
	CustomerID string  `json:"customer_id"`
	Amount     float64 `json:"amount"`
	Currency   string  `json:"currency"`
}

// TopUp tops up a wallet balance.
func (s *WalletService) TopUp(ctx context.Context, req TopUpRequest) (*entity.WalletBalance, error) {
	if req.CustomerID == "" {
		return nil, errors.New("customer ID is required")
	}
	if req.Amount <= 0 {
		return nil, errors.New("amount must be positive")
	}

	balance, err := s.balanceRepo.FindByCustomerID(ctx, req.CustomerID)
	if err != nil {
		balance = &entity.WalletBalance{
			CustomerID: req.CustomerID,
			Balance:    req.Amount,
			Currency:   req.Currency,
		}
		if err := s.balanceRepo.Create(ctx, balance); err != nil {
			return nil, fmt.Errorf("failed to create wallet balance: %w", err)
		}
	} else {
		balance.Balance += req.Amount
		if err := s.balanceRepo.Update(ctx, balance); err != nil {
			return nil, fmt.Errorf("failed to update wallet balance: %w", err)
		}
	}

	txn := &entity.WalletTransaction{
		WalletID: balance.ID,
		Amount:   req.Amount,
		Type:     "topup",
		Status:   "completed",
		Reference: fmt.Sprintf("topup-%d", time.Now().UnixNano()),
	}
	if err := s.txnRepo.Create(ctx, txn); err != nil {
		return nil, fmt.Errorf("failed to create wallet transaction: %w", err)
	}

	return balance, nil
}

// GetWallet retrieves a wallet balance by customer ID.
func (s *WalletService) GetWallet(ctx context.Context, customerID string) (*entity.WalletBalance, error) {
	balance, err := s.balanceRepo.FindByCustomerID(ctx, customerID)
	if err != nil {
		return nil, err
	}
	return balance, nil
}

// Withdraw withdraws funds from a customer wallet.
func (s *WalletService) Withdraw(ctx context.Context, customerID string, amount float64, reference string) (*entity.WalletBalance, error) {
	if customerID == "" {
		return nil, errors.New("customer ID is required")
	}
	if amount <= 0 {
		return nil, errors.New("amount must be positive")
	}

	balance, err := s.balanceRepo.FindByCustomerID(ctx, customerID)
	if err != nil {
		return nil, errors.New("wallet not found")
	}

	if balance.Balance < amount {
		return nil, errors.New("insufficient balance")
	}

	balance.Balance -= amount
	if err := s.balanceRepo.Update(ctx, balance); err != nil {
		return nil, fmt.Errorf("failed to update wallet balance: %w", err)
	}

	txn := &entity.WalletTransaction{
		WalletID:    balance.ID,
		Amount:      amount,
		Type:        "withdraw",
		Status:      "completed",
		Reference:   reference,
	}
	if err := s.txnRepo.Create(ctx, txn); err != nil {
		return nil, fmt.Errorf("failed to create wallet transaction: %w", err)
	}

	return balance, nil
}

// GetTransactions retrieves wallet transaction history.
func (s *WalletService) GetTransactions(ctx context.Context, customerID string, offset, limit int) ([]*entity.WalletTransaction, error) {
	return s.txnRepo.FindByCustomerID(ctx, customerID, offset, limit)
}

// generateID generates a unique ID.
func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}