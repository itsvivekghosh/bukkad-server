package repository

import (
	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"github.com/jackc/pgx/v5"
)

// scanSubscriptionPlan scans a subscription plan from a row scanner.
func (r *SubscriptionJDBCRepository) scanSubscriptionPlan(scanner interface{ Scan(...interface{}) error }) (*entity.SubscriptionPlan, error) {
	var plan entity.SubscriptionPlan
	err := scanner.Scan(
		&plan.ID, &plan.UserID, &plan.RestaurantID, &plan.Title, &plan.ItemsJSON,
		&plan.Weekday, &plan.DeliveryTime, &plan.DeliveryAddressID, &plan.PaymentMethod,
		&plan.Status, &plan.StartDate, &plan.NextDeliveryDate, &plan.CreatedAt, &plan.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &plan, err
}

// scanSubscriptionPlanRow scans a subscription plan from pgx.Rows.
func (r *SubscriptionJDBCRepository) scanSubscriptionPlanRow(rows pgx.Rows) (*entity.SubscriptionPlan, error) {
	var plan entity.SubscriptionPlan
	err := rows.Scan(
		&plan.ID, &plan.UserID, &plan.RestaurantID, &plan.Title, &plan.ItemsJSON,
		&plan.Weekday, &plan.DeliveryTime, &plan.DeliveryAddressID, &plan.PaymentMethod,
		&plan.Status, &plan.StartDate, &plan.NextDeliveryDate, &plan.CreatedAt, &plan.UpdatedAt,
	)
	return &plan, err
}

// scanSubscriptionPlans scans multiple subscription plans from pgx.Rows.
func (r *SubscriptionJDBCRepository) scanSubscriptionPlans(rows pgx.Rows) ([]*entity.SubscriptionPlan, error) {
	var plans []*entity.SubscriptionPlan
	for rows.Next() {
		plan, err := r.scanSubscriptionPlanRow(rows)
		if err != nil {
			return nil, err
		}
		plans = append(plans, plan)
	}
	return plans, rows.Err()
}

// scanSubscriptionDelivery scans a subscription delivery from a row scanner.
func (r *SubscriptionJDBCRepository) scanSubscriptionDelivery(scanner interface{ Scan(...interface{}) error }) (*entity.SubscriptionDelivery, error) {
	var delivery entity.SubscriptionDelivery
	err := scanner.Scan(
		&delivery.ID, &delivery.SubscriptionPlanID, &delivery.OrderID, &delivery.ScheduledDate,
		&delivery.Status, &delivery.CreatedAt, &delivery.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &delivery, err
}

// scanSubscriptionDeliveryRow scans a subscription delivery from pgx.Rows.
func (r *SubscriptionJDBCRepository) scanSubscriptionDeliveryRow(rows pgx.Rows) (*entity.SubscriptionDelivery, error) {
	var delivery entity.SubscriptionDelivery
	err := rows.Scan(
		&delivery.ID, &delivery.SubscriptionPlanID, &delivery.OrderID, &delivery.ScheduledDate,
		&delivery.Status, &delivery.CreatedAt, &delivery.UpdatedAt,
	)
	return &delivery, err
}

// scanSubscription scans a subscription from a row scanner.
func (r *SubscriptionJDBCRepository) scanSubscription(scanner interface{ Scan(...interface{}) error }) (*entity.Subscription, error) {
	var sub entity.Subscription
	err := scanner.Scan(
		&sub.ID, &sub.CustomerID, &sub.RestaurantID, &sub.Status, &sub.ItemsJSON,
		&sub.FulfillmentType, &sub.ScheduledAt, &sub.DeliveryAddressID, &sub.SpecialInstructions,
		&sub.CreatedAt, &sub.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &sub, err
}

// scanSubscriptionRow scans a subscription from pgx.Rows.
func (r *SubscriptionJDBCRepository) scanSubscriptionRow(rows pgx.Rows) (*entity.Subscription, error) {
	var sub entity.Subscription
	err := rows.Scan(
		&sub.ID, &sub.CustomerID, &sub.RestaurantID, &sub.Status, &sub.ItemsJSON,
		&sub.FulfillmentType, &sub.ScheduledAt, &sub.DeliveryAddressID, &sub.SpecialInstructions,
		&sub.CreatedAt, &sub.UpdatedAt,
	)
	return &sub, err
}

