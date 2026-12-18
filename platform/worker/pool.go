package worker

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bhukkad/platform/database/gormx/plugin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type Job func(ctx context.Context) error

type WorkerPool struct {
	name        string
	workers     int
	jobQueue    chan Job
	wg          sync.WaitGroup
	stopped     atomic.Bool
	activeJobs  atomic.Int64
	completed   atomic.Int64
	failed      atomic.Int64
	queueDepth  int
	logger      *zap.Logger
}

func NewWorkerPool(name string, workers, queueDepth int) *WorkerPool {
	if workers <= 0 {
		workers = runtime.NumCPU() * 2
	}
	if queueDepth <= 0 {
		queueDepth = workers * 100
	}

	return &WorkerPool{
		name:       name,
		workers:    workers,
		jobQueue:   make(chan Job, queueDepth),
		queueDepth: queueDepth,
		logger:     zap.L().Named("worker." + name),
	}
}

func (p *WorkerPool) Start(ctx context.Context) {
	for i := 0; i < p.workers; i++ {
		p.wg.Add(1)
		go p.worker(ctx, i)
	}
	p.logger.Info("worker pool started", zap.Int("workers", p.workers), zap.Int("queue_depth", p.queueDepth))
}

func (p *WorkerPool) worker(ctx context.Context, id int) {
	defer p.wg.Done()
	workerLogger := p.logger.With(zap.Int("worker_id", id))

	for {
		select {
		case <-ctx.Done():
			workerLogger.Info("worker stopped")
			return
		case job, ok := <-p.jobQueue:
			if !ok {
				workerLogger.Info("job queue closed")
				return
			}

			p.activeJobs.Add(1)
			start := time.Now()

			// Recover panics
			func() {
				defer func() {
					if r := recover(); r != nil {
						p.failed.Add(1)
						workerLogger.Error("job panic recovered", zap.Any("panic", r), zap.Stack("stack"))
					}
				}()

				if err := job(ctx); err != nil {
					p.failed.Add(1)
					workerLogger.Error("job failed", zap.Error(err), zap.Duration("duration", time.Since(start)))
				} else {
					p.completed.Add(1)
					workerLogger.Debug("job completed", zap.Duration("duration", time.Since(start)))
				}
			}()

			p.activeJobs.Add(-1)
		}
	}
}

func (p *WorkerPool) Submit(job Job) error {
	if p.stopped.Load() {
		return ErrPoolStopped
	}
	select {
	case p.jobQueue <- job:
		return nil
	default:
		return ErrQueueFull
	}
}

func (p *WorkerPool) SubmitWithTenant(ctx context.Context, tenantID uuid.UUID, job Job) error {
	// Wrap job with tenant context
	wrapped := func(ctx context.Context) error {
		ctx = plugin.WithTenantID(ctx, tenantID)
		return job(ctx)
	}
	return p.Submit(wrapped)
}

func (p *WorkerPool) SubmitWait(ctx context.Context, job Job) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case p.jobQueue <- job:
		return nil
	}
}

func (p *WorkerPool) Stop() {
	p.stopped.Store(true)
	close(p.jobQueue)
	p.wg.Wait()
	p.logger.Info("worker pool stopped",
		zap.Int64("completed", p.completed.Load()),
		zap.Int64("failed", p.failed.Load()))
}

func (p *WorkerPool) Stats() PoolStats {
	return PoolStats{
		Name:         p.name,
		Workers:      p.workers,
		QueueDepth:   p.queueDepth,
		ActiveJobs:   p.activeJobs.Load(),
		Completed:    p.completed.Load(),
		Failed:       p.failed.Load(),
		QueueLength:  len(p.jobQueue),
	}
}

type PoolStats struct {
	Name         string
	Workers      int
	QueueDepth   int
	ActiveJobs   int64
	Completed    int64
	Failed       int64
	QueueLength  int
}

var (
	ErrPoolStopped = fmt.Errorf("worker pool stopped")
	ErrQueueFull   = fmt.Errorf("worker pool queue full")
)