package repository

import (
	"context"
	"database/sql"

	"com.bhukkad/admin/internal/entity"
)

// AdminQueryRepository provides admin query data access.
type AdminQueryRepository interface {
	AuditTrail(ctx context.Context, entityType string, entityID int64) ([]*entity.AuditEvent, error)
	FraudAlerts(ctx context.Context, status *string) ([]*entity.FraudEvent, error)
	FlagFraud(ctx context.Context, customerID int64, rule, severity string) (*entity.FraudEvent, error)
	RestaurantStats(ctx context.Context) ([]*entity.RestaurantOrderStat, error)
}

type adminQueryRepository struct {
	db *sql.DB
}

func NewAdminQueryRepository(db *sql.DB) AdminQueryRepository {
	return &adminQueryRepository{db: db}
}

func (r *adminQueryRepository) AuditTrail(ctx context.Context, entityType string, entityID int64) ([]*entity.AuditEvent, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, actor_id, action, resource, resource_id, details, created_at
		FROM audit_events
		WHERE resource = $1 AND resource_id = $2
		ORDER BY created_at DESC
	`, entityType, entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*entity.AuditEvent
	for rows.Next() {
		var e entity.AuditEvent
		if err := rows.Scan(&e.ID, &e.ActorID, &e.Action, &e.Resource, &e.ResourceID, &e.Details, &e.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, &e)
	}
	return events, nil
}

func (r *adminQueryRepository) FraudAlerts(ctx context.Context, status *string) ([]*entity.FraudEvent, error) {
	var rows *sql.Rows
	var err error
	if status != nil {
		rows, err = r.db.QueryContext(ctx, `
			SELECT id, customer_id, rule, severity, status, created_at
			FROM fraud_events
			WHERE status = $1
			ORDER BY created_at DESC
		`, *status)
	} else {
		rows, err = r.db.QueryContext(ctx, `
			SELECT id, customer_id, rule, severity, status, created_at
			FROM fraud_events
			ORDER BY created_at DESC
		`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*entity.FraudEvent
	for rows.Next() {
		var e entity.FraudEvent
		if err := rows.Scan(&e.ID, &e.CustomerID, &e.Rule, &e.Severity, &e.Status, &e.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, &e)
	}
	return events, nil
}

func (r *adminQueryRepository) FlagFraud(ctx context.Context, customerID int64, rule, severity string) (*entity.FraudEvent, error) {
	var e entity.FraudEvent
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO fraud_events (customer_id, rule, severity, status, created_at)
		VALUES ($1, $2, $3, 'OPEN', now())
		RETURNING id, customer_id, rule, severity, status, created_at
	`, customerID, rule, severity).Scan(&e.ID, &e.CustomerID, &e.Rule, &e.Severity, &e.Status, &e.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *adminQueryRepository) RestaurantStats(ctx context.Context) ([]*entity.RestaurantOrderStat, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT r.id, r.name, COUNT(o.id), COALESCE(SUM(o.total_amount), 0), o.currency
		FROM restaurants r
		LEFT JOIN orders o ON o.restaurant_id = r.id
		GROUP BY r.id, r.name, o.currency
		ORDER BY order_count DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stats []*entity.RestaurantOrderStat
	for rows.Next() {
		var s entity.RestaurantOrderStat
		if err := rows.Scan(&s.RestaurantID, &s.RestaurantName, &s.OrderCount, &s.TotalAmount, &s.Currency); err != nil {
			return nil, err
		}
		stats = append(stats, &s)
	}
	return stats, nil
}
