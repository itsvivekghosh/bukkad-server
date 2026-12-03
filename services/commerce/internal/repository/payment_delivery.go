package repository

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"time"

	"github.com/bhukkad/commerce/internal/entity"
)

// PaymentRepository provides payment data access.
type PaymentRepository interface {
	Create(ctx context.Context, payment *entity.Payment) error
	FindByID(ctx context.Context, id int64) (*entity.Payment, error)
	FindByOrderID(ctx context.Context, orderID int64) (*entity.Payment, error)
	UpdateStatus(ctx context.Context, id int64, status string, gatewayRef string) error
	FindByCustomerID(ctx context.Context, customerID string, offset, limit int) ([]*entity.Payment, error)
	Update(ctx context.Context, payment *entity.Payment) error
}

type paymentRepository struct {
	db *sql.DB
}

func NewPaymentRepository(db *sql.DB) PaymentRepository {
	return &paymentRepository{db: db}
}

func (r *paymentRepository) Create(ctx context.Context, p *entity.Payment) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO payments (order_id, customer_id, amount, currency, status, provider, gateway_ref, idempotency_key, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, now(), now())
		RETURNING id, created_at, updated_at
	`, p.OrderID, p.CustomerID, p.Amount, p.Currency, p.Status, p.Provider, p.GatewayRef, p.IdempotencyKey).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
	return err
}

func (r *paymentRepository) FindByID(ctx context.Context, id int64) (*entity.Payment, error) {
	var p entity.Payment
	err := r.db.QueryRowContext(ctx, `
		SELECT id, order_id, customer_id, amount, currency, status, provider, gateway_ref, idempotency_key, created_at, updated_at
		FROM payments WHERE id = $1
	`, id).Scan(&p.ID, &p.OrderID, &p.CustomerID, &p.Amount, &p.Currency, &p.Status, &p.Provider, &p.GatewayRef, &p.IdempotencyKey, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("payment not found")
		}
		return nil, err
	}
	return &p, nil
}

func (r *paymentRepository) FindByOrderID(ctx context.Context, orderID int64) (*entity.Payment, error) {
	var p entity.Payment
	err := r.db.QueryRowContext(ctx, `
		SELECT id, order_id, customer_id, amount, currency, status, provider, gateway_ref, idempotency_key, created_at, updated_at
		FROM payments WHERE order_id = $1
	`, orderID).Scan(&p.ID, &p.OrderID, &p.CustomerID, &p.Amount, &p.Currency, &p.Status, &p.Provider, &p.GatewayRef, &p.IdempotencyKey, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("payment not found")
		}
		return nil, err
	}
	return &p, nil
}

func (r *paymentRepository) UpdateStatus(ctx context.Context, id int64, status string, gatewayRef string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE payments SET status = $2, gateway_ref = $3, updated_at = now() WHERE id = $1
	`, id, status, gatewayRef)
	return err
}

func (r *paymentRepository) FindByCustomerID(ctx context.Context, customerID string, offset, limit int) ([]*entity.Payment, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, order_id, customer_id, amount, currency, status, provider, gateway_ref, idempotency_key, created_at, updated_at
		FROM payments WHERE customer_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`, customerID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []*entity.Payment
	for rows.Next() {
		var p entity.Payment
		if err := rows.Scan(&p.ID, &p.OrderID, &p.CustomerID, &p.Amount, &p.Currency, &p.Status, &p.Provider, &p.GatewayRef, &p.IdempotencyKey, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		payments = append(payments, &p)
	}
	return payments, nil
}

func (r *paymentRepository) Update(ctx context.Context, payment *entity.Payment) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE payments SET amount = $2, currency = $3, status = $4, provider = $5, gateway_ref = $6, idempotency_key = $7, updated_at = now() WHERE id = $1
	`, payment.ID, payment.Amount, payment.Currency, payment.Status, payment.Provider, payment.GatewayRef, payment.IdempotencyKey)
	return err
}

// WalletBalanceRepository provides wallet balance data access.
type WalletBalanceRepository interface {
	FindByCustomerID(ctx context.Context, customerID string) (*entity.WalletBalance, error)
	Create(ctx context.Context, balance *entity.WalletBalance) error
	Update(ctx context.Context, balance *entity.WalletBalance) error
}

type walletBalanceRepository struct {
	db *sql.DB
}

func NewWalletBalanceRepository(db *sql.DB) WalletBalanceRepository {
	return &walletBalanceRepository{db: db}
}

