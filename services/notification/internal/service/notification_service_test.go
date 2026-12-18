package service

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/notification/internal/channel"
	"github.com/bhukkad/notification/internal/domain"
	"github.com/bhukkad/notification/internal/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/jackc/pgx/v5/pgxpool"
)

func setupTestService(t *testing.T) (*NotificationService, *mocks.NotificationRepository, *mocks.TemplateRepository) {
	notificationRepo := mocks.NewNotificationRepository(t)
	templateRepo := mocks.NewTemplateRepository(t)
	db := &pgxpool.Pool{} // nil pool for unit tests

	svc := NewNotificationService(notificationRepo, templateRepo, db)

	return svc, notificationRepo, templateRepo
}

func TestNotificationService_Send_Success(t *testing.T) {
	ctx := context.Background()
	svc, notificationRepo, _ := setupTestService(t)

	req := &domain.SendNotificationRequest{
		Type:    "welcome",
		Channel: domain.ChannelEmail,
		Subject: "Welcome!",
		Body:    "Welcome to our service",
		Recipient: domain.Recipient{
			ID:    "user-123",
			Name:  "John",
			Email: "john@example.com",
		},
	}

	notificationRepo.On("Create", ctx, mock.MatchedBy(func(n *domain.Notification) bool {
		return n.Type == req.Type && n.Recipient.ID == req.Recipient.ID
	})).Return(nil).Once()

	// Also expect UpdateStatus to be called during async delivery
	notificationRepo.On("UpdateStatus", ctx, mock.MatchedBy(func(s string) bool { return true }), domain.StatusSent, "").Return(nil).Once()

	// Register a log channel for testing
	logChannel := channel.NewLogChannel(domain.ChannelEmail)
	svc.RegisterChannel(logChannel)

	notification, err := svc.Send(ctx, req)

	require.NoError(t, err)
	require.NotNil(t, notification)
	assert.Equal(t, req.Type, notification.Type)
	assert.Equal(t, req.Channel, notification.Channel)
	assert.Equal(t, req.Subject, notification.Subject)
	assert.Equal(t, req.Recipient.ID, notification.Recipient.ID)
	assert.Equal(t, domain.StatusPending, notification.Status)

	// Wait for async delivery to complete
	svc.WaitForDeliveries()

	notificationRepo.AssertExpectations(t)
}

func TestNotificationService_Send_WithTemplate(t *testing.T) {
	ctx := context.Background()
	svc, notificationRepo, templateRepo := setupTestService(t)

	req := &domain.SendNotificationRequest{
		Type:      "welcome",
		Channel:   domain.ChannelEmail,
		Subject:   "Welcome!",
		Body:      "Welcome to our service",
		Template:  "welcome-email",
		Data:      map[string]interface{}{"name": "John"},
		Recipient: domain.Recipient{ID: "user-123", Name: "John", Email: "john@example.com"},
	}

	mockTemplate := &domain.Template{
		ID:        uuid.New(),
		Name:      "welcome-email",
		Subject:   "Welcome {{name}}!",
		Body:      "Hi {{name}}, welcome!",
		Channel:   domain.ChannelEmail,
		Version:   1,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	templateRepo.On("GetByNameAndChannel", ctx, "welcome-email", domain.ChannelEmail).Return(mockTemplate, nil).Once()
	notificationRepo.On("Create", ctx, mock.AnythingOfType("*domain.Notification")).Return(nil).Once()
	notificationRepo.On("UpdateStatus", ctx, mock.MatchedBy(func(s string) bool { return true }), domain.StatusSent, "").Return(nil).Once()

	logChannel := channel.NewLogChannel(domain.ChannelEmail)
	svc.RegisterChannel(logChannel)

	notification, err := svc.Send(ctx, req)

	require.NoError(t, err)
	require.NotNil(t, notification)
	assert.Equal(t, "Welcome John!", notification.Subject)
	assert.Equal(t, "Hi John, welcome!", notification.Body)

	// Wait for async delivery to complete
	svc.WaitForDeliveries()

	templateRepo.AssertExpectations(t)
	notificationRepo.AssertExpectations(t)
}

func TestNotificationService_Send_TemplateNotFound(t *testing.T) {
	ctx := context.Background()
	svc, _, templateRepo := setupTestService(t)

	req := &domain.SendNotificationRequest{
		Type:      "welcome",
		Channel:   domain.ChannelEmail,
		Subject:   "Welcome!",
		Body:      "Welcome to our service",
		Template:  "non-existent",
		Recipient: domain.Recipient{ID: "user-123", Name: "John", Email: "john@example.com"},
	}

	templateRepo.On("GetByNameAndChannel", ctx, "non-existent", domain.ChannelEmail).Return(nil, assert.AnError).Once()

	_, err := svc.Send(ctx, req)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "template not found")
	templateRepo.AssertExpectations(t)
}

