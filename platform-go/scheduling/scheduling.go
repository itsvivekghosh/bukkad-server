package scheduling

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Job struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Schedule    string                 `json:"schedule"` // Cron expression
	Payload     map[string]interface{} `json:"payload"`
	Enabled     bool                   `json:"enabled"`
	Timeout     time.Duration          `json:"timeout"`
	Retries     int                    `json:"retries"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
	LastRun     *time.Time             `json:"last_run,omitempty"`
	NextRun     *time.Time             `json:"next_run,omitempty"`
}

type JobHandler func(ctx context.Context, payload map[string]interface{}) error

type Scheduler interface {
	Schedule(job *Job, handler JobHandler) error
	Unschedule(jobID string) error
	GetJob(jobID string) (*Job, error)
	ListJobs() []*Job
	Start(ctx context.Context) error
	Stop() error
}

type JobScheduler struct {
	jobs     map[string]*Job
	handlers map[string]JobHandler
	mu       sync.RWMutex
	stopCh   chan struct{}
	wg       sync.WaitGroup
}

func NewJobScheduler() *JobScheduler {
	return &JobScheduler{
		jobs:     make(map[string]*Job),
		handlers: make(map[string]JobHandler),
		stopCh:   make(chan struct{}),
	}
}

func (s *JobScheduler) Schedule(job *Job, handler JobHandler) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if job.ID == "" {
		job.ID = uuid.New().String()
	}
	job.CreatedAt = time.Now().UTC()
	job.UpdatedAt = time.Now().UTC()

	if job.Schedule == "" {
		return fmt.Errorf("schedule is required")
	}

	nextRun, err := s.calculateNextRun(job.Schedule)
	if err != nil {
		return fmt.Errorf("invalid schedule: %w", err)
	}
	job.NextRun = &nextRun

	s.jobs[job.ID] = job
	s.handlers[job.ID] = handler
	return nil
}

func (s *JobScheduler) Unschedule(jobID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.jobs[jobID]; !ok {
		return fmt.Errorf("job not found: %s", jobID)
	}

	delete(s.jobs, jobID)
	delete(s.handlers, jobID)
	return nil
}

func (s *JobScheduler) GetJob(jobID string) (*Job, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	job, ok := s.jobs[jobID]
	if !ok {
		return nil, fmt.Errorf("job not found: %s", jobID)
	}
	return job, nil
}

func (s *JobScheduler) ListJobs() []*Job {
	s.mu.RLock()
	defer s.mu.RUnlock()

	jobs := make([]*Job, 0, len(s.jobs))
	for _, job := range s.jobs {
		jobs = append(jobs, job)
	}
	return jobs
}

func (s *JobScheduler) Start(ctx context.Context) error {
	s.wg.Add(1)
	go s.run(ctx)
	return nil
}

func (s *JobScheduler) Stop() error {
	close(s.stopCh)
	s.wg.Wait()
	return nil
}

func (s *JobScheduler) run(ctx context.Context) {
	defer s.wg.Done()

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stopCh:
			return
		case <-ticker.C:
			s.checkJobs(ctx)
		}
	}
}

func (s *JobScheduler) checkJobs(ctx context.Context) {
	s.mu.RLock()
	jobs := make([]*Job, 0, len(s.jobs))
	for _, job := range s.jobs {
		if job.Enabled && job.NextRun != nil && time.Now().UTC().After(*job.NextRun) {
			jobs = append(jobs, job)
		}
	}
	s.mu.RUnlock()

	for _, job := range jobs {
		s.executeJob(ctx, job)
	}
}

func (s *JobScheduler) executeJob(ctx context.Context, job *Job) {
	s.mu.RLock()
	handler, ok := s.handlers[job.ID]
	s.mu.RUnlock()

	if !ok {
		return
	}

	now := time.Now().UTC()
	job.LastRun = &now
	nextRun, err := s.calculateNextRun(job.Schedule)
	if err == nil {
		job.NextRun = &nextRun
	}
	job.UpdatedAt = time.Now().UTC()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), job.Timeout)
		defer cancel()

		err := handler(ctx, job.Payload)
		if err != nil {
			// Log error
		}
	}()
}

func (s *JobScheduler) calculateNextRun(schedule string) (time.Time, error) {
	// Simplified cron parsing - in production use a proper cron library
	// This is a placeholder implementation
	return time.Now().Add(time.Minute), nil
}

type CronJob struct {
	Job
	CronExpr string
}

type CronScheduler struct {
	jobs    map[string]*CronJob
	mu      sync.RWMutex
	stopCh  chan struct{}
	wg      sync.WaitGroup
}

func NewCronScheduler() *CronScheduler {
	return &CronScheduler{
		jobs:     make(map[string]*CronJob),
		stopCh:   make(chan struct{}),
	}
}

func (s *CronScheduler) AddJob(job *CronJob) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if job.ID == "" {
		job.ID = uuid.New().String()
	}
	job.CreatedAt = time.Now().UTC()
	job.UpdatedAt = time.Now().UTC()

	s.jobs[job.ID] = job
	return nil
}

func (s *CronScheduler) RemoveJob(jobID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.jobs[jobID]; !ok {
		return fmt.Errorf("job not found: %s", jobID)
	}

	delete(s.jobs, jobID)
	return nil
}

func (s *CronScheduler) GetJob(jobID string) (*CronJob, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	job, ok := s.jobs[jobID]
	if !ok {
		return nil, fmt.Errorf("job not found: %s", jobID)
	}
	return job, nil
}

func (s *CronScheduler) ListJobs() []*CronJob {
	s.mu.RLock()
	defer s.mu.RUnlock()

	jobs := make([]*CronJob, 0, len(s.jobs))
	for _, job := range s.jobs {
		jobs = append(jobs, job)
	}
	return jobs
}

func (s *CronScheduler) Start(ctx context.Context) error {
	s.wg.Add(1)
	go s.run(ctx)
	return nil
}

func (s *CronScheduler) Stop() error {
	close(s.stopCh)
	s.wg.Wait()
	return nil
}

func (s *CronScheduler) run(ctx context.Context) {
	defer s.wg.Done()

	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stopCh:
			return
		case <-ticker.C:
			s.checkJobs(ctx)
		}
	}
}

func (s *CronScheduler) checkJobs(ctx context.Context) {
	s.mu.RLock()
	jobs := make([]*CronJob, 0, len(s.jobs))
	for _, job := range s.jobs {
		if job.Enabled && s.shouldRun(job.CronExpr) {
			jobs = append(jobs, job)
		}
	}
	s.mu.RUnlock()

	for _, job := range jobs {
		s.executeJob(ctx, job)
	}
}

func (s *CronScheduler) shouldRun(cronExpr string) bool {
	// Simplified - in production use a proper cron library
	return true
}

func (s *CronScheduler) executeJob(ctx context.Context, job *CronJob) {
	// Execute job handler
}

type IntervalJob struct {
	Job
	Interval time.Duration
}

type IntervalScheduler struct {
	jobs     map[string]*IntervalJob
	handlers map[string]JobHandler
	mu       sync.RWMutex
	stopCh   chan struct{}
	wg       sync.WaitGroup
}

func NewIntervalScheduler() *IntervalScheduler {
	return &IntervalScheduler{
		jobs:     make(map[string]*IntervalJob),
		handlers: make(map[string]JobHandler),
		stopCh:   make(chan struct{}),
	}
}

func (s *IntervalScheduler) Schedule(job *IntervalJob, handler JobHandler) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if job.ID == "" {
		job.ID = uuid.New().String()
	}
	job.CreatedAt = time.Now().UTC()
	job.UpdatedAt = time.Now().UTC()

	s.jobs[job.ID] = job
	s.handlers[job.ID] = handler
	return nil
}

func (s *IntervalScheduler) Unschedule(jobID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.jobs[jobID]; !ok {
		return fmt.Errorf("job not found: %s", jobID)
	}

	delete(s.jobs, jobID)
	delete(s.handlers, jobID)
	return nil
}

func (s *IntervalScheduler) Start(ctx context.Context) error {
	s.wg.Add(1)
	go s.run(ctx)
	return nil
}

func (s *IntervalScheduler) Stop() error {
	close(s.stopCh)
	s.wg.Wait()
	return nil
}

func (s *IntervalScheduler) run(ctx context.Context) {
	defer s.wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stopCh:
			return
		default:
			s.checkJobs(ctx)
			time.Sleep(time.Second)
		}
	}
}

func (s *IntervalScheduler) checkJobs(ctx context.Context) {
	s.mu.RLock()
	jobs := make([]*IntervalJob, 0, len(s.jobs))
	for _, job := range s.jobs {
		if job.Enabled && job.NextRun != nil && time.Now().UTC().After(*job.NextRun) {
			jobs = append(jobs, job)
		}
	}
	s.mu.RUnlock()

	for _, job := range jobs {
		s.executeJob(ctx, job)
	}
}

func (s *IntervalScheduler) executeJob(ctx context.Context, job *IntervalJob) {
	s.mu.RLock()
	handler, ok := s.handlers[job.ID]
	s.mu.RUnlock()

	if !ok {
		return
	}

	now := time.Now().UTC()
	job.LastRun = &now
	nextRun := now.Add(job.Interval)
	job.NextRun = &nextRun
	job.UpdatedAt = time.Now().UTC()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), job.Timeout)
		defer cancel()

		err := handler(ctx, job.Payload)
		if err != nil {
			// Log error
		}
	}()
}