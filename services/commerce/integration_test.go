package commerce

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/bhukkad/commerce/internal/entity"
	"github.com/bhukkad/commerce/internal/service"
)

// ---- In-memory stub repositories for commerce testing ----

type stubOrderRepository struct {
	items  map[int64]*entity.Order
	nextID int64
}

func newStubOrderRepository() *stubOrderRepository {
	return &stubOrderRepository{items: make(map[int64]*entity.Order)}
}

func (r *stubOrderRepository) Create(ctx context.Context, order *entity.Order) error {
	r.nextID++
	order.ID = r.nextID
	now := time.Now()
	order.CreatedAt = now
	order.UpdatedAt = now
	r.items[r.nextID] = order
	return nil
}

func (r *stubOrderRepository) FindByID(ctx context.Context, id int64) (*entity.Order, error) {
	if o, ok := r.items[id]; ok {
		return o, nil
	}
	return nil, errors.New("order not found")
}

func (r *stubOrderRepository) FindByCustomerID(ctx context.Context, customerID int64, offset, limit int) ([]*entity.Order, error) {
	var result []*entity.Order
	for _, o := range r.items {
		if o.CustomerID == customerID {
			result = append(result, o)
		}
	}
	return result, nil
}

func (r *stubOrderRepository) FindByRestaurantID(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.Order, error) {
	var result []*entity.Order
	for _, o := range r.items {
		if o.RestaurantID == restaurantID {
			result = append(result, o)
		}
	}
	return result, nil
}

func (r *stubOrderRepository) FindByStatus(ctx context.Context, status string, offset, limit int) ([]*entity.Order, error) {
	var result []*entity.Order
	for _, o := range r.items {
		if o.Status == status {
			result = append(result, o)
		}
	}
	return result, nil
}

func (r *stubOrderRepository) FindByStatusAndScheduledAtLessThanEqual(ctx context.Context, status string, scheduledAt time.Time, offset, limit int) ([]*entity.Order, error) {
	var result []*entity.Order
	for _, o := range r.items {
		if o.Status == status && o.ScheduledAt != nil && !o.ScheduledAt.After(scheduledAt) {
			result = append(result, o)
		}
	}
	return result, nil
}

func (r *stubOrderRepository) UpdateStatus(ctx context.Context, id int64, status string) error {
	if o, ok := r.items[id]; ok {
		o.Status = status
		o.UpdatedAt = time.Now()
		return nil
	}
	return errors.New("order not found")
}

func (r *stubOrderRepository) CountByCustomerID(ctx context.Context, customerID int64) (int64, error) {
	var count int64
	for _, o := range r.items {
		if o.CustomerID == customerID {
			count++
		}
	}
	return count, nil
}

func (r *stubOrderRepository) CountByRestaurantID(ctx context.Context, restaurantID int64) (int64, error) {
	var count int64
	for _, o := range r.items {
		if o.RestaurantID == restaurantID {
			count++
		}
	}
	return count, nil
}

func (r *stubOrderRepository) CountByStatus(ctx context.Context, status string) (int64, error) {
	var count int64
	for _, o := range r.items {
		if o.Status == status {
			count++
		}
	}
	return count, nil
}

func (r *stubOrderRepository) ExistsByID(ctx context.Context, id int64) (bool, error) {
	_, ok := r.items[id]
	return ok, nil
}

func (r *stubOrderRepository) FindByIDWithItems(ctx context.Context, id int64) (*entity.Order, error) {
	order, err := r.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	// In a real implementation, this would fetch items
	// For now, return order with empty items
	return order, nil
}

func (r *stubOrderRepository) FindByCustomerIDCursor(ctx context.Context, customerID int64, cursor string, limit int) ([]*entity.Order, string, error) {
	var result []*entity.Order
	for _, o := range r.items {
		if o.CustomerID == customerID {
			result = append(result, o)
		}
	}
	// Simple implementation - just return all matching orders
	nextCursor := ""
	if len(result) > 0 {
		nextCursor = result[len(result)-1].CreatedAt.Format(time.RFC3339Nano)
	}
	return result, nextCursor, nil
}

