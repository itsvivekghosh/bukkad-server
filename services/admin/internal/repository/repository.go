package repository

import (
	"context"
	"database/sql"
	"errors"

	"com.bhukkad/admin/internal/entity"
)

var ErrNotFound = errors.New("not found")

// AnalyticsRepository provides analytics metric data access.
type AnalyticsRepository interface {
	Create(ctx context.Context, metric *entity.AnalyticsMetric) error
	FindByID(ctx context.Context, id int64) (*entity.AnalyticsMetric, error)
	ListByMetric(ctx context.Context, metric string, offset, limit int) ([]*entity.AnalyticsMetric, error)
}

type analyticsRepository struct {
	db *sql.DB
}

func NewAnalyticsRepository(db *sql.DB) AnalyticsRepository {
	return &analyticsRepository{db: db}
}

func (r *analyticsRepository) Create(ctx context.Context, metric *entity.AnalyticsMetric) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO analytics_metrics (metric, value, date, created_at)
		VALUES ($1, $2, $3, now())
		RETURNING id, created_at
	`, metric.Metric, metric.Value, metric.Date).Scan(&metric.ID, &metric.CreatedAt)
	return err
}

func (r *analyticsRepository) FindByID(ctx context.Context, id int64) (*entity.AnalyticsMetric, error) {
	var metric entity.AnalyticsMetric
	err := r.db.QueryRowContext(ctx, `
		SELECT id, metric, value, date, created_at FROM analytics_metrics WHERE id = $1
	`, id).Scan(&metric.ID, &metric.Metric, &metric.Value, &metric.Date, &metric.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &metric, nil
}

func (r *analyticsRepository) ListByMetric(ctx context.Context, metric string, offset, limit int) ([]*entity.AnalyticsMetric, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, metric, value, date, created_at FROM analytics_metrics WHERE metric = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`, metric, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var metrics []*entity.AnalyticsMetric
	for rows.Next() {
		var metric entity.AnalyticsMetric
		if err := rows.Scan(&metric.ID, &metric.Metric, &metric.Value, &metric.Date, &metric.CreatedAt); err != nil {
			return nil, err
		}
		metrics = append(metrics, &metric)
	}
	return metrics, nil
}

// AuditRepository provides audit event data access.
type AuditRepository interface {
	Create(ctx context.Context, event *entity.AuditEvent) error
	FindByID(ctx context.Context, id int64) (*entity.AuditEvent, error)
	ListByActor(ctx context.Context, actorID string, offset, limit int) ([]*entity.AuditEvent, error)
}

type auditRepository struct {
	db *sql.DB
}

func NewAuditRepository(db *sql.DB) AuditRepository {
	return &auditRepository{db: db}
}

func (r *auditRepository) Create(ctx context.Context, event *entity.AuditEvent) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO audit_events (actor_id, action, resource, resource_id, details, created_at)
		VALUES ($1, $2, $3, $4, $5, now())
		RETURNING id, created_at
	`, event.ActorID, event.Action, event.Resource, event.ResourceID, event.Details).Scan(&event.ID, &event.CreatedAt)
	return err
}

func (r *auditRepository) FindByID(ctx context.Context, id int64) (*entity.AuditEvent, error) {
	var event entity.AuditEvent
	err := r.db.QueryRowContext(ctx, `
		SELECT id, actor_id, action, resource, resource_id, details, created_at FROM audit_events WHERE id = $1
	`, id).Scan(&event.ID, &event.ActorID, &event.Action, &event.Resource, &event.ResourceID, &event.Details, &event.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &event, nil
}

func (r *auditRepository) ListByActor(ctx context.Context, actorID string, offset, limit int) ([]*entity.AuditEvent, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, actor_id, action, resource, resource_id, details, created_at FROM audit_events WHERE actor_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`, actorID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*entity.AuditEvent
	for rows.Next() {
		var event entity.AuditEvent
		if err := rows.Scan(&event.ID, &event.ActorID, &event.Action, &event.Resource, &event.ResourceID, &event.Details, &event.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, &event)
	}
	return events, nil
}

// FraudRepository provides fraud score data access.
type FraudRepository interface {
	Create(ctx context.Context, score *entity.FraudScore) error
	FindByID(ctx context.Context, id int64) (*entity.FraudScore, error)
	FindByEntity(ctx context.Context, entityID, entityType string) (*entity.FraudScore, error)
}

type fraudRepository struct {
	db *sql.DB
}

func NewFraudRepository(db *sql.DB) FraudRepository {
	return &fraudRepository{db: db}
}

