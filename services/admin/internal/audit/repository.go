package audit

import (
	"context"
	"database/sql"
	"errors"
	"time"

	apperror "com.bhukkad/platform-lib/error"
)

// AuditEvent represents an audit event.
type AuditEvent struct {
	ID        int64     `json:"id"`
	ActorID   string    `json:"actor_id"`
	Action    string    `json:"action"`
	Resource  string    `json:"resource"`
	ResourceID string   `json:"resource_id"`
	Details   string    `json:"details"`
	CreatedAt time.Time `json:"created_at"`
}

// AuditRepository is the interface for audit data access.
type AuditRepository interface {
	Create(ctx context.Context, event *AuditEvent) error
	GetByID(ctx context.Context, id int64) (*AuditEvent, error)
	ListByActor(ctx context.Context, actorID string, offset, limit int) ([]*AuditEvent, error)
}

type auditRepository struct {
	db *sql.DB
}

func NewAuditRepository(db *sql.DB) AuditRepository {
	return &auditRepository{db: db}
}

func (r *auditRepository) Create(ctx context.Context, event *AuditEvent) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO audit_events (actor_id, action, resource, resource_id, details, created_at)
		VALUES ($1, $2, $3, $4, $5, now())
		RETURNING id, created_at
	`, event.ActorID, event.Action, event.Resource, event.ResourceID, event.Details).Scan(&event.ID, &event.CreatedAt)
	return err
}

func (r *auditRepository) GetByID(ctx context.Context, id int64) (*AuditEvent, error) {
	var e AuditEvent
	err := r.db.QueryRowContext(ctx, `
		SELECT id, actor_id, action, resource, resource_id, details, created_at
		FROM audit_events
		WHERE id = $1
	`, id).Scan(&e.ID, &e.ActorID, &e.Action, &e.Resource, &e.ResourceID, &e.Details, &e.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, apperror.NewResourceNotFoundException("audit event")
		}
		return nil, err
	}
	return &e, nil
}

func (r *auditRepository) ListByActor(ctx context.Context, actorID string, offset, limit int) ([]*AuditEvent, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, actor_id, action, resource, resource_id, details, created_at
		FROM audit_events
		WHERE actor_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, actorID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*AuditEvent
	for rows.Next() {
		var e AuditEvent
		if err := rows.Scan(&e.ID, &e.ActorID, &e.Action, &e.Resource, &e.ResourceID, &e.Details, &e.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, &e)
	}
	return events, nil
}

var errAuditNotFound = errors.New("audit event not found")
