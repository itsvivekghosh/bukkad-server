package notification

import (
	"context"
	"errors"
)

// NotificationService handles notification business logic.
type NotificationService struct {
	repo NotificationRepository
}

// NewNotificationService creates a NotificationService.
func NewNotificationService(repo NotificationRepository) *NotificationService {
	return &NotificationService{repo: repo}
}

// CreateNotification creates a new notification.
func (s *NotificationService) CreateNotification(ctx context.Context, userID, nType, title, content string) (*Notification, error) {
	if userID == "" {
		return nil, errors.New("user ID is required")
	}
	if title == "" {
		return nil, errors.New("title is required")
	}
	n := &Notification{
		UserID:  userID,
		Type:    nType,
		Title:   title,
		Content: content,
		Read:    false,
	}
	if err := s.repo.Create(ctx, n); err != nil {
		return nil, err
	}
	return n, nil
}

// GetNotification retrieves a notification by ID.
func (s *NotificationService) GetNotification(ctx context.Context, id int64) (*Notification, error) {
	return s.repo.GetByID(ctx, id)
}

// ListNotifications returns notifications for a user.
func (s *NotificationService) ListNotifications(ctx context.Context, userID string, offset, limit int) ([]*Notification, error) {
	if limit > 100 {
		limit = 100
	}
	return s.repo.ListByUser(ctx, userID, offset, limit)
}

// MarkRead marks a notification as read.
func (s *NotificationService) MarkRead(ctx context.Context, id int64) error {
	return s.repo.MarkRead(ctx, id)
}

var errEmptyUserID = errors.New("user ID is required")
