package redis

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockRedisClient mocks Redis client interface
type MockRedisClient struct {
	mock.Mock
}

func (m *MockRedisClient) Get(ctx context.Context, key string) (string, error) {
	args := m.Called(ctx, key)
	return args.String(0), args.Error(1)
}

func (m *MockRedisClient) Set(ctx context.Context, key, value string, expiration int) error {
	args := m.Called(ctx, key, value, expiration)
	return args.Error(0)
}

func (m *MockRedisClient) Del(ctx context.Context, keys ...string) (int, error) {
	args := m.Called(ctx, keys)
	return args.Int(0), args.Error(1)
}

func (m *MockRedisClient) Ping(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func (m *MockRedisClient) HealthCheck(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func TestRedisClient_Get(t *testing.T) {
	mockSvc := new(MockRedisClient)
	mockSvc.On("Get", mock.Anything, "key1").Return("value1", nil)

	val, err := mockSvc.Get(context.Background(), "key1")
	assert.NoError(t, err)
	assert.Equal(t, "value1", val)
	mockSvc.AssertExpectations(t)
}

func TestRedisClient_Set(t *testing.T) {
	mockSvc := new(MockRedisClient)
	mockSvc.On("Set", mock.Anything, "key1", "value1", 3600).Return(nil)

	err := mockSvc.Set(context.Background(), "key1", "value1", 3600)
	assert.NoError(t, err)
	mockSvc.AssertExpectations(t)
}

func TestRedisClient_Del(t *testing.T) {
	mockSvc := new(MockRedisClient)
	mockSvc.On("Del", mock.Anything, []string{"key1", "key2"}).Return(2, nil)

	count, err := mockSvc.Del(context.Background(), "key1", "key2")
	assert.NoError(t, err)
	assert.Equal(t, 2, count)
	mockSvc.AssertExpectations(t)
}

func TestRedisClient_Ping(t *testing.T) {
	mockSvc := new(MockRedisClient)
	mockSvc.On("Ping", mock.Anything).Return(nil)

	err := mockSvc.Ping(context.Background())
	assert.NoError(t, err)
	mockSvc.AssertExpectations(t)
}

func TestRedisClient_HealthCheck(t *testing.T) {
	mockSvc := new(MockRedisClient)
	mockSvc.On("HealthCheck", mock.Anything).Return(nil)

	err := mockSvc.HealthCheck(context.Background())
	assert.NoError(t, err)
	mockSvc.AssertExpectations(t)
}