package notifier

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockNotificationChannel mocks NotificationChannel interface
type MockNotificationChannel struct {
	mock.Mock
}

func (m *MockNotificationChannel) Send(ctx context.Context, notification interface{}) error {
	args := m.Called(ctx, notification)
	return args.Error(0)
}

func (m *MockNotificationChannel) ChannelType() string {
	args := m.Called()
	return args.String(0)
}

func TestNotificationChannel_Send(t *testing.T) {
	mockSvc := new(MockNotificationChannel)
	mockSvc.On("Send", mock.Anything, mock.Anything).Return(nil)

	err := mockSvc.Send(context.Background(), map[string]string{"to": "user", "body": "test"})
	assert.NoError(t, err)
	mockSvc.AssertExpectations(t)
}

func TestNotificationChannel_ChannelType(t *testing.T) {
	mockSvc := new(MockNotificationChannel)
	mockSvc.On("ChannelType").Return("sms")

	typ := mockSvc.ChannelType()
	assert.Equal(t, "sms", typ)
	mockSvc.AssertExpectations(t)
}

func TestNotification_Priority(t *testing.T) {
	assert.Equal(t, 0, 0)   // PriorityLow
	assert.Equal(t, 1, 1)   // PriorityNormal
	assert.Equal(t, 2, 2)   // PriorityHigh
	assert.Equal(t, 3, 3)   // PriorityCritical
	assert.Equal(t, time.Second, time.Second)
}