func TestNotificationService_Send_ChannelNotRegistered(t *testing.T) {
	ctx := context.Background()
	svc, notificationRepo, _ := setupTestService(t)

	req := &domain.SendNotificationRequest{
		Type:      "welcome",
		Channel:   domain.ChannelEmail,
		Subject:   "Welcome!",
		Body:      "Welcome to our service",
		Recipient: domain.Recipient{ID: "user-123", Name: "John", Email: "john@example.com"},
	}

	notificationRepo.On("Create", ctx, mock.AnythingOfType("*domain.Notification")).Return(nil).Once()
	notificationRepo.On("UpdateStatus", ctx, mock.MatchedBy(func(s string) bool { return true }), domain.StatusFailed, mock.MatchedBy(func(s string) bool { return true })).Return(nil).Once()

	// Don't register any channel
	notification, err := svc.Send(ctx, req)

	require.NoError(t, err) // Send succeeds, delivery fails async
	require.NotNil(t, notification)

	// Wait for async delivery to complete
	svc.WaitForDeliveries()

	notificationRepo.AssertExpectations(t)
}

func TestNotificationService_SendBatch_Success(t *testing.T) {
	ctx := context.Background()
	svc, notificationRepo, _ := setupTestService(t)

	req := &domain.SendBatchRequest{
		Notifications: []*domain.SendNotificationRequest{
			{
				Type:      "welcome",
				Channel:   domain.ChannelEmail,
				Subject:   "Welcome 1",
				Body:      "Body 1",
				Recipient: domain.Recipient{ID: "user-1", Name: "User 1", Email: "user1@example.com"},
			},
			{
				Type:      "welcome",
				Channel:   domain.ChannelSMS,
				Subject:   "Welcome 2",
				Body:      "Body 2",
				Recipient: domain.Recipient{ID: "user-2", Name: "User 2", Phone: "+1234567890"},
			},
		},
	}

	notificationRepo.On("CreateBatch", ctx, mock.MatchedBy(func(notifications []*domain.Notification) bool {
		return len(notifications) == 2
	})).Return(nil).Once()
	// Expect UpdateStatus for each notification (two separate calls with different IDs)
	notificationRepo.On("UpdateStatus", ctx, mock.MatchedBy(func(s string) bool { return true }), domain.StatusSent, "").Return(nil).Once()
	notificationRepo.On("UpdateStatus", ctx, mock.MatchedBy(func(s string) bool { return true }), domain.StatusSent, "").Return(nil).Once()

	logChannel := channel.NewLogChannel(domain.ChannelEmail)
	svc.RegisterChannel(logChannel)
	logChannel2 := channel.NewLogChannel(domain.ChannelSMS)
	svc.RegisterChannel(logChannel2)

	notifications, err := svc.SendBatch(ctx, req)

	require.NoError(t, err)
	require.Len(t, notifications, 2)
	assert.Equal(t, "user-1", notifications[0].Recipient.ID)
	assert.Equal(t, "user-2", notifications[1].Recipient.ID)

	// Wait for async deliveries to complete
	svc.WaitForDeliveries()

	notificationRepo.AssertExpectations(t)
}