func (r *stubOrderRepository) FindTimeline(ctx context.Context, orderID int64) ([]*entity.OrderTimelineEvent, error) {
	// Return empty timeline for stub
	return []*entity.OrderTimelineEvent{}, nil
}

type stubOrderItemRepository struct {
	items  map[int64]*entity.OrderItem
	nextID int64
}

func newStubOrderItemRepository() *stubOrderItemRepository {
	return &stubOrderItemRepository{items: make(map[int64]*entity.OrderItem)}
}

func (r *stubOrderItemRepository) Create(ctx context.Context, item *entity.OrderItem) error {
	r.nextID++
	item.ID = r.nextID
	item.CreatedAt = time.Now()
	r.items[r.nextID] = item
	return nil
}

func (r *stubOrderItemRepository) FindByID(ctx context.Context, id int64) (*entity.OrderItem, error) {
	if item, ok := r.items[id]; ok {
		return item, nil
	}
	return nil, errors.New("order item not found")
}

func (r *stubOrderItemRepository) FindByOrderID(ctx context.Context, orderID int64) ([]*entity.OrderItem, error) {
	var result []*entity.OrderItem
	for _, item := range r.items {
		if item.OrderID == orderID {
			result = append(result, item)
		}
	}
	return result, nil
}

func (r *stubOrderItemRepository) Update(ctx context.Context, item *entity.OrderItem) error {
	if _, ok := r.items[item.ID]; !ok {
		return errors.New("order item not found")
	}
	r.items[item.ID] = item
	return nil
}

func (r *stubOrderItemRepository) Delete(ctx context.Context, id int64) error {
	if _, ok := r.items[id]; !ok {
		return errors.New("order item not found")
	}
	delete(r.items, id)
	return nil
}

// ---- Test: Order CRUD ----

