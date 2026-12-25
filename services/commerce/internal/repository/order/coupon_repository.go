package order

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	"github.com/shopspring/decimal"
)

// CouponRepositoryInterface defines coupon repository operations.
type CouponRepositoryInterface interface {
	CreateCoupon(ctx context.Context, c *order_domain.Coupon) (*order_domain.Coupon, error)
	GetCouponByCode(ctx context.Context, code string) (*order_domain.Coupon, error)
	UseCoupon(ctx context.Context, couponID, customerID int64, orderID *int64) error
	UpdateCoupon(ctx context.Context, c *order_domain.Coupon) error
	DeleteCoupon(ctx context.Context, id int64) error
	ListCoupons(ctx context.Context, filter order_domain.CouponFilter) ([]*order_domain.Coupon, int64, error)
	GetCouponUsageCount(ctx context.Context, couponID int64) (int64, error)
	GetCouponUsage(ctx context.Context, couponID, customerID int64) (*order_domain.CouponUsage, error)
	GetCouponUsages(ctx context.Context, couponID int64) ([]*order_domain.CouponUsage, error)
}

func (r *Repository) CreateCoupon(ctx context.Context, c *order_domain.Coupon) (*order_domain.Coupon, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()
	if c.MinimumOrderAmount == nil {
		v := decimal.Zero
		c.MinimumOrderAmount = &v
	}
	if c.MaximumDiscountAmount == nil {
		v := decimal.Zero
		c.MaximumDiscountAmount = &v
	}
	if c.UsageLimit == nil {
		v := 0
		c.UsageLimit = &v
	}
	if c.PerUserLimit == nil {
		v := 0
		c.PerUserLimit = &v
	}

	query := `
		INSERT INTO coupons (
			code, description, discount_type, discount_value,
			minimum_order_amount, maximum_discount_amount,
			usage_limit, per_user_limit, valid_from, valid_until,
			active, restaurant_id, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, NOW())
		RETURNING id, created_at
	`
	err := r.db.QueryRow(ctx, query,
		c.Code, c.Description, c.DiscountType, c.DiscountValue,
		c.MinimumOrderAmount, c.MaximumDiscountAmount,
		c.UsageLimit, c.PerUserLimit, c.ValidFrom, c.ValidUntil,
		c.Active, c.RestaurantID,
	).Scan(&c.ID, &c.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("create coupon: %w", err)
	}

	return c, nil
}

func (r *Repository) GetCouponByCode(ctx context.Context, code string) (*order_domain.Coupon, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, code, COALESCE(description, '') AS description, discount_type, discount_value,
		minimum_order_amount, maximum_discount_amount,
		usage_limit, used_count, per_user_limit,
		valid_from, valid_until, active,
		restaurant_id, created_at
		FROM coupons WHERE code = $1`
	var c order_domain.Coupon
	err := r.db.QueryRow(ctx, query, code).Scan(
		&c.ID, &c.Code, &c.Description, &c.DiscountType, &c.DiscountValue,
		&c.MinimumOrderAmount, &c.MaximumDiscountAmount,
		&c.UsageLimit, &c.UsedCount, &c.PerUserLimit,
		&c.ValidFrom, &c.ValidUntil, &c.Active,
		&c.RestaurantID, &c.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, err
	}

	return &c, nil
}

func (r *Repository) UseCoupon(ctx context.Context, couponID, customerID int64, orderID *int64) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		INSERT INTO coupon_usage (coupon_id, customer_id, order_id, used_at)
		VALUES ($1, $2, $3, NOW())
	`
	_, err := r.db.Exec(ctx, query, couponID, customerID, orderID)
	if err != nil {
		return fmt.Errorf("use coupon: %w", err)
	}

	// Increment used count
	_, err = r.db.Exec(ctx, `UPDATE coupons SET used_count = used_count + 1 WHERE id = $1`, couponID)
	return err
}

