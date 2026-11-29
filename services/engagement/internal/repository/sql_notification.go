package repository

import (
	"context"
	"database/sql"
	"time"

	"com.bhukkad/engagement/internal/entity"
)

// SQLNotificationRepository is a PostgreSQL-backed NotificationRepository.
type SQLNotificationRepository struct {
	db *sql.DB
}

// NewSQLNotificationRepository creates a new SQL-backed NotificationRepository.
func NewSQLNotificationRepository(db *sql.DB) *SQLNotificationRepository {
	return &SQLNotificationRepository{db: db}
}

func (r *SQLNotificationRepository) Create(ctx context.Context, n *entity.Notification) error {
	if n.CreatedAt.IsZero() {
		n.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `
		INSERT INTO notifications (id, user_id, type, title, content, read, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		RETURNING id, created_at
	`, n.ID, n.UserID, n.Type, n.Title, n.Content, n.Read, n.CreatedAt).Scan(&n.ID, &n.CreatedAt)
}

func (r *SQLNotificationRepository) ListByUser(ctx context.Context, userID string, offset, limit int) ([]*entity.Notification, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, type, title, content, read, created_at
		FROM notifications WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*entity.Notification
	for rows.Next() {
		var n entity.Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.Type, &n.Title, &n.Content, &n.Read, &n.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &n)
	}
	return out, rows.Err()
}

func (r *SQLNotificationRepository) MarkRead(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `UPDATE notifications SET read = TRUE WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}