func (r *walletBalanceRepository) FindByCustomerID(ctx context.Context, customerID string) (*entity.WalletBalance, error) {
	var w entity.WalletBalance
	err := r.db.QueryRowContext(ctx, `
		SELECT id, customer_id, balance, currency, created_at, updated_at
		FROM wallet_balances WHERE customer_id = $1
	`, customerID).Scan(&w.ID, &w.CustomerID, &w.Balance, &w.Currency, &w.CreatedAt, &w.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("wallet balance not found")
		}
		return nil, err
	}
	return &w, nil
}

func (r *walletBalanceRepository) Create(ctx context.Context, w *entity.WalletBalance) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO wallet_balances (customer_id, balance, currency, created_at, updated_at)
		VALUES ($1, $2, $3, now(), now())
		RETURNING id, created_at, updated_at
	`, w.CustomerID, w.Balance, w.Currency).Scan(&w.ID, &w.CreatedAt, &w.UpdatedAt)
	return err
}

func (r *walletBalanceRepository) Update(ctx context.Context, w *entity.WalletBalance) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE wallet_balances SET balance = $2, updated_at = now() WHERE id = $1
	`, w.ID, w.Balance)
	return err
}

// WalletTransactionRepository provides wallet transaction data access.
type WalletTransactionRepository interface {
	Create(ctx context.Context, tx *entity.WalletTransaction) error
	FindByCustomerID(ctx context.Context, customerID string, offset, limit int) ([]*entity.WalletTransaction, error)
	FindByWalletID(ctx context.Context, walletID int64, offset, limit int) ([]*entity.WalletTransaction, error)
}

type walletTransactionRepository struct {
	db *sql.DB
}

func NewWalletTransactionRepository(db *sql.DB) WalletTransactionRepository {
	return &walletTransactionRepository{db: db}
}

func (r *walletTransactionRepository) Create(ctx context.Context, tx *entity.WalletTransaction) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO wallet_transactions (customer_id, type, amount, balance_after, reference, created_at)
		VALUES ($1, $2, $3, $4, $5, now())
	`, tx.CustomerID, tx.Type, tx.Amount, tx.BalanceAfter, tx.Reference)
	return err
}

func (r *walletTransactionRepository) FindByCustomerID(ctx context.Context, customerID string, offset, limit int) ([]*entity.WalletTransaction, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, wallet_id, customer_id, type, amount, balance_after, reference, created_at
		FROM wallet_transactions WHERE customer_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`, customerID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []*entity.WalletTransaction
	for rows.Next() {
		var tx entity.WalletTransaction
		if err := rows.Scan(&tx.ID, &tx.WalletID, &tx.CustomerID, &tx.Type, &tx.Amount, &tx.BalanceAfter, &tx.Reference, &tx.CreatedAt); err != nil {
			return nil, err
		}
		transactions = append(transactions, &tx)
	}
	return transactions, nil
}

func (r *walletTransactionRepository) FindByWalletID(ctx context.Context, walletID int64, offset, limit int) ([]*entity.WalletTransaction, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, wallet_id, customer_id, type, amount, balance_after, reference, created_at
		FROM wallet_transactions WHERE wallet_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`, walletID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []*entity.WalletTransaction
	for rows.Next() {
		var tx entity.WalletTransaction
		if err := rows.Scan(&tx.ID, &tx.WalletID, &tx.CustomerID, &tx.Type, &tx.Amount, &tx.BalanceAfter, &tx.Reference, &tx.CreatedAt); err != nil {
			return nil, err
		}
		transactions = append(transactions, &tx)
	}
	return transactions, nil
}

// DeliveryAgentRepository provides delivery agent data access.
type DeliveryAgentRepository interface {
	Create(ctx context.Context, agent *entity.DeliveryAgent) error
	FindByID(ctx context.Context, id int64) (*entity.DeliveryAgent, error)
	FindOnline(ctx context.Context) ([]*entity.DeliveryAgent, error)
	UpdateLocation(ctx context.Context, id int64, lat, lng float64) error
	SetOnline(ctx context.Context, id int64, online bool) error
	Update(ctx context.Context, agent *entity.DeliveryAgent) error
}

type deliveryAgentRepository struct {
	db *sql.DB
}

func NewDeliveryAgentRepository(db *sql.DB) DeliveryAgentRepository {
	return &deliveryAgentRepository{db: db}
}

func (r *deliveryAgentRepository) Create(ctx context.Context, a *entity.DeliveryAgent) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO delivery_agents (user_id, phone, vehicle_type, is_active, is_online, current_lat, current_lng, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, now(), now())
	`, a.UserID, a.PhoneNumber, a.VehicleType, a.IsActive, a.IsOnline, a.CurrentLat, a.CurrentLng)
	return err
}

