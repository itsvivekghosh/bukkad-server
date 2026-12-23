package payment

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	delivery_domain "github.com/bhukkad/commerce/internal/domain/delivery"
	"github.com/bhukkad/commerce/internal/domain/payment"
	"github.com/bhukkad/commerce/pkg/database"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

type Repository struct {
	db *pgxpool.Pool
}

func New(db *database.Pool) *Repository {
	return &Repository{db: db.GetPool()}
}

// Transaction executes fn within a database transaction.
func (r *Repository) Transaction(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p)
		}
	}()
	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			return fmt.Errorf("transaction failed: %v, rollback failed: %w", err, rbErr)
		}
		return err
	}
	return tx.Commit(ctx)
}

func (r *Repository) CreatePayment(ctx context.Context, p *payment.Payment) (*payment.Payment, error) {
	query := `
		INSERT INTO payments (order_id, customer_id, amount, currency, status, provider, provider_ref, purpose, payment_method, wallet_amount, gateway_amount, transaction_id, gateway_order_id, gateway_payment_id, idempotency_key)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15) RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		p.OrderID, p.CustomerID, p.Amount, p.Currency, p.Status, p.Provider, p.ProviderRef,
		p.Purpose, p.PaymentMethod, p.WalletAmount, p.GatewayAmount,
		p.TransactionID, p.GatewayOrderID, p.GatewayPaymentID, p.IdempotencyKey,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("create payment: %w", err)
	}
	return p, nil
}

// OrderExists reports whether an order row exists (used to reject payments
// against non-existent orders instead of relying on a legacy FK that most
// deployments' payments table does not have).
func (r *Repository) OrderExists(ctx context.Context, orderID int64) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM orders WHERE id = $1)`, orderID).Scan(&exists)
	return exists, err
}

