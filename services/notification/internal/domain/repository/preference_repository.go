package repository

import (
	"context"

	"github.com/bhukkad/notification/internal/domain"
)

type PreferenceRepository interface {
	Get(ctx context.Context, userID string) (*domain.NotificationPreference, error)
	Upsert(ctx context.Context, pref *domain.NotificationPreference) error
	Delete(ctx context.Context, userID string) error
	List(ctx context.Context, limit, offset int) ([]*domain.NotificationPreference, error)
}