func (r *deliveryAgentRepository) FindByID(ctx context.Context, id int64) (*entity.DeliveryAgent, error) {
	var a entity.DeliveryAgent
	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, phone, vehicle_type, is_active, is_online, current_lat, current_lng, created_at, updated_at
		FROM delivery_agents WHERE id = $1
	`, id).Scan(&a.ID, &a.UserID, &a.PhoneNumber, &a.VehicleType, &a.IsActive, &a.IsOnline, &a.CurrentLat, &a.CurrentLng, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("delivery agent not found")
		}
		return nil, err
	}
	return &a, nil
}

func (r *deliveryAgentRepository) FindOnline(ctx context.Context) ([]*entity.DeliveryAgent, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, phone, vehicle_type, is_active, is_online, current_lat, current_lng, created_at, updated_at
		FROM delivery_agents WHERE is_online = true AND is_active = true
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var agents []*entity.DeliveryAgent
	for rows.Next() {
		var a entity.DeliveryAgent
		if err := rows.Scan(&a.ID, &a.UserID, &a.PhoneNumber, &a.VehicleType, &a.IsActive, &a.IsOnline, &a.CurrentLat, &a.CurrentLng, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		agents = append(agents, &a)
	}
	return agents, nil
}

func (r *deliveryAgentRepository) UpdateLocation(ctx context.Context, id int64, lat, lng float64) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE delivery_agents SET current_lat = $2, current_lng = $3, updated_at = now() WHERE id = $1
	`, id, lat, lng)
	return err
}

func (r *deliveryAgentRepository) SetOnline(ctx context.Context, id int64, online bool) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE delivery_agents SET is_online = $2, updated_at = now() WHERE id = $1
	`, id, online)
	return err
}

func (r *deliveryAgentRepository) Update(ctx context.Context, agent *entity.DeliveryAgent) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE delivery_agents SET user_id = $2, phone = $3, vehicle_type = $4, is_active = $5, is_online = $6, current_lat = $7, current_lng = $8, updated_at = now() WHERE id = $1
	`, agent.ID, agent.UserID, agent.PhoneNumber, agent.VehicleType, agent.IsActive, agent.IsOnline, agent.CurrentLat, agent.CurrentLng)
	return err
}

// DeliveryAssignmentRepository provides delivery assignment data access.
type DeliveryAssignmentRepository interface {
	Create(ctx context.Context, assignment *entity.DeliveryAssignment) error
	FindByID(ctx context.Context, id int64) (*entity.DeliveryAssignment, error)
	FindByOrderID(ctx context.Context, orderID int64) (*entity.DeliveryAssignment, error)
	UpdateStatus(ctx context.Context, id int64, status string) error
}

type deliveryAssignmentRepository struct {
	db *sql.DB
}

func NewDeliveryAssignmentRepository(db *sql.DB) DeliveryAssignmentRepository {
	return &deliveryAssignmentRepository{db: db}
}

func (r *deliveryAssignmentRepository) Create(ctx context.Context, a *entity.DeliveryAssignment) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO delivery_assignments (order_id, agent_id, status, assigned_at, created_at)
		VALUES ($1, $2, $3, now(), now())
	`, a.OrderID, a.AgentID, a.Status)
	return err
}

func (r *deliveryAssignmentRepository) FindByID(ctx context.Context, id int64) (*entity.DeliveryAssignment, error) {
	var a entity.DeliveryAssignment
	err := r.db.QueryRowContext(ctx, `
		SELECT id, order_id, agent_id, status, assigned_at, picked_up_at, delivered_at, created_at
		FROM delivery_assignments WHERE id = $1
	`, id).Scan(&a.ID, &a.OrderID, &a.AgentID, &a.Status, &a.AssignedAt, &a.PickedUpAt, &a.DeliveredAt, &a.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("delivery assignment not found")
		}
		return nil, err
	}
	return &a, nil
}

func (r *deliveryAssignmentRepository) FindByOrderID(ctx context.Context, orderID int64) (*entity.DeliveryAssignment, error) {
	var a entity.DeliveryAssignment
	err := r.db.QueryRowContext(ctx, `
		SELECT id, order_id, agent_id, status, assigned_at, picked_up_at, delivered_at, created_at
		FROM delivery_assignments WHERE order_id = $1
	`, orderID).Scan(&a.ID, &a.OrderID, &a.AgentID, &a.Status, &a.AssignedAt, &a.PickedUpAt, &a.DeliveredAt, &a.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("delivery assignment not found")
		}
		return nil, err
	}
	return &a, nil
}

func (r *deliveryAssignmentRepository) UpdateStatus(ctx context.Context, id int64, status string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE delivery_assignments SET status = $2, updated_at = now() WHERE id = $1
	`, id, status)
	return err
}

