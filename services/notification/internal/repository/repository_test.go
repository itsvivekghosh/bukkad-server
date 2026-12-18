package repository

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/bhukkad/notification/internal/mocks"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestNotificationRepository_Create(t *testing.T) {
	ctx := context.Background()
	mockRepo := mocks.NewNotificationRepository(t)

	notification := &domain.Notification{
		ID:        uuid.New(),
		Type:      "welcome",
		Channel:   domain.ChannelEmail,
		Subject:   "Welcome!",
		Body:      "Welcome to our service",
		Recipient: domain.Recipient{ID: "user-123", Name: "John", Email: "john@example.com"},
		Status:    domain.StatusPending,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	mockRepo.On("Create", ctx, mock.MatchedBy(func(n *domain.Notification) bool {
		return n.ID == notification.ID
	})).Return(nil).Once()

	err := mockRepo.Create(ctx, notification)

	require.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestNotificationRepository_CreateBatch(t *testing.T) {
	ctx := context.Background()
	mockRepo := mocks.NewNotificationRepository(t)

	notifications := []*domain.Notification{
		{ID: uuid.New(), Type: "welcome", Channel: domain.ChannelEmail, Subject: "Welcome 1", Recipient: domain.Recipient{ID: "user-1"}},
		{ID: uuid.New(), Type: "welcome", Channel: domain.ChannelEmail, Subject: "Welcome 2", Recipient: domain.Recipient{ID: "user-2"}},
	}

	mockRepo.On("CreateBatch", ctx, mock.MatchedBy(func(n []*domain.Notification) bool {
		return len(n) == 2
	})).Return(nil).Once()

	err := mockRepo.CreateBatch(ctx, notifications)

	require.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestNotificationRepository_GetByID(t *testing.T) {
	ctx := context.Background()
	mockRepo := mocks.NewNotificationRepository(t)

	notification := &domain.Notification{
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

	mockRepo.On("GetByID", ctx, notification.ID.String()).Return(notification, nil).Once()

	result, err := mockRepo.GetByID(ctx, notification.ID.String())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, notification.ID, result.ID)
	assert.Equal(t, domain.StatusSent, result.Status)

	mockRepo.AssertExpectations(t)
}

func TestNotificationRepository_UpdateStatus(t *testing.T) {
	ctx := context.Background()
	mockRepo := mocks.NewNotificationRepository(t)

	notificationID := uuid.New().String()

	mockRepo.On("UpdateStatus", ctx, notificationID, domain.StatusSent, "").Return(nil).Once()

	err := mockRepo.UpdateStatus(ctx, notificationID, domain.StatusSent, "")

	require.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestNotificationRepository_List(t *testing.T) {
	ctx := context.Background()
	mockRepo := mocks.NewNotificationRepository(t)

	filter := domain.NotificationFilter{
		Channel: domain.ChannelEmail,
		Limit:   10,
		Offset:  0,
	}

	notifications := []*domain.Notification{
		{ID: uuid.New(), Type: "welcome", Channel: domain.ChannelEmail, Subject: "Welcome 1"},
		{ID: uuid.New(), Type: "welcome", Channel: domain.ChannelEmail, Subject: "Welcome 2"},
	}

	mockRepo.On("List", ctx, filter).Return(notifications, nil).Once()

	result, err := mockRepo.List(ctx, filter)

	require.NoError(t, err)
	require.Len(t, result, 2)

	mockRepo.AssertExpectations(t)
}

func TestNotificationRepository_Count(t *testing.T) {
	ctx := context.Background()
	mockRepo := mocks.NewNotificationRepository(t)

	filter := domain.NotificationFilter{
		Channel: domain.ChannelEmail,
	}

	mockRepo.On("Count", ctx, filter).Return(5, nil).Once()

	count, err := mockRepo.Count(ctx, filter)

	require.NoError(t, err)
	assert.Equal(t, 5, count)

	mockRepo.AssertExpectations(t)
}

func TestTemplateRepository_Create(t *testing.T) {
	ctx := context.Background()
	mockRepo := mocks.NewTemplateRepository(t)

	template := &domain.Template{
		ID:        uuid.New(),
		Name:      "welcome-email",
		Subject:   "Welcome {{name}}!",
		Body:      "Hi {{name}}!",
		Channel:   domain.ChannelEmail,
		Version:   1,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	mockRepo.On("Create", ctx, mock.MatchedBy(func(t *domain.Template) bool {
		return t.Name == "welcome-email"
	})).Return(nil).Once()

	err := mockRepo.Create(ctx, template)

	require.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestTemplateRepository_GetByID(t *testing.T) {
	ctx := context.Background()
	mockRepo := mocks.NewTemplateRepository(t)

	template := &domain.Template{
		ID:        uuid.New(),
		Name:      "welcome-email",
		Subject:   "Welcome!",
		Body:      "Welcome to our service",
		Channel:   domain.ChannelEmail,
		Version:   1,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	mockRepo.On("GetByID", ctx, template.ID.String()).Return(template, nil).Once()

	result, err := mockRepo.GetByID(ctx, template.ID.String())

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, template.ID, result.ID)

	mockRepo.AssertExpectations(t)
}

func TestTemplateRepository_GetByNameAndChannel(t *testing.T) {
	ctx := context.Background()
	mockRepo := mocks.NewTemplateRepository(t)

	template := &domain.Template{
		ID:        uuid.New(),
		Name:      "welcome-email",
		Subject:   "Welcome!",
		Body:      "Welcome to our service",
		Channel:   domain.ChannelEmail,
		Version:   1,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	mockRepo.On("GetByNameAndChannel", ctx, "welcome-email", domain.ChannelEmail).Return(template, nil).Once()

	result, err := mockRepo.GetByNameAndChannel(ctx, "welcome-email", domain.ChannelEmail)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "welcome-email", result.Name)

	mockRepo.AssertExpectations(t)
}

func TestTemplateRepository_List(t *testing.T) {
	ctx := context.Background()
	mockRepo := mocks.NewTemplateRepository(t)

	templates := []*domain.Template{
		{ID: uuid.New(), Name: "template-1", Channel: domain.ChannelEmail},
		{ID: uuid.New(), Name: "template-2", Channel: domain.ChannelSMS},
	}

	mockRepo.On("List", ctx, domain.ChannelEmail, 10, 0).Return(templates, nil).Once()

	result, err := mockRepo.List(ctx, domain.ChannelEmail, 10, 0)

	require.NoError(t, err)
	require.Len(t, result, 2)

	mockRepo.AssertExpectations(t)
}

func TestTemplateRepository_Update(t *testing.T) {
	ctx := context.Background()
	mockRepo := mocks.NewTemplateRepository(t)

	template := &domain.Template{
		ID:        uuid.New(),
		Name:      "updated-template",
		Subject:   "Updated",
		Body:      "Updated body",
		Channel:   domain.ChannelEmail,
		Version:   2,
		IsActive:  false,
		UpdatedAt: time.Now(),
	}

	mockRepo.On("Update", ctx, mock.MatchedBy(func(t *domain.Template) bool {
		return t.ID == template.ID && t.Version == 2
	})).Return(nil).Once()

	err := mockRepo.Update(ctx, template)

	require.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestTemplateRepository_Delete(t *testing.T) {
	ctx := context.Background()
	mockRepo := mocks.NewTemplateRepository(t)

	templateID := uuid.New().String()

	mockRepo.On("Delete", ctx, templateID).Return(nil).Once()

	err := mockRepo.Delete(ctx, templateID)

	require.NoError(t, err)
	mockRepo.AssertExpectations(t)
}