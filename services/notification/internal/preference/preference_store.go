package preference

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PreferenceStore struct {
	db *pgxpool.Pool
}

type NotificationPreference struct {
	ID          uuid.UUID              `json:"id"`
	UserID      uuid.UUID              `json:"user_id"`
	TenantID    uuid.UUID              `json:"tenant_id"`
	Channel     string                 `json:"channel"` // email, sms, push, webhook
	Enabled     bool                   `json:"enabled"`
	Categories  map[string]bool        `json:"categories"` // category -> enabled
	QuietHours  *QuietHours            `json:"quiet_hours,omitempty"`
	Frequency   string                 `json:"frequency"` // immediate, daily_digest, weekly_digest
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

type QuietHours struct {
	StartTime string `json:"start_time"` // HH:MM format
	EndTime   string `json:"end_time"`   // HH:MM format
	Timezone  string `json:"timezone"`
}

type PreferenceFilter struct {
	UserID   uuid.UUID
	TenantID uuid.UUID
	Channel  string
}

func NewPreferenceStore(db *pgxpool.Pool) *PreferenceStore {
	return &PreferenceStore{db: db}
}

func (s *PreferenceStore) Create(ctx context.Context, pref *NotificationPreference) error {
	categoriesJSON, _ := json.Marshal(pref.Categories)
	quietHoursJSON, _ := json.Marshal(pref.QuietHours)

	query := `
		INSERT INTO notification_preferences (id, user_id, tenant_id, channel, enabled, categories, quiet_hours, frequency, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $9)
		ON CONFLICT (user_id, tenant_id, channel) DO UPDATE SET
			enabled = EXCLUDED.enabled,
			categories = EXCLUDED.categories,
			quiet_hours = EXCLUDED.quiet_hours,
			frequency = EXCLUDED.frequency,
			updated_at = EXCLUDED.updated_at
	`
	_, err := s.db.Exec(ctx, query,
		pref.ID, pref.UserID, pref.TenantID, pref.Channel, pref.Enabled,
		categoriesJSON, quietHoursJSON, pref.Frequency, pref.CreatedAt,
	)
	return err
}

func (s *PreferenceStore) Get(ctx context.Context, userID, tenantID uuid.UUID, channel string) (*NotificationPreference, error) {
	query := `
		SELECT id, user_id, tenant_id, channel, enabled, categories, quiet_hours, frequency, created_at, updated_at
		FROM notification_preferences
		WHERE user_id = $1 AND tenant_id = $2 AND channel = $3
	`

	var pref NotificationPreference
	var categoriesJSON, quietHoursJSON []byte

	err := s.db.QueryRow(ctx, query, userID, tenantID, channel).Scan(
		&pref.ID, &pref.UserID, &pref.TenantID, &pref.Channel, &pref.Enabled,
		&categoriesJSON, &quietHoursJSON, &pref.Frequency, &pref.CreatedAt, &pref.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("preference not found")
		}
		return nil, err
	}

	json.Unmarshal(categoriesJSON, &pref.Categories)
	if len(quietHoursJSON) > 0 {
		json.Unmarshal(quietHoursJSON, &pref.QuietHours)
	}

	return &pref, nil
}

func (s *PreferenceStore) GetAll(ctx context.Context, userID, tenantID uuid.UUID) ([]*NotificationPreference, error) {
	query := `
		SELECT id, user_id, tenant_id, channel, enabled, categories, quiet_hours, frequency, created_at, updated_at
		FROM notification_preferences
		WHERE user_id = $1 AND tenant_id = $2
	`

	rows, err := s.db.Query(ctx, query, userID, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prefs []*NotificationPreference
	for rows.Next() {
		var pref NotificationPreference
		var categoriesJSON, quietHoursJSON []byte

		err := rows.Scan(
			&pref.ID, &pref.UserID, &pref.TenantID, &pref.Channel, &pref.Enabled,
			&categoriesJSON, &quietHoursJSON, &pref.Frequency, &pref.CreatedAt, &pref.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		json.Unmarshal(categoriesJSON, &pref.Categories)
		if len(quietHoursJSON) > 0 {
			json.Unmarshal(quietHoursJSON, &pref.QuietHours)
		}

		prefs = append(prefs, &pref)
	}

	return prefs, nil
}

func (s *PreferenceStore) Update(ctx context.Context, pref *NotificationPreference) error {
	categoriesJSON, _ := json.Marshal(pref.Categories)
	quietHoursJSON, _ := json.Marshal(pref.QuietHours)

	query := `
		UPDATE notification_preferences
		SET enabled = $1, categories = $2, quiet_hours = $3, frequency = $4, updated_at = $5
		WHERE user_id = $6 AND tenant_id = $7 AND channel = $8
	`
	_, err := s.db.Exec(ctx, query,
		pref.Enabled, categoriesJSON, quietHoursJSON, pref.Frequency, time.Now(),
		pref.UserID, pref.TenantID, pref.Channel,
	)
	return err
}

func (s *PreferenceStore) Delete(ctx context.Context, userID, tenantID uuid.UUID, channel string) error {
	query := `DELETE FROM notification_preferences WHERE user_id = $1 AND tenant_id = $2 AND channel = $3`
	_, err := s.db.Exec(ctx, query, userID, tenantID, channel)
	return err
}

func (s *PreferenceStore) IsEnabled(ctx context.Context, userID, tenantID, channel, category string) (bool, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return true, nil
	}
	tid, err := uuid.Parse(tenantID)
	if err != nil {
		return true, nil
	}

	pref, err := s.Get(ctx, uid, tid, channel)
	if err != nil {
		// Default to enabled if no preference exists
		return true, nil
	}

	if !pref.Enabled {
		return false, nil
	}

	// Check category-specific preference
	if category != "" {
		if enabled, ok := pref.Categories[category]; ok {
			return enabled, nil
		}
	}

	return true, nil
}

func (s *PreferenceStore) IsInQuietHours(ctx context.Context, userID, tenantID, channel string) (bool, error) {
	uid, err := uuid.Parse(userID)
	if err != nil {
		return false, nil
	}
	tid, err := uuid.Parse(tenantID)
	if err != nil {
		return false, nil
	}

	pref, err := s.Get(ctx, uid, tid, channel)
	if err != nil || pref.QuietHours == nil {
		return false, nil
	}

	now := time.Now()
	loc, err := time.LoadLocation(pref.QuietHours.Timezone)
	if err != nil {
		loc = time.UTC
	}
	localTime := now.In(loc)

	startTime, err := time.Parse("15:04", pref.QuietHours.StartTime)
	if err != nil {
		return false, nil
	}
	endTime, err := time.Parse("15:04", pref.QuietHours.EndTime)
	if err != nil {
		return false, nil
	}

	currentTime := time.Date(0, 1, 1, localTime.Hour(), localTime.Minute(), 0, 0, time.UTC)
	start := time.Date(0, 1, 1, startTime.Hour(), startTime.Minute(), 0, 0, time.UTC)
	end := time.Date(0, 1, 1, endTime.Hour(), endTime.Minute(), 0, 0, time.UTC)

	if start.Before(end) {
		return currentTime.After(start) && currentTime.Before(end), nil
	}
	// Overnight quiet hours (e.g., 22:00 to 08:00)
	return currentTime.After(start) || currentTime.Before(end), nil
}