// ---- In-memory stubs for advanced domains ----

type stubOrderItemRepository struct {
	mu     sync.Mutex
	items  map[int64][]*entity.OrderItem
	nextID int64
}

func NewStubOrderItemRepository() OrderItemRepository {
	return &stubOrderItemRepository{items: make(map[int64][]*entity.OrderItem)}
}

type OrderItemRepository interface {
	Create(ctx context.Context, item *entity.OrderItem) error
	FindByOrderID(ctx context.Context, orderID int64) ([]*entity.OrderItem, error)
}

func (r *stubOrderItemRepository) Create(ctx context.Context, item *entity.OrderItem) error {
	r.mu.Lock(); defer r.mu.Unlock()
	r.nextID++
	item.ID = r.nextID
	item.CreatedAt = time.Now()
	r.items[item.OrderID] = append(r.items[item.OrderID], item)
	return nil
}

func (r *stubOrderItemRepository) FindByOrderID(ctx context.Context, orderID int64) ([]*entity.OrderItem, error) {
	r.mu.Lock(); defer r.mu.Unlock()
	if items, ok := r.items[orderID]; ok {
		out := make([]*entity.OrderItem, len(items))
		copy(out, items)
		return out, nil
	}
	return nil, nil
}

type stubSubscriptionPlanRepository struct {
	mu     sync.Mutex
	items  map[int64]*entity.SubscriptionPlan
	byUser map[int64][]*entity.SubscriptionPlan
	nextID int64
}

type SubscriptionPlanRepository interface {
	Create(ctx context.Context, plan *entity.SubscriptionPlan) error
	Update(ctx context.Context, plan *entity.SubscriptionPlan) error
	FindByID(ctx context.Context, id int64) (*entity.SubscriptionPlan, error)
	FindByUserID(ctx context.Context, userID int64) ([]*entity.SubscriptionPlan, error)
	FindActivePlansDueOnOrBefore(ctx context.Context, date string) ([]*entity.SubscriptionPlan, error)
	FindByIDAndUserID(ctx context.Context, planID, userID int64) (*entity.SubscriptionPlan, error)
}

func NewStubSubscriptionPlanRepository() SubscriptionPlanRepository {
	return &stubSubscriptionPlanRepository{items: make(map[int64]*entity.SubscriptionPlan), byUser: make(map[int64][]*entity.SubscriptionPlan)}
}

func (r *stubSubscriptionPlanRepository) Create(ctx context.Context, plan *entity.SubscriptionPlan) error {
	r.mu.Lock(); defer r.mu.Unlock()
	r.nextID++
	plan.ID = r.nextID
	plan.CreatedAt = time.Now()
	r.items[plan.ID] = plan
	r.byUser[plan.UserID] = append(r.byUser[plan.UserID], plan)
	return nil
}

func (r *stubSubscriptionPlanRepository) Update(ctx context.Context, plan *entity.SubscriptionPlan) error {
	r.mu.Lock(); defer r.mu.Unlock()
	if _, ok := r.items[plan.ID]; !ok {
		return errors.New("plan not found")
	}
	r.items[plan.ID] = plan
	return nil
}

func (r *stubSubscriptionPlanRepository) FindByID(ctx context.Context, id int64) (*entity.SubscriptionPlan, error) {
	r.mu.Lock(); defer r.mu.Unlock()
	if p, ok := r.items[id]; ok {
		return p, nil
	}
	return nil, errors.New("plan not found")
}

func (r *stubSubscriptionPlanRepository) FindByUserID(ctx context.Context, userID int64) ([]*entity.SubscriptionPlan, error) {
	r.mu.Lock(); defer r.mu.Unlock()
	if plans, ok := r.byUser[userID]; ok {
		out := make([]*entity.SubscriptionPlan, len(plans))
		copy(out, plans)
		return out, nil
	}
	return nil, nil
}

func (r *stubSubscriptionPlanRepository) FindActivePlansDueOnOrBefore(ctx context.Context, date string) ([]*entity.SubscriptionPlan, error) {
	r.mu.Lock(); defer r.mu.Unlock()
	var out []*entity.SubscriptionPlan
	for _, p := range r.items {
		if p.Status == entity.SubscriptionPlanStatusActive && p.NextDeliveryDate != nil && *p.NextDeliveryDate <= date {
			out = append(out, p)
		}
	}
	return out, nil
}

