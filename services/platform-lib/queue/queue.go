package queue

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Task represents a queue task.
type Task struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	Payload   map[string]interface{} `json:"payload"`
	Priority  int                    `json:"priority"`
	Attempts  int                    `json:"attempts"`
	MaxRetries int                   `json:"max_retries"`
	CreatedAt time.Time             `json:"created_at"`
	RunAt     time.Time             `json:"run_at"`
}

// Handler is a task handler.
type Handler interface {
	Handle(ctx context.Context, task *Task) error
}

// HandlerFunc is a function-based handler.
type HandlerFunc func(ctx context.Context, task *Task) error

func (f HandlerFunc) Handle(ctx context.Context, task *Task) error {
	return f(ctx, task)
}

// Queue is a task queue.
type Queue struct {
	mu         sync.RWMutex
	pending    []*Task
	processing map[string]*Task
	completed  map[string]*Task
	handlers   map[string]Handler
	stopCh     chan struct{}
	wg         sync.WaitGroup
}

// NewQueue creates a new queue.
func NewQueue() *Queue {
	return &Queue{
		pending:    make([]*Task, 0),
		processing: make(map[string]*Task),
		completed:  make(map[string]*Task),
		handlers:   make(map[string]Handler),
		stopCh:     make(chan struct{}),
	}
}

// RegisterHandler registers a handler for a task type.
func (q *Queue) RegisterHandler(taskType string, handler Handler) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.handlers[taskType] = handler
}

// Enqueue adds a task to the queue.
func (q *Queue) Enqueue(task *Task) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if task.ID == "" {
		task.ID = generateID()
	}
	if task.CreatedAt.IsZero() {
		task.CreatedAt = time.Now()
	}
	if task.RunAt.IsZero() {
		task.RunAt = time.Now()
	}

	q.pending = append(q.pending, task)
}

// Dequeue removes and returns the next task.
func (q *Queue) Dequeue() *Task {
	q.mu.Lock()
	defer q.mu.Unlock()

	if len(q.pending) == 0 {
		return nil
	}

	task := q.pending[0]
	q.pending = q.pending[1:]
	q.processing[task.ID] = task
	return task
}

// Complete marks a task as completed.
func (q *Queue) Complete(id string) {
	q.mu.Lock()
	defer q.mu.Unlock()

	if task, ok := q.processing[id]; ok {
		delete(q.processing, id)
		q.completed[id] = task
	}
}

// Retry re-queues a failed task.
func (q *Queue) Retry(task *Task, err error) {
	task.Attempts++
	if task.Attempts >= task.MaxRetries {
		return
	}
	task.RunAt = time.Now().Add(time.Duration(task.Attempts) * time.Minute)
	q.Enqueue(task)
}

// Start starts the queue processor.
func (q *Queue) Start(ctx context.Context) {
	q.wg.Add(1)
	go func() {
		defer q.wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case <-q.stopCh:
				return
			default:
				task := q.Dequeue()
				if task == nil {
					time.Sleep(100 * time.Millisecond)
					continue
				}
				handler := q.handlers[task.Type]
				if handler == nil {
					q.Complete(task.ID)
					continue
				}
				if err := handler.Handle(context.Background(), task); err != nil {
					q.Retry(task, err)
				} else {
					q.Complete(task.ID)
				}
			}
		}
	}()
}

// Stop stops the queue processor.
func (q *Queue) Stop() {
	close(q.stopCh)
	q.wg.Wait()
}

// Stats returns queue statistics.
func (q *Queue) Stats() map[string]int {
	q.mu.RLock()
	defer q.mu.RUnlock()

	return map[string]int{
		"pending":   len(q.pending),
		"processing": len(q.processing),
		"completed": len(q.completed),
	}
}

// StatsData is detailed queue statistics.
type StatsData struct {
	Pending   int `json:"pending"`
	Processing int `json:"processing"`
	Completed int `json:"completed"`
}

func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}