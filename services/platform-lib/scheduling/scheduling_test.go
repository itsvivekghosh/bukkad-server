package scheduling

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestSchedulerLockConfig(t *testing.T) {
	config := NewSchedulerLockConfig()
	if config.LockTTL != 5*time.Minute {
		t.Fatalf("expected 5m lock TTL, got %v", config.LockTTL)
	}
	if config.LockRetryDelay != 1*time.Second {
		t.Fatalf("expected 1s retry delay, got %v", config.LockRetryDelay)
	}
	if config.LockRetryCount != 5 {
		t.Fatalf("expected 5 retry count, got %d", config.LockRetryCount)
	}
	if config.LockPrefix != "bhukkad:scheduler:lock:" {
		t.Fatalf("expected prefix bhukkad:scheduler:lock:, got %s", config.LockPrefix)
	}
}

func TestSchedulerTask(t *testing.T) {
	task := &SchedulerTask{
		ID:      "task-1",
		Name:    "Test Task",
		Cron:    "0 * * * *",
		Enabled: true,
	}
	if task.ID != "task-1" {
		t.Fatalf("expected task-1, got %s", task.ID)
	}
	if !task.Enabled {
		t.Fatal("expected enabled true")
	}
}

func TestScheduler_RegisterGetRemove(t *testing.T) {
	scheduler := NewScheduler()
	if scheduler == nil {
		t.Fatal("expected non-nil scheduler")
	}

	task := &SchedulerTask{
		ID:   "task-1",
		Name: "Test Task",
		Handler: func(ctx context.Context) error {
			return nil
		},
		Enabled: true,
	}
	scheduler.RegisterTask(task)

	retrieved, ok := scheduler.GetTask("task-1")
	if !ok {
		t.Fatal("expected task-1 to exist")
	}
	if retrieved.ID != "task-1" {
		t.Fatalf("expected task-1, got %s", retrieved.ID)
	}

	if _, ok := scheduler.GetTask("task-2"); ok {
		t.Fatal("expected task-2 not to exist")
	}

	scheduler.RemoveTask("task-1")
	if _, ok := scheduler.GetTask("task-1"); ok {
		t.Fatal("expected task-1 removed")
	}
}

func TestScheduler_StartStop(t *testing.T) {
	scheduler := NewScheduler()
	if err := scheduler.Start(context.Background()); err != nil {
		t.Fatalf("failed to start scheduler: %v", err)
	}
	if err := scheduler.Start(context.Background()); err != nil {
		t.Fatal("expected idempotent start")
	}
	scheduler.Stop()
}

func TestScheduler_TaskCount(t *testing.T) {
	scheduler := NewScheduler()
	if count := scheduler.TaskCount(); count != 0 {
		t.Fatalf("expected 0 tasks, got %d", count)
	}

	scheduler.RegisterTask(&SchedulerTask{
		ID:   "task-1",
		Name: "Task 1",
		Handler: func(ctx context.Context) error { return nil },
		Enabled: true,
	})
	scheduler.RegisterTask(&SchedulerTask{
		ID:   "task-2",
		Name: "Task 2",
		Handler: func(ctx context.Context) error { return nil },
		Enabled: true,
	})
	if count := scheduler.TaskCount(); count != 2 {
		t.Fatalf("expected 2 tasks, got %d", count)
	}

	scheduler.RemoveTask("task-1")
	if count := scheduler.TaskCount(); count != 1 {
		t.Fatalf("expected 1 task after removal, got %d", count)
	}
}

func TestScheduler_ExecuteTasks(t *testing.T) {
	scheduler := NewScheduler()
	var counter int32

	scheduler.RegisterTask(&SchedulerTask{
		ID:   "task-1",
		Name: "Counter Task",
		Handler: func(ctx context.Context) error {
			atomic.AddInt32(&counter, 1)
			return nil
		},
		Enabled: true,
	})

	scheduler.Start(context.Background())
	time.Sleep(2 * time.Second)
	scheduler.Stop()

	if counter == 0 {
		t.Fatal("expected task to have been executed")
	}
}

func TestScheduler_DisabledTask(t *testing.T) {
	scheduler := NewScheduler()
	var counter int32

	scheduler.RegisterTask(&SchedulerTask{
		ID:      "task-1",
		Name:    "Disabled Task",
		Handler: func(ctx context.Context) error {
			atomic.AddInt32(&counter, 1)
			return nil
		},
		Enabled: false,
	})

	scheduler.Start(context.Background())
	time.Sleep(2 * time.Second)
	scheduler.Stop()

	if counter != 0 {
		t.Fatalf("expected disabled task not to execute, got %d", counter)
	}
}
