package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/bhukkad/commerce/internal/entity"
)

// SQLSubscriptionPlanRepository is a PostgreSQL-backed SubscriptionPlanRepository.
type SQLSubscriptionPlanRepository struct{ db *sql.DB }

func NewSQLSubscriptionPlanRepository(db *sql.DB) *SQLSubscriptionPlanRepository {
	return &SQLSubscriptionPlanRepository{db: db}
}

func (r *SQLSubscriptionPlanRepository) Create(ctx context.Context, p *entity.SubscriptionPlan) error {
	if p.CreatedAt.IsZero() {
		p.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `INSERT INTO subscription_plans (id, user_id, restaurant_id, title, items_json, weekday, delivery_time, delivery_address_id, payment_method, status, start_date, next_delivery_date, created_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) RETURNING id, created_at`,
		p.ID, p.UserID, p.RestaurantID, p.Title, p.ItemsJSON, p.Weekday, p.DeliveryTime, p.DeliveryAddressID, p.PaymentMethod, p.Status, p.StartDate, nullStrPtr(p.NextDeliveryDate), p.CreatedAt).Scan(&p.ID, &p.CreatedAt)
}

func (r *SQLSubscriptionPlanRepository) Update(ctx context.Context, p *entity.SubscriptionPlan) error {
	_, err := r.db.ExecContext(ctx, `UPDATE subscription_plans SET restaurant_id=$2, title=$3, items_json=$4, weekday=$5, delivery_time=$6, delivery_address_id=$7, payment_method=$8, status=$9, start_date=$10, next_delivery_date=$11 WHERE id=$1`,
		p.ID, p.RestaurantID, p.Title, p.ItemsJSON, p.Weekday, p.DeliveryTime, p.DeliveryAddressID, p.PaymentMethod, p.Status, p.StartDate, nullStrPtr(p.NextDeliveryDate))
	return err
}

func scanSubPlan(row interface{ Scan(dest ...interface{}) error }) (*entity.SubscriptionPlan, error) {
	var p entity.SubscriptionPlan
	var next sql.NullString
	err := row.Scan(&p.ID, &p.UserID, &p.RestaurantID, &p.Title, &p.ItemsJSON, &p.Weekday, &p.DeliveryTime, &p.DeliveryAddressID, &p.PaymentMethod, &p.Status, &p.StartDate, &next, &p.CreatedAt)
	if err != nil {
		return nil, notFound(err)
	}
	if next.Valid {
		s := next.String
		p.NextDeliveryDate = &s
	}
	return &p, nil
}

const subPlanCols = `id, user_id, restaurant_id, title, items_json, weekday, delivery_time, delivery_address_id, payment_method, status, start_date, next_delivery_date, created_at`

func (r *SQLSubscriptionPlanRepository) FindByID(ctx context.Context, id int64) (*entity.SubscriptionPlan, error) {
	return scanSubPlan(r.db.QueryRowContext(ctx, `SELECT `+subPlanCols+` FROM subscription_plans WHERE id=$1`, id))
}

