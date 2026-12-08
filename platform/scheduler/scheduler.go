package scheduler

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// Task represents a scheduled task
type Task struct {
	Name        string
	Schedule    string        // Cron expression or interval
	Interval    time.Duration // For interval-based scheduling
	CronExpr    string        // Cron expression (takes precedence over Interval)
	Handler     func(ctx context.Context) error
	Timeout     time.Duration
	MaxRetries  int
	RetryDelay  time.Duration
	LockName    string        // Distributed lock name (optional)
	LockTTL     time.Duration // Lock TTL
	Enabled     bool
	RunOnStart  bool          // Run immediately on startup
	Tags        map[string]string
}

// TaskResult represents the result of a task execution
type TaskResult struct {
	TaskName    string
	StartTime   time.Time
	EndTime     time.Time
	Duration    time.Duration
	Error       error
	Retries     int
	Skipped     bool // True if task was skipped due to lock
	LockAcquired bool
}

// TaskListener defines callbacks for task lifecycle events
type TaskListener interface {
	OnTaskStart(ctx context.Context, task *Task)
	OnTaskComplete(ctx context.Context, result *TaskResult)
	OnTaskError(ctx context.Context, task *Task, err error)
	OnTaskSkipped(ctx context.Context, task *Task, reason string)
}

// DistributedLock implements a Redis-based distributed lock
type DistributedLock struct {
	client *redis.Client
	name   string
	ttl    time.Duration
	value  string
	mu     sync.Mutex
	held   bool
}

// NewDistributedLock creates a new distributed lock
func NewDistributedLock(client *redis.Client, name string, ttl time.Duration) *DistributedLock {
	return &DistributedLock{
		client: client,
		name:   "lock:" + name,
		ttl:    ttl,
		value:  fmt.Sprintf("%d-%s", time.Now().UnixNano(), randomString(8)),
	}
}

// TryAcquire attempts to acquire the lock without blocking
func (l *DistributedLock) TryAcquire(ctx context.Context) (bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.held {
		return true, nil
	}

	acquired, err := l.client.SetNX(ctx, l.name, l.value, l.ttl).Result()
	if err != nil {
		return false, err
	}

	if acquired {
		l.held = true
		// Start keep-alive goroutine
		go l.keepAlive(ctx)
	}

	return acquired, nil
}

// Acquire blocks until the lock is acquired or context is cancelled
func (l *DistributedLock) Acquire(ctx context.Context) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.held {
		return nil
	}

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		acquired, err := l.client.SetNX(ctx, l.name, l.value, l.ttl).Result()
		if err != nil {
			return err
		}

		if acquired {
			l.held = true
			go l.keepAlive(ctx)
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

// Release releases the lock
func (l *DistributedLock) Release(ctx context.Context) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if !l.held {
		return nil
	}

	// Use Lua script to safely release only if we own the lock
	script := redis.NewScript(`
		if redis.call("get", KEYS[1]) == ARGV[1] then
			return redis.call("del", KEYS[1])
		else
			return 0
		end
	`)

	_, err := script.Run(ctx, l.client, []string{l.name}, l.value).Result()
	l.held = false
	return err
}

// IsHeld returns whether the lock is currently held
func (l *DistributedLock) IsHeld() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.held
}

func (l *DistributedLock) keepAlive(ctx context.Context) {
	ticker := time.NewTicker(l.ttl / 3)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			l.mu.Lock()
			if !l.held {
				l.mu.Unlock()
				return
			}
			// Extend TTL
			l.client.Expire(ctx, l.name, l.ttl)
			l.mu.Unlock()
		}
	}
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
		time.Sleep(1 * time.Nanosecond)
	}
	return string(b)
}

// Scheduler manages scheduled tasks with distributed locking and cron support
type Scheduler struct {
	tasks      map[string]*Task
	cron       *cron.Cron
	lockClient *redis.Client
	listeners  []TaskListener
	mu         sync.RWMutex
	running    bool
	stopCh     chan struct{}
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
	logger     *zap.Logger
}

// SchedulerConfig holds scheduler configuration
type SchedulerConfig struct {
	LockClient *redis.Client
	Logger     *zap.Logger
	Timezone   *time.Location
}

// NewScheduler creates a new scheduler
func NewScheduler(cfg SchedulerConfig) *Scheduler {
	if cfg.Logger == nil {
		cfg.Logger = zap.L().Named("scheduler")
	}
	if cfg.Timezone == nil {
		cfg.Timezone = time.UTC
	}

	c := cron.New(
		cron.WithLocation(cfg.Timezone),
		cron.WithSeconds(),
		cron.WithChain(cron.Recover(cron.DefaultLogger)),
	)

	return &Scheduler{
		tasks:      make(map[string]*Task),
		cron:       c,
		lockClient: cfg.LockClient,
		listeners:  make([]TaskListener, 0),
		stopCh:     make(chan struct{}),
		logger:     cfg.Logger,
	}
}