func TestCommerceIntegration_OrderCRUD(t *testing.T) {
	orderRepo := newStubOrderRepository()
	orderItemRepo := newStubOrderItemRepository()

	orderService := service.NewOrderService(orderRepo, orderItemRepo)

	ctx := context.Background()

	// Create an order
	order, err := orderService.CreateOrder(ctx, service.CreateRequest{
		CustomerID:   1,
		RestaurantID: 10,
		Items: []service.CreateOrderItemRequest{
			{MenuItemID: 100, Quantity: 2, UnitPrice: 12.99},
			{MenuItemID: 101, Quantity: 1, UnitPrice: 8.50},
		},
	})
	if err != nil {
		t.Fatalf("order create failed: %v", err)
	}
	if order.ID == 0 {
		t.Fatal("expected non-zero order ID")
	}
	if order.CustomerID != 1 {
		t.Fatalf("expected customer ID 1, got %d", order.CustomerID)
	}
	if order.RestaurantID != 10 {
		t.Fatalf("expected restaurant ID 10, got %d", order.RestaurantID)
	}
	if order.Status != string(entity.StatusCreated) {
		t.Fatalf("expected status CREATED, got %s", order.Status)
	}
	if order.TotalAmount <= 0 || math.Abs(order.Subtotal-34.48) > 0.001 {
		t.Fatalf("expected subtotal 34.48 and positive total, got subtotal=%f total=%f", order.Subtotal, order.TotalAmount)
	}

	// Get order
	got, err := orderService.GetOrder(ctx, order.ID)
	if err != nil {
		t.Fatalf("order get failed: %v", err)
	}
	if got.ID != order.ID {
		t.Fatalf("expected order ID %d, got %d", order.ID, got.ID)
	}
	if got.TotalAmount <= 0 {
		t.Fatalf("expected positive total, got %f", got.TotalAmount)
	}

	// List orders by customer
	orders, err := orderService.ListOrdersByCustomer(ctx, 1, 0, 10)
	if err != nil {
		t.Fatalf("order list by customer failed: %v", err)
	}
	if len(orders) == 0 {
		t.Fatal("expected at least 1 order")
	}
	if orders[0].ID != order.ID {
		t.Fatalf("expected order ID %d, got %d", order.ID, orders[0].ID)
	}

	// List orders by restaurant
	restaurantOrders, err := orderRepo.FindByRestaurantID(ctx, 10, 0, 10)
	if err != nil {
		t.Fatalf("order list by restaurant failed: %v", err)
	}
	if len(restaurantOrders) == 0 {
		t.Fatal("expected at least 1 restaurant order")
	}

	// Update order status
	err = orderService.UpdateOrderStatus(ctx, order.ID, string(entity.StatusConfirmed))
	if err != nil {
		t.Fatalf("order status update failed: %v", err)
	}
	updatedOrder, err := orderRepo.FindByID(ctx, order.ID)
	if err != nil {
		t.Fatalf("order find by id failed: %v", err)
	}
	if updatedOrder.Status != string(entity.StatusConfirmed) {
		t.Fatalf("expected status CONFIRMED, got %s", updatedOrder.Status)
	}

	// Update order status to invalid (should fail)
	err = orderService.UpdateOrderStatus(ctx, order.ID, "INVALID_STATUS")
	if err == nil {
		t.Fatal("expected error for invalid status")
	}

	// Order count by customer
	count, err := orderRepo.CountByCustomerID(ctx, 1)
	if err != nil {
		t.Fatalf("order count by customer failed: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected order count 1, got %d", count)
	}

	// Order count by status
	count, err = orderRepo.CountByStatus(ctx, string(entity.StatusConfirmed))
	if err != nil {
		t.Fatalf("order count by status failed: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected order count 1 for CONFIRMED, got %d", count)
	}

	// Exists by ID
	exists, err := orderRepo.ExistsByID(ctx, order.ID)
	if err != nil {
		t.Fatalf("order exists check failed: %v", err)
	}
	if !exists {
		t.Fatal("expected order to exist")
	}

	// Exists by non-existent ID
	exists, err = orderRepo.ExistsByID(ctx, 99999)
	if err != nil {
		t.Fatalf("order exists check for non-existent failed: %v", err)
	}
	if exists {
		t.Fatal("expected order not to exist")
	}
}

// ---- Test: Order Validation ----

func TestCommerceIntegration_OrderValidation(t *testing.T) {
	orderRepo := newStubOrderRepository()
	orderItemRepo := newStubOrderItemRepository()

	orderService := service.NewOrderService(orderRepo, orderItemRepo)

	ctx := context.Background()

	// Create order with missing customer ID
	_, err := orderService.CreateOrder(ctx, service.CreateRequest{
		RestaurantID: 10,
		Items: []service.CreateOrderItemRequest{
			{MenuItemID: 100, Quantity: 1, UnitPrice: 10.00},
		},
	})
	if err == nil {
		t.Fatal("expected error for missing customer ID")
	}

	// Create order with missing restaurant ID
	_, err = orderService.CreateOrder(ctx, service.CreateRequest{
		CustomerID: 1,
		Items: []service.CreateOrderItemRequest{
			{MenuItemID: 100, Quantity: 1, UnitPrice: 10.00},
		},
	})
	if err == nil {
		t.Fatal("expected error for missing restaurant ID")
	}

	// Create order with no items
	_, err = orderService.CreateOrder(ctx, service.CreateRequest{
		CustomerID:   1,
		RestaurantID: 10,
		Items:        []service.CreateOrderItemRequest{},
	})
	if err == nil {
		t.Fatal("expected error for no items")
	}

	// Create order with invalid item (quantity <= 0)
	_, err = orderService.CreateOrder(ctx, service.CreateRequest{
		CustomerID:   1,
		RestaurantID: 10,
		Items: []service.CreateOrderItemRequest{
			{MenuItemID: 100, Quantity: 0, UnitPrice: 10.00},
		},
	})
	if err == nil {
		t.Fatal("expected error for zero quantity")
	}

	// Create order with invalid item (unit price <= 0)
	_, err = orderService.CreateOrder(ctx, service.CreateRequest{
		CustomerID:   1,
		RestaurantID: 10,
		Items: []service.CreateOrderItemRequest{
			{MenuItemID: 100, Quantity: 1, UnitPrice: 0},
		},
	})
	if err == nil {
		t.Fatal("expected error for zero unit price")
	}
}

