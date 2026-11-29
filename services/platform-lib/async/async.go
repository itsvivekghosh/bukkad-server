package async

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"
)

// AsyncConfig holds async task configuration.
type AsyncConfig struct {
	CorePoolSize      int           `mapstructure:"core-pool-size"`
	MaxPoolSize       int           `mapstructure:"max-pool-size"`
	QueueCapacity     int           `mapstructure:"queue-capacity"`
	KeepAliveTime     time.Duration `mapstructure:"keep-alive-time"`
	AllowCoreThreadTimeout bool     `mapstructure:"allow-core-thread-timeout"`
	ThreadNamePrefix  string        `mapstructure:"thread-name-prefix"`
	RejectedExecutionHandler string  `mapstructure:"rejected-execution-handler"`
}

func NewAsyncConfig() *AsyncConfig {
	return &AsyncConfig{
		CorePoolSize:       10,
		MaxPoolSize:        50,
		QueueCapacity:      1000,
		KeepAliveTime:      60 * time.Second,
		ThreadNamePrefix:   "bhukkad-async-",
	}
}

// Task represents an async task.
type Task func(ctx context.Context) error

// Pool manages a pool of workers for async tasks.
type Pool struct {
	mu           sync.Mutex
	maxWorkers   int
	taskQueue    chan Task
	activeTasks  int32
	completedTasks int64
	failedTasks  int64
	stopCh       chan struct{}
	shutdownOnce sync.Once
	wg           sync.WaitGroup
	shutdownCh   chan struct{}
}

func NewPool(config *AsyncConfig) *Pool {
	if config == nil {
		config = NewAsyncConfig()
	}
	p := &Pool{
		maxWorkers: config.MaxPoolSize,
		taskQueue:  make(chan Task, config.QueueCapacity),
		stopCh:     make(chan struct{}),
		shutdownCh: make(chan struct{}),
	}
	for i := 0; i < config.CorePoolSize; i++ {
		p.startWorker(config.ThreadNamePrefix)
	}
	return p
}

func (p *Pool) startWorker(prefix string) {
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		for {
			select {
			case task, ok := <-p.taskQueue:
				if !ok {
					return
				}
				atomic.AddInt32(&p.activeTasks, 1)

				func() {
					defer func() {
						if r := recover(); r != nil {
							// Log panic but continue
						}
					}()
					ctx := context.Background()
					if err := task(ctx); err != nil {
						atomic.AddInt64(&p.failedTasks, 1)
					} else {
						atomic.AddInt64(&p.completedTasks, 1)
					}
				}()

				atomic.AddInt32(&p.activeTasks, -1)
			case <-p.stopCh:
				return
			}
		}
	}()
}

func (p *Pool) Submit(ctx context.Context, task Task) error {
	// Check context before submitting
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	select {
	case p.taskQueue <- task:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-p.stopCh:
		return ErrPoolStopped
	}
}

func (p *Pool) SubmitWithTimeout(task Task, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return p.Submit(ctx, task)
}

func (p *Pool) GetActiveTasks() int {
	return int(atomic.LoadInt32(&p.activeTasks))
}

func (p *Pool) GetCompletedTasks() int64 {
	return atomic.LoadInt64(&p.completedTasks)
}

func (p *Pool) GetFailedTasks() int64 {
	return atomic.LoadInt64(&p.failedTasks)
}

func (p *Pool) GetQueueSize() int {
	return len(p.taskQueue)
}

func (p *Pool) Shutdown(ctx context.Context) error {
	var err error
	p.shutdownOnce.Do(func() {
		close(p.stopCh)
		done := make(chan struct{})
		go func() {
			p.wg.Wait()
			close(done)
		}()
		select {
		case <-done:
			err = nil
		case <-ctx.Done():
			err = ctx.Err()
		}
		close(p.shutdownCh)
	})
	return err
}

func (p *Pool) IsShutdown() bool {
	select {
	case <-p.shutdownCh:
		return true
	default:
		return false
	}
}

var ErrPoolStopped = errors.New("pool is stopped")
