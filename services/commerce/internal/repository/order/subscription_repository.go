package order

import (
	"context"
	"fmt"

	"github.com/bhukkad/commerce/internal/domain/order"
)

// SubscriptionRepositoryInterface defines subscription repository operations.
type SubscriptionRepositoryInterface interface {
	CreateSubscriptionPlan(ctx context.Context, p *order.SubscriptionPlan) (*order.SubscriptionPlan, error)
	ListSubscriptionPlans(ctx context.Context, userID int64) ([]*order.SubscriptionPlan, error)
	GetSubscriptionPlan(ctx context.Context, id int64) (*order.SubscriptionPlan, error)
	UpdateSubscriptionPlan(ctx context.Context, p *order.SubscriptionPlan) error
	CreateSubscriptionDelivery(ctx context.Context, d *order.SubscriptionDelivery) (*order.SubscriptionDelivery, error)
	GetSubscriptionDeliveries(ctx context.Context, planID int64) ([]*order.SubscriptionDelivery, error)
	UpdateSubscriptionDelivery(ctx context.Context, d *order.SubscriptionDelivery) error
	GetNextDelivery(ctx context.Context, planID int64) (*order.SubscriptionDelivery, error)
	GetDueDeliveries(ctx context.Context) ([]*order.SubscriptionDelivery, error)
}

func (r *Repository) CreateSubscriptionPlan(ctx context.Context, p *order.SubscriptionPlan) (*order.SubscriptionPlan, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		INSERT INTO subscription_plans (
			user_id, restaurant_id, title, items_json, weekday, delivery_time,
			delivery_address_id, payment_method, status, start_date, next_delivery_date, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW())
		RETURNING id, created_at
	`
	err := r.db.QueryRow(ctx, query,
		p.UserID, p.RestaurantID, p.Title, p.ItemsJSON, p.Weekday, p.DeliveryTime,
		p.DeliveryAddressID, p.PaymentMethod, p.Status, p.StartDate, p.NextDeliveryDate,
	).Scan(&p.ID, &p.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create subscription plan: %w", err)
	}
	return p, nil
}

func (r *Repository) ListSubscriptionPlans(ctx context.Context, userID int64) ([]*order.SubscriptionPlan, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, user_id, restaurant_id, title, items_json, weekday, delivery_time, delivery_address_id, payment_method, status, start_date, next_delivery_date, created_at FROM subscription_plans WHERE user_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var plans []*order.SubscriptionPlan
	for rows.Next() {
		var p order.SubscriptionPlan
		err := rows.Scan(
			&p.ID, &p.UserID, &p.RestaurantID, &p.Title, &p.ItemsJSON, &p.Weekday,
			&p.DeliveryTime, &p.DeliveryAddressID, &p.PaymentMethod, &p.Status,
			&p.StartDate, &p.NextDeliveryDate, &p.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		plans = append(plans, &p)
	}
	return plans, rows.Err()
}

func (r *Repository) GetSubscriptionPlan(ctx context.Context, id int64) (*order.SubscriptionPlan, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, user_id, restaurant_id, title, items_json, weekday, delivery_time, delivery_address_id, payment_method, status, start_date, next_delivery_date, created_at FROM subscription_plans WHERE id = $1`
	var p order.SubscriptionPlan
	err := r.db.QueryRow(ctx, query, id).Scan(
		&p.ID, &p.UserID, &p.RestaurantID, &p.Title, &p.ItemsJSON, &p.Weekday,
		&p.DeliveryTime, &p.DeliveryAddressID, &p.PaymentMethod, &p.Status,
		&p.StartDate, &p.NextDeliveryDate, &p.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repository) UpdateSubscriptionPlan(ctx context.Context, p *order.SubscriptionPlan) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		UPDATE subscription_plans SET
			title = $2, items_json = $3, weekday = $4, delivery_time = $5,
			delivery_address_id = $6, payment_method = $7, status = $8,
			next_delivery_date = $9
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query,
		p.ID, p.Title, p.ItemsJSON, p.Weekday, p.DeliveryTime,
		p.DeliveryAddressID, p.PaymentMethod, p.Status, p.NextDeliveryDate,
	)
	return err
}

func (r *Repository) CreateSubscriptionDelivery(ctx context.Context, d *order.SubscriptionDelivery) (*order.SubscriptionDelivery, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		INSERT INTO subscription_deliveries (
			subscription_plan_id, order_id, scheduled_date, status, created_at
		) VALUES ($1, $2, $3, $4, NOW())
		RETURNING id
	`
	err := r.db.QueryRow(ctx, query,
		d.SubscriptionPlanID, d.OrderID, d.ScheduledDate, d.Status,
	).Scan(&d.ID)
	if err != nil {
		return nil, fmt.Errorf("create subscription delivery: %w", err)
	}
	return d, nil
}

func (r *Repository) GetSubscriptionDeliveries(ctx context.Context, planID int64) ([]*order.SubscriptionDelivery, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, subscription_plan_id, order_id, scheduled_date, status FROM subscription_deliveries WHERE subscription_plan_id = $1 ORDER BY scheduled_date ASC`
	rows, err := r.db.Query(ctx, query, planID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var deliveries []*order.SubscriptionDelivery
	for rows.Next() {
		var d order.SubscriptionDelivery
		err := rows.Scan(
			&d.ID, &d.SubscriptionPlanID, &d.OrderID, &d.ScheduledDate, &d.Status,
		)
		if err != nil {
			return nil, err
		}
		deliveries = append(deliveries, &d)
	}
	return deliveries, rows.Err()
}

func (r *Repository) UpdateSubscriptionDelivery(ctx context.Context, d *order.SubscriptionDelivery) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		UPDATE subscription_deliveries SET
			order_id = $2, scheduled_date = $3, status = $4
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, d.ID, d.OrderID, d.ScheduledDate, d.Status)
	return err
}

func (r *Repository) GetNextDelivery(ctx context.Context, planID int64) (*order.SubscriptionDelivery, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, subscription_plan_id, order_id, scheduled_date, status FROM subscription_deliveries WHERE subscription_plan_id = $1 AND status = 'PENDING' ORDER BY scheduled_date ASC LIMIT 1`
	var d order.SubscriptionDelivery
	err := r.db.QueryRow(ctx, query, planID).Scan(
		&d.ID, &d.SubscriptionPlanID, &d.OrderID, &d.ScheduledDate, &d.Status,
	)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *Repository) GetDueDeliveries(ctx context.Context) ([]*order.SubscriptionDelivery, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, subscription_plan_id, order_id, scheduled_date, status FROM subscription_deliveries WHERE status = 'PENDING' AND scheduled_date <= NOW() ORDER BY scheduled_date ASC`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var deliveries []*order.SubscriptionDelivery
	for rows.Next() {
		var d order.SubscriptionDelivery
		err := rows.Scan(
			&d.ID, &d.SubscriptionPlanID, &d.OrderID, &d.ScheduledDate, &d.Status,
		)
		if err != nil {
			return nil, err
		}
		deliveries = append(deliveries, &d)
	}
	return deliveries, rows.Err()
}