// ---- Test: Payment Service ----

func TestCommerceIntegration_PaymentService(t *testing.T) {
	paymentRepo := newStubPaymentRepository()
	walletBalanceRepo := newStubWalletBalanceRepository()
	walletTxnRepo := newStubWalletTransactionRepository()

	paymentService := service.NewPaymentService(paymentRepo, walletBalanceRepo, walletTxnRepo)

	ctx := context.Background()

	// Process a payment (CustomerID is string in Payment entity)
	payment, err := paymentService.ProcessPayment(ctx, 1, "customer_1", 50.00, "CARD", "idem_key_1")
	if err != nil {
		t.Fatalf("payment process failed: %v", err)
	}
	if payment.ID == 0 {
		t.Fatal("expected non-zero payment ID")
	}
	if payment.OrderID != 1 {
		t.Fatalf("expected order ID 1, got %d", payment.OrderID)
	}
	if payment.Amount != 50.00 {
		t.Fatalf("expected amount 50.00, got %f", payment.Amount)
	}
	if payment.Status != string(entity.PaymentStatusSuccess) {
		t.Fatalf("expected status SUCCESS, got %s", payment.Status)
	}

	// Get payment by order ID
	got, err := paymentRepo.FindByOrderID(ctx, 1)
	if err != nil {
		t.Fatalf("payment find by order ID failed: %v", err)
	}
	if got.ID != payment.ID {
		t.Fatalf("expected payment ID %d, got %d", payment.ID, got.ID)
	}

	// Process duplicate payment with same idempotency key (should return existing)
	dupPayment, err := paymentService.ProcessPayment(ctx, 1, "customer_1", 50.00, "CARD", "idem_key_1")
	if err != nil {
		t.Fatalf("duplicate payment process failed: %v", err)
	}
	if dupPayment.ID != payment.ID {
		t.Fatalf("expected same payment ID %d, got %d", payment.ID, dupPayment.ID)
	}

	// Process payment with invalid order ID
	_, err = paymentService.ProcessPayment(ctx, 0, "customer_1", 50.00, "CARD", "idem_key_2")
	if err == nil {
		t.Fatal("expected error for invalid order ID")
	}

	// Process payment with empty customer ID
	_, err = paymentService.ProcessPayment(ctx, 2, "", 50.00, "CARD", "idem_key_3")
	if err == nil {
		t.Fatal("expected error for empty customer ID")
	}

	// Process payment with zero amount
	_, err = paymentService.ProcessPayment(ctx, 2, "customer_1", 0, "CARD", "idem_key_4")
	if err == nil {
		t.Fatal("expected error for zero amount")
	}
}

// ---- Stub payment repositories ----

type stubPaymentRepository struct {
	items  map[int64]*entity.Payment
	nextID int64
}

func newStubPaymentRepository() *stubPaymentRepository {
	return &stubPaymentRepository{items: make(map[int64]*entity.Payment)}
}

func (r *stubPaymentRepository) Create(ctx context.Context, payment *entity.Payment) error {
	r.nextID++
	payment.ID = r.nextID
	now := time.Now()
	payment.CreatedAt = now
	payment.UpdatedAt = now
	r.items[r.nextID] = payment
	return nil
}