// AddTask adds a task to the scheduler
func (s *Scheduler) AddTask(task *Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if task.Name == "" {
		return fmt.Errorf("task name is required")
	}

	if task.Handler == nil {
		return fmt.Errorf("task handler is required")
	}

	if _, exists := s.tasks[task.Name]; exists {
		return fmt.Errorf("task %s already exists", task.Name)
	}

	// Set defaults
	if task.Timeout == 0 {
		task.Timeout = 5 * time.Minute
	}
	if task.MaxRetries == 0 {
		task.MaxRetries = 3
	}
	if task.RetryDelay == 0 {
		task.RetryDelay = 1 * time.Second
	}
	if task.LockTTL == 0 {
		task.LockTTL = 30 * time.Second
	}
	if !task.Enabled {
		task.Enabled = true // Default to enabled
	}

	s.tasks[task.Name] = task
	s.logger.Info("Task added", zap.String("name", task.Name), zap.String("schedule", task.Schedule), zap.String("cron", task.CronExpr))
	return nil
}

// RemoveTask removes a task from the scheduler
func (s *Scheduler) RemoveTask(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[name]; !exists {
		return fmt.Errorf("task %s not found", name)
	}

	// Remove from cron
	s.cron.Remove(cron.EntryID(s.tasks[name].Hash()))
	delete(s.tasks, name)
	s.logger.Info("Task removed", zap.String("name", name))
	return nil
}

// AddListener adds a task listener
func (s *Scheduler) AddListener(listener TaskListener) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.listeners = append(s.listeners, listener)
}

// Start starts the scheduler
func (s *Scheduler) Start(ctx context.Context) error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return nil
	}
	s.running = true
	s.stopCh = make(chan struct{})
	// Create a cancellable context for cron-scheduled tasks
	s.ctx, s.cancel = context.WithCancel(ctx)
	s.mu.Unlock()

	s.mu.RLock()
	tasks := make([]*Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		if task.Enabled {
			tasks = append(tasks, task)
		}
	}
	s.mu.RUnlock()

	// Schedule tasks
	for _, task := range tasks {
		hasSchedule := task.CronExpr != "" || task.Schedule != "" || task.Interval > 0
		
		if hasSchedule {
			if err := s.scheduleTask(task); err != nil {
				s.logger.Error("Failed to schedule task", zap.Error(err), zap.String("name", task.Name))
				continue
			}
		}

		// Run on start if configured (works with or without schedule)
		if task.RunOnStart {
			s.wg.Add(1)
			go s.executeTask(s.ctx, task)
		}
	}

	s.cron.Start()
	s.logger.Info("Scheduler started", zap.Int("tasks", len(tasks)))
	return nil
}

// Stop stops the scheduler
func (s *Scheduler) Stop() error {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return nil
	}
	s.running = false
	close(s.stopCh)
	// Cancel the context to stop any running cron-scheduled tasks
	if s.cancel != nil {
		s.cancel()
	}
	s.mu.Unlock()

	s.cron.Stop()
	s.wg.Wait()
	s.logger.Info("Scheduler stopped")
	return nil
}

// IsRunning returns whether the scheduler is running
func (s *Scheduler) IsRunning() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.running
}

// GetTask returns a task by name
func (s *Scheduler) GetTask(name string) (*Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	task, ok := s.tasks[name]
	return task, ok
}

// ListTasks returns all tasks
func (s *Scheduler) ListTasks() []*Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tasks := make([]*Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		tasks = append(tasks, task)
	}
	return tasks
}

// scheduleTask schedules a task using cron or interval
func (s *Scheduler) scheduleTask(task *Task) error {
	var schedule string

	if task.CronExpr != "" {
		schedule = task.CronExpr
	} else if task.Schedule != "" {
		schedule = task.Schedule
	} else if task.Interval > 0 {
		// Convert interval to cron expression (every N seconds)
		schedule = fmt.Sprintf("@every %s", task.Interval)
	} else {
		return fmt.Errorf("task %s has no schedule", task.Name)
	}

	entryID, err := s.cron.AddFunc(schedule, func() {
		s.mu.RLock()
		ctx := s.ctx
		running := s.running
		s.mu.RUnlock()
		if ctx != nil && running {
			s.wg.Add(1)
			s.executeTask(ctx, task)
		}
	})
	if err != nil {
		return err
	}

	// Store entry ID in task for removal
	// Note: We'd need to add an EntryID field to Task
	s.logger.Debug("Task scheduled", zap.String("name", task.Name), zap.String("schedule", schedule), zap.Int("entry_id", int(entryID)))
	return nil
}