func (r *stubSubscriptionPlanRepository) FindByIDAndUserID(ctx context.Context, planID, userID int64) (*entity.SubscriptionPlan, error) {
	r.mu.Lock(); defer r.mu.Unlock()
	if p, ok := r.items[planID]; ok && p.UserID == userID {
		return p, nil
	}
	return nil, errors.New("plan not found")
}

type stubSubscriptionDeliveryRepository struct {
	mu      sync.Mutex
	items   map[int64]*entity.SubscriptionDelivery
	byPlan  map[int64][]*entity.SubscriptionDelivery
	nextID  int64
}

type SubscriptionDeliveryRepository interface {
	FindByPlanIDAndScheduledDate(ctx context.Context, planID int64, scheduledDate string) (*entity.SubscriptionDelivery, error)
	FindByPlanID(ctx context.Context, planID int64) ([]*entity.SubscriptionDelivery, error)
	FindUpcomingByPlanID(ctx context.Context, planID int64) ([]*entity.SubscriptionDelivery, error)
	Create(ctx context.Context, delivery *entity.SubscriptionDelivery) error
	Update(ctx context.Context, delivery *entity.SubscriptionDelivery) error
}

func NewStubSubscriptionDeliveryRepository() SubscriptionDeliveryRepository {
	return &stubSubscriptionDeliveryRepository{items: make(map[int64]*entity.SubscriptionDelivery), byPlan: make(map[int64][]*entity.SubscriptionDelivery)}
}

func (r *stubSubscriptionDeliveryRepository) FindByPlanIDAndScheduledDate(ctx context.Context, planID int64, scheduledDate string) (*entity.SubscriptionDelivery, error) {
	r.mu.Lock(); defer r.mu.Unlock()
	if deliveries, ok := r.byPlan[planID]; ok {
		for _, d := range deliveries {
			if d.ScheduledDate == scheduledDate {
				return d, nil
			}
		}
	}
	return nil, errors.New("delivery not found")
}

func (r *stubSubscriptionDeliveryRepository) Create(ctx context.Context, delivery *entity.SubscriptionDelivery) error {
	r.mu.Lock(); defer r.mu.Unlock()
	r.nextID++
	delivery.ID = r.nextID
	r.items[delivery.ID] = delivery
	r.byPlan[delivery.PlanID] = append(r.byPlan[delivery.PlanID], delivery)
	return nil
}

func (r *stubSubscriptionDeliveryRepository) Update(ctx context.Context, delivery *entity.SubscriptionDelivery) error {
	r.mu.Lock(); defer r.mu.Unlock()
	if _, ok := r.items[delivery.ID]; !ok {
		return errors.New("delivery not found")
	}
	r.items[delivery.ID] = delivery
	return nil
}

func (r *stubSubscriptionDeliveryRepository) FindByPlanID(ctx context.Context, planID int64) ([]*entity.SubscriptionDelivery, error) {
	r.mu.Lock(); defer r.mu.Unlock()
	if deliveries, ok := r.byPlan[planID]; ok {
		return deliveries, nil
	}
	return []*entity.SubscriptionDelivery{}, nil
}

func (r *stubSubscriptionDeliveryRepository) FindUpcomingByPlanID(ctx context.Context, planID int64) ([]*entity.SubscriptionDelivery, error) {
	r.mu.Lock(); defer r.mu.Unlock()
	if deliveries, ok := r.byPlan[planID]; ok {
		now := time.Now()
		var result []*entity.SubscriptionDelivery
		for _, d := range deliveries {
			if d.ScheduledDate >= now.Format("2006-01-02") {
				result = append(result, d)
			}
		}
		return result, nil
	}
	return []*entity.SubscriptionDelivery{}, nil
}

type stubGiftCardRepository struct {
	mu     sync.Mutex
	items  map[int64]*entity.GiftCard
	byCode map[string]*entity.GiftCard
	nextID int64
}

type GiftCardRepository interface {
	Create(ctx context.Context, card *entity.GiftCard) error
	FindByCode(ctx context.Context, code string) (*entity.GiftCard, error)
	FindByID(ctx context.Context, id int64) (*entity.GiftCard, error)
FindByPurchasedBy(ctx context.Context, purchasedBy int64, offset, limit int) ([]*entity.GiftCard, error)
	Update(ctx context.Context, card *entity.GiftCard) error
}

