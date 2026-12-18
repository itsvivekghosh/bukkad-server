package repository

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