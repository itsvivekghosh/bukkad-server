package service

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/bhukkad/notification/internal/repository"
	"github.com/google/uuid"
)

type NotificationService struct {
	channels      map[domain.ChannelType]domain.Channel
	repo         repository.NotificationRepositoryInterface
	templateRepo repository.TemplateRepositoryInterface
	mu           sync.RWMutex
}

func NewNotificationService(
	repo repository.NotificationRepositoryInterface,
	templateRepo repository.TemplateRepositoryInterface,
) *NotificationService {
	return &NotificationService{
		channels:      make(map[domain.ChannelType]domain.Channel),
		repo:          repo,
		templateRepo:  templateRepo,
	}
}

func (s *NotificationService) RegisterChannel(channel domain.Channel) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.channels[channel.ChannelType()] = channel
}

func (s *NotificationService) GetChannel(channelType domain.ChannelType) (domain.Channel, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ch, ok := s.channels[channelType]
	return ch, ok
}

func (s *NotificationService) Send(ctx context.Context, notification *domain.Notification) error {
	channel, ok := s.GetChannel(notification.Channel)
	if !ok {
		return fmt.Errorf("channel %s not registered", notification.Channel)
	}

	// Save notification to repository
	if err := s.repo.Create(ctx, notification); err != nil {
		return fmt.Errorf("failed to save notification: %w", err)
	}

	// Render template if specified
	if notification.Template != "" {
		template, err := s.templateRepo.Get(ctx, notification.Template)
		if err != nil {
			return fmt.Errorf("template not found: %w", err)
		}
		notification.Subject = s.renderTemplate(template.Subject, notification.Data)
		notification.Body = s.renderTemplate(template.Body, notification.Data)
	}

	// Send via channel
	if err := channel.Send(ctx, notification); err != nil {
		// Update status to failed
		s.repo.UpdateStatus(ctx, notification.ID, domain.StatusFailed, err.Error())
		return err
	}

	// Update status to sent
	s.repo.UpdateStatus(ctx, notification.ID, domain.StatusSent, "")
	
	return nil
}

func (s *NotificationService) SendBatch(ctx context.Context, notifications []*domain.Notification) error {
	// Group by channel type for batch sending
	byChannel := make(map[domain.ChannelType][]*domain.Notification)
	for _, n := range notifications {
		byChannel[n.Channel] = append(byChannel[n.Channel], n)
	}

	for channelType, notifications := range byChannel {
		channel, ok := s.GetChannel(channelType)
		if !ok {
			continue
		}

		// Save all notifications
		for _, n := range notifications {
			s.repo.Create(ctx, n)
		}

		// Send batch
		if err := channel.SendBatch(ctx, notifications); err != nil {
			// Update failed status
			for _, n := range notifications {
				s.repo.UpdateStatus(ctx, n.ID, domain.StatusFailed, err.Error())
			}
			return err
		}

		// Update status to sent
		for _, n := range notifications {
			s.repo.UpdateStatus(ctx, n.ID, domain.StatusSent, "")
		}
	}

	return nil
}

func (s *NotificationService) Get(ctx context.Context, id uuid.UUID) (*domain.Notification, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *NotificationService) List(ctx context.Context, filter *domain.NotificationFilter) ([]*domain.Notification, int64, error) {
	return s.repo.List(ctx, filter)
}

func (s *NotificationService) CreateTemplate(ctx context.Context, template *domain.Template) error {
	return s.templateRepo.Create(ctx, template)
}

func (s *NotificationService) GetTemplate(ctx context.Context, name string) (*domain.Template, error) {
	return s.templateRepo.Get(ctx, name)
}

func (s *NotificationService) renderTemplate(template string, data map[string]interface{}) string {
	result := template
	for k, v := range data {
		placeholder := fmt.Sprintf("{{.%s}}", k)
		value := fmt.Sprintf("%v", v)
		result = strings.ReplaceAll(result, placeholder, value)
	}
	return result
}
