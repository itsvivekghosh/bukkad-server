package order

import (
	"context"
	"fmt"

	"github.com/bhukkad/commerce/internal/domain/order"
)

// SettlementRepositoryInterface defines settlement repository operations.
type SettlementRepositoryInterface interface {
	CreateRestaurantSettlement(ctx context.Context, s *order.RestaurantSettlement) (*order.RestaurantSettlement, error)
	GetRestaurantSettlements(ctx context.Context, filter order.RestaurantSettlementFilter) ([]*order.RestaurantSettlement, int64, error)
	ProcessRestaurantSettlement(ctx context.Context, settlementID int64) error
	CreateRestaurantCommission(ctx context.Context, c *order.RestaurantCommission) (*order.RestaurantCommission, error)
	ListRestaurantCommissions(ctx context.Context, filter order.RestaurantCommissionFilter) ([]*order.RestaurantCommission, int64, error)
	GetRestaurantCommission(ctx context.Context, id int64) (*order.RestaurantCommission, error)
	UpdateRestaurantCommission(ctx context.Context, c *order.RestaurantCommission) error
	DeleteRestaurantCommission(ctx context.Context, id int64) error
}

func (r *Repository) CreateRestaurantSettlement(ctx context.Context, s *order.RestaurantSettlement) (*order.RestaurantSettlement, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		INSERT INTO restaurant_settlements (
			restaurant_id, period_start, period_end, total_orders, total_revenue,
			commission_rate, commission_amount, net_amount, status, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		s.RestaurantID, s.PeriodStart, s.PeriodEnd, s.TotalOrders, s.TotalRevenue,
		s.CommissionRate, s.CommissionAmt, s.NetAmount, s.Status,
	).Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create restaurant settlement: %w", err)
	}
	return s, nil
}

func (r *Repository) GetRestaurantSettlements(ctx context.Context, filter order.RestaurantSettlementFilter) ([]*order.RestaurantSettlement, int64, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, restaurant_id, period_start, period_end, total_orders, total_revenue, commission_rate, commission_amount, net_amount, status, created_at, updated_at, paid_at FROM restaurant_settlements WHERE 1=1`
	args := []interface{}{}
	argIdx := 1

	if filter.RestaurantID != nil {
		query += fmt.Sprintf(" AND restaurant_id = $%d", argIdx)
		args = append(args, *filter.RestaurantID)
		argIdx++
	}
	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, *filter.Status)
		argIdx++
	}
	if filter.PeriodStart != nil {
		query += fmt.Sprintf(" AND period_start >= $%d", argIdx)
		args = append(args, *filter.PeriodStart)
		argIdx++
	}
	if filter.PeriodEnd != nil {
		query += fmt.Sprintf(" AND period_end <= $%d", argIdx)
		args = append(args, *filter.PeriodEnd)
		argIdx++
	}

	query += " ORDER BY created_at DESC"
	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIdx)
		args = append(args, filter.Limit)
		argIdx++
	}
	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIdx)
		args = append(args, filter.Offset)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var settlements []*order.RestaurantSettlement
	for rows.Next() {
		var s order.RestaurantSettlement
		err := rows.Scan(
			&s.ID, &s.RestaurantID, &s.PeriodStart, &s.PeriodEnd, &s.TotalOrders,
			&s.TotalRevenue, &s.CommissionRate, &s.CommissionAmt, &s.NetAmount,
			&s.Status, &s.CreatedAt, &s.UpdatedAt, &s.PaidAt,
		)
		if err != nil {
			return nil, 0, err
		}
		settlements = append(settlements, &s)
	}

	var total int64
	countQuery := `SELECT COUNT(*) FROM restaurant_settlements WHERE 1=1`
	if filter.RestaurantID != nil {
		countQuery += fmt.Sprintf(" AND restaurant_id = $1")
	}
	if filter.Status != nil {
		countQuery += fmt.Sprintf(" AND status = $%d", len(args)+1)
	}
	// Simplified count query
	err = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM restaurant_settlements`).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	return settlements, total, rows.Err()
}

func (r *Repository) ProcessRestaurantSettlement(ctx context.Context, settlementID int64) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		UPDATE restaurant_settlements SET
			status = 'PAID',
			paid_at = NOW(),
			updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, settlementID)
	return err
}

func (r *Repository) CreateRestaurantCommission(ctx context.Context, c *order.RestaurantCommission) (*order.RestaurantCommission, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		INSERT INTO restaurant_commissions (
			restaurant_id, order_id, commission_rate, commission_amount, status, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		c.RestaurantID, c.OrderID, c.CommissionRate, c.CommissionAmt, c.Status,
	).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create restaurant commission: %w", err)
	}
	return c, nil
}

func (r *Repository) ListRestaurantCommissions(ctx context.Context, filter order.RestaurantCommissionFilter) ([]*order.RestaurantCommission, int64, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, restaurant_id, order_id, commission_rate, commission_amount, status, created_at, updated_at FROM restaurant_commissions WHERE 1=1`
	args := []interface{}{}
	argIdx := 1

	if filter.RestaurantID != nil {
		query += fmt.Sprintf(" AND restaurant_id = $%d", argIdx)
		args = append(args, *filter.RestaurantID)
		argIdx++
	}
	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, *filter.Status)
		argIdx++
	}
	if filter.DateFrom != nil {
		query += fmt.Sprintf(" AND created_at >= $%d", argIdx)
		args = append(args, *filter.DateFrom)
		argIdx++
	}
	if filter.DateTo != nil {
		query += fmt.Sprintf(" AND created_at <= $%d", argIdx)
		args = append(args, *filter.DateTo)
		argIdx++
	}

	query += " ORDER BY created_at DESC"
	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIdx)
		args = append(args, filter.Limit)
		argIdx++
	}
	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIdx)
		args = append(args, filter.Offset)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var commissions []*order.RestaurantCommission
	for rows.Next() {
		var c order.RestaurantCommission
		err := rows.Scan(
			&c.ID, &c.RestaurantID, &c.OrderID, &c.CommissionRate, &c.CommissionAmt,
			&c.Status, &c.CreatedAt, &c.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		commissions = append(commissions, &c)
	}

	var total int64
	err = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM restaurant_commissions`).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	return commissions, total, rows.Err()
}

func (r *Repository) GetRestaurantCommission(ctx context.Context, id int64) (*order.RestaurantCommission, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, restaurant_id, order_id, commission_rate, commission_amount, status, created_at, updated_at FROM restaurant_commissions WHERE id = $1`
	var c order.RestaurantCommission
	err := r.db.QueryRow(ctx, query, id).Scan(
		&c.ID, &c.RestaurantID, &c.OrderID, &c.CommissionRate, &c.CommissionAmt,
		&c.Status, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *Repository) UpdateRestaurantCommission(ctx context.Context, c *order.RestaurantCommission) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		UPDATE restaurant_commissions SET
			commission_rate = $2,
			commission_amount = $3,
			status = $4,
			updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, c.ID, c.CommissionRate, c.CommissionAmt, c.Status)
	return err
}

func (r *Repository) DeleteRestaurantCommission(ctx context.Context, id int64) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `DELETE FROM restaurant_commissions WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}