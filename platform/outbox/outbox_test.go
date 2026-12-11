package outbox

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockOutboxRepository mocks OutboxRepository interface
type MockOutboxRepository struct {
	mock.Mock
}

func (m *MockOutboxRepository) Save(ctx context.Context, event interface{}) error {
	args := m.Called(ctx, event)
	return args.Error(0)
}

func (m *MockOutboxRepository) GetPending(ctx context.Context, limit int) ([]interface{}, error) {
	args := m.Called(ctx, limit)
	return args.Get(0).([]interface{}), args.Error(1)
}

func (m *MockOutboxRepository) MarkProcessed(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestOutboxRepository_Save(t *testing.T) {
	mockSvc := new(MockOutboxRepository)
	mockSvc.On("Save", mock.Anything, mock.Anything).Return(nil)

	err := mockSvc.Save(context.Background(), map[string]string{"type": "order.created"})
	assert.NoError(t, err)
	mockSvc.AssertExpectations(t)
}

func TestOutboxRepository_GetPending(t *testing.T) {
	mockSvc := new(MockOutboxRepository)
	mockSvc.On("GetPending", mock.Anything, 10).Return([]interface{}{}, nil)

	events, err := mockSvc.GetPending(context.Background(), 10)
	assert.NoError(t, err)
	assert.NotNil(t, events)
	mockSvc.AssertExpectations(t)
}

func TestOutboxRepository_MarkProcessed(t *testing.T) {
	mockSvc := new(MockOutboxRepository)
	mockSvc.On("MarkProcessed", mock.Anything, "event-1").Return(nil)

	err := mockSvc.MarkProcessed(context.Background(), "event-1")
	assert.NoError(t, err)
	mockSvc.AssertExpectations(t)
}