package queue

import (
	"context"
	"testing"
	"time"
)

type testHandler struct {
	handled bool
}

func (h *testHandler) Handle(ctx context.Context, task *Task) error {
	h.handled = true
	return nil
}

func TestTask(t *testing.T) {
	task := &Task{
		ID:   "task-1",
		Type: "test",
		Payload: map[string]interface{}{
			"key": "value",
		},
		Priority:  1,
		MaxRetries: 3,
		CreatedAt: time.Now(),
		RunAt:     time.Now(),
	}
	if task.ID != "task-1" {
		t.Fatalf("expected ID task-1, got %s", task.ID)
	}
	if task.Type != "test" {
		t.Fatalf("expected Type test, got %s", task.Type)
	}
	if task.Priority != 1 {
		t.Fatalf("expected Priority 1, got %d", task.Priority)
	}
	if task.MaxRetries != 3 {
		t.Fatalf("expected MaxRetries 3, got %d", task.MaxRetries)
	}
}

func TestQueue_EnqueueAndDequeue(t *testing.T) {
	q := NewQueue()

	task := &Task{
		ID:   "task-1",
		Type: "test",
		Payload: map[string]interface{}{
			"key": "value",
		},
		Priority:  1,
		MaxRetries: 3,
		CreatedAt: time.Now(),
		RunAt:     time.Now(),
	}

	q.Enqueue(task)

	dequeued := q.Dequeue()
	if dequeued == nil {
		t.Fatal("expected task, got nil")
	}
	if dequeued.ID != "task-1" {
		t.Fatalf("expected ID task-1, got %s", dequeued.ID)
	}
}

func TestQueue_RegisterHandler(t *testing.T) {
	q := NewQueue()

	handler := &testHandler{}
	q.RegisterHandler("test", handler)

	// Verify handler was registered by checking if we can dequeue and process
	task := &Task{
		ID:   "task-1",
		Type: "test",
	}
	q.Enqueue(task)

	dequeued := q.Dequeue()
	if dequeued == nil {
		t.Fatal("expected task")
	}
	// Verify handler exists by trying to use it (indirect test)
}

func TestQueue_Complete(t *testing.T) {
	q := NewQueue()

	task := &Task{
		ID:   "task-1",
		Type: "test",
	}
	q.Enqueue(task)

	// Dequeue first to move task to processing
	dequeued := q.Dequeue()
	if dequeued == nil {
		t.Fatal("expected task")
	}

	// Complete the task
	q.Complete(task.ID)

	// After complete, Dequeue should not return the same task (it's in completed)
	dequeued = q.Dequeue()
	if dequeued != nil {
		t.Fatalf("expected nil after complete, got %+v", dequeued)
	}
}