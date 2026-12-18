package delivery

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/bhukkad/notification/internal/domain/repository"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DeliveryTracker struct {
	db              *pgxpool.Pool
	notificationRepo repository.NotificationRepository
}

func NewDeliveryTracker(db *pgxpool.Pool, notificationRepo repository.NotificationRepository) *DeliveryTracker {
	return &DeliveryTracker{
		db:              db,
		notificationRepo: notificationRepo,
	}
}

func (t *DeliveryTracker) RecordDelivery(ctx context.Context, notificationID string, status domain.NotificationStatus, providerResponse string) error {
	query := `
		INSERT INTO delivery_tracking (id, notification_id, status, provider_response, created_at)
		VALUES (gen_random_uuid(), $1, $2, $3, NOW())
	`
	_, err := t.db.Exec(ctx, query, notificationID, status, providerResponse)
	if err != nil {
		return fmt.Errorf("failed to record delivery: %w", err)
	}
	return nil
}

func (t *DeliveryTracker) RecordFailure(ctx context.Context, notificationID string, errorMsg string) error {
	query := `
		INSERT INTO delivery_tracking (id, notification_id, status, provider_response, error_message, created_at)
		VALUES (gen_random_uuid(), $1, $2, $3, $4, NOW())
	`
	_, err := t.db.Exec(ctx, query, notificationID, domain.StatusFailed, "", errorMsg)
	if err != nil {
		return fmt.Errorf("failed to record failure: %w", err)
	}
	return nil
}

func (t *DeliveryTracker) GetDeliveryHistory(ctx context.Context, notificationID string) ([]*DeliveryRecord, error) {
	query := `
		SELECT id, notification_id, status, provider_response, error_message, created_at
		FROM delivery_tracking
		WHERE notification_id = $1
		ORDER BY created_at DESC
	`
	rows, err := t.db.Query(ctx, query, notificationID)
	if err != nil {
		return nil, fmt.Errorf("failed to get delivery history: %w", err)
	}
	defer rows.Close()

	var records []*DeliveryRecord
	for rows.Next() {
		var r DeliveryRecord
		err := rows.Scan(&r.ID, &r.NotificationID, &r.Status, &r.ProviderResponse, &r.ErrorMessage, &r.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan delivery record: %w", err)
		}
		records = append(records, &r)
	}
	return records, rows.Err()
}

func (t *DeliveryTracker) GetDeliveryStats(ctx context.Context, channel domain.ChannelType, startTime, endTime time.Time) (*DeliveryStats, error) {
	query := `
		SELECT 
			COUNT(*) as total,
			COUNT(CASE WHEN status = 'delivered' THEN 1 END) as delivered,
			COUNT(CASE WHEN status = 'failed' THEN 1 END) as failed,
			COUNT(CASE WHEN status = 'sent' THEN 1 END) as sent
		FROM delivery_tracking dt
		JOIN notifications n ON dt.notification_id = n.id
		WHERE n.channel = $1 AND dt.created_at BETWEEN $2 AND $3
	`
	var stats DeliveryStats
	err := t.db.QueryRow(ctx, query, channel, startTime, endTime).Scan(
		&stats.Total, &stats.Delivered, &stats.Failed, &stats.Sent,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get delivery stats: %w", err)
	}

	if stats.Total > 0 {
		stats.DeliveryRate = float64(stats.Delivered) / float64(stats.Total)
		stats.FailureRate = float64(stats.Failed) / float64(stats.Total)
	}

	return &stats, nil
}

type DeliveryRecord struct {
	ID               string
	NotificationID   string
	Status           domain.NotificationStatus
	ProviderResponse string
	ErrorMessage     string
	CreatedAt        time.Time
}

type DeliveryStats struct {
	Total        int64
	Delivered    int64
	Failed       int64
	Sent         int64
	DeliveryRate float64
	FailureRate  float64
}