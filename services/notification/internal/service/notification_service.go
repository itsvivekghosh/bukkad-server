package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/bhukkad/notification/internal/domain/repository"
	"github.com/bhukkad/notification/internal/template"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type NotificationService struct {
	notificationRepo repository.NotificationRepository
	templateRepo     repository.TemplateRepository
	db               *pgxpool.Pool
	channels         map[domain.ChannelType]domain.Channel
	mu               sync.RWMutex
	templateEngine   *template.Engine
	deliveryWG       sync.WaitGroup // For test synchronization
}

func NewNotificationService(
	notificationRepo repository.NotificationRepository,
	templateRepo repository.TemplateRepository,
	db *pgxpool.Pool,
) *NotificationService {
	return &NotificationService{
		notificationRepo: notificationRepo,
		templateRepo:     templateRepo,
		db:               db,
		channels:         make(map[domain.ChannelType]domain.Channel),
		templateEngine:   template.NewEngine(),
	}
}

// WaitForDeliveries waits for all async deliveries to complete (for testing)
func (s *NotificationService) WaitForDeliveries() {
	s.deliveryWG.Wait()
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

func (s *NotificationService) Send(ctx context.Context, req *domain.SendNotificationRequest) (*domain.Notification, error) {
	notification := &domain.Notification{
		ID:        uuid.New(),
		Type:      req.Type,
		Channel:   req.Channel,
		Subject:   req.Subject,
		Body:      req.Body,
		Template:  req.Template,
		Data:      req.Data,
		Recipient: req.Recipient,
		Status:    domain.StatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if req.Template != "" {
		tmpl, err := s.templateRepo.GetByNameAndChannel(ctx, req.Template, req.Channel)
		if err != nil {
			return nil, fmt.Errorf("template not found: %w", err)
		}
		subject, body, err := s.templateEngine.Render(tmpl, req.Data)
		if err != nil {
			return nil, fmt.Errorf("failed to render template: %w", err)
		}
		notification.Subject = subject
		notification.Body = body
	}

	if err := s.notificationRepo.Create(ctx, notification); err != nil {
		return nil, fmt.Errorf("failed to create notification: %w", err)
	}

	s.deliveryWG.Add(1)
	go s.deliverAsync(context.Background(), notification)

	return notification, nil
}

func (s *NotificationService) SendBatch(ctx context.Context, req *domain.SendBatchRequest) ([]*domain.Notification, error) {
	notifications := make([]*domain.Notification, len(req.Notifications))
	for i, r := range req.Notifications {
		n := &domain.Notification{
			ID:        uuid.New(),
			Type:      r.Type,
			Channel:   r.Channel,
			Subject:   r.Subject,
			Body:      r.Body,
			Template:  r.Template,
			Data:      r.Data,
			Recipient: r.Recipient,
			Status:    domain.StatusPending,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		if r.Template != "" {
			tmpl, err := s.templateRepo.GetByNameAndChannel(ctx, r.Template, r.Channel)
			if err != nil {
				return nil, fmt.Errorf("template not found for notification %d: %w", i, err)
			}
			subject, body, err := s.templateEngine.Render(tmpl, r.Data)
			if err != nil {
				return nil, fmt.Errorf("failed to render template for notification %d: %w", i, err)
			}
			n.Subject = subject
			n.Body = body
		}

		notifications[i] = n
	}

	if err := s.notificationRepo.CreateBatch(ctx, notifications); err != nil {
		return nil, fmt.Errorf("failed to create notifications batch: %w", err)
	}

	for _, n := range notifications {
		s.deliveryWG.Add(1)
		go s.deliverAsync(context.Background(), n)
	}

	return notifications, nil
}

func (s *NotificationService) deliverAsync(ctx context.Context, notification *domain.Notification) {
	defer s.deliveryWG.Done()

	channel, ok := s.GetChannel(notification.Channel)
	if !ok {
		s.updateStatus(ctx, notification.ID.String(), domain.StatusFailed, fmt.Sprintf("channel not registered: %s", notification.Channel))
		return
	}

	err := channel.Send(ctx, notification)
	if err != nil {
		s.updateStatus(ctx, notification.ID.String(), domain.StatusFailed, err.Error())
		return
	}

	s.updateStatus(ctx, notification.ID.String(), domain.StatusSent, "")
}

func (s *NotificationService) updateStatus(ctx context.Context, id string, status domain.NotificationStatus, errorMsg string) {
	if err := s.notificationRepo.UpdateStatus(ctx, id, status, errorMsg); err != nil {
		// Log error but don't fail the delivery
		_ = err
	}
}

func (s *NotificationService) GetNotification(ctx context.Context, id string) (*domain.Notification, error) {
	return s.notificationRepo.GetByID(ctx, id)
}

func (s *NotificationService) ListNotifications(ctx context.Context, filter domain.NotificationFilter) ([]*domain.Notification, int, error) {
	notifications, err := s.notificationRepo.List(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	count, err := s.notificationRepo.Count(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	return notifications, count, nil
}

func (s *NotificationService) CreateTemplate(ctx context.Context, tmpl *domain.Template) error {
	tmpl.ID = uuid.New()
	tmpl.CreatedAt = time.Now()
	tmpl.UpdatedAt = time.Now()
	return s.templateRepo.Create(ctx, tmpl)
}

func (s *NotificationService) GetTemplate(ctx context.Context, id string) (*domain.Template, error) {
	return s.templateRepo.GetByID(ctx, id)
}

func (s *NotificationService) GetTemplateByNameAndChannel(ctx context.Context, name string, channel domain.ChannelType) (*domain.Template, error) {
	return s.templateRepo.GetByNameAndChannel(ctx, name, channel)
}

func (s *NotificationService) ListTemplates(ctx context.Context, channel domain.ChannelType, limit, offset int) ([]*domain.Template, error) {
	return s.templateRepo.List(ctx, channel, limit, offset)
}

func (s *NotificationService) UpdateTemplate(ctx context.Context, tmpl *domain.Template) error {
	tmpl.UpdatedAt = time.Now()
	return s.templateRepo.Update(ctx, tmpl)
}

func (s *NotificationService) DeleteTemplate(ctx context.Context, id string) error {
	return s.templateRepo.Delete(ctx, id)
}

func (s *NotificationService) HealthCheck(ctx context.Context) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, ch := range s.channels {
		if err := ch.HealthCheck(ctx); err != nil {
			return fmt.Errorf("channel %s health check failed: %w", ch.ChannelType(), err)
		}
	}
	return nil
}

// Batcher accumulates notification requests and flushes them in batches
// to external providers, reducing per-message overhead and improving throughput.
type Batcher struct {
	mu        sync.Mutex
	messages  []*domain.SendNotificationRequest
	maxBatch  int
	maxWait   time.Duration
	timer     *time.Timer
	svc       *NotificationService
}

// NewBatcher creates a batcher that flushes when maxBatch is reached or
// maxWait has elapsed since the first message was added.
func NewBatcher(svc *NotificationService, maxBatch int, maxWait time.Duration) *Batcher {
	return &Batcher{
		maxBatch: maxBatch,
		maxWait:  maxWait,
		svc:      svc,
	}
}

// Add queues a notification for batched delivery. Returns an error if the
// batch is full and needs to be flushed immediately.
func (b *Batcher) Add(msg *domain.SendNotificationRequest) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.messages = append(b.messages, msg)
	if len(b.messages) >= b.maxBatch {
		return b.flushLocked()
	}

	if b.timer == nil {
		b.timer = time.AfterFunc(b.maxWait, func() {
			b.mu.Lock()
			defer b.mu.Unlock()
			b.flushLocked()
		})
	}
	return nil
}

// flushLocked sends all accumulated messages as a batch and resets state.
// Must be called with b.mu held.
func (b *Batcher) flushLocked() error {
	if b.timer != nil {
		b.timer.Stop()
		b.timer = nil
	}
	if len(b.messages) == 0 {
		return nil
	}

	batch := &domain.SendBatchRequest{
		Notifications: b.messages,
	}
	b.messages = nil

	_, err := b.svc.SendBatch(context.Background(), batch)
	if err != nil {
		return fmt.Errorf("failed to send batched notifications: %w", err)
	}
	return nil
}

// Close flushes any remaining messages and stops the timer.
func (b *Batcher) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.flushLocked()
}
