package repository

import (
	"context"

	"github.com/bhukkad/identity/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type NotificationPreferencesRepository struct {
	db *pgxpool.Pool
}

func NewNotificationPreferencesRepository(db *pgxpool.Pool) *NotificationPreferencesRepository {
	return &NotificationPreferencesRepository{db: db}
}

func (r *NotificationPreferencesRepository) GetByUserID(ctx context.Context, userID string) (*model.NotificationPreferences, error) {
	var prefs model.NotificationPreferences
	err := r.db.QueryRow(ctx,
		`SELECT u.id_uuid::text, p.push_enabled, p.email_enabled, p.sms_enabled, p.marketing_enabled, p.order_updates, p.promotions, p.created_at, p.updated_at
		 FROM notification_preferences p
		 JOIN users u ON u.id = p.user_id
		 WHERE p.user_id = (SELECT id FROM users WHERE id_uuid = $1::uuid)`, userID).
		Scan(&prefs.UserID, &prefs.PushEnabled, &prefs.EmailEnabled, &prefs.SMSEnabled,
			&prefs.MarketingEnabled, &prefs.OrderUpdates, &prefs.Promotions, &prefs.CreatedAt, &prefs.UpdatedAt)
	if err != nil {
		// Return defaults if not found
		return &model.NotificationPreferences{
			UserID:           userID,
			PushEnabled:      true,
			EmailEnabled:     true,
			SMSEnabled:       false,
			MarketingEnabled: false,
			OrderUpdates:     true,
			Promotions:       true,
		}, nil
	}
	return &prefs, nil
}

func (r *NotificationPreferencesRepository) Upsert(ctx context.Context, prefs *model.NotificationPreferences) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO notification_preferences (user_id, push_enabled, email_enabled, sms_enabled, marketing_enabled, order_updates, promotions, created_at, updated_at)
		 SELECT (SELECT id FROM users WHERE id_uuid = $1::uuid), $2, $3, $4, $5, $6, $7, NOW(), NOW()
		 ON CONFLICT (user_id) DO UPDATE SET
		 push_enabled = EXCLUDED.push_enabled,
		 email_enabled = EXCLUDED.email_enabled,
		 sms_enabled = EXCLUDED.sms_enabled,
		 marketing_enabled = EXCLUDED.marketing_enabled,
		 order_updates = EXCLUDED.order_updates,
		 promotions = EXCLUDED.promotions,
		 updated_at = NOW()`,
		prefs.UserID, prefs.PushEnabled, prefs.EmailEnabled, prefs.SMSEnabled,
		prefs.MarketingEnabled, prefs.OrderUpdates, prefs.Promotions)
	return err
}