func NewStubGiftCardRepository() GiftCardRepository {
	return &stubGiftCardRepository{items: make(map[int64]*entity.GiftCard), byCode: make(map[string]*entity.GiftCard)}
}

func (r *stubGiftCardRepository) Create(ctx context.Context, card *entity.GiftCard) error {
	r.mu.Lock(); defer r.mu.Unlock()
	r.nextID++
	card.ID = r.nextID
	card.CreatedAt = time.Now()
	r.items[card.ID] = card
	r.byCode[card.Code] = card
	return nil
}

func (r *stubGiftCardRepository) FindByCode(ctx context.Context, code string) (*entity.GiftCard, error) {
	r.mu.Lock(); defer r.mu.Unlock()
	if c, ok := r.byCode[code]; ok {
		return c, nil
	}
	return nil, errors.New("gift card not found")
}

func (r *stubGiftCardRepository) Update(ctx context.Context, card *entity.GiftCard) error {
	r.mu.Lock(); defer r.mu.Unlock()
	if _, ok := r.items[card.ID]; !ok {
		return errors.New("gift card not found")
	}
	r.items[card.ID] = card
	if card.Code != "" {
		r.byCode[card.Code] = card
	}
	return nil
}

func (r *stubGiftCardRepository) FindByID(ctx context.Context, id int64) (*entity.GiftCard, error) {
	r.mu.Lock(); defer r.mu.Unlock()
	if card, ok := r.items[id]; ok {
		return card, nil
	}
	return nil, errors.New("gift card not found")
}

func (r *stubGiftCardRepository) FindByPurchasedBy(ctx context.Context, purchasedBy int64, offset, limit int) ([]*entity.GiftCard, error) {
	r.mu.Lock(); defer r.mu.Unlock()
	var out []*entity.GiftCard
	for _, c := range r.items {
		if c.PurchasedBy != nil && *c.PurchasedBy == purchasedBy {
			out = append(out, c)
		}
	}
	return out, nil
}

type stubGroupOrderRepository struct {
	mu     sync.Mutex
	items  map[int64]*entity.GroupOrder
	nextID int64
}

type GroupOrderRepository interface {
	Create(ctx context.Context, order *entity.GroupOrder) error
	FindByID(ctx context.Context, id int64) (*entity.GroupOrder, error)
	Update(ctx context.Context, order *entity.GroupOrder) error
}

func NewStubGroupOrderRepository() GroupOrderRepository {
	return &stubGroupOrderRepository{items: make(map[int64]*entity.GroupOrder)}
}

func (r *stubGroupOrderRepository) Create(ctx context.Context, order *entity.GroupOrder) error {
	r.mu.Lock(); defer r.mu.Unlock()
	r.nextID++
	order.ID = r.nextID
	order.CreatedAt = time.Now()
	order.UpdatedAt = time.Now()
	r.items[order.ID] = order
	return nil
}

func (r *stubGroupOrderRepository) FindByID(ctx context.Context, id int64) (*entity.GroupOrder, error) {
	r.mu.Lock(); defer r.mu.Unlock()
	if o, ok := r.items[id]; ok {
		return o, nil
	}
	return nil, errors.New("group order not found")
}

func (r *stubGroupOrderRepository) Update(ctx context.Context, order *entity.GroupOrder) error {
	r.mu.Lock(); defer r.mu.Unlock()
	if _, ok := r.items[order.ID]; !ok {
		return errors.New("group order not found")
	}
	order.UpdatedAt = time.Now()
	r.items[order.ID] = order
	return nil
}

type stubDunningRunRepository struct {
	mu     sync.Mutex
	items  map[int64]*entity.DunningRun
	byStat map[string][]*entity.DunningRun
	nextID int64
}

type DunningRunRepository interface {
	Create(ctx context.Context, run *entity.DunningRun) error
	FindByStatus(ctx context.Context, status string) ([]*entity.DunningRun, error)
	FindByID(ctx context.Context, id int64) (*entity.DunningRun, error)
	FindByPaymentID(ctx context.Context, paymentID int64) ([]*entity.DunningRun, error)
	Update(ctx context.Context, run *entity.DunningRun) error
	FindByStatusAndScheduledBefore(ctx context.Context, status string, before time.Time) ([]*entity.DunningRun, error)
}

func NewStubDunningRunRepository() DunningRunRepository {
	return &stubDunningRunRepository{items: make(map[int64]*entity.DunningRun), byStat: make(map[string][]*entity.DunningRun)}
}

