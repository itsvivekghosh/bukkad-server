package services

import (
	"context"
	"fmt"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/bhukkad/notification/internal/repos"
)

type NotificationBusinessService struct {
	notificationRepo repos.NotificationRepository
	templateRepo     repos.TemplateRepository
	preferenceRepo   repos.PreferenceRepository
}

func NewNotificationBusinessService(
	notificationRepo repos.NotificationRepository,
	templateRepo repos.TemplateRepository,
	preferenceRepo repos.PreferenceRepository,
) *NotificationBusinessService {
	return &NotificationBusinessService{
		notificationRepo: notificationRepo,
		templateRepo:     templateRepo,
		preferenceRepo:   preferenceRepo,
	}
}

func (s *NotificationBusinessService) SendNotification(ctx context.Context, req *domain.SendNotificationRequest) (*domain.Notification, error) {
	// Check user preferences
	enabled, err := s.preferenceRepo.Get(ctx, req.Recipient.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get preferences: %w", err)
	}

	if enabled != nil {
		channelEnabled := true
		switch req.Channel {
		case domain.ChannelEmail:
			channelEnabled = enabled.EmailEnabled
		case domain.ChannelSMS:
			channelEnabled = enabled.SMSEnabled
		case domain.ChannelPush:
			channelEnabled = enabled.PushEnabled
		case domain.ChannelWebhook:
			channelEnabled = enabled.WebhookEnabled
		}

		if !channelEnabled {
			return nil, fmt.Errorf("channel %s is disabled for user", req.Channel)
		}
	}

	// TODO: Implement actual notification sending logic
	// This is a placeholder for the business logic layer
	return nil, fmt.Errorf("not implemented")
}

func (s *NotificationBusinessService) SendBatchNotification(ctx context.Context, req *domain.SendBatchRequest) ([]*domain.Notification, error) {
	// TODO: Implement batch sending logic
	return nil, fmt.Errorf("not implemented")
}

func (s *NotificationBusinessService) GetNotification(ctx context.Context, id string) (*domain.Notification, error) {
	return s.notificationRepo.GetByID(ctx, id)
}

func (s *NotificationBusinessService) ListNotifications(ctx context.Context, filter domain.NotificationFilter) ([]*domain.Notification, error) {
	return s.notificationRepo.List(ctx, filter)
}