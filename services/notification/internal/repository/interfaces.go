package repository

import (
	"context"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/google/uuid"
)

type NotificationRepositoryInterface interface {
	Create(ctx context.Context, n *domain.Notification) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Notification, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.NotificationStatus, errorMsg string) error
	List(ctx context.Context, filter *domain.NotificationFilter) ([]*domain.Notification, int64, error)
}

type TemplateRepositoryInterface interface {
	Create(ctx context.Context, t *domain.Template) error
	Get(ctx context.Context, name string) (*domain.Template, error)
	Update(ctx context.Context, t *domain.Template) error
	List(ctx context.Context, channel string) ([]*domain.Template, error)
}
