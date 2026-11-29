package async

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Task struct {
	ID        uuid.UUID       `json:"id"`
	Name      string          `json:"name"`
	Handler   TaskHandler     `json:"-"`
	Payload   json.RawMessage `json:"payload"`
	Status    TaskStatus      `json:"status"`
	Result    json.RawMessage `json:"result,omitempty"`
	Error     string          `json:"error,omitempty"`
	Attempts  int             `json:"attempts"`
	MaxRetries int            `json:"max_retries"`
	CreatedAt time.Time       `json:"created_at"`
	StartedAt *time.Time      `json:"started_at,omitempty"`
	CompletedAt *time.Time    `json:"completed_at,omitempty"`
	Timeout   time.Duration   `json:"timeout"`
}

type TaskHandler func(ctx context.Context, payload json.RawMessage) (interface{}, error)

type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "PENDING"
	TaskStatusRunning   TaskStatus = "RUNNING"
	TaskStatusCompleted TaskStatus = "COMPLETED"
	TaskStatusFailed    TaskStatus = "FAILED"
	TaskStatusCancelled TaskStatus = "CANCELLED"
)

type Queue struct {
	tasks    map[uuid.UUID]*Task
	workers  int
	queue    chan *Task
	mu       sync.RWMutex
	wg       sync.WaitGroup
	stopCh   chan struct{}
	handlers map[string]TaskHandler
}

func NewQueue(workers int, bufferSize int) *Queue {
	if bufferSize <= 0 {
		bufferSize = 100
	}
	return &Queue{
		tasks:    make(map[uuid.UUID]*Task),
		workers:  workers,
		queue:    make(chan *Task, bufferSize),
		stopCh:   make(chan struct{}),
		handlers: make(map[string]TaskHandler),
	}
}

func (q *Queue) Register(name string, handler TaskHandler) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.handlers[name] = handler
}

func (q *Queue) Enqueue(task *Task) error {
	if task.ID == uuid.Nil {
		task.ID = uuid.New()
	}
	task.Status = TaskStatusPending
	task.CreatedAt = time.Now()
	task.MaxRetries = 3

	q.mu.Lock()
	q.tasks[task.ID] = task
	q.mu.Unlock()

	q.queue <- task
	return nil
}

func (q *Queue) Start(ctx context.Context) {
	for i := 0; i < q.workers; i++ {
		q.wg.Add(1)
		go q.worker(ctx, i)
	}
}

func (q *Queue) Stop() {
	close(q.stopCh)
	q.wg.Wait()
}

func (q *Queue) worker(ctx context.Context, workerID int) {
	defer q.wg.Done()

	for {
		select {
		case task := <-q.queue:
			q.executeTask(ctx, task)
		case <-q.stopCh:
			return
		case <-ctx.Done():
			return
		}
	}
}

func (q *Queue) executeTask(ctx context.Context, task *Task) {
	q.mu.Lock()
	task.Status = TaskStatusRunning
	now := time.Now()
	task.StartedAt = &now
	q.mu.Unlock()

	q.mu.RLock()
	handler, ok := q.handlers[task.Name]
	q.mu.RUnlock()

	if !ok {
		q.failTask(task, errors.New("task handler not found"))
		return
	}

	ctx, cancel := context.WithTimeout(ctx, task.Timeout)
	defer cancel()

	result, err := handler(ctx, task.Payload)
	if err != nil {
		if task.Attempts < task.MaxRetries {
			task.Attempts++
			q.retryTask(task, err)
			return
		}
		q.failTask(task, err)
		return
	}

	q.completeTask(task, result)
}

func (q *Queue) retryTask(task *Task, err error) {
	q.mu.Lock()
	task.Status = TaskStatusPending
	task.Error = err.Error()
	q.mu.Unlock()

	time.AfterFunc(time.Duration(task.Attempts)*time.Second, func() {
		q.queue <- task
	})
}

func (q *Queue) failTask(task *Task, err error) {
	q.mu.Lock()
	task.Status = TaskStatusFailed
	task.Error = err.Error()
	now := time.Now()
	task.CompletedAt = &now
	q.mu.Unlock()
}

func (q *Queue) completeTask(task *Task, result interface{}) {
	resultJSON, _ := json.Marshal(result)
	q.mu.Lock()
	task.Status = TaskStatusCompleted
	task.Result = resultJSON
	now := time.Now()
	task.CompletedAt = &now
	q.mu.Unlock()
}

func (q *Queue) GetTask(id uuid.UUID) (*Task, error) {
	q.mu.RLock()
	defer q.mu.RUnlock()

	task, ok := q.tasks[id]
	if !ok {
		return nil, errors.New("task not found")
	}
	return task, nil
}

func (q *Queue) GetTasks(status TaskStatus) []*Task {
	q.mu.RLock()
	defer q.mu.RUnlock()

	var result []*Task
	for _, task := range q.tasks {
		if task.Status == status {
			result = append(result, task)
		}
	}
	return result
}

func (q *Queue) DeleteTask(id uuid.UUID) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	delete(q.tasks, id)
	return nil
}

func (q *Queue) Clear(ctx context.Context) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.tasks = make(map[uuid.UUID]*Task)
	return nil
}

func (q *Queue) Close() error {
	q.Stop()
	return nil
}