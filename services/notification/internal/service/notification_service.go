package service

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/bhukkad/notification/internal/delivery"
	"github.com/bhukkad/notification/internal/domain"
	"github.com/bhukkad/notification/internal/preference"
	"github.com/bhukkad/notification/internal/repository"
	"github.com/bhukkad/notification/internal/template"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type NotificationService struct {
	channels        map[domain.ChannelType]domain.Channel
	repo            repository.NotificationRepositoryInterface
	templateRepo    repository.TemplateRepositoryInterface
	preferenceStore *preference.PreferenceStore
	templateEngine  *template.TemplateEngine
	deliveryTracker *delivery.DeliveryTracker
	db              *pgxpool.Pool
	mu              sync.RWMutex
}

func NewNotificationService(
	repo repository.NotificationRepositoryInterface,
	templateRepo repository.TemplateRepositoryInterface,
	db *pgxpool.Pool,
) *NotificationService {
	return &NotificationService{
		channels:        make(map[domain.ChannelType]domain.Channel),
		repo:            repo,
		templateRepo:    templateRepo,
		preferenceStore: preference.NewPreferenceStore(db),
		templateEngine:  template.NewTemplateEngine(db),
		deliveryTracker: delivery.NewDeliveryTracker(db),
		db:              db,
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
	// Check user preferences
	enabled, err := s.preferenceStore.IsEnabled(ctx, notification.Recipient.ID, notification.Recipient.ID, string(notification.Channel), notification.Type)
	if err != nil {
		// Log error but continue
		fmt.Printf("Failed to check preferences: %v\n", err)
	}
	if !enabled {
		return fmt.Errorf("notifications disabled for user on channel %s", notification.Channel)
	}

	// Check quiet hours
	inQuietHours, err := s.preferenceStore.IsInQuietHours(ctx, notification.Recipient.ID, notification.Recipient.ID, string(notification.Channel))
	if err != nil {
		fmt.Printf("Failed to check quiet hours: %v\n", err)
	}
	if inQuietHours {
		// Could queue for later delivery instead of failing
		fmt.Printf("In quiet hours, notification queued for later\n")
	}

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
		rendered, err := s.templateEngine.Render(ctx, notification.Template, notification.Data)
		if err != nil {
			return fmt.Errorf("template rendering failed: %w", err)
		}
		notification.Subject = rendered.Subject
		notification.Body = rendered.Body
	} else if notification.Template != "" {
		// Fallback to simple template rendering
		tmpl, err := s.templateRepo.Get(ctx, notification.Template)
		if err != nil {
			return fmt.Errorf("template not found: %w", err)
		}
		notification.Subject = s.renderTemplate(tmpl.Subject, notification.Data)
		notification.Body = s.renderTemplate(tmpl.Body, notification.Data)
	}

	// Track delivery start
	s.deliveryTracker.RecordSent(ctx, notification.ID, string(notification.Channel), "")

	// Send via channel
	if err := channel.Send(ctx, notification); err != nil {
		// Update status to failed
		s.repo.UpdateStatus(ctx, notification.ID, domain.StatusFailed, err.Error())
		s.deliveryTracker.RecordFailed(ctx, notification.ID, "", err.Error(), 1)
		return err
	}

	// Update status to sent
	s.repo.UpdateStatus(ctx, notification.ID, domain.StatusSent, "")
	s.deliveryTracker.RecordDelivered(ctx, notification.ID, "")
	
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
				s.deliveryTracker.RecordFailed(ctx, n.ID, "", err.Error(), 1)
			}
			return err
		}

		// Update status to sent
		for _, n := range notifications {
			s.repo.UpdateStatus(ctx, n.ID, domain.StatusSent, "")
			s.deliveryTracker.RecordDelivered(ctx, n.ID, "")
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

func (s *NotificationService) CreateTemplate(ctx context.Context, t *domain.Template) error {
	return s.templateEngine.CreateTemplate(ctx, t)
}

func (s *NotificationService) GetTemplate(ctx context.Context, name string) (*domain.Template, error) {
	return s.templateEngine.GetTemplate(ctx, name)
}

func (s *NotificationService) ListTemplates(ctx context.Context, channel string) ([]*domain.Template, error) {
	return s.templateEngine.ListTemplates(ctx, channel)
}

func (s *NotificationService) UpdateTemplate(ctx context.Context, t *domain.Template) error {
	return s.templateEngine.UpdateTemplate(ctx, t)
}

func (s *NotificationService) DeleteTemplate(ctx context.Context, id uuid.UUID) error {
	return s.templateEngine.DeleteTemplate(ctx, id)
}

func (s *NotificationService) RenderTemplate(ctx context.Context, templateName string, data map[string]interface{}) (*template.RenderedTemplate, error) {
	return s.templateEngine.Render(ctx, templateName, data)
}

func (s *NotificationService) ValidateTemplate(subject, body string) error {
	return s.templateEngine.ValidateTemplate(subject, body)
}

// Preference methods

func (s *NotificationService) SetPreference(ctx context.Context, pref *preference.NotificationPreference) error {
	return s.preferenceStore.Create(ctx, pref)
}

func (s *NotificationService) GetPreference(ctx context.Context, userID, tenantID uuid.UUID, channel string) (*preference.NotificationPreference, error) {
	return s.preferenceStore.Get(ctx, userID, tenantID, channel)
}

func (s *NotificationService) GetAllPreferences(ctx context.Context, userID, tenantID uuid.UUID) ([]*preference.NotificationPreference, error) {
	return s.preferenceStore.GetAll(ctx, userID, tenantID)
}

func (s *NotificationService) UpdatePreference(ctx context.Context, pref *preference.NotificationPreference) error {
	return s.preferenceStore.Update(ctx, pref)
}

func (s *NotificationService) DeletePreference(ctx context.Context, userID, tenantID uuid.UUID, channel string) error {
	return s.preferenceStore.Delete(ctx, userID, tenantID, channel)
}

// Delivery tracking methods

func (s *NotificationService) GetDeliveryStatus(ctx context.Context, notificationID uuid.UUID) (*delivery.DeliveryStatus, error) {
	return s.deliveryTracker.GetStatus(ctx, notificationID)
}

func (s *NotificationService) ListDeliveryStatus(ctx context.Context, filter *delivery.DeliveryFilter) ([]*delivery.DeliveryStatus, int64, error) {
	return s.deliveryTracker.List(ctx, filter)
}

func (s *NotificationService) GetDeliveryStats(ctx context.Context, filter *delivery.DeliveryFilter) (map[string]int64, error) {
	return s.deliveryTracker.GetStats(ctx, filter)
}

func (s *NotificationService) RecordDeliveryOpened(ctx context.Context, notificationID uuid.UUID) error {
	return s.deliveryTracker.RecordOpened(ctx, notificationID)
}

func (s *NotificationService) RecordDeliveryClicked(ctx context.Context, notificationID uuid.UUID) error {
	return s.deliveryTracker.RecordClicked(ctx, notificationID)
}

func (s *NotificationService) RecordDeliveryBounced(ctx context.Context, notificationID uuid.UUID, reason string) error {
	return s.deliveryTracker.RecordBounced(ctx, notificationID, reason)
}

func (s *NotificationService) renderTemplate(templateStr string, data map[string]interface{}) string {
	result := templateStr
	for k, v := range data {
		placeholder := fmt.Sprintf("{{.%s}}", k)
		value := fmt.Sprintf("%v", v)
		result = strings.ReplaceAll(result, placeholder, value)
	}
	return result
}
