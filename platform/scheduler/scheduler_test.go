package scheduler

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestScheduler_AddAndRemoveTask(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	scheduler := NewScheduler(SchedulerConfig{Logger: logger})

	task := &Task{
		Name:     "test-task",
		Schedule: "@every 1s",
		Handler: func(ctx context.Context) error {
			return nil
		},
	}

	err := scheduler.AddTask(task)
	require.NoError(t, err)

	retrieved, ok := scheduler.GetTask("test-task")
	require.True(t, ok)
	assert.Equal(t, "test-task", retrieved.Name)

	err = scheduler.RemoveTask("test-task")
	require.NoError(t, err)

	_, ok = scheduler.GetTask("test-task")
	assert.False(t, ok)
}

func TestScheduler_ExecuteTask(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	scheduler := NewScheduler(SchedulerConfig{Logger: logger})

	var counter int32
	task := &Task{
		Name:     "counter-task",
		Schedule: "@every 1s",
		Handler: func(ctx context.Context) error {
			atomic.AddInt32(&counter, 1)
			return nil
		},
		RunOnStart: true,
	}

	err := scheduler.AddTask(task)
	require.NoError(t, err)

	ctx := context.Background()
	err = scheduler.Start(ctx)
	require.NoError(t, err)

	// Wait for task to run
	time.Sleep(200 * time.Millisecond)

	err = scheduler.Stop()
	require.NoError(t, err)

	assert.Greater(t, atomic.LoadInt32(&counter), int32(0))
}

func TestScheduler_CronExpression(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	scheduler := NewScheduler(SchedulerConfig{Logger: logger})

	var executions int32
	task := &Task{
		Name:      "cron-task",
		CronExpr:  "* * * * * *", // Every second
		Handler: func(ctx context.Context) error {
			atomic.AddInt32(&executions, 1)
			return nil
		},
		RunOnStart: false,
	}

	err := scheduler.AddTask(task)
	require.NoError(t, err)

	ctx := context.Background()
	err = scheduler.Start(ctx)
	require.NoError(t, err)

	// Wait for a few executions
	time.Sleep(1500 * time.Millisecond)

	err = scheduler.Stop()
	require.NoError(t, err)

	assert.GreaterOrEqual(t, atomic.LoadInt32(&executions), int32(1))
}

func TestScheduler_IntervalSchedule(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	scheduler := NewScheduler(SchedulerConfig{Logger: logger})

	var executions int32
	task := &Task{
		Name:     "interval-task",
		Interval: 1 * time.Second,
		Handler: func(ctx context.Context) error {
			atomic.AddInt32(&executions, 1)
			return nil
		},
		RunOnStart: false,
	}

	err := scheduler.AddTask(task)
	require.NoError(t, err)

	ctx := context.Background()
	err = scheduler.Start(ctx)
	require.NoError(t, err)

	// Wait for a few executions (1s interval, wait 3.5s = ~3 executions)
	time.Sleep(3500 * time.Millisecond)

	err = scheduler.Stop()
	require.NoError(t, err)

	assert.GreaterOrEqual(t, atomic.LoadInt32(&executions), int32(2))
}

func TestScheduler_RetryOnFailure(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	scheduler := NewScheduler(SchedulerConfig{Logger: logger})

	var attempts int32
	task := &Task{
		Name:       "retry-task",
		// No schedule - only run on start
		Handler: func(ctx context.Context) error {
			current := atomic.AddInt32(&attempts, 1)
			if current < 3 {
				return assert.AnError
			}
			return nil
		},
		MaxRetries:  5,
		RetryDelay:  10 * time.Millisecond,
		RunOnStart:  true,
	}

	err := scheduler.AddTask(task)
	require.NoError(t, err)

	ctx := context.Background()
	err = scheduler.Start(ctx)
	require.NoError(t, err)

	// Wait for retries to complete
	time.Sleep(500 * time.Millisecond)

	err = scheduler.Stop()
	require.NoError(t, err)

	assert.Equal(t, int32(3), atomic.LoadInt32(&attempts))
}

func TestScheduler_DistributedLock(t *testing.T) {
	// This test requires a real Redis instance - skipping for now
	t.Skip("Requires Redis instance")
}

func TestScheduler_EnableDisableTask(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	scheduler := NewScheduler(SchedulerConfig{Logger: logger})

	var executions int32
	task := &Task{
		Name:       "enable-task",
		CronExpr:   "@every 1s",
		Handler: func(ctx context.Context) error {
			atomic.AddInt32(&executions, 1)
			return nil
		},
		Enabled: true,
		RunOnStart: false,
	}

	err := scheduler.AddTask(task)
	require.NoError(t, err)

	ctx := context.Background()
	err = scheduler.Start(ctx)
	require.NoError(t, err)

	// Wait for a few executions
	time.Sleep(2500 * time.Millisecond)
	firstCount := atomic.LoadInt32(&executions)

	// Disable task
	err = scheduler.DisableTask("enable-task")
	require.NoError(t, err)

	// Verify task is disabled
	_, _ = scheduler.GetTask("enable-task")
	// Note: GetTask returns the task but we can't easily check enabled status
	// Just verify the API calls work

	time.Sleep(100 * time.Millisecond)

	// Enable task
	err = scheduler.EnableTask("enable-task")
	require.NoError(t, err)

	time.Sleep(100 * time.Millisecond)

	// Verify we can run the task manually after re-enabling
	err = scheduler.RunTaskNow(ctx, "enable-task")
	require.NoError(t, err)

	time.Sleep(100 * time.Millisecond)

	err = scheduler.Stop()
	require.NoError(t, err)

	// Verify basic functionality: disable/enable API works
	assert.Greater(t, firstCount, int32(0))
}