func (r *fraudRepository) Create(ctx context.Context, score *entity.FraudScore) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO fraud_scores (entity_id, entity_type, score, level, created_at)
		VALUES ($1, $2, $3, $4, now())
		RETURNING id, created_at
	`, score.EntityID, score.EntityType, score.Score, score.Level).Scan(&score.ID, &score.CreatedAt)
	return err
}

func (r *fraudRepository) FindByID(ctx context.Context, id int64) (*entity.FraudScore, error) {
	var score entity.FraudScore
	err := r.db.QueryRowContext(ctx, `
		SELECT id, entity_id, entity_type, score, level, created_at FROM fraud_scores WHERE id = $1
	`, id).Scan(&score.ID, &score.EntityID, &score.EntityType, &score.Score, &score.Level, &score.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &score, nil
}

func (r *fraudRepository) FindByEntity(ctx context.Context, entityID, entityType string) (*entity.FraudScore, error) {
	var score entity.FraudScore
	err := r.db.QueryRowContext(ctx, `
		SELECT id, entity_id, entity_type, score, level, created_at FROM fraud_scores WHERE entity_id = $1 AND entity_type = $2
	`, entityID, entityType).Scan(&score.ID, &score.EntityID, &score.EntityType, &score.Score, &score.Level, &score.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &score, nil
}

// ExperimentRepository provides experiment data access.
type ExperimentRepository interface {
	Create(ctx context.Context, e *entity.Experiment) error
	FindByID(ctx context.Context, id int64) (*entity.Experiment, error)
	List(ctx context.Context, offset, limit int) ([]*entity.Experiment, error)
}

type experimentRepository struct {
	db *sql.DB
}

func NewExperimentRepository(db *sql.DB) ExperimentRepository {
	return &experimentRepository{db: db}
}

func (r *experimentRepository) Create(ctx context.Context, e *entity.Experiment) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO experiments (name, description, status, start_date, end_date, created_at)
		VALUES ($1, $2, $3, $4, $5, now())
		RETURNING id, created_at
	`, e.Name, e.Description, e.Status, e.StartDate, e.EndDate).Scan(&e.ID, &e.CreatedAt)
	return err
}

func (r *experimentRepository) FindByID(ctx context.Context, id int64) (*entity.Experiment, error) {
	var e entity.Experiment
	err := r.db.QueryRowContext(ctx, `SELECT id, name, description, status, start_date, end_date, created_at FROM experiments WHERE id = $1`, id).Scan(&e.ID, &e.Name, &e.Description, &e.Status, &e.StartDate, &e.EndDate, &e.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &e, nil
}

func (r *experimentRepository) List(ctx context.Context, offset, limit int) ([]*entity.Experiment, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, description, status, start_date, end_date, created_at FROM experiments ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var experiments []*entity.Experiment
	for rows.Next() {
		var e entity.Experiment
		if err := rows.Scan(&e.ID, &e.Name, &e.Description, &e.Status, &e.StartDate, &e.EndDate, &e.CreatedAt); err != nil {
			return nil, err
		}
		experiments = append(experiments, &e)
	}
	return experiments, nil
}

// SupportTicketRepository provides support ticket data access.
type SupportTicketRepository interface {
	Create(ctx context.Context, t *entity.SupportTicket) error
	ListByUser(ctx context.Context, userID string, offset, limit int) ([]*entity.SupportTicket, error)
}

type supportTicketRepository struct {
	db *sql.DB
}

func NewSupportTicketRepository(db *sql.DB) SupportTicketRepository {
	return &supportTicketRepository{db: db}
}

func (r *supportTicketRepository) Create(ctx context.Context, t *entity.SupportTicket) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO support_tickets (user_id, subject, description, status, created_at)
		VALUES ($1, $2, $3, $4, now())
		RETURNING id, created_at
	`, t.UserID, t.Subject, t.Description, t.Status).Scan(&t.ID, &t.CreatedAt)
	return err
}

func (r *supportTicketRepository) ListByUser(ctx context.Context, userID string, offset, limit int) ([]*entity.SupportTicket, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, user_id, subject, description, status, created_at FROM support_tickets WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tickets []*entity.SupportTicket
	for rows.Next() {
		var t entity.SupportTicket
		if err := rows.Scan(&t.ID, &t.UserID, &t.Subject, &t.Description, &t.Status, &t.CreatedAt); err != nil {
			return nil, err
		}
		tickets = append(tickets, &t)
	}
	return tickets, nil
}