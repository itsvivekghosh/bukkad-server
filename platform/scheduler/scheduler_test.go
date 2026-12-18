package scheduler

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap/zaptest"
)

// MockTaskHandler mocks task handler
type MockTaskHandler struct {
	mock.Mock
}

func (m *MockTaskHandler) Handle(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func TestTask_Creation(t *testing.T) {
	task := Task{
		Name:        "test-task",
		Interval:    time.Second,
		Handler:     func(ctx context.Context) error { return nil },
		Timeout:     5 * time.Second,
		MaxRetries:  3,
		RetryDelay:  time.Second,
		Enabled:     true,
		RunOnStart:  false,
	}
	assert.Equal(t, "test-task", task.Name)
	assert.Equal(t, time.Second, task.Interval)
	assert.True(t, task.Enabled)
	assert.False(t, task.RunOnStart)
}

func TestDistributedLock(t *testing.T) {
	client := (*redis.Client)(nil)
	lock := NewDistributedLock(client, "test-lock", time.Second)
	assert.NotNil(t, lock)
	assert.Equal(t, "lock:test-lock", lock.name)
	assert.Equal(t, time.Second, lock.ttl)
	assert.False(t, lock.IsHeld())
}

func TestScheduler_Config(t *testing.T) {
	logger := zaptest.NewLogger(t)
	cfg := SchedulerConfig{
		LockClient: (*redis.Client)(nil),
		Logger:     logger,
		Timezone:   time.UTC,
	}
	assert.NotNil(t, cfg.Logger)
	assert.Equal(t, time.UTC, cfg.Timezone)
}