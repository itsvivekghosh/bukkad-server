package preference

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/bhukkad/notification/internal/domain/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type mockPreferenceRepository struct {
	mock.Mock
}

func (m *mockPreferenceRepository) Get(ctx context.Context, userID string) (*domain.NotificationPreference, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.NotificationPreference), args.Error(1)
}

func (m *mockPreferenceRepository) Upsert(ctx context.Context, pref *domain.NotificationPreference) error {
	args := m.Called(ctx, pref)
	return args.Error(0)
}

func (m *mockPreferenceRepository) Delete(ctx context.Context, userID string) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

func (m *mockPreferenceRepository) List(ctx context.Context, limit, offset int) ([]*domain.NotificationPreference, error) {
	args := m.Called(ctx, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.NotificationPreference), args.Error(1)
}

var _ repository.PreferenceRepository = (*mockPreferenceRepository)(nil)

func TestPreferenceService_GetPreference(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mockPreferenceRepository)
	svc := NewPreferenceService(mockRepo)

	expectedPref := &domain.NotificationPreference{
		UserID:         "user-123",
		EmailEnabled:   true,
		SMSEnabled:     false,
		PushEnabled:    true,
		WebhookEnabled: false,
		Timezone:       "UTC",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	mockRepo.On("Get", ctx, "user-123").Return(expectedPref, nil).Once()

	pref, err := svc.GetPreference(ctx, "user-123")

	require.NoError(t, err)
	require.NotNil(t, pref)
	assert.Equal(t, "user-123", pref.UserID)
	assert.True(t, pref.EmailEnabled)
	assert.False(t, pref.SMSEnabled)

	mockRepo.AssertExpectations(t)
}

func TestPreferenceService_GetPreference_NotFound(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mockPreferenceRepository)
	svc := NewPreferenceService(mockRepo)

	// Repository returns (nil, nil) when pgx.ErrNoRows is encountered
	mockRepo.On("Get", ctx, "user-123").Return(nil, nil).Once()

	pref, err := svc.GetPreference(ctx, "user-123")

	require.NoError(t, err)
	assert.Nil(t, pref)

	mockRepo.AssertExpectations(t)
}

func TestPreferenceService_UpdatePreference(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mockPreferenceRepository)
	svc := NewPreferenceService(mockRepo)

	pref := &domain.NotificationPreference{
		UserID:         "user-123",
		EmailEnabled:   true,
		SMSEnabled:     true,
		PushEnabled:    false,
		WebhookEnabled: true,
		Timezone:       "America/New_York",
	}

	mockRepo.On("Upsert", ctx, mock.MatchedBy(func(p *domain.NotificationPreference) bool {
		return p.UserID == "user-123" && p.EmailEnabled && p.SMSEnabled
	})).Return(nil).Once()

	err := svc.UpdatePreference(ctx, pref)

	require.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestPreferenceService_DeletePreference(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mockPreferenceRepository)
	svc := NewPreferenceService(mockRepo)

	mockRepo.On("Delete", ctx, "user-123").Return(nil).Once()

	err := svc.DeletePreference(ctx, "user-123")

	require.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestPreferenceService_IsChannelEnabled_Email(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mockPreferenceRepository)
	svc := NewPreferenceService(mockRepo)

	pref := &domain.NotificationPreference{
		UserID:       "user-123",
		EmailEnabled: true,
		SMSEnabled:   false,
	}

	mockRepo.On("Get", ctx, "user-123").Return(pref, nil).Once()

	enabled, err := svc.IsChannelEnabled(ctx, "user-123", domain.ChannelEmail)

	require.NoError(t, err)
	assert.True(t, enabled)

	mockRepo.AssertExpectations(t)
}

func TestPreferenceService_IsChannelEnabled_SMS(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mockPreferenceRepository)
	svc := NewPreferenceService(mockRepo)

	pref := &domain.NotificationPreference{
		UserID:       "user-123",
		EmailEnabled: true,
		SMSEnabled:   false,
	}

	mockRepo.On("Get", ctx, "user-123").Return(pref, nil).Once()

	enabled, err := svc.IsChannelEnabled(ctx, "user-123", domain.ChannelSMS)

	require.NoError(t, err)
	assert.False(t, enabled)

	mockRepo.AssertExpectations(t)
}

func TestPreferenceService_IsChannelEnabled_NoPreference(t *testing.T) {
	ctx := context.Background()
	mockRepo := new(mockPreferenceRepository)
	svc := NewPreferenceService(mockRepo)

	// Repository returns (nil, nil) when pgx.ErrNoRows is encountered
	mockRepo.On("Get", ctx, "user-123").Return(nil, nil).Once()

	enabled, err := svc.IsChannelEnabled(ctx, "user-123", domain.ChannelEmail)

	require.NoError(t, err)
	assert.True(t, enabled) // Default to enabled

	mockRepo.AssertExpectations(t)
}

func TestPreferenceRepository_Get(t *testing.T) {
	// Integration test would require a real database
	// This is a placeholder for the repository test structure
}

func TestPreferenceRepository_Upsert(t *testing.T) {
	// Integration test would require a real database
}

func TestPreferenceRepository_Delete(t *testing.T) {
	// Integration test would require a real database
}

func TestPreferenceRepository_List(t *testing.T) {
	// Integration test would require a real database
}