func TestNotificationService_GetNotification(t *testing.T) {
	ctx := context.Background()
	svc, notificationRepo, _ := setupTestService(t)

	mockNotification := &domain.Notification{
		ID:        uuid.New(),
		Type:      "welcome",
		Channel:   domain.ChannelEmail,
		Subject:   "Welcome!",
		Body:      "Welcome to our service",
		Recipient: domain.Recipient{ID: "user-123", Name: "John", Email: "john@example.com"},
		Status:    domain.StatusSent,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	notificationRepo.On("GetByID", ctx, mockNotification.ID.String()).Return(mockNotification, nil).Once()

	notification, err := svc.GetNotification(ctx, mockNotification.ID.String())

	require.NoError(t, err)
	require.NotNil(t, notification)
	assert.Equal(t, mockNotification.ID, notification.ID)
	assert.Equal(t, domain.StatusSent, notification.Status)

	notificationRepo.AssertExpectations(t)
}

func TestNotificationService_ListNotifications(t *testing.T) {
	ctx := context.Background()
	svc, notificationRepo, _ := setupTestService(t)

	filter := domain.NotificationFilter{
		Channel: domain.ChannelEmail,
		Limit:   10,
		Offset:  0,
	}

	mockNotifications := []*domain.Notification{
		{ID: uuid.New(), Type: "welcome", Channel: domain.ChannelEmail, Subject: "Welcome 1", Recipient: domain.Recipient{ID: "user-1"}},
		{ID: uuid.New(), Type: "welcome", Channel: domain.ChannelEmail, Subject: "Welcome 2", Recipient: domain.Recipient{ID: "user-2"}},
	}

	notificationRepo.On("List", ctx, filter).Return(mockNotifications, nil).Once()
	notificationRepo.On("Count", ctx, filter).Return(2, nil).Once()

	notifications, total, err := svc.ListNotifications(ctx, filter)

	require.NoError(t, err)
	require.Len(t, notifications, 2)
	assert.Equal(t, 2, total)

	notificationRepo.AssertExpectations(t)
}

func TestNotificationService_CreateTemplate(t *testing.T) {
	ctx := context.Background()
	svc, _, templateRepo := setupTestService(t)

	tmpl := &domain.Template{
		Name:     "test-template",
		Subject:  "Test {{name}}",
		Body:     "Hello {{name}}!",
		Channel:  domain.ChannelEmail,
		Version:  1,
		IsActive: true,
	}

	templateRepo.On("Create", ctx, mock.MatchedBy(func(t *domain.Template) bool {
		return t.Name == "test-template" && t.Channel == domain.ChannelEmail
	})).Return(nil).Once()

	err := svc.CreateTemplate(ctx, tmpl)

	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil, tmpl.ID)
	assert.False(t, tmpl.CreatedAt.IsZero())
	assert.False(t, tmpl.UpdatedAt.IsZero())

	templateRepo.AssertExpectations(t)
}

func TestNotificationService_GetTemplate(t *testing.T) {
	ctx := context.Background()
	svc, _, templateRepo := setupTestService(t)

	mockTemplate := &domain.Template{
		ID:        uuid.New(),
		Name:      "test-template",
		Subject:   "Test",
		Body:      "Hello!",
		Channel:   domain.ChannelEmail,
		Version:   1,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	templateRepo.On("GetByID", ctx, mockTemplate.ID.String()).Return(mockTemplate, nil).Once()

	template, err := svc.GetTemplate(ctx, mockTemplate.ID.String())

	require.NoError(t, err)
	require.NotNil(t, template)
	assert.Equal(t, mockTemplate.ID, template.ID)

	templateRepo.AssertExpectations(t)
}

func TestNotificationService_HealthCheck(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := setupTestService(t)

	logChannel := channel.NewLogChannel(domain.ChannelEmail)
	svc.RegisterChannel(logChannel)

	err := svc.HealthCheck(ctx)

	require.NoError(t, err)
}

func TestNotificationService_HealthCheck_ChannelFails(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := setupTestService(t)

	// Create a failing channel
	failingChannel := &failingChannel{}
	svc.RegisterChannel(failingChannel)

	err := svc.HealthCheck(ctx)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "health check failed")
}

type failingChannel struct{}

func (f *failingChannel) Send(ctx context.Context, notification *domain.Notification) error {
	return nil
}

func (f *failingChannel) SendBatch(ctx context.Context, notifications []*domain.Notification) error {
	return nil
}

func (f *failingChannel) ChannelType() domain.ChannelType {
	return domain.ChannelEmail
}

func (f *failingChannel) HealthCheck(ctx context.Context) error {
	return assert.AnError
}