package preference

import (
	"context"
	"fmt"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/bhukkad/notification/internal/domain/repository"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PreferenceRepository struct {
	db *pgxpool.Pool
}

func NewPreferenceRepository(db *pgxpool.Pool) *PreferenceRepository {
	return &PreferenceRepository{db: db}
}

func (r *PreferenceRepository) Get(ctx context.Context, userID string) (*domain.NotificationPreference, error) {
	query := `
		SELECT user_id, email_enabled, sms_enabled, push_enabled, webhook_enabled, quiet_hours_start, quiet_hours_end, timezone, created_at, updated_at
		FROM notification_preferences
		WHERE user_id = $1
	`
	row := r.db.QueryRow(ctx, query, userID)
	return r.scanPreference(row)
}

func (r *PreferenceRepository) Upsert(ctx context.Context, pref *domain.NotificationPreference) error {
	query := `
		INSERT INTO notification_preferences (user_id, email_enabled, sms_enabled, push_enabled, webhook_enabled, quiet_hours_start, quiet_hours_end, timezone, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW())
		ON CONFLICT (user_id) DO UPDATE SET
			email_enabled = EXCLUDED.email_enabled,
			sms_enabled = EXCLUDED.sms_enabled,
			push_enabled = EXCLUDED.push_enabled,
			webhook_enabled = EXCLUDED.webhook_enabled,
			quiet_hours_start = EXCLUDED.quiet_hours_start,
			quiet_hours_end = EXCLUDED.quiet_hours_end,
			timezone = EXCLUDED.timezone,
			updated_at = NOW()
	`
	_, err := r.db.Exec(ctx, query,
		pref.UserID,
		pref.EmailEnabled,
		pref.SMSEnabled,
		pref.PushEnabled,
		pref.WebhookEnabled,
		pref.QuietHoursStart,
		pref.QuietHoursEnd,
		pref.Timezone,
	)
	if err != nil {
		return fmt.Errorf("failed to upsert preference: %w", err)
	}
	return nil
}

func (r *PreferenceRepository) Delete(ctx context.Context, userID string) error {
	query := `DELETE FROM notification_preferences WHERE user_id = $1`
	_, err := r.db.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("failed to delete preference: %w", err)
	}
	return nil
}

func (r *PreferenceRepository) List(ctx context.Context, limit, offset int) ([]*domain.NotificationPreference, error) {
	query := `
		SELECT user_id, email_enabled, sms_enabled, push_enabled, webhook_enabled, quiet_hours_start, quiet_hours_end, timezone, created_at, updated_at
		FROM notification_preferences
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list preferences: %w", err)
	}
	defer rows.Close()

	var prefs []*domain.NotificationPreference
	for rows.Next() {
		p, err := r.scanPreference(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan preference: %w", err)
		}
		prefs = append(prefs, p)
	}
	return prefs, rows.Err()
}

func (r *PreferenceRepository) scanPreference(scanner interface {
	Scan(dest ...interface{}) error
}) (*domain.NotificationPreference, error) {
	var p domain.NotificationPreference
	err := scanner.Scan(
		&p.UserID,
		&p.EmailEnabled,
		&p.SMSEnabled,
		&p.PushEnabled,
		&p.WebhookEnabled,
		&p.QuietHoursStart,
		&p.QuietHoursEnd,
		&p.Timezone,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

type PreferenceService struct {
	repo repository.PreferenceRepository
}

func NewPreferenceService(repo repository.PreferenceRepository) *PreferenceService {
	return &PreferenceService{repo: repo}
}

func (s *PreferenceService) GetPreference(ctx context.Context, userID string) (*domain.NotificationPreference, error) {
	return s.repo.Get(ctx, userID)
}

func (s *PreferenceService) UpdatePreference(ctx context.Context, pref *domain.NotificationPreference) error {
	return s.repo.Upsert(ctx, pref)
}

func (s *PreferenceService) DeletePreference(ctx context.Context, userID string) error {
	return s.repo.Delete(ctx, userID)
}

func (s *PreferenceService) IsChannelEnabled(ctx context.Context, userID string, channel domain.ChannelType) (bool, error) {
	pref, err := s.repo.Get(ctx, userID)
	if err != nil {
		return false, err
	}
	if pref == nil {
		// Default to all enabled
		return true, nil
	}

	switch channel {
	case domain.ChannelEmail:
		return pref.EmailEnabled, nil
	case domain.ChannelSMS:
		return pref.SMSEnabled, nil
	case domain.ChannelPush:
		return pref.PushEnabled, nil
	case domain.ChannelWebhook:
		return pref.WebhookEnabled, nil
	default:
		return true, nil
	}
}