func (r *stubDunningRunRepository) Create(ctx context.Context, run *entity.DunningRun) error {
	r.mu.Lock(); defer r.mu.Unlock()
	r.nextID++
	run.ID = r.nextID
	run.CreatedAt = time.Now()
	r.items[run.ID] = run
	r.byStat[run.Status] = append(r.byStat[run.Status], run)
	return nil
}

func (r *stubDunningRunRepository) FindByStatus(ctx context.Context, status string) ([]*entity.DunningRun, error) {
	r.mu.Lock(); defer r.mu.Unlock()
	if runs, ok := r.byStat[status]; ok {
		out := make([]*entity.DunningRun, len(runs))
		copy(out, runs)
		return out, nil
	}
	return nil, nil
}

func (r *stubDunningRunRepository) FindByID(ctx context.Context, id int64) (*entity.DunningRun, error) {
	r.mu.Lock(); defer r.mu.Unlock()
	if run, ok := r.items[id]; ok {
		return run, nil
	}
	return nil, errors.New("dunning run not found")
}

func (r *stubDunningRunRepository) FindByPaymentID(ctx context.Context, paymentID int64) ([]*entity.DunningRun, error) {
	r.mu.Lock(); defer r.mu.Unlock()
	var result []*entity.DunningRun
	for _, run := range r.items {
		if run.PaymentID == paymentID {
			result = append(result, run)
		}
	}
	return result, nil
}

func (r *stubDunningRunRepository) Update(ctx context.Context, run *entity.DunningRun) error {
	r.mu.Lock(); defer r.mu.Unlock()
	if _, ok := r.items[run.ID]; !ok {
		return errors.New("dunning run not found")
	}
	r.items[run.ID] = run
	return nil
}

func (r *stubDunningRunRepository) FindByStatusAndScheduledBefore(ctx context.Context, status string, before time.Time) ([]*entity.DunningRun, error) {
	r.mu.Lock(); defer r.mu.Unlock()
	var result []*entity.DunningRun
	for _, run := range r.items {
		if run.Status == status && run.ScheduledAt.Before(before) {
			result = append(result, run)
		}
	}
	return result, nil
}

type stubSettlementRunRepository struct {
	mu     sync.Mutex
	items  map[int64]*entity.SettlementRun
	nextID int64
}

type SettlementRunRepository interface {
	Create(ctx context.Context, run *entity.SettlementRun) error
	Update(ctx context.Context, run *entity.SettlementRun) error
	FindByID(ctx context.Context, id int64) (*entity.SettlementRun, error)
	FindByDateRange(ctx context.Context, from, to string) ([]*entity.SettlementRun, error)
	FindByStatus(ctx context.Context, status string) ([]*entity.SettlementRun, error)
}

func NewStubSettlementRunRepository() SettlementRunRepository {
	return &stubSettlementRunRepository{items: make(map[int64]*entity.SettlementRun)}
}

func (r *stubSettlementRunRepository) Create(ctx context.Context, run *entity.SettlementRun) error {
	r.mu.Lock(); defer r.mu.Unlock()
	r.nextID++
	run.ID = r.nextID
	run.CreatedAt = time.Now()
	run.UpdatedAt = time.Now()
	r.items[run.ID] = run
	return nil
}

func (r *stubSettlementRunRepository) Update(ctx context.Context, run *entity.SettlementRun) error {
	r.mu.Lock(); defer r.mu.Unlock()
	if _, ok := r.items[run.ID]; !ok {
		return errors.New("settlement run not found")
	}
	run.UpdatedAt = time.Now()
	r.items[run.ID] = run
	return nil
}

func (r *stubSettlementRunRepository) FindByID(ctx context.Context, id int64) (*entity.SettlementRun, error) {
	r.mu.Lock(); defer r.mu.Unlock()
	if run, ok := r.items[id]; ok {
		return run, nil
	}
	return nil, errors.New("settlement run not found")
}

func (r *stubSettlementRunRepository) FindByDateRange(ctx context.Context, from, to string) ([]*entity.SettlementRun, error) {
	r.mu.Lock(); defer r.mu.Unlock()
	var result []*entity.SettlementRun
	for _, run := range r.items {
		if run.RunDate >= from && run.RunDate <= to {
			result = append(result, run)
		}
	}
	return result, nil
}

func (r *stubSettlementRunRepository) FindByStatus(ctx context.Context, status string) ([]*entity.SettlementRun, error) {
	r.mu.Lock(); defer r.mu.Unlock()
	var result []*entity.SettlementRun
	for _, run := range r.items {
		if run.Status == status {
			result = append(result, run)
		}
	}
	return result, nil
}

