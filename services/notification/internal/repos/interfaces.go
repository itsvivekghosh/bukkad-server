package repos

import (
	"context"

	"github.com/bhukkad/notification/internal/domain"
)

type NotificationRepository interface {
	Create(ctx context.Context, notification *domain.Notification) error
	CreateBatch(ctx context.Context, notifications []*domain.Notification) error
	GetByID(ctx context.Context, id string) (*domain.Notification, error)
	UpdateStatus(ctx context.Context, id string, status domain.NotificationStatus, errorMsg string) error
	List(ctx context.Context, filter domain.NotificationFilter) ([]*domain.Notification, error)
	Count(ctx context.Context, filter domain.NotificationFilter) (int, error)
}

type TemplateRepository interface {
	Create(ctx context.Context, template *domain.Template) error
	GetByID(ctx context.Context, id string) (*domain.Template, error)
	GetByNameAndChannel(ctx context.Context, name string, channel domain.ChannelType) (*domain.Template, error)
	List(ctx context.Context, channel domain.ChannelType, limit, offset int) ([]*domain.Template, error)
	Update(ctx context.Context, template *domain.Template) error
	Delete(ctx context.Context, id string) error
}

type PreferenceRepository interface {
	Get(ctx context.Context, userID string) (*domain.NotificationPreference, error)
	Upsert(ctx context.Context, pref *domain.NotificationPreference) error
	Delete(ctx context.Context, userID string) error
	List(ctx context.Context, limit, offset int) ([]*domain.NotificationPreference, error)
}