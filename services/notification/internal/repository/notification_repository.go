package repository

import (
	"context"
	"fmt"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type NotificationRepository struct {
	db *pgxpool.Pool
}

func NewNotificationRepository(db *pgxpool.Pool) *NotificationRepository {
	return &NotificationRepository{db: db}
}

func (r *NotificationRepository) Create(ctx context.Context, notification *domain.Notification) error {
	query := `
		INSERT INTO notifications (id, type, channel, subject, body, template, data, recipient_id, recipient_name, recipient_email, recipient_phone, recipient_device_token, recipient_platform, recipient_webhook_url, status, error_message, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
	`
	_, err := r.db.Exec(ctx, query,
		notification.ID,
		notification.Type,
		notification.Channel,
		notification.Subject,
		notification.Body,
		notification.Template,
		notification.Data,
		notification.Recipient.ID,
		notification.Recipient.Name,
		notification.Recipient.Email,
		notification.Recipient.Phone,
		notification.Recipient.DeviceToken,
		notification.Recipient.Platform,
		notification.Recipient.WebhookURL,
		notification.Status,
		notification.ErrorMsg,
		notification.CreatedAt,
		notification.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create notification: %w", err)
	}
	return nil
}

func (r *NotificationRepository) CreateBatch(ctx context.Context, notifications []*domain.Notification) error {
	if len(notifications) == 0 {
		return nil
	}

	batch := &pgx.Batch{}
	for _, n := range notifications {
		batch.Queue(`
			INSERT INTO notifications (id, type, channel, subject, body, template, data, recipient_id, recipient_name, recipient_email, recipient_phone, recipient_device_token, recipient_platform, recipient_webhook_url, status, error_message, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
		`,
			n.ID,
			n.Type,
			n.Channel,
			n.Subject,
			n.Body,
			n.Template,
			n.Data,
			n.Recipient.ID,
			n.Recipient.Name,
			n.Recipient.Email,
			n.Recipient.Phone,
			n.Recipient.DeviceToken,
			n.Recipient.Platform,
			n.Recipient.WebhookURL,
			n.Status,
			n.ErrorMsg,
			n.CreatedAt,
			n.UpdatedAt,
		)
	}

	br := r.db.SendBatch(ctx, batch)
	defer br.Close()

	for i := 0; i < len(notifications); i++ {
		_, err := br.Exec()
		if err != nil {
			return fmt.Errorf("failed to create notification batch at index %d: %w", i, err)
		}
	}
	return nil
}

func (r *NotificationRepository) GetByID(ctx context.Context, id string) (*domain.Notification, error) {
	query := `
		SELECT id, type, channel, subject, body, template, data, recipient_id, recipient_name, recipient_email, recipient_phone, recipient_device_token, recipient_platform, recipient_webhook_url, status, error_message, created_at, updated_at
		FROM notifications
		WHERE id = $1
	`
	row := r.db.QueryRow(ctx, query, id)
	return r.scanNotification(row)
}

func (r *NotificationRepository) UpdateStatus(ctx context.Context, id string, status domain.NotificationStatus, errorMsg string) error {
	query := `
		UPDATE notifications
		SET status = $1, error_message = $2, updated_at = NOW()
		WHERE id = $3
	`
	_, err := r.db.Exec(ctx, query, status, errorMsg, id)
	if err != nil {
		return fmt.Errorf("failed to update notification status: %w", err)
	}
	return nil
}

func (r *NotificationRepository) List(ctx context.Context, filter domain.NotificationFilter) ([]*domain.Notification, error) {
	query := `
		SELECT id, type, channel, subject, body, template, data, recipient_id, recipient_name, recipient_email, recipient_phone, recipient_device_token, recipient_platform, recipient_webhook_url, status, error_message, created_at, updated_at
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
		query += fmt.Sprintf(" AND recipient_id = $%d", argCount)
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

	query += " ORDER BY created_at DESC"

	if filter.Limit > 0 {
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, filter.Limit)
	}
	if filter.Offset > 0 {
		argCount++
		query += fmt.Sprintf(" OFFSET $%d", argCount)
		args = append(args, filter.Offset)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list notifications: %w", err)
	}
	defer rows.Close()

	var notifications []*domain.Notification
	for rows.Next() {
		n, err := r.scanNotification(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan notification: %w", err)
		}
		notifications = append(notifications, n)
	}
	return notifications, rows.Err()
}

func (r *NotificationRepository) Count(ctx context.Context, filter domain.NotificationFilter) (int, error) {
	query := `SELECT COUNT(*) FROM notifications WHERE 1=1`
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
		query += fmt.Sprintf(" AND recipient_id = $%d", argCount)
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

	var count int
	err := r.db.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count notifications: %w", err)
	}
	return count, nil
}

func (r *NotificationRepository) scanNotification(scanner interface {
	Scan(dest ...interface{}) error
}) (*domain.Notification, error) {
	var n domain.Notification
	var data []byte
	err := scanner.Scan(
		&n.ID,
		&n.Type,
		&n.Channel,
		&n.Subject,
		&n.Body,
		&n.Template,
		&data,
		&n.Recipient.ID,
		&n.Recipient.Name,
		&n.Recipient.Email,
		&n.Recipient.Phone,
		&n.Recipient.DeviceToken,
		&n.Recipient.Platform,
		&n.Recipient.WebhookURL,
		&n.Status,
		&n.ErrorMsg,
		&n.CreatedAt,
		&n.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &n, nil
}