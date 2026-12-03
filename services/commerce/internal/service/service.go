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