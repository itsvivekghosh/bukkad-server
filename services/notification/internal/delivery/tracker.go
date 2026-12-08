package delivery

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DeliveryTracker struct {
	db *pgxpool.Pool
}

type DeliveryStatus struct {
	ID              uuid.UUID `json:"id"`
	NotificationID  uuid.UUID `json:"notification_id"`
	Channel         string    `json:"channel"`
	Status          string    `json:"status"` // sent, delivered, failed, bounced, opened, clicked
	ProviderID      string    `json:"provider_id,omitempty"`
	ProviderStatus  string    `json:"provider_status,omitempty"`
	ErrorMessage    string    `json:"error_message,omitempty"`
	Metadata        string    `json:"metadata,omitempty"` // JSON
	AttemptNumber   int       `json:"attempt_number"`
	SentAt          time.Time `json:"sent_at"`
	DeliveredAt     *time.Time `json:"delivered_at,omitempty"`
	OpenedAt        *time.Time `json:"opened_at,omitempty"`
	ClickedAt       *time.Time `json:"clicked_at,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type DeliveryFilter struct {
	NotificationID uuid.UUID
	Channel        string
	Status         string
	StartTime      *time.Time
	EndTime        *time.Time
	Limit          int
	Offset         int
}

func NewDeliveryTracker(db *pgxpool.Pool) *DeliveryTracker {
	return &DeliveryTracker{db: db}
}

func (t *DeliveryTracker) RecordSent(ctx context.Context, notificationID uuid.UUID, channel string, providerID string) error {
	query := `
		INSERT INTO delivery_status (id, notification_id, channel, status, provider_id, attempt_number, sent_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $7, $7)
		ON CONFLICT (notification_id, attempt_number) DO UPDATE SET
			status = EXCLUDED.status,
			provider_id = EXCLUDED.provider_id,
			sent_at = EXCLUDED.sent_at,
			updated_at = EXCLUDED.updated_at
	`
	_, err := t.db.Exec(ctx, query,
		uuid.New(), notificationID, channel, "sent", providerID, 1, time.Now(),
	)
	return err
}

func (t *DeliveryTracker) RecordDelivered(ctx context.Context, notificationID uuid.UUID, providerID string) error {
	query := `
		UPDATE delivery_status
		SET status = 'delivered', provider_id = $1, delivered_at = $2, updated_at = $2
		WHERE notification_id = $3 AND status = 'sent'
	`
	_, err := t.db.Exec(ctx, query, providerID, time.Now(), notificationID)
	return err
}

func (t *DeliveryTracker) RecordFailed(ctx context.Context, notificationID uuid.UUID, providerID, errorMsg string, attemptNumber int) error {
	query := `
		INSERT INTO delivery_status (id, notification_id, channel, status, provider_id, provider_status, error_message, attempt_number, sent_at, created_at, updated_at)
		SELECT $1, notification_id, channel, 'failed', $2, 'failed', $3, $4, $5, $5, $5
		FROM delivery_status
		WHERE notification_id = $6
		ORDER BY attempt_number DESC
		LIMIT 1
	`
	// If no previous record, create a new one
	if attemptNumber == 1 {
		query = `
			INSERT INTO delivery_status (id, notification_id, channel, status, provider_id, provider_status, error_message, attempt_number, sent_at, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $9, $9)
		`
		_, err := t.db.Exec(ctx, query,
			uuid.New(), notificationID, "", "failed", providerID, "failed", errorMsg, 1, time.Now(),
		)
		return err
	}

	_, err := t.db.Exec(ctx, query,
		uuid.New(), providerID, "failed", errorMsg, attemptNumber, time.Now(), notificationID,
	)
	return err
}

func (t *DeliveryTracker) RecordOpened(ctx context.Context, notificationID uuid.UUID) error {
	query := `
		UPDATE delivery_status
		SET status = 'opened', opened_at = $1, updated_at = $1
		WHERE notification_id = $2 AND status IN ('sent', 'delivered')
	`
	_, err := t.db.Exec(ctx, query, time.Now(), notificationID)
	return err
}

func (t *DeliveryTracker) RecordClicked(ctx context.Context, notificationID uuid.UUID) error {
	query := `
		UPDATE delivery_status
		SET status = 'clicked', clicked_at = $1, updated_at = $1
		WHERE notification_id = $2 AND status IN ('sent', 'delivered', 'opened')
	`
	_, err := t.db.Exec(ctx, query, time.Now(), notificationID)
	return err
}

func (t *DeliveryTracker) RecordBounced(ctx context.Context, notificationID uuid.UUID, reason string) error {
	query := `
		UPDATE delivery_status
		SET status = 'bounced', provider_status = 'bounced', error_message = $1, updated_at = $2
		WHERE notification_id = $3 AND status IN ('sent', 'delivered')
	`
	_, err := t.db.Exec(ctx, query, reason, time.Now(), notificationID)
	return err
}

func (t *DeliveryTracker) GetStatus(ctx context.Context, notificationID uuid.UUID) (*DeliveryStatus, error) {
	query := `
		SELECT id, notification_id, channel, status, provider_id, provider_status, error_message, metadata,
			attempt_number, sent_at, delivered_at, opened_at, clicked_at, created_at, updated_at
		FROM delivery_status
		WHERE notification_id = $1
		ORDER BY attempt_number DESC
		LIMIT 1
	`

	var ds DeliveryStatus
	var deliveredAt, openedAt, clickedAt sql.NullTime
	var metadata, errorMsg, providerStatus, providerID sql.NullString

	err := t.db.QueryRow(ctx, query, notificationID).Scan(
		&ds.ID, &ds.NotificationID, &ds.Channel, &ds.Status, &providerID, &providerStatus,
		&errorMsg, &metadata, &ds.AttemptNumber, &ds.SentAt,
		&deliveredAt, &openedAt, &clickedAt, &ds.CreatedAt, &ds.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("delivery status not found")
		}
		return nil, err
	}

	if providerID.Valid {
		ds.ProviderID = providerID.String
	}
	if providerStatus.Valid {
		ds.ProviderStatus = providerStatus.String
	}
	if errorMsg.Valid {
		ds.ErrorMessage = errorMsg.String
	}
	if metadata.Valid {
		ds.Metadata = metadata.String
	}
	if deliveredAt.Valid {
		ds.DeliveredAt = &deliveredAt.Time
	}
	if openedAt.Valid {
		ds.OpenedAt = &openedAt.Time
	}
	if clickedAt.Valid {
		ds.ClickedAt = &clickedAt.Time
	}

	return &ds, nil
}

func (t *DeliveryTracker) List(ctx context.Context, filter *DeliveryFilter) ([]*DeliveryStatus, int64, error) {
	query := `
		SELECT id, notification_id, channel, status, provider_id, provider_status, error_message, metadata,
			attempt_number, sent_at, delivered_at, opened_at, clicked_at, created_at, updated_at
		FROM delivery_status
		WHERE 1=1
	`
	args := []interface{}{}
	argCount := 0

	if filter.NotificationID != uuid.Nil {
		argCount++
		query += fmt.Sprintf(" AND notification_id = $%d", argCount)
		args = append(args, filter.NotificationID)
	}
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
	err := t.db.QueryRow(ctx, countQuery, args...).Scan(&total)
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

	rows, err := t.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var statuses []*DeliveryStatus
	for rows.Next() {
		var ds DeliveryStatus
		var deliveredAt, openedAt, clickedAt sql.NullTime
		var metadata, errorMsg, providerStatus, providerID sql.NullString

		err := rows.Scan(
			&ds.ID, &ds.NotificationID, &ds.Channel, &ds.Status, &providerID, &providerStatus,
			&errorMsg, &metadata, &ds.AttemptNumber, &ds.SentAt,
			&deliveredAt, &openedAt, &clickedAt, &ds.CreatedAt, &ds.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}

		if providerID.Valid {
			ds.ProviderID = providerID.String
		}
		if providerStatus.Valid {
			ds.ProviderStatus = providerStatus.String
		}
		if errorMsg.Valid {
			ds.ErrorMessage = errorMsg.String
		}
		if metadata.Valid {
			ds.Metadata = metadata.String
		}
		if deliveredAt.Valid {
			ds.DeliveredAt = &deliveredAt.Time
		}
		if openedAt.Valid {
			ds.OpenedAt = &openedAt.Time
		}
		if clickedAt.Valid {
			ds.ClickedAt = &clickedAt.Time
		}

		statuses = append(statuses, &ds)
	}

	return statuses, total, nil
}

func (t *DeliveryTracker) GetStats(ctx context.Context, filter *DeliveryFilter) (map[string]int64, error) {
	query := `
		SELECT status, COUNT(*)
		FROM delivery_status
		WHERE 1=1
	`
	args := []interface{}{}
	argCount := 0

	if filter.Channel != "" {
		argCount++
		query += fmt.Sprintf(" AND channel = $%d", argCount)
		args = append(args, filter.Channel)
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

	query += " GROUP BY status"

	rows, err := t.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	stats := make(map[string]int64)
	for rows.Next() {
		var status string
		var count int64
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		stats[status] = count
	}

	return stats, nil
}