type stubRestaurantSettlementRepository struct {
	mu     sync.Mutex
	items  map[int64]*entity.RestaurantSettlement
	nextID int64
}

type RestaurantSettlementRepository interface {
	Create(ctx context.Context, s *entity.RestaurantSettlement) error
	FindByID(ctx context.Context, id int64) (*entity.RestaurantSettlement, error)
	FindByRunID(ctx context.Context, runID int64) ([]*entity.RestaurantSettlement, error)
	FindByRestaurantID(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.RestaurantSettlement, error)
	FindByDateRange(ctx context.Context, from, to string) ([]*entity.RestaurantSettlement, error)
	Update(ctx context.Context, s *entity.RestaurantSettlement) error
}

func NewStubRestaurantSettlementRepository() RestaurantSettlementRepository {
	return &stubRestaurantSettlementRepository{items: make(map[int64]*entity.RestaurantSettlement)}
}

func (r *stubRestaurantSettlementRepository) Create(ctx context.Context, s *entity.RestaurantSettlement) error {
	r.mu.Lock(); defer r.mu.Unlock()
	r.nextID++
	s.ID = r.nextID
	r.items[s.ID] = s
	return nil
}

func (r *stubRestaurantSettlementRepository) FindByID(ctx context.Context, id int64) (*entity.RestaurantSettlement, error) {
	r.mu.Lock(); defer r.mu.Unlock()
	if s, ok := r.items[id]; ok {
		return s, nil
	}
	return nil, errors.New("restaurant settlement not found")
}

func (r *stubRestaurantSettlementRepository) FindByRunID(ctx context.Context, runID int64) ([]*entity.RestaurantSettlement, error) {
	r.mu.Lock(); defer r.mu.Unlock()
	var result []*entity.RestaurantSettlement
	for _, s := range r.items {
		if s.SettlementRunID == runID {
			result = append(result, s)
		}
	}
	return result, nil
}

func (r *stubRestaurantSettlementRepository) FindByRestaurantID(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.RestaurantSettlement, error) {
	r.mu.Lock(); defer r.mu.Unlock()
	var result []*entity.RestaurantSettlement
	for _, s := range r.items {
		if s.RestaurantID == restaurantID {
			result = append(result, s)
		}
	}
	return result, nil
}

func (r *stubRestaurantSettlementRepository) FindByDateRange(ctx context.Context, from, to string) ([]*entity.RestaurantSettlement, error) {
	r.mu.Lock(); defer r.mu.Unlock()
	var result []*entity.RestaurantSettlement
	for _, s := range r.items {
		// Stub has no date column; return all (SQL impl filters by join)
		result = append(result, s)
	}
	return result, nil
}

func (r *stubRestaurantSettlementRepository) Update(ctx context.Context, s *entity.RestaurantSettlement) error {
	r.mu.Lock(); defer r.mu.Unlock()
	if _, ok := r.items[s.ID]; !ok {
		return errors.New("restaurant settlement not found")
	}
	r.items[s.ID] = s
	return nil
}

type stubOrderTimelineEventRepository struct {
	mu     sync.Mutex
	items  map[int64][]*entity.OrderTimelineEvent
	nextID int64
}

type OrderTimelineEventRepository interface {
	Create(ctx context.Context, event *entity.OrderTimelineEvent) error
	FindByOrderIDOrderByCreatedAtAsc(ctx context.Context, orderID int64) ([]*entity.OrderTimelineEvent, error)
}

func NewStubOrderTimelineEventRepository() OrderTimelineEventRepository {
	return &stubOrderTimelineEventRepository{items: make(map[int64][]*entity.OrderTimelineEvent)}
}

func (r *stubOrderTimelineEventRepository) Create(ctx context.Context, event *entity.OrderTimelineEvent) error {
	r.mu.Lock(); defer r.mu.Unlock()
	r.nextID++
	event.ID = r.nextID
	r.items[event.OrderID] = append(r.items[event.OrderID], event)
	return nil
}

func (r *stubOrderTimelineEventRepository) FindByOrderIDOrderByCreatedAtAsc(ctx context.Context, orderID int64) ([]*entity.OrderTimelineEvent, error) {
	r.mu.Lock(); defer r.mu.Unlock()
	if events, ok := r.items[orderID]; ok {
		out := make([]*entity.OrderTimelineEvent, len(events))
		copy(out, events)
		return out, nil
	}
	return nil, nil
}