func (r *Repository) UpdateCoupon(ctx context.Context, c *order_domain.Coupon) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()
	if c.MinimumOrderAmount == nil {
		v := decimal.Zero
		c.MinimumOrderAmount = &v
	}
	if c.MaximumDiscountAmount == nil {
		v := decimal.Zero
		c.MaximumDiscountAmount = &v
	}
	if c.UsageLimit == nil {
		v := 0
		c.UsageLimit = &v
	}
	if c.PerUserLimit == nil {
		v := 0
		c.PerUserLimit = &v
	}

	query := `
		UPDATE coupons SET
			code = $2, description = $3, discount_type = $4, discount_value = $5,
			minimum_order_amount = $6, maximum_discount_amount = $7,
			usage_limit = $8, per_user_limit = $9, valid_from = $10, valid_until = $11,
			active = $12, restaurant_id = $13
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query,
		c.ID, c.Code, c.Description, c.DiscountType, c.DiscountValue,
		c.MinimumOrderAmount, c.MaximumDiscountAmount,
		c.UsageLimit, c.PerUserLimit, c.ValidFrom, c.ValidUntil,
		c.Active, c.RestaurantID,
	)
	return err
}

func (r *Repository) DeleteCoupon(ctx context.Context, id int64) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `DELETE FROM coupons WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *Repository) ListCoupons(ctx context.Context, filter order_domain.CouponFilter) ([]*order_domain.Coupon, int64, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, code, COALESCE(description, '') AS description, discount_type, discount_value,
		minimum_order_amount, maximum_discount_amount,
		usage_limit, used_count, per_user_limit,
		valid_from, valid_until, active,
		restaurant_id, created_at
		FROM coupons WHERE 1=1`
	args := []interface{}{}
	argIdx := 1

	if filter.RestaurantID != nil {
		query += fmt.Sprintf(" AND restaurant_id = $%d", argIdx)
		args = append(args, *filter.RestaurantID)
		argIdx++
	}
	if filter.Active != nil {
		query += fmt.Sprintf(" AND active = $%d", argIdx)
		args = append(args, *filter.Active)
		argIdx++
	}
	if filter.Code != nil {
		query += fmt.Sprintf(" AND code = $%d", argIdx)
		args = append(args, *filter.Code)
		argIdx++
	}

	// Get total count
	countQuery := "SELECT COUNT(*) FROM (" + query + ") t"
	var total int64
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	query += " ORDER BY created_at DESC"

	if filter.CursorID > 0 {
		query += fmt.Sprintf(" AND id < $%d", argIdx)
		args = append(args, filter.CursorID)
		argIdx++
	}

	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIdx)
		args = append(args, filter.Limit)
		argIdx++
	} else {
		// Default limit to prevent unbounded queries
		query += fmt.Sprintf(" LIMIT $%d", argIdx)
		args = append(args, 100)
		argIdx++
	}

	if filter.Offset > 0 && filter.CursorID == 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIdx)
		args = append(args, filter.Offset)
		argIdx++
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var coupons []*order_domain.Coupon
	for rows.Next() {
		var c order_domain.Coupon
		err := rows.Scan(
			&c.ID, &c.Code, &c.Description, &c.DiscountType, &c.DiscountValue,
			&c.MinimumOrderAmount, &c.MaximumDiscountAmount,
			&c.UsageLimit, &c.UsedCount, &c.PerUserLimit,
			&c.ValidFrom, &c.ValidUntil, &c.Active,
			&c.RestaurantID, &c.CreatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		coupons = append(coupons, &c)
	}

	return coupons, total, nil
}

func (r *Repository) GetCouponUsageCount(ctx context.Context, couponID int64) (int64, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	var count int64
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM coupon_usage WHERE coupon_id = $1`, couponID).Scan(&count)
	return count, err
}

func (r *Repository) GetCouponUsage(ctx context.Context, couponID, customerID int64) (*order_domain.CouponUsage, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, coupon_id, customer_id, order_id, used_at FROM coupon_usage WHERE coupon_id = $1 AND customer_id = $2`
	var usage order_domain.CouponUsage
	err := r.db.QueryRow(ctx, query, couponID, customerID).Scan(
		&usage.ID, &usage.CouponID, &usage.CustomerID, &usage.OrderID, &usage.UsedAt,
	)
	if err != nil {
		return nil, err
	}
	return &usage, nil
}

func (r *Repository) GetCouponUsages(ctx context.Context, couponID int64) ([]*order_domain.CouponUsage, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, coupon_id, customer_id, order_id, used_at FROM coupon_usage WHERE coupon_id = $1 ORDER BY used_at DESC`
	rows, err := r.db.Query(ctx, query, couponID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var usages []*order_domain.CouponUsage
	for rows.Next() {
		var u order_domain.CouponUsage
		err := rows.Scan(&u.ID, &u.CouponID, &u.CustomerID, &u.OrderID, &u.UsedAt)
		if err != nil {
			return nil, err
		}
		usages = append(usages, &u)
	}
	return usages, nil
}
