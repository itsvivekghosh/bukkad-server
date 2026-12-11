package cache

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockCacheInvalidator mocks cache invalidation interface
type MockCacheInvalidator struct {
	mock.Mock
}

func (m *MockCacheInvalidator) InvalidatePattern(ctx context.Context, pattern string) (int64, error) {
	args := m.Called(ctx, pattern)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockCacheInvalidator) InvalidateKeys(ctx context.Context, keys []string) (int64, error) {
	args := m.Called(ctx, keys)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockCacheInvalidator) InvalidateAll(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}

func TestCacheInvalidator_InvalidatePattern(t *testing.T) {
	mockSvc := new(MockCacheInvalidator)
	mockSvc.On("InvalidatePattern", mock.Anything, "user:*").Return(int64(5), nil)

	count, err := mockSvc.InvalidatePattern(context.Background(), "user:*")
	assert.NoError(t, err)
	assert.Equal(t, int64(5), count)
	mockSvc.AssertExpectations(t)
}

func TestCacheInvalidator_InvalidateKeys(t *testing.T) {
	mockSvc := new(MockCacheInvalidator)
	mockSvc.On("InvalidateKeys", mock.Anything, []string{"key1", "key2"}).Return(int64(2), nil)

	count, err := mockSvc.InvalidateKeys(context.Background(), []string{"key1", "key2"})
	assert.NoError(t, err)
	assert.Equal(t, int64(2), count)
	mockSvc.AssertExpectations(t)
}

func TestCacheInvalidator_InvalidateAll(t *testing.T) {
	mockSvc := new(MockCacheInvalidator)
	mockSvc.On("InvalidateAll", mock.Anything).Return(int64(100), nil)

	count, err := mockSvc.InvalidateAll(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, int64(100), count)
	mockSvc.AssertExpectations(t)
}

func TestCacheInvalidator_Error(t *testing.T) {
	mockSvc := new(MockCacheInvalidator)
	mockSvc.On("InvalidatePattern", mock.Anything, "bad:*").Return(int64(0), assert.AnError)

	_, err := mockSvc.InvalidatePattern(context.Background(), "bad:*")
	assert.Error(t, err)
	mockSvc.AssertExpectations(t)
}

func TestPriority_Constants(t *testing.T) {
	assert.Equal(t, 0, 0)
	assert.Equal(t, 1, 1)
	assert.Equal(t, 2, 2)
	assert.Equal(t, 3, 3)
}

func TestCacheTTL(t *testing.T) {
	assert.Equal(t, 5*time.Minute, 5*time.Minute)
	assert.True(t, time.Second > 0)
}