func (r *stubPaymentRepository) FindByID(ctx context.Context, id int64) (*entity.Payment, error) {
	if p, ok := r.items[id]; ok {
		return p, nil
	}
	return nil, errors.New("payment not found")
}

func (r *stubPaymentRepository) FindByOrderID(ctx context.Context, orderID int64) (*entity.Payment, error) {
	for _, p := range r.items {
		if p.OrderID == orderID {
			return p, nil
		}
	}
	return nil, errors.New("payment not found")
}

func (r *stubPaymentRepository) UpdateStatus(ctx context.Context, id int64, status string, gatewayRef string) error {
	if p, ok := r.items[id]; ok {
		p.Status = status
		p.GatewayRef = gatewayRef
		p.UpdatedAt = time.Now()
		return nil
	}
	return errors.New("payment not found")
}

func (r *stubPaymentRepository) FindByCustomerID(ctx context.Context, customerID string, offset, limit int) ([]*entity.Payment, error) {
	var result []*entity.Payment
	for _, p := range r.items {
		if p.CustomerID == customerID {
			result = append(result, p)
		}
	}
	return result, nil
}

func (r *stubPaymentRepository) Update(ctx context.Context, payment *entity.Payment) error {
	if _, ok := r.items[payment.ID]; ok {
		r.items[payment.ID] = payment
		payment.UpdatedAt = time.Now()
		return nil
	}
	return errors.New("payment not found")
}

type stubWalletBalanceRepository struct {
	items  map[string]*entity.WalletBalance
	nextID int64
}

func newStubWalletBalanceRepository() *stubWalletBalanceRepository {
	return &stubWalletBalanceRepository{items: make(map[string]*entity.WalletBalance)}
}

func (r *stubWalletBalanceRepository) Create(ctx context.Context, balance *entity.WalletBalance) error {
	r.nextID++
	balance.ID = r.nextID
	now := time.Now()
	balance.CreatedAt = now
	balance.UpdatedAt = now
	r.items[balance.CustomerID] = balance
	return nil
}

func (r *stubWalletBalanceRepository) FindByCustomerID(ctx context.Context, customerID string) (*entity.WalletBalance, error) {
	if b, ok := r.items[customerID]; ok {
		return b, nil
	}
	return nil, errors.New("wallet balance not found")
}

func (r *stubWalletBalanceRepository) Update(ctx context.Context, balance *entity.WalletBalance) error {
	if _, ok := r.items[balance.CustomerID]; !ok {
		return errors.New("wallet balance not found")
	}
	r.items[balance.CustomerID] = balance
	return nil
}

type stubWalletTransactionRepository struct {
	items  map[int64]*entity.WalletTransaction
	nextID int64
}

func newStubWalletTransactionRepository() *stubWalletTransactionRepository {
	return &stubWalletTransactionRepository{items: make(map[int64]*entity.WalletTransaction)}
}

func (r *stubWalletTransactionRepository) Create(ctx context.Context, txn *entity.WalletTransaction) error {
	r.nextID++
	txn.ID = r.nextID
	txn.CreatedAt = time.Now()
	r.items[r.nextID] = txn
	return nil
}

func (r *stubWalletTransactionRepository) FindByCustomerID(ctx context.Context, customerID string, offset, limit int) ([]*entity.WalletTransaction, error) {
	var result []*entity.WalletTransaction
	for _, txn := range r.items {
		if txn.CustomerID == customerID {
			result = append(result, txn)
		}
	}
	return result, nil
}

func (r *stubWalletTransactionRepository) FindByWalletID(ctx context.Context, walletID int64, offset, limit int) ([]*entity.WalletTransaction, error) {
	var result []*entity.WalletTransaction
	for _, txn := range r.items {
		if txn.WalletID == walletID {
			result = append(result, txn)
		}
	}
	return result, nil
}
