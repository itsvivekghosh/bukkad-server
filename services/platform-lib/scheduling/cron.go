package scheduling

import (
	"context"
	"sync"
	"time"
)

// SchedulerLockConfig holds scheduler lock configuration.
type SchedulerLockConfig struct {
	LockTTL       time.Duration `json:"lock_ttl" yaml:"lock_ttl"`
	LockRetryDelay time.Duration `json:"lock_retry_delay" yaml:"lock_retry_delay"`
	LockRetryCount int          `json:"lock_retry_count" yaml:"lock_retry_count"`
	LockPrefix    string        `json:"lock_prefix" yaml:"lock_prefix"`
}

func NewSchedulerLockConfig() *SchedulerLockConfig {
	return &SchedulerLockConfig{
		LockTTL:        5 * time.Minute,
		LockRetryDelay: 1 * time.Second,
		LockRetryCount: 5,
		LockPrefix:     "bhukkad:scheduler:lock:",
	}
}

// SchedulerTask represents a scheduled task.
type SchedulerTask struct {
	ID       string            `json:"id" yaml:"id"`
	Name     string            `json:"name" yaml:"name"`
	Cron     string            `json:"cron" yaml:"cron"`
	Handler  func(ctx context.Context) error `json:"-" yaml:"-"`
	Enabled  bool              `json:"enabled" yaml:"enabled"`
}

// Scheduler manages scheduled tasks.
type Scheduler struct {
	mu        sync.RWMutex
	tasks     map[string]*SchedulerTask
	running   bool
	stop      chan struct{}
	tickInterval time.Duration
}

func NewScheduler() *Scheduler {
	return &Scheduler{
		tasks:       make(map[string]*SchedulerTask),
		stop:        make(chan struct{}),
		tickInterval: 500 * time.Millisecond,
	}
}

// WithTickInterval sets the tick interval for the scheduler (for testing).
func (s *Scheduler) WithTickInterval(interval time.Duration) *Scheduler {
	s.tickInterval = interval
	return s
}

func (s *Scheduler) RegisterTask(task *SchedulerTask) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tasks[task.ID] = task
}

func (s *Scheduler) GetTask(id string) (*SchedulerTask, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.tasks[id]
	return t, ok
}

func (s *Scheduler) RemoveTask(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.tasks, id)
}

func (s *Scheduler) TaskCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.tasks)
}

func (s *Scheduler) Start(ctx context.Context) error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return nil
	}
	s.running = true
	s.stop = make(chan struct{})
	s.mu.Unlock()

	go func() {
		ticker := time.NewTicker(s.tickInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-s.stop:
				return
			case <-ticker.C:
				s.runDue(ctx)
			}
		}
	}()
	return nil
}

func (s *Scheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		close(s.stop)
		s.running = false
	}
}

func (s *Scheduler) runDue(ctx context.Context) {
	s.mu.Lock()
	tasks := make([]*SchedulerTask, 0, len(s.tasks))
	for _, t := range s.tasks {
		if t.Enabled {
			tasks = append(tasks, t)
		}
	}
	s.mu.Unlock()

	for _, t := range tasks {
		go func(task *SchedulerTask) {
			if err := task.Handler(ctx); err != nil {
				// In production, log error
			}
		}(t)
	}
}

// CronJob represents a scheduled job.
type CronJob struct {
	ID       string
	Schedule string // cron expression
	Handler  func(ctx context.Context) error
	NextRun  time.Time
	Active   bool
}

// Cron manages scheduled jobs.
type Cron struct {
	mu    sync.Mutex
	jobs  map[string]*CronJob
	stop  chan struct{}
}

func NewCron() *Cron {
	return &Cron{
		jobs: make(map[string]*CronJob),
		stop: make(chan struct{}),
	}
}

func (c *Cron) Register(job CronJob) {
	c.mu.Lock()
	defer c.mu.Unlock()
	job.Active = true
	c.jobs[job.ID] = &job
}

func (c *Cron) Unregister(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.jobs, id)
}

func (c *Cron) Start(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-c.stop:
				return
			case <-ticker.C:
				c.runDue(ctx)
			}
		}
	}()
}

func (c *Cron) Stop() {
	close(c.stop)
}

func (c *Cron) runDue(ctx context.Context) {
	c.mu.Lock()
	jobs := make([]*CronJob, 0, len(c.jobs))
	for _, j := range c.jobs {
		if j.Active && !j.NextRun.IsZero() && j.NextRun.Before(time.Now()) {
			jobs = append(jobs, j)
		}
	}
	c.mu.Unlock()

	for _, j := range jobs {
		go func(job *CronJob) {
			if err := job.Handler(ctx); err != nil {
				// In production, log error
			}
		}(j)
	}
}