func (r *Repository) GetPaymentByID(ctx context.Context, id int64) (*payment.Payment, error) {
	query := `SELECT id, order_id, customer_id, amount, COALESCE(currency,''), COALESCE(status,''), COALESCE(provider,''), COALESCE(provider_ref,''), created_at, updated_at, COALESCE(purpose,''), COALESCE(payment_method,''), wallet_amount, gateway_amount, COALESCE(transaction_id,''), COALESCE(gateway_order_id,''), COALESCE(gateway_payment_id,''), COALESCE(idempotency_key,''), COALESCE(payment_gateway_response,''), completed_at FROM payments WHERE id = $1`
	var p payment.Payment
	err := r.db.QueryRow(ctx, query, id).Scan(
		&p.ID, &p.OrderID, &p.CustomerID, &p.Amount, &p.Currency, &p.Status,
		&p.Provider, &p.ProviderRef, &p.CreatedAt, &p.UpdatedAt, &p.Purpose,
		&p.PaymentMethod, &p.WalletAmount, &p.GatewayAmount, &p.TransactionID,
		&p.GatewayOrderID, &p.GatewayPaymentID, &p.IdempotencyKey,
		&p.PaymentGatewayResponse, &p.CompletedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repository) GetPaymentByIdempotencyKey(ctx context.Context, key string) (*payment.Payment, error) {
	query := `SELECT id, order_id, customer_id, amount, COALESCE(currency,''), COALESCE(status,''), COALESCE(provider,''), COALESCE(provider_ref,''), created_at, updated_at, COALESCE(purpose,''), COALESCE(payment_method,''), wallet_amount, gateway_amount, COALESCE(transaction_id,''), COALESCE(gateway_order_id,''), COALESCE(gateway_payment_id,''), COALESCE(idempotency_key,''), COALESCE(payment_gateway_response,''), completed_at FROM payments WHERE idempotency_key = $1`
	var p payment.Payment
	err := r.db.QueryRow(ctx, query, key).Scan(
		&p.ID, &p.OrderID, &p.CustomerID, &p.Amount, &p.Currency, &p.Status,
		&p.Provider, &p.ProviderRef, &p.CreatedAt, &p.UpdatedAt, &p.Purpose,
		&p.PaymentMethod, &p.WalletAmount, &p.GatewayAmount, &p.TransactionID,
		&p.GatewayOrderID, &p.GatewayPaymentID, &p.IdempotencyKey,
		&p.PaymentGatewayResponse, &p.CompletedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repository) GetPaymentByGatewayPaymentID(ctx context.Context, gatewayPaymentID string) (*payment.Payment, error) {
	var p payment.Payment
	err := r.db.QueryRow(ctx, `SELECT id, order_id, customer_id, amount, COALESCE(currency,''), COALESCE(status,''), COALESCE(provider,''), COALESCE(provider_ref,''), created_at, updated_at, COALESCE(purpose,''), COALESCE(payment_method,''), wallet_amount, gateway_amount, COALESCE(transaction_id,''), COALESCE(gateway_order_id,''), COALESCE(gateway_payment_id,''), COALESCE(idempotency_key,''), COALESCE(payment_gateway_response,''), completed_at FROM payments WHERE gateway_payment_id = $1 ORDER BY created_at DESC LIMIT 1`, gatewayPaymentID).Scan(
		&p.ID, &p.OrderID, &p.CustomerID, &p.Amount, &p.Currency, &p.Status,
		&p.Provider, &p.ProviderRef, &p.CreatedAt, &p.UpdatedAt, &p.Purpose,
		&p.PaymentMethod, &p.WalletAmount, &p.GatewayAmount, &p.TransactionID,
		&p.GatewayOrderID, &p.GatewayPaymentID, &p.IdempotencyKey,
		&p.PaymentGatewayResponse, &p.CompletedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repository) GetPaymentByGatewayOrderID(ctx context.Context, gatewayOrderID string) (*payment.Payment, error) {
	var p payment.Payment
	err := r.db.QueryRow(ctx, `SELECT id, order_id, customer_id, amount, COALESCE(currency,''), COALESCE(status,''), COALESCE(provider,''), COALESCE(provider_ref,''), created_at, updated_at, COALESCE(purpose,''), COALESCE(payment_method,''), wallet_amount, gateway_amount, COALESCE(transaction_id,''), COALESCE(gateway_order_id,''), COALESCE(gateway_payment_id,''), COALESCE(idempotency_key,''), COALESCE(payment_gateway_response,''), completed_at FROM payments WHERE gateway_order_id = $1 ORDER BY created_at DESC LIMIT 1`, gatewayOrderID).Scan(
		&p.ID, &p.OrderID, &p.CustomerID, &p.Amount, &p.Currency, &p.Status,
		&p.Provider, &p.ProviderRef, &p.CreatedAt, &p.UpdatedAt, &p.Purpose,
		&p.PaymentMethod, &p.WalletAmount, &p.GatewayAmount, &p.TransactionID,
		&p.GatewayOrderID, &p.GatewayPaymentID, &p.IdempotencyKey,
		&p.PaymentGatewayResponse, &p.CompletedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repository) UpdatePayment(ctx context.Context, p *payment.Payment) error {
	query := `UPDATE payments SET status = $2, provider = $3, provider_ref = $4, transaction_id = $5, gateway_order_id = $6, gateway_payment_id = $7, payment_gateway_response = $8, completed_at = $9, updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, p.ID, p.Status, p.Provider, p.ProviderRef, p.TransactionID, p.GatewayOrderID, p.GatewayPaymentID, p.PaymentGatewayResponse, p.CompletedAt)
	return err
}

func (r *Repository) GetWalletBalance(ctx context.Context, customerID int64) (*decimal.Decimal, error) {
	// NOTE: wallet_balances table uses 'user_id' column (not 'customer_id').
	query := `SELECT balance FROM wallet_balances WHERE user_id = $1`
	var balance decimal.Decimal
	err := r.db.QueryRow(ctx, query, customerID).Scan(&balance)
	if err == pgx.ErrNoRows {
		zero := decimal.NewFromInt(0)
		return &zero, nil
	}
	if err != nil {
		return nil, err
	}
	return &balance, nil
}

// GetWalletBalanceTx is GetWalletBalance within a transaction.
// GetWalletBalancesBatch fetches wallet balances for multiple customer IDs in a single query.
// Returns a map of customerID -> balance. Missing customers get zero balance.
func (r *Repository) GetWalletBalancesBatch(ctx context.Context, customerIDs []int64) (map[int64]decimal.Decimal, error) {
	if len(customerIDs) == 0 {
		return map[int64]decimal.Decimal{}, nil
	}
	// Build placeholders for IN clause
	placeholders := make([]string, len(customerIDs))
	args := make([]interface{}, len(customerIDs))
	for i, id := range customerIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}
	// NOTE: wallet_balances table uses 'user_id' column (not 'customer_id').
	// Use IN (not ANY) so each int64 arg encodes as int8, not int8 array.
	query := `SELECT user_id, balance FROM wallet_balances WHERE user_id IN (` + strings.Join(placeholders, ",") + `)`
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	balances := make(map[int64]decimal.Decimal, len(customerIDs))
	for rows.Next() {
		var customerID int64
		var balance decimal.Decimal
		if err := rows.Scan(&customerID, &balance); err != nil {
			return nil, err
		}
		balances[customerID] = balance
	}
	// Fill in zero for missing customers
	for _, id := range customerIDs {
		if _, ok := balances[id]; !ok {
			balances[id] = decimal.NewFromInt(0)
		}
	}
	return balances, rows.Err()
}

func (r *Repository) GetWalletBalanceTx(tx pgx.Tx, ctx context.Context, customerID int64) (*decimal.Decimal, error) {
	// NOTE: wallet_balances table uses 'user_id' column (not 'customer_id').
	query := `SELECT balance FROM wallet_balances WHERE user_id = $1 FOR UPDATE`
	var balance decimal.Decimal
	err := tx.QueryRow(ctx, query, customerID).Scan(&balance)
	if err == pgx.ErrNoRows {
		zero := decimal.NewFromInt(0)
		return &zero, nil
	}
	if err != nil {
		return nil, err
	}
	return &balance, nil
}

func (r *Repository) CreateWalletBalance(ctx context.Context, customerID int64) error {
	// NOTE: wallet_balances table uses 'user_id' column (not 'customer_id').
	query := `INSERT INTO wallet_balances (user_id, balance, updated_at) VALUES ($1, 0, NOW()) ON CONFLICT (user_id) DO NOTHING`
	_, err := r.db.Exec(ctx, query, customerID)
	return err
}

func (r *Repository) UpdateWalletBalance(ctx context.Context, customerID int64, amount decimal.Decimal) error {
	// NOTE: wallet_balances table uses 'user_id' column (not 'customer_id').
	query := `INSERT INTO wallet_balances (user_id, balance, updated_at) VALUES ($1, $2, NOW()) ON CONFLICT (user_id) DO UPDATE SET balance = wallet_balances.balance + EXCLUDED.balance, updated_at = NOW()`
	_, err := r.db.Exec(ctx, query, customerID, amount)
	return err
}

// UpdateWalletBalanceTx is UpdateWalletBalance within a transaction.
func (r *Repository) UpdateWalletBalanceTx(tx pgx.Tx, ctx context.Context, customerID int64, amount decimal.Decimal) error {
	// NOTE: wallet_balances table uses 'user_id' column (not 'customer_id').
	query := `INSERT INTO wallet_balances (user_id, balance, updated_at) VALUES ($1, $2, NOW()) ON CONFLICT (user_id) DO UPDATE SET balance = wallet_balances.balance + EXCLUDED.balance, updated_at = NOW()`
	_, err := tx.Exec(ctx, query, customerID, amount)
	return err
}

func (r *Repository) TopUpWallet(ctx context.Context, customerID int64, amount decimal.Decimal, paymentMethod string) error {
	// NOTE: wallet_balances table uses 'user_id' column (not 'customer_id').
	query := `INSERT INTO wallet_balances (user_id, balance, updated_at) VALUES ($1, $2, NOW()) ON CONFLICT (user_id) DO UPDATE SET balance = wallet_balances.balance + EXCLUDED.balance, updated_at = NOW()`
	_, err := r.db.Exec(ctx, query, customerID, amount)
	if err != nil {
		return err
	}

	// Create transaction record
	tx := &payment.WalletTransaction{
		CustomerID:   customerID,
		Type:         "CREDIT",
		Amount:       amount,
		BalanceAfter: decimal.Zero, // Would calculate actual balance
		Reference:    fmt.Sprintf("TOPUP:%s", paymentMethod),
	}
	return r.CreateWalletTransaction(ctx, tx)
}

func (r *Repository) CreateWalletTransaction(ctx context.Context, tx *payment.WalletTransaction) error {
	// NOTE: wallet_transactions table uses 'user_id' and has no 'balance_after' column.
	query := `INSERT INTO wallet_transactions (user_id, type, amount, reference, created_at) VALUES ($1,$2,$3,$4,NOW()) RETURNING id`
	return r.db.QueryRow(ctx, query, tx.CustomerID, tx.Type, tx.Amount, tx.Reference).Scan(&tx.ID)
}

// CreateWalletTransactionTx is CreateWalletTransaction within a transaction.
func (r *Repository) CreateWalletTransactionTx(tx pgx.Tx, ctx context.Context, txn *payment.WalletTransaction) error {
	// NOTE: wallet_transactions table uses 'user_id' and has no 'balance_after' column.
	query := `INSERT INTO wallet_transactions (user_id, type, amount, reference, created_at) VALUES ($1,$2,$3,$4,NOW()) RETURNING id`
	return tx.QueryRow(ctx, query, txn.CustomerID, txn.Type, txn.Amount, txn.Reference).Scan(&txn.ID)
}

func (r *Repository) GetWalletTransactions(ctx context.Context, customerID int64, limit, offset int) ([]*payment.WalletTransaction, error) {
	// NOTE: wallet_transactions table uses 'user_id' and has no 'balance_after' column.
	query := `SELECT id, user_id, type, amount, reference, created_at FROM wallet_transactions WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.db.Query(ctx, query, customerID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txs []*payment.WalletTransaction
	for rows.Next() {
		var tx payment.WalletTransaction
		if err := rows.Scan(&tx.ID, &tx.CustomerID, &tx.Type, &tx.Amount, &tx.Reference, &tx.CreatedAt); err != nil {
			return nil, err
		}
		txs = append(txs, &tx)
	}
	return txs, rows.Err()
}

func (r *Repository) CreateIdempotencyRecord(ctx context.Context, rec *payment.IdempotencyRecord) error {
	query := `INSERT INTO idempotency_records (idempotency_key, scope, owner_id, status, response_payload, created_at, expires_at) VALUES ($1,$2,$3,$4,$5,NOW(),$6) ON CONFLICT (scope, idempotency_key) DO UPDATE SET status = EXCLUDED.status, response_payload = EXCLUDED.response_payload`
	_, err := r.db.Exec(ctx, query, rec.IdempotencyKey, rec.Scope, rec.OwnerID, rec.Status, rec.ResponsePayload, rec.ExpiresAt)
	return err
}

func (r *Repository) GetIdempotencyRecord(ctx context.Context, scope, key string) (*payment.IdempotencyRecord, error) {
	query := `SELECT id, idempotency_key, scope, owner_id, status, response_payload, created_at, expires_at FROM idempotency_records WHERE scope = $1 AND idempotency_key = $2`
	var rec payment.IdempotencyRecord
	err := r.db.QueryRow(ctx, query, scope, key).Scan(&rec.ID, &rec.IdempotencyKey, &rec.Scope, &rec.OwnerID, &rec.Status, &rec.ResponsePayload, &rec.CreatedAt, &rec.ExpiresAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &rec, err
}

func (r *Repository) CreateOutboxEvent(ctx context.Context, evt *payment.OutboxEvent) error {
	query := `INSERT INTO outbox_events (event_type, aggregate_type, aggregate_id, payload, status, retry_count, created_at) VALUES ($1,$2,$3,$4,$5,$6,NOW()) RETURNING id`
	return r.db.QueryRow(ctx, query, evt.EventType, evt.AggregateType, evt.AggregateID, evt.Payload, evt.Status, evt.RetryCount).Scan(&evt.ID)
}

func (r *Repository) GetPendingOutboxEvents(ctx context.Context, limit int) ([]*payment.OutboxEvent, error) {
	query := `SELECT id, event_type, aggregate_type, aggregate_id, payload, status, retry_count, last_error, created_at, published_at, processing_started_at FROM outbox_events WHERE status = 'PENDING' ORDER BY created_at LIMIT $1`
	rows, err := r.db.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*payment.OutboxEvent
	for rows.Next() {
		var evt payment.OutboxEvent
		if err := rows.Scan(&evt.ID, &evt.EventType, &evt.AggregateType, &evt.AggregateID, &evt.Payload, &evt.Status, &evt.RetryCount, &evt.LastError, &evt.CreatedAt, &evt.PublishedAt, &evt.ProcessingStartedAt); err != nil {
			return nil, err
		}
		events = append(events, &evt)
	}
	return events, rows.Err()
}

func (r *Repository) UpdateOutboxEventStatus(ctx context.Context, id int64, status string, errorMsg string) error {
	query := `UPDATE outbox_events SET status = $2, last_error = $3, published_at = CASE WHEN $2 = 'PUBLISHED' THEN NOW() ELSE NULL END, processing_started_at = CASE WHEN $2 = 'PROCESSING' THEN NOW() ELSE NULL END WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id, status, errorMsg)
	return err
}

func (r *Repository) CreateDispute(ctx context.Context, d *payment.Dispute) (*payment.Dispute, error) {
	query := `INSERT INTO disputes (payment_id, customer_id, order_id, reason, status, amount, resolution, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,NOW(),NOW()) RETURNING id, created_at, updated_at`
	err := r.db.QueryRow(ctx, query, d.PaymentID, d.CustomerID, d.OrderID, d.Reason, d.Status, d.Amount, d.Resolution).Scan(&d.ID, &d.CreatedAt, &d.UpdatedAt)
	return d, err
}

func (r *Repository) GetDispute(ctx context.Context, id int64) (*payment.Dispute, error) {
	query := `SELECT id, payment_id, customer_id, order_id, reason, status, amount, resolution, created_at, updated_at FROM disputes WHERE id = $1`
	var d payment.Dispute
	err := r.db.QueryRow(ctx, query, id).Scan(&d.ID, &d.PaymentID, &d.CustomerID, &d.OrderID, &d.Reason, &d.Status, &d.Amount, &d.Resolution, &d.CreatedAt, &d.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &d, err
}

func (r *Repository) UpdateDispute(ctx context.Context, d *payment.Dispute) error {
	query := `UPDATE disputes SET status = $2, resolution = $3, updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, d.ID, d.Status, d.Resolution)
	return err
}

func (r *Repository) ListDisputes(ctx context.Context, customerID int64, limit, offset int) ([]*payment.Dispute, error) {
	query := `SELECT id, payment_id, customer_id, order_id, reason, status, amount, resolution, created_at, updated_at FROM disputes WHERE customer_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.db.Query(ctx, query, customerID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var disputes []*payment.Dispute
	for rows.Next() {
		var d payment.Dispute
		if err := rows.Scan(&d.ID, &d.PaymentID, &d.CustomerID, &d.OrderID, &d.Reason, &d.Status, &d.Amount, &d.Resolution, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, err
		}
		disputes = append(disputes, &d)
	}
	return disputes, rows.Err()
}

func (r *Repository) CreateDunningRun(ctx context.Context, d *payment.DunningRun) (*payment.DunningRun, error) {
	query := `INSERT INTO dunning_runs (payment_id, attempt, status, scheduled_at, created_at) VALUES ($1,$2,$3,$4,NOW()) RETURNING id, created_at`
	err := r.db.QueryRow(ctx, query, d.PaymentID, d.Attempt, d.Status, d.ScheduledAt).Scan(&d.ID, &d.CreatedAt)
	return d, err
}

func (r *Repository) GetDunningRuns(ctx context.Context, paymentID int64) ([]*payment.DunningRun, error) {
	query := `SELECT id, payment_id, attempt, status, scheduled_at, created_at FROM dunning_runs WHERE payment_id = $1 ORDER BY attempt`
	rows, err := r.db.Query(ctx, query, paymentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var runs []*payment.DunningRun
	for rows.Next() {
		var d payment.DunningRun
		if err := rows.Scan(&d.ID, &d.PaymentID, &d.Attempt, &d.Status, &d.ScheduledAt, &d.CreatedAt); err != nil {
			return nil, err
		}
		runs = append(runs, &d)
	}
	return runs, rows.Err()
}

func (r *Repository) UpdateDunningRun(ctx context.Context, d *payment.DunningRun) error {
	query := `UPDATE dunning_runs SET status = $2 WHERE id = $1`
	_, err := r.db.Exec(ctx, query, d.ID, d.Status)
	return err
}

func (r *Repository) CreateSettlementRun(ctx context.Context, s *payment.SettlementRun) (*payment.SettlementRun, error) {
	query := `INSERT INTO settlement_runs (run_date, status, total_amount, created_at, updated_at) VALUES ($1,$2,$3,NOW(),NOW()) RETURNING id, created_at, updated_at`
	err := r.db.QueryRow(ctx, query, s.RunDate, s.Status, s.TotalAmount).Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)
	return s, err
}

func (r *Repository) GetSettlementRun(ctx context.Context, id int64) (*payment.SettlementRun, error) {
	query := `SELECT id, run_date, status, total_amount, created_at, updated_at FROM settlement_runs WHERE id = $1`
	var s payment.SettlementRun
	err := r.db.QueryRow(ctx, query, id).Scan(&s.ID, &s.RunDate, &s.Status, &s.TotalAmount, &s.CreatedAt, &s.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &s, err
}

func (r *Repository) UpdateSettlementRun(ctx context.Context, s *payment.SettlementRun) error {
	query := `UPDATE settlement_runs SET status = $2, total_amount = $3, updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, s.ID, s.Status, s.TotalAmount)
	return err
}

func (r *Repository) ListSettlementRuns(ctx context.Context, limit, offset int) ([]*payment.SettlementRun, error) {
	query := `SELECT id, run_date, status, total_amount, created_at, updated_at FROM settlement_runs ORDER BY run_date DESC LIMIT $1 OFFSET $2`
	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var runs []*payment.SettlementRun
	for rows.Next() {
		var s payment.SettlementRun
		if err := rows.Scan(&s.ID, &s.RunDate, &s.Status, &s.TotalAmount, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, err
		}
		runs = append(runs, &s)
	}
	return runs, rows.Err()
}

func (r *Repository) CreateRestaurantSettlement(ctx context.Context, s *payment.RestaurantSettlement) (*payment.RestaurantSettlement, error) {
	query := `INSERT INTO restaurant_settlements (settlement_run_id, restaurant_id, restaurant_uuid, order_count, gross_amount, commission, net_amount, status, created_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,NOW()) RETURNING id, created_at`
	err := r.db.QueryRow(ctx, query, s.SettlementRunID, s.RestaurantID, s.RestaurantUUID, s.OrderCount, s.GrossAmount, s.Commission, s.NetAmount, s.Status).Scan(&s.ID, &s.CreatedAt)
	return s, err
}

// RestaurantOrderAgg is the per-restaurant order aggregate for a settlement day.
type RestaurantOrderAgg struct {
	RestaurantID   int64
	RestaurantUUID *string
	OrderCount     int
	GrossAmount    decimal.Decimal
}

// AggregateOrdersByRestaurant sums completed/delivered orders created on
// runDate, grouped by restaurant (numeric id and catalog UUID).
func (r *Repository) AggregateOrdersByRestaurant(ctx context.Context, runDate time.Time) ([]*RestaurantOrderAgg, error) {
	query := `
		SELECT restaurant_id, restaurant_uuid::text, COUNT(*), COALESCE(SUM(total_amount), 0)
		FROM orders
		WHERE status IN ('COMPLETED', 'DELIVERED') AND DATE(created_at) = $1
		GROUP BY restaurant_id, restaurant_uuid
		ORDER BY restaurant_id`
	rows, err := r.db.Query(ctx, query, runDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	aggs := make([]*RestaurantOrderAgg, 0)
	for rows.Next() {
		var a RestaurantOrderAgg
		if err := rows.Scan(&a.RestaurantID, &a.RestaurantUUID, &a.OrderCount, &a.GrossAmount); err != nil {
			return nil, err
		}
		aggs = append(aggs, &a)
	}
	return aggs, rows.Err()
}

func (r *Repository) GetRestaurantSettlements(ctx context.Context, runID int64) ([]*payment.RestaurantSettlement, error) {
	query := `SELECT id, settlement_run_id, restaurant_id, restaurant_uuid, order_count, gross_amount, commission, net_amount, status, created_at FROM restaurant_settlements WHERE settlement_run_id = $1`
	rows, err := r.db.Query(ctx, query, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var settlements []*payment.RestaurantSettlement
	for rows.Next() {
		var s payment.RestaurantSettlement
		if err := rows.Scan(&s.ID, &s.SettlementRunID, &s.RestaurantID, &s.RestaurantUUID, &s.OrderCount, &s.GrossAmount, &s.Commission, &s.NetAmount, &s.Status, &s.CreatedAt); err != nil {
			return nil, err
		}
		settlements = append(settlements, &s)
	}
	return settlements, rows.Err()
}

func (r *Repository) CreateAgentCODWallet(ctx context.Context, w *payment.AgentCODWallet) error {
	query := `INSERT INTO agent_cod_wallets (agent_id, total_cash_collected, total_cash_deposited, last_reconciled_at, created_at) VALUES ($1,$2,$3,$4,NOW()) RETURNING id, created_at`
	return r.db.QueryRow(ctx, query, w.AgentID, w.TotalCashCollected, w.TotalCashDeposited, w.LastReconciledAt).Scan(&w.ID, &w.CreatedAt)
}

func (r *Repository) GetCODWallet(ctx context.Context, agentID int64) (*payment.AgentCODWallet, error) {
	query := `SELECT id, agent_id, total_cash_collected, total_cash_deposited, last_reconciled_at, created_at FROM agent_cod_wallets WHERE agent_id = $1`
	var w payment.AgentCODWallet
	err := r.db.QueryRow(ctx, query, agentID).Scan(&w.ID, &w.AgentID, &w.TotalCashCollected, &w.TotalCashDeposited, &w.LastReconciledAt, &w.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &w, err
}

func (r *Repository) UpdateCODWallet(ctx context.Context, w *payment.AgentCODWallet) error {
	query := `UPDATE agent_cod_wallets SET total_cash_collected = $2, total_cash_deposited = $3, last_reconciled_at = $4 WHERE agent_id = $1`
	_, err := r.db.Exec(ctx, query, w.AgentID, w.TotalCashCollected, w.TotalCashDeposited, w.LastReconciledAt)
	return err
}

func (r *Repository) CreateRiderEarnings(ctx context.Context, e *payment.RiderEarnings) error {
	query := `INSERT INTO rider_earnings (agent_id, order_id, amount, status, paid_at, created_at, bonus_amount, bonus_reason) VALUES ($1,$2,$3,$4,$5,NOW(),$6,$7) RETURNING id, created_at`
	return r.db.QueryRow(ctx, query, e.AgentID, e.OrderID, e.Amount, e.Status, e.PaidAt, e.BonusAmount, e.BonusReason).Scan(&e.ID, &e.CreatedAt)
}

func (r *Repository) GetRiderEarnings(ctx context.Context, agentID int64, limit, offset int) ([]*payment.RiderEarnings, error) {
	query := `SELECT id, agent_id, order_id, amount, status, paid_at, created_at, bonus_amount, bonus_reason FROM rider_earnings WHERE agent_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.db.Query(ctx, query, agentID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var earnings []*payment.RiderEarnings
	for rows.Next() {
		var e payment.RiderEarnings
		if err := rows.Scan(&e.ID, &e.AgentID, &e.OrderID, &e.Amount, &e.Status, &e.PaidAt, &e.CreatedAt, &e.BonusAmount, &e.BonusReason); err != nil {
			return nil, err
		}
		earnings = append(earnings, &e)
	}
	return earnings, rows.Err()
}

func (r *Repository) GetRiderEarningsSummary(ctx context.Context, agentID int64) (*delivery_domain.RiderEarningsSummary, error) {
	query := `
		SELECT 
			COALESCE(SUM(CASE WHEN status = 'PAID' THEN amount ELSE 0 END), 0) as total_earnings,
			COALESCE(SUM(CASE WHEN status = 'PENDING' THEN amount ELSE 0 END), 0) as pending_earnings,
			COUNT(CASE WHEN status = 'PAID' THEN 1 END) as completed_orders,
			COUNT(CASE WHEN status = 'CANCELLED' THEN 1 END) as cancelled_orders
		FROM rider_earnings WHERE agent_id = $1
	`
	var summary delivery_domain.RiderEarningsSummary
	err := r.db.QueryRow(ctx, query, agentID).Scan(&summary.TotalEarnings, &summary.PendingEarnings, &summary.CompletedOrders, &summary.CancelledOrders)
	return &summary, err
}

func (r *Repository) CreateCommissionTier(ctx context.Context, c *payment.CommissionTier) (*payment.CommissionTier, error) {
	query := `INSERT INTO commission_tiers (min_orders, max_orders, commission_rate, is_active) VALUES ($1,$2,$3,$4) RETURNING id`
	err := r.db.QueryRow(ctx, query, c.MinOrderCount, c.MaxOrderCount, c.CommissionPct, c.Active).Scan(&c.ID)
	if err == nil && c.CreatedAt.IsZero() {
		c.CreatedAt = time.Now()
	}
	return c, err
}

// ListWalletTransactionsCursor returns wallet transactions with id < cursor
// (cursor <= 0 means start from newest), newest first.
func (r *Repository) ListWalletTransactionsCursor(ctx context.Context, customerID, cursorID int64, limit int) ([]*payment.WalletTransaction, error) {
	// NOTE: wallet_transactions table uses 'user_id' and has no 'balance_after' column.
	query := `SELECT id, user_id, type, amount, reference, created_at FROM wallet_transactions WHERE user_id = $1 AND ($2 <= 0 OR id < $2) ORDER BY id DESC LIMIT $3`
	rows, err := r.db.Query(ctx, query, customerID, cursorID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	txs := make([]*payment.WalletTransaction, 0, limit)
	for rows.Next() {
		var tx payment.WalletTransaction
		if err := rows.Scan(&tx.ID, &tx.CustomerID, &tx.Type, &tx.Amount, &tx.Reference, &tx.CreatedAt); err != nil {
			return nil, err
		}
		txs = append(txs, &tx)
	}
	return txs, rows.Err()
}

// ListPendingDunningRuns returns dunning runs awaiting retry (PENDING and due).
func (r *Repository) ListPendingDunningRuns(ctx context.Context, limit int) ([]*payment.DunningRun, error) {
	query := `SELECT id, payment_id, attempt, status, scheduled_at, created_at FROM dunning_runs WHERE status = 'PENDING' AND (scheduled_at IS NULL OR scheduled_at <= NOW()) ORDER BY scheduled_at ASC NULLS FIRST LIMIT $1`
	rows, err := r.db.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	runs := make([]*payment.DunningRun, 0, limit)
	for rows.Next() {
		var d payment.DunningRun
		if err := rows.Scan(&d.ID, &d.PaymentID, &d.Attempt, &d.Status, &d.ScheduledAt, &d.CreatedAt); err != nil {
			return nil, err
		}
		runs = append(runs, &d)
	}
	return runs, rows.Err()
}

// ListDueDunningRuns is an alias used by the dunning processor.
func (r *Repository) ListDueDunningRuns(ctx context.Context, limit int) ([]*payment.DunningRun, error) {
	return r.ListPendingDunningRuns(ctx, limit)
}

// GetRestaurantCommission returns the catalog commission_rate for a
// restaurant UUID (shared restaurants table), if set.
func (r *Repository) GetRestaurantCommission(ctx context.Context, restaurantUUID string) (float64, bool, error) {
	var rate *float64
	err := r.db.QueryRow(ctx, `SELECT commission_rate FROM restaurants WHERE id::text = $1`, restaurantUUID).Scan(&rate)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, false, nil
		}
		return 0, false, err
	}
	if rate == nil {
		return 0, false, nil
	}
	return *rate, true, nil
}

func (r *Repository) GetCommissionTiers(ctx context.Context) ([]*payment.CommissionTier, error) {
	query := `SELECT id, min_orders, max_orders, commission_rate, is_active FROM commission_tiers WHERE is_active = true ORDER BY min_orders`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tiers []*payment.CommissionTier
	for rows.Next() {
		var c payment.CommissionTier
		if err := rows.Scan(&c.ID, &c.MinOrderCount, &c.MaxOrderCount, &c.CommissionPct, &c.Active); err != nil {
			return nil, err
		}
		tiers = append(tiers, &c)
	}
	return tiers, rows.Err()
}

func (r *Repository) CreateSagaInstance(ctx context.Context, s *payment.SagaInstance) (*payment.SagaInstance, error) {
	query := `INSERT INTO saga_instances (saga_type, saga_id, current_step, status, payload, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,NOW(),NOW()) RETURNING id, created_at, updated_at`
	err := r.db.QueryRow(ctx, query, s.SagaType, s.SagaID, s.CurrentStep, s.Status, s.Payload).Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)
	return s, err
}

func (r *Repository) GetSagaInstance(ctx context.Context, sagaID string) (*payment.SagaInstance, error) {
	query := `SELECT id, saga_type, saga_id, current_step, status, payload, created_at, updated_at FROM saga_instances WHERE saga_id = $1`
	var s payment.SagaInstance
	err := r.db.QueryRow(ctx, query, sagaID).Scan(&s.ID, &s.SagaType, &s.SagaID, &s.CurrentStep, &s.Status, &s.Payload, &s.CreatedAt, &s.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &s, err
}

func (r *Repository) UpdateSagaInstance(ctx context.Context, s *payment.SagaInstance) error {
	query := `UPDATE saga_instances SET current_step = $2, status = $3, payload = $4, updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, s.ID, s.CurrentStep, s.Status, s.Payload)
	return err
}

func (r *Repository) CreateSagaStep(ctx context.Context, step *payment.SagaStep) error {
	query := `INSERT INTO saga_steps (saga_instance_id, step_order, step_name, status, payload, compensation_payload, error_message, created_at, updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,NOW(),NOW()) RETURNING id, created_at, updated_at`
	return r.db.QueryRow(ctx, query, step.SagaInstanceID, step.StepOrder, step.StepName, step.Status, step.Payload, step.CompensationPayload, step.ErrorMessage).Scan(&step.ID, &step.CreatedAt, &step.UpdatedAt)
}

func (r *Repository) GetSagaSteps(ctx context.Context, sagaInstanceID int64) ([]*payment.SagaStep, error) {
	query := `SELECT id, saga_instance_id, step_order, step_name, status, payload, compensation_payload, error_message, created_at, updated_at FROM saga_steps WHERE saga_instance_id = $1 ORDER BY step_order`
	rows, err := r.db.Query(ctx, query, sagaInstanceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var steps []*payment.SagaStep
	for rows.Next() {
		var step payment.SagaStep
		if err := rows.Scan(&step.ID, &step.SagaInstanceID, &step.StepOrder, &step.StepName, &step.Status, &step.Payload, &step.CompensationPayload, &step.ErrorMessage, &step.CreatedAt, &step.UpdatedAt); err != nil {
			return nil, err
		}
		steps = append(steps, &step)
	}
	return steps, rows.Err()
}

func (r *Repository) UpdateSagaStep(ctx context.Context, step *payment.SagaStep) error {
	query := `UPDATE saga_steps SET status = $2, payload = $3, compensation_payload = $4, error_message = $5, updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, step.ID, step.Status, step.Payload, step.CompensationPayload, step.ErrorMessage)
	return err
}

func (r *Repository) CreateDeadLetterEvent(ctx context.Context, e *payment.DeadLetterEvent) error {
	query := `INSERT INTO dead_letter_events (event_type, aggregate_type, aggregate_id, payload, last_error, retry_count, source, status, created_at, requeued_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,NOW(),$9) RETURNING id`
	return r.db.QueryRow(ctx, query, e.EventType, e.AggregateType, e.AggregateID, e.Payload, e.LastError, e.RetryCount, e.Source, e.Status, e.RequeuedAt).Scan(&e.ID)
}

func (r *Repository) GetDeadLetterEvents(ctx context.Context, status string, limit int) ([]*payment.DeadLetterEvent, error) {
	query := `SELECT id, event_type, aggregate_type, aggregate_id, payload, last_error, retry_count, source, status, created_at, requeued_at FROM dead_letter_events WHERE status = $1 ORDER BY created_at LIMIT $2`
	rows, err := r.db.Query(ctx, query, status, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*payment.DeadLetterEvent
	for rows.Next() {
		var e payment.DeadLetterEvent
		if err := rows.Scan(&e.ID, &e.EventType, &e.AggregateType, &e.AggregateID, &e.Payload, &e.LastError, &e.RetryCount, &e.Source, &e.Status, &e.CreatedAt, &e.RequeuedAt); err != nil {
			return nil, err
		}
		events = append(events, &e)
	}
	return events, rows.Err()
}

func (r *Repository) UpdateDeadLetterEvent(ctx context.Context, e *payment.DeadLetterEvent) error {
	query := `UPDATE dead_letter_events SET status = $2, last_error = $3, retry_count = $4, requeued_at = $5 WHERE id = $1`
	_, err := r.db.Exec(ctx, query, e.ID, e.Status, e.LastError, e.RetryCount, e.RequeuedAt)
	return err
}

func (r *Repository) GetDunningRun(ctx context.Context, id int64) (*payment.DunningRun, error) {
	query := `SELECT id, payment_id, attempt, status, scheduled_at, created_at FROM dunning_runs WHERE id = $1`
	var d payment.DunningRun
	err := r.db.QueryRow(ctx, query, id).Scan(&d.ID, &d.PaymentID, &d.Attempt, &d.Status, &d.ScheduledAt, &d.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &d, err
}

type PaymentFilter struct {
	CustomerID    *int64
	OrderID       *int64
	Status        *string
	PaymentMethod *string
	Limit         int
	Offset        int
	CursorID      int64 // Cursor-based pagination: payments with id < cursorID
}

func (r *Repository) ListPayments(ctx context.Context, filter PaymentFilter) ([]*payment.Payment, error) {
	query := `SELECT id, order_id, customer_id, amount, COALESCE(currency,''), COALESCE(status,''), COALESCE(provider,''), COALESCE(provider_ref,''), created_at, updated_at, COALESCE(purpose,''), COALESCE(payment_method,''), wallet_amount, gateway_amount, COALESCE(transaction_id,''), COALESCE(gateway_order_id,''), COALESCE(gateway_payment_id,''), COALESCE(idempotency_key,''), COALESCE(payment_gateway_response,''), completed_at FROM payments WHERE 1=1`
	args := []interface{}{}
	argCount := 0

	if filter.CustomerID != nil {
		argCount++
		query += fmt.Sprintf(" AND customer_id = $%d", argCount)
		args = append(args, *filter.CustomerID)
	}

	if filter.OrderID != nil {
		argCount++
		query += fmt.Sprintf(" AND order_id = $%d", argCount)
		args = append(args, *filter.OrderID)
	}

	if filter.Status != nil {
		argCount++
		query += fmt.Sprintf(" AND status = $%d", argCount)
		args = append(args, *filter.Status)
	}

	if filter.PaymentMethod != nil {
		argCount++
		query += fmt.Sprintf(" AND payment_method = $%d", argCount)
		args = append(args, *filter.PaymentMethod)
	}

	query += " ORDER BY created_at DESC"

	if filter.CursorID > 0 {
		argCount++
		query += fmt.Sprintf(" AND id < $%d", argCount)
		args = append(args, filter.CursorID)
	}

	if filter.Limit > 0 {
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, filter.Limit)
	} else {
		// Default limit to prevent unbounded queries
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, 100)
	}

	if filter.Offset > 0 && filter.CursorID == 0 {
		argCount++
		query += fmt.Sprintf(" OFFSET $%d", argCount)
		args = append(args, filter.Offset)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list payments: %w", err)
	}
	defer rows.Close()

	var payments []*payment.Payment
	for rows.Next() {
		var p payment.Payment
		if err := rows.Scan(
			&p.ID, &p.OrderID, &p.CustomerID, &p.Amount, &p.Currency, &p.Status,
			&p.Provider, &p.ProviderRef, &p.CreatedAt, &p.UpdatedAt, &p.Purpose,
			&p.PaymentMethod, &p.WalletAmount, &p.GatewayAmount, &p.TransactionID,
			&p.GatewayOrderID, &p.GatewayPaymentID, &p.IdempotencyKey,
			&p.PaymentGatewayResponse, &p.CompletedAt,
		); err != nil {
			return nil, fmt.Errorf("scan payment: %w", err)
		}
		payments = append(payments, &p)
	}

	return payments, rows.Err()
}