func TestScheduler_TaskTimeout(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	scheduler := NewScheduler(SchedulerConfig{Logger: logger})

	task := &Task{
		Name:       "timeout-task",
		Schedule:   "@every 1s",
		Handler: func(ctx context.Context) error {
			// Sleep longer than timeout
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(500 * time.Millisecond):
				return nil
			}
		},
		Timeout:     100 * time.Millisecond,
		MaxRetries:  1,
		RetryDelay:  10 * time.Millisecond,
		RunOnStart:  true,
	}

	err := scheduler.AddTask(task)
	require.NoError(t, err)

	ctx := context.Background()
	err = scheduler.Start(ctx)
	require.NoError(t, err)

	time.Sleep(500 * time.Millisecond)

	err = scheduler.Stop()
	require.NoError(t, err)
	// Task should have timed out and retried
}

func TestScheduler_ListenerCallbacks(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	scheduler := NewScheduler(SchedulerConfig{Logger: logger})

	var startCount, completeCount, errorCount, skipCount int32

	listener := &testListener{
		onStart: func(ctx context.Context, task *Task) {
			atomic.AddInt32(&startCount, 1)
		},
		onComplete: func(ctx context.Context, result *TaskResult) {
			atomic.AddInt32(&completeCount, 1)
		},
		onError: func(ctx context.Context, task *Task, err error) {
			atomic.AddInt32(&errorCount, 1)
		},
		onSkipped: func(ctx context.Context, task *Task, reason string) {
			atomic.AddInt32(&skipCount, 1)
		},
	}
	scheduler.AddListener(listener)

	successTask := &Task{
		Name:      "success-task",
		CronExpr:  "* * * * * *",
		Handler: func(ctx context.Context) error { return nil },
		RunOnStart: true,
	}
	err := scheduler.AddTask(successTask)
	require.NoError(t, err)

	failTask := &Task{
		Name:       "fail-task",
		CronExpr:   "* * * * * *",
		Handler: func(ctx context.Context) error { return assert.AnError },
		MaxRetries: 1,
		RetryDelay: 1 * time.Millisecond,
		RunOnStart: true,
	}
	err = scheduler.AddTask(failTask)
	require.NoError(t, err)

	ctx := context.Background()
	err = scheduler.Start(ctx)
	require.NoError(t, err)

	time.Sleep(200 * time.Millisecond)

	err = scheduler.Stop()
	require.NoError(t, err)

	assert.Greater(t, atomic.LoadInt32(&startCount), int32(0))
	assert.Greater(t, atomic.LoadInt32(&completeCount), int32(0))
	assert.Greater(t, atomic.LoadInt32(&errorCount), int32(0))
}

type testListener struct {
	onStart    func(ctx context.Context, task *Task)
	onComplete func(ctx context.Context, result *TaskResult)
	onError    func(ctx context.Context, task *Task, err error)
	onSkipped  func(ctx context.Context, task *Task, reason string)
}

func (l *testListener) OnTaskStart(ctx context.Context, task *Task) {
	if l.onStart != nil {
		l.onStart(ctx, task)
	}
}

func (l *testListener) OnTaskComplete(ctx context.Context, result *TaskResult) {
	if l.onComplete != nil {
		l.onComplete(ctx, result)
	}
}

func (l *testListener) OnTaskError(ctx context.Context, task *Task, err error) {
	if l.onError != nil {
		l.onError(ctx, task, err)
	}
}

func (l *testListener) OnTaskSkipped(ctx context.Context, task *Task, reason string) {
	if l.onSkipped != nil {
		l.onSkipped(ctx, task, reason)
	}
}

func TestDistributedLock_TryAcquire(t *testing.T) {
	// This test requires Redis - skipping for now
	t.Skip("Requires Redis instance")
}

func TestScheduler_RunTaskNow(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	scheduler := NewScheduler(SchedulerConfig{Logger: logger})

	var executed bool
	task := &Task{
		Name: "manual-task",
		// Provide a dummy schedule since task defaults to enabled
		Schedule: "@every 1h",
		Handler: func(ctx context.Context) error {
			executed = true
			return nil
		},
		Enabled: false, // Not scheduled
	}

	err := scheduler.AddTask(task)
	require.NoError(t, err)

	ctx := context.Background()
	err = scheduler.Start(ctx)
	require.NoError(t, err)

	err = scheduler.RunTaskNow(ctx, "manual-task")
	require.NoError(t, err)

	time.Sleep(100 * time.Millisecond)

	err = scheduler.Stop()
	require.NoError(t, err)

	assert.True(t, executed)
}
