package repository

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/order/entity"
)

// CreateSubscriptionDelivery creates a new subscription delivery.
func (r *SubscriptionJDBCRepository) CreateSubscriptionDelivery(ctx context.Context, delivery *entity.SubscriptionDelivery) (*entity.SubscriptionDelivery, error) {
	query := `
		INSERT INTO subscription_deliveries (subscription_plan_id, order_id, scheduled_date, status)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`
	err := r.client.QueryRow(ctx, query,
		delivery.SubscriptionPlanID, delivery.OrderID, delivery.ScheduledDate, delivery.Status,
	).Scan(&delivery.ID, &delivery.CreatedAt, &delivery.UpdatedAt)
	return delivery, err
}

// GetSubscriptionDeliveryByID retrieves a subscription delivery by ID.
func (r *SubscriptionJDBCRepository) GetSubscriptionDeliveryByID(ctx context.Context, id int64) (*entity.SubscriptionDelivery, error) {
	query := `SELECT id, subscription_plan_id, order_id, scheduled_date, status, created_at, updated_at FROM subscription_deliveries WHERE id = $1`
	return r.scanSubscriptionDelivery(r.client.QueryRow(ctx, query, id))
}

// GetSubscriptionDeliveriesByPlanID retrieves subscription deliveries by plan ID.
func (r *SubscriptionJDBCRepository) GetSubscriptionDeliveriesByPlanID(ctx context.Context, planID int64) ([]*entity.SubscriptionDelivery, error) {
	query := `SELECT id, subscription_plan_id, order_id, scheduled_date, status, created_at, updated_at FROM subscription_deliveries WHERE subscription_plan_id = $1`
	rows, err := r.client.Query(ctx, query, planID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var deliveries []*entity.SubscriptionDelivery
	for rows.Next() {
		delivery, err := r.scanSubscriptionDeliveryRow(rows)
		if err != nil {
			return nil, err
		}
		deliveries = append(deliveries, delivery)
	}
	return deliveries, nil
}

// UpdateSubscriptionDelivery updates a subscription delivery.
func (r *SubscriptionJDBCRepository) UpdateSubscriptionDelivery(ctx context.Context, delivery *entity.SubscriptionDelivery) error {
	query := `
		UPDATE subscription_deliveries SET subscription_plan_id = $2, order_id = $3, scheduled_date = $4, status = $5, updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.client.Exec(ctx, query,
		delivery.ID, delivery.SubscriptionPlanID, delivery.OrderID, delivery.ScheduledDate, delivery.Status,
	)
	return err
}

// DeleteSubscriptionDelivery deletes a subscription delivery.
func (r *SubscriptionJDBCRepository) DeleteSubscriptionDelivery(ctx context.Context, id int64) error {
	query := `DELETE FROM subscription_deliveries WHERE id = $1`
	_, err := r.client.Exec(ctx, query, id)
	return err
}

