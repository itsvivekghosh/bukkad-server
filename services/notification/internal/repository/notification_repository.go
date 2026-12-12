package repository

import (
	"context"
	"fmt"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type NotificationRepository struct {
	db *pgxpool.Pool
}

func NewNotificationRepository(db *pgxpool.Pool) *NotificationRepository {
	return &NotificationRepository{db: db}
}

func (r *NotificationRepository) Create(ctx context.Context, n *domain.Notification) error {
	if n.Data == nil {
		n.Data = map[string]interface{}{}
	}
	query := `
		INSERT INTO notifications (id, type, channel, subject, body, template, data, recipient, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $10)
	`
	_, err := r.db.Exec(ctx, query,
		n.ID, n.Type, n.Channel, n.Subject, n.Body, n.Template,
		n.Data, n.Recipient, n.Status, n.CreatedAt,
	)
	return err
}

func (r *NotificationRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Notification, error) {
	query := `
		SELECT id, type, channel, subject, body, template, data, recipient, status, created_at, updated_at
		FROM notifications WHERE id = $1
	`
	var n domain.Notification
	err := r.db.QueryRow(ctx, query, id).Scan(
		&n.ID, &n.Type, &n.Channel, &n.Subject, &n.Body, &n.Template,
		&n.Data, &n.Recipient, &n.Status, &n.CreatedAt, &n.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (r *NotificationRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.NotificationStatus, errorMsg string) error {
	query := `
		UPDATE notifications SET status = $2, error_message = $3, updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, id, status, errorMsg)
	return err
}

func (r *NotificationRepository) List(ctx context.Context, filter *domain.NotificationFilter) ([]*domain.Notification, int64, error) {
	query := `
		SELECT id, type, channel, subject, body, template, data, recipient, status, created_at, updated_at
		FROM notifications
		WHERE 1=1
	`
	args := []interface{}{}
	argCount := 0

	if filter.Channel != "" {
		argCount++
		query += fmt.Sprintf(" AND channel = $%d", argCount)
		args = append(args, filter.Channel)
	}
	if filter.Status != "" {
		argCount++
		query += fmt.Sprintf(" AND status = $%d", argCount)
		args = append(args, filter.Status)
	}
	if filter.RecipientID != "" {
		argCount++
		query += fmt.Sprintf(" AND recipient->>'id' = $%d", argCount)
		args = append(args, filter.RecipientID)
	}
	if filter.StartTime != nil {
		argCount++
		query += fmt.Sprintf(" AND created_at >= $%d", argCount)
		args = append(args, *filter.StartTime)
	}
	if filter.EndTime != nil {
		argCount++
		query += fmt.Sprintf(" AND created_at <= $%d", argCount)
		args = append(args, *filter.EndTime)
	}

	// Count total
	countQuery := "SELECT COUNT(*) FROM (" + query + ") t"
	var total int64
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Add pagination
	argCount++
	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d", argCount)
	args = append(args, filter.Limit)
	argCount++
	query += fmt.Sprintf(" OFFSET $%d", argCount)
	args = append(args, filter.Offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var notifications []*domain.Notification
	for rows.Next() {
		var n domain.Notification
		err := rows.Scan(
			&n.ID, &n.Type, &n.Channel, &n.Subject, &n.Body, &n.Template,
			&n.Data, &n.Recipient, &n.Status, &n.CreatedAt, &n.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		notifications = append(notifications, &n)
	}

	return notifications, total, nil
}