// executeTask executes a task with distributed locking and retries
func (s *Scheduler) executeTask(ctx context.Context, task *Task) {
	defer s.wg.Done()

	s.mu.RLock()
	listeners := make([]TaskListener, len(s.listeners))
	copy(listeners, s.listeners)
	s.mu.RUnlock()

	// Notify start
	for _, l := range listeners {
		l.OnTaskStart(ctx, task)
	}

	result := &TaskResult{
		TaskName:  task.Name,
		StartTime: time.Now(),
	}

	// Acquire distributed lock if configured
	var lock *DistributedLock
	if task.LockName != "" && s.lockClient != nil {
		lock = NewDistributedLock(s.lockClient, task.LockName, task.LockTTL)
		acquired, err := lock.TryAcquire(ctx)
		result.LockAcquired = acquired
		if err != nil {
			result.Error = fmt.Errorf("lock error: %w", err)
			result.EndTime = time.Now()
			result.Duration = result.EndTime.Sub(result.StartTime)
			for _, l := range listeners {
				l.OnTaskError(ctx, task, result.Error)
			}
			s.logger.Error("Task lock error", zap.Error(result.Error), zap.String("name", task.Name))
			return
		}

		if !acquired {
			result.Skipped = true
			result.EndTime = time.Now()
			result.Duration = result.EndTime.Sub(result.StartTime)
			for _, l := range listeners {
				l.OnTaskSkipped(ctx, task, "lock not acquired")
			}
			s.logger.Info("Task skipped - lock not acquired", zap.String("name", task.Name))
			return
		}
		defer lock.Release(ctx)
	}

	// Execute with retries
	var lastErr error
	for attempt := 0; attempt <= task.MaxRetries; attempt++ {
		result.Retries = attempt

		execCtx, cancel := context.WithTimeout(ctx, task.Timeout)
		err := task.Handler(execCtx)
		cancel()

		if err == nil {
			// Success
			result.EndTime = time.Now()
			result.Duration = result.EndTime.Sub(result.StartTime)
			for _, l := range listeners {
				l.OnTaskComplete(ctx, result)
			}
			s.logger.Info("Task completed", zap.String("name", task.Name), zap.Duration("duration", result.Duration), zap.Int("retries", attempt))
			return
		}

		lastErr = err
		s.logger.Warn("Task attempt failed", zap.Error(err), zap.String("name", task.Name), zap.Int("attempt", attempt+1), zap.Int("max_retries", task.MaxRetries))

		if attempt < task.MaxRetries {
			select {
			case <-ctx.Done():
				result.Error = ctx.Err()
				result.EndTime = time.Now()
				result.Duration = result.EndTime.Sub(result.StartTime)
				for _, l := range listeners {
					l.OnTaskError(ctx, task, result.Error)
				}
				return
			case <-time.After(task.RetryDelay):
			}
		}
	}

	// All retries failed
	result.Error = fmt.Errorf("max retries exceeded: %w", lastErr)
	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)
	for _, l := range listeners {
		l.OnTaskError(ctx, task, result.Error)
	}
	s.logger.Error("Task failed after retries", zap.Error(result.Error), zap.String("name", task.Name), zap.Int("retries", task.MaxRetries))
}

// RunTaskNow runs a task immediately (outside of schedule)
func (s *Scheduler) RunTaskNow(ctx context.Context, name string) error {
	s.mu.RLock()
	task, ok := s.tasks[name]
	s.mu.RUnlock()

	if !ok {
		return fmt.Errorf("task %s not found", name)
	}

	s.wg.Add(1)
	go s.executeTask(ctx, task)
	return nil
}

// EnableTask enables a task
func (s *Scheduler) EnableTask(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, ok := s.tasks[name]
	if !ok {
		return fmt.Errorf("task %s not found", name)
	}

	if task.Enabled {
		return nil
	}

	task.Enabled = true
	return s.scheduleTask(task)
}

// DisableTask disables a task
func (s *Scheduler) DisableTask(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, ok := s.tasks[name]
	if !ok {
		return fmt.Errorf("task %s not found", name)
	}

	if !task.Enabled {
		return nil
	}

	task.Enabled = false
	s.cron.Remove(cron.EntryID(task.Hash()))
	return nil
}

// DefaultTaskListener provides a default no-op implementation
type DefaultTaskListener struct{}

func (d *DefaultTaskListener) OnTaskStart(ctx context.Context, task *Task)            {}
func (d *DefaultTaskListener) OnTaskComplete(ctx context.Context, result *TaskResult)  {}
func (d *DefaultTaskListener) OnTaskError(ctx context.Context, task *Task, err error)  {}
func (d *DefaultTaskListener) OnTaskSkipped(ctx context.Context, task *Task, reason string) {}

// Hash returns a hash for the task (used as cron entry ID)
func (t *Task) Hash() uint64 {
	h := uint64(0)
	for i := 0; i < len(t.Name); i++ {
		h = h*31 + uint64(t.Name[i])
	}
	return h
}
