package kafka

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockProducer mocks the Producer interface
type MockProducer struct {
	mock.Mock
}

func (m *MockProducer) Publish(ctx context.Context, key, value []byte) error {
	args := m.Called(ctx, key, value)
	return args.Error(0)
}

func (m *MockProducer) PublishBatch(ctx context.Context, msgs ...[]byte) error {
	args := m.Called(ctx, msgs)
	return args.Error(0)
}

func (m *MockProducer) Close() error {
	args := m.Called()
	return args.Error(0)
}

// MockConsumer mocks the Consumer interface
type MockConsumer struct {
	mock.Mock
}

func (m *MockConsumer) ReadMessage(ctx context.Context) ([]byte, []byte, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, nil, args.Error(2)
	}
	return args.Get(0).([]byte), args.Get(1).([]byte), args.Error(2)
}

func (m *MockConsumer) Close() error {
	args := m.Called()
	return args.Error(0)
}

func TestProducer_Publish(t *testing.T) {
	mockSvc := new(MockProducer)
	mockSvc.On("Publish", mock.Anything, []byte("key"), []byte("value")).Return(nil)

	err := mockSvc.Publish(context.Background(), []byte("key"), []byte("value"))
	assert.NoError(t, err)
	mockSvc.AssertExpectations(t)
}

func TestProducer_Publish_Error(t *testing.T) {
	mockSvc := new(MockProducer)
	mockSvc.On("Publish", mock.Anything, []byte("key"), []byte("value")).Return(assert.AnError)

	err := mockSvc.Publish(context.Background(), []byte("key"), []byte("value"))
	assert.Error(t, err)
	mockSvc.AssertExpectations(t)
}

func TestConsumer_ReadMessage(t *testing.T) {
	mockSvc := new(MockConsumer)
	mockSvc.On("ReadMessage", mock.Anything).Return([]byte("key"), []byte("value"), nil)

	key, value, err := mockSvc.ReadMessage(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, []byte("key"), key)
	assert.Equal(t, []byte("value"), value)
	mockSvc.AssertExpectations(t)
}

func TestConsumer_ReadMessage_Error(t *testing.T) {
	mockSvc := new(MockConsumer)
	mockSvc.On("ReadMessage", mock.Anything).Return(nil, nil, assert.AnError)

	key, value, err := mockSvc.ReadMessage(context.Background())
	assert.Error(t, err)
	assert.Nil(t, key)
	assert.Nil(t, value)
	mockSvc.AssertExpectations(t)
}

func TestProducer_Close(t *testing.T) {
	mockSvc := new(MockProducer)
	mockSvc.On("Close").Return(nil)

	err := mockSvc.Close()
	assert.NoError(t, err)
	mockSvc.AssertExpectations(t)
}

func TestConsumer_Close(t *testing.T) {
	mockSvc := new(MockConsumer)
	mockSvc.On("Close").Return(nil)

	err := mockSvc.Close()
	assert.NoError(t, err)
	mockSvc.AssertExpectations(t)
}