func (r *SQLSubscriptionPlanRepository) FindByUserID(ctx context.Context, userID int64) ([]*entity.SubscriptionPlan, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT `+subPlanCols+` FROM subscription_plans WHERE user_id=$1 ORDER BY created_at DESC LIMIT 100`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.SubscriptionPlan
	for rows.Next() {
		p, err := scanSubPlan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *SQLSubscriptionPlanRepository) FindActivePlansDueOnOrBefore(ctx context.Context, date string) ([]*entity.SubscriptionPlan, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT `+subPlanCols+` FROM subscription_plans WHERE status='ACTIVE' AND start_date <= $1 ORDER BY start_date LIMIT 100`, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*entity.SubscriptionPlan
	for rows.Next() {
		p, err := scanSubPlan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *SQLSubscriptionPlanRepository) FindByIDAndUserID(ctx context.Context, planID, userID int64) (*entity.SubscriptionPlan, error) {
	return scanSubPlan(r.db.QueryRowContext(ctx, `SELECT `+subPlanCols+` FROM subscription_plans WHERE id=$1 AND user_id=$2`, planID, userID))
}

// SQLSubscriptionDeliveryRepository is a PostgreSQL-backed SubscriptionDeliveryRepository.
type SQLSubscriptionDeliveryRepository struct{ db *sql.DB }

func NewSQLSubscriptionDeliveryRepository(db *sql.DB) *SQLSubscriptionDeliveryRepository {
	return &SQLSubscriptionDeliveryRepository{db: db}
}

func (r *SQLSubscriptionDeliveryRepository) Create(ctx context.Context, d *entity.SubscriptionDelivery) error {
	return r.db.QueryRowContext(ctx, `INSERT INTO subscription_deliveries (id, plan_id, scheduled_date, order_id, status) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		d.ID, d.PlanID, d.ScheduledDate, nullInt64(d.OrderID), d.Status).Scan(&d.ID)
}

func (r *SQLSubscriptionDeliveryRepository) Update(ctx context.Context, d *entity.SubscriptionDelivery) error {
	_, err := r.db.ExecContext(ctx, `UPDATE subscription_deliveries SET order_id=$2, status=$3 WHERE id=$1`, d.ID, nullInt64(d.OrderID), d.Status)
	return err
}

func (r *SQLSubscriptionDeliveryRepository) FindByPlanIDAndScheduledDate(ctx context.Context, planID int64, scheduledDate string) (*entity.SubscriptionDelivery, error) {
	var d entity.SubscriptionDelivery
	var orderID sql.NullInt64
	err := r.db.QueryRowContext(ctx, `SELECT id, plan_id, scheduled_date, order_id, status FROM subscription_deliveries WHERE plan_id=$1 AND scheduled_date=$2`, planID, scheduledDate).
		Scan(&d.ID, &d.PlanID, &d.ScheduledDate, &orderID, &d.Status)
	if err != nil {
		return nil, notFound(err)
	}
	if orderID.Valid {
		d.OrderID = &orderID.Int64
	}
	return &d, nil
}

func (r *SQLSubscriptionDeliveryRepository) FindByPlanID(ctx context.Context, planID int64) ([]*entity.SubscriptionDelivery, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, plan_id, scheduled_date, order_id, status FROM subscription_deliveries WHERE plan_id=$1 ORDER BY scheduled_date ASC LIMIT 100`, planID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var deliveries []*entity.SubscriptionDelivery
	for rows.Next() {
		var d entity.SubscriptionDelivery
		var orderID sql.NullInt64
		if err := rows.Scan(&d.ID, &d.PlanID, &d.ScheduledDate, &orderID, &d.Status); err != nil {
			return nil, err
		}
		if orderID.Valid {
			d.OrderID = &orderID.Int64
		}
		deliveries = append(deliveries, &d)
	}
	return deliveries, rows.Err()
}

func (r *SQLSubscriptionDeliveryRepository) FindUpcomingByPlanID(ctx context.Context, planID int64) ([]*entity.SubscriptionDelivery, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, plan_id, scheduled_date, order_id, status FROM subscription_deliveries WHERE plan_id=$1 AND scheduled_date >= $2 ORDER BY scheduled_date ASC LIMIT 100`, planID, time.Now().Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var deliveries []*entity.SubscriptionDelivery
	for rows.Next() {
		var d entity.SubscriptionDelivery
		var orderID sql.NullInt64
		if err := rows.Scan(&d.ID, &d.PlanID, &d.ScheduledDate, &orderID, &d.Status); err != nil {
			return nil, err
		}
		if orderID.Valid {
			d.OrderID = &orderID.Int64
		}
		deliveries = append(deliveries, &d)
	}
	return deliveries, rows.Err()
}