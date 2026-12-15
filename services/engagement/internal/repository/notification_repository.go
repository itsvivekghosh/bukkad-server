package repository

import (
	"context"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type NotificationRepository struct {
	db *pgxpool.Pool
}

func NewNotificationRepository(db *pgxpool.Pool) *NotificationRepository {
	return &NotificationRepository{db: db}
}

func (r *NotificationRepository) Create(ctx context.Context, n *Notification) error {
	// notifications.id is a bigint identity in deployed schemas; only pass
	// an explicit ID when it is numeric, otherwise let the DB generate it.
	// (Previously callers set string IDs like "test-<ts>" which violated the
	// bigint PK with SQLSTATE 22P02.)
	if _, err := strconv.ParseInt(n.ID, 10, 64); err == nil && n.ID != "" {
		_, err := r.db.Exec(ctx, `
		INSERT INTO notifications (id, user_id, channel, template, subject, body, status, data, created_at, sent_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
			n.ID, n.UserID, n.Channel, n.Template, n.Subject, n.Body, n.Status, n.Data, n.CreatedAt, n.SentAt)
		return err
	}
	_, err := r.db.Exec(ctx, `
		INSERT INTO notifications (user_id, channel, template, subject, body, status, data, created_at, sent_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		n.UserID, n.Channel, n.Template, n.Subject, n.Body, n.Status, n.Data, n.CreatedAt, n.SentAt)
	return err
}

func (r *NotificationRepository) GetByUser(ctx context.Context, userID string, channel string) ([]*Notification, error) {
	var rows pgx.Rows
	var err error
	if channel != "" {
		rows, err = r.db.Query(ctx, `
			SELECT id, user_id, channel, template, subject, body, status, data, created_at, sent_at
			FROM notifications WHERE user_id = $1 AND channel = $2 ORDER BY created_at DESC LIMIT 100`, userID, channel)
	} else {
		rows, err = r.db.Query(ctx, `
			SELECT id, user_id, channel, template, subject, body, status, data, created_at, sent_at
			FROM notifications WHERE user_id = $1 ORDER BY created_at DESC LIMIT 100`, userID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var notifications []*Notification
	for rows.Next() {
		var n Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.Channel, &n.Template, &n.Subject, &n.Body, &n.Status, &n.Data, &n.CreatedAt, &n.SentAt); err != nil {
			return nil, err
		}
		notifications = append(notifications, &n)
	}
	return notifications, nil
}

func (r *NotificationRepository) GetAll(ctx context.Context, channel string) ([]*Notification, error) {
	var rows pgx.Rows
	var err error
	if channel != "" {
		rows, err = r.db.Query(ctx, `
			SELECT id, user_id, channel, template, subject, body, status, data, created_at, sent_at
			FROM notifications WHERE channel = $1 ORDER BY created_at DESC LIMIT 200`, channel)
	} else {
		rows, err = r.db.Query(ctx, `
			SELECT id, user_id, channel, template, subject, body, status, data, created_at, sent_at
			FROM notifications ORDER BY created_at DESC LIMIT 200`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var notifications []*Notification
	for rows.Next() {
		var n Notification
		if err := rows.Scan(&n.ID, &n.UserID, &n.Channel, &n.Template, &n.Subject, &n.Body, &n.Status, &n.Data, &n.CreatedAt, &n.SentAt); err != nil {
			return nil, err
		}
		notifications = append(notifications, &n)
	}
	return notifications, nil
}

func (r *NotificationRepository) CountPendingByUser(ctx context.Context, userID string) (int64, error) {
	var count int64
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND status = 'pending'`, userID).Scan(&count)
	return count, err
}

func (r *NotificationRepository) UpdateStatus(ctx context.Context, id, status string, sentAt *time.Time) error {
	_, err := r.db.Exec(ctx, `
		UPDATE notifications SET status = $2, sent_at = $3 WHERE id = $1`, id, status, sentAt)
	return err
}
