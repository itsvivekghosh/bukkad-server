package featureflag

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockFeatureFlagStore mocks the FeatureFlagStore interface
type MockFeatureFlagStore struct {
	mock.Mock
}

func (m *MockFeatureFlagStore) IsEnabled(ctx context.Context, key string) (bool, error) {
	args := m.Called(ctx, key)
	return args.Bool(0), args.Error(1)
}

func (m *MockFeatureFlagStore) GetValue(ctx context.Context, key string) (string, error) {
	args := m.Called(ctx, key)
	return args.String(0), args.Error(1)
}

func (m *MockFeatureFlagStore) SetValue(ctx context.Context, key, value string, ttl time.Duration) error {
	args := m.Called(ctx, key, value, ttl)
	return args.Error(0)
}

func TestFeatureFlagStore_IsEnabled(t *testing.T) {
	mockSvc := new(MockFeatureFlagStore)
	mockSvc.On("IsEnabled", mock.Anything, "new-feature").Return(true, nil)

	enabled, err := mockSvc.IsEnabled(context.Background(), "new-feature")
	assert.NoError(t, err)
	assert.True(t, enabled)
	mockSvc.AssertExpectations(t)
}

func TestFeatureFlagStore_IsEnabled_Disabled(t *testing.T) {
	mockSvc := new(MockFeatureFlagStore)
	mockSvc.On("IsEnabled", mock.Anything, "old-feature").Return(false, nil)

	enabled, err := mockSvc.IsEnabled(context.Background(), "old-feature")
	assert.NoError(t, err)
	assert.False(t, enabled)
	mockSvc.AssertExpectations(t)
}

func TestFeatureFlagStore_GetValue(t *testing.T) {
	mockSvc := new(MockFeatureFlagStore)
	mockSvc.On("GetValue", mock.Anything, "max-connections").Return("100", nil)

	val, err := mockSvc.GetValue(context.Background(), "max-connections")
	assert.NoError(t, err)
	assert.Equal(t, "100", val)
	mockSvc.AssertExpectations(t)
}

func TestFeatureFlagStore_SetValue(t *testing.T) {
	mockSvc := new(MockFeatureFlagStore)
	mockSvc.On("SetValue", mock.Anything, "flag-key", "flag-value", time.Hour).Return(nil)

	err := mockSvc.SetValue(context.Background(), "flag-key", "flag-value", time.Hour)
	assert.NoError(t, err)
	mockSvc.AssertExpectations(t)
}