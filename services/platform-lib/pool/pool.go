package pool

import (
	"context"
	"sync"
	"time"
)

// PoolTuningConfig holds pool tuning configuration.
type PoolTuningConfig struct {
	MinIdle          int           `mapstructure:"min-idle"`
	MaxIdle          int           `mapstructure:"max-idle"`
	MaxTotal         int           `mapstructure:"max-total"`
	MinEvictableIdle time.Duration `mapstructure:"min-evictable-idle"`
	EvictionInterval time.Duration `mapstructure:"eviction-interval"`
	TestOnBorrow     bool          `mapstructure:"test-on-borrow"`
	TestOnReturn     bool          `mapstructure:"test-on-return"`
	TestWhileIdle    bool          `mapstructure:"test-while-idle"`
	BlockWhenExhausted bool        `mapstructure:"block-when-exhausted"`
	MaxWait          time.Duration `mapstructure:"max-wait"`
}

func NewPoolTuningConfig() *PoolTuningConfig {
	return &PoolTuningConfig{
		MinIdle:            5,
		MaxIdle:            20,
		MaxTotal:           50,
		MinEvictableIdle:   30 * time.Minute,
		EvictionInterval:   5 * time.Minute,
		TestOnBorrow:       true,
		TestOnReturn:       false,
		TestWhileIdle:      true,
		BlockWhenExhausted: true,
		MaxWait:            30 * time.Second,
	}
}

// PoolTuningProperties holds pool tuning properties for external configuration.
type PoolTuningProperties struct {
	Datasource *PoolTuningConfig `mapstructure:"datasource"`
	Redis      *PoolTuningConfig `mapstructure:"redis"`
	HttpClient *PoolTuningConfig `mapstructure:"http-client"`
	Database   *PoolTuningConfig `mapstructure:"database"`
}

// ObjectPool is a generic object pool.
type ObjectPool[T comparable] struct {
	mu        sync.Mutex
	createFn  func() (T, error)
	destroyFn func(T) error
	validateFn func(T) bool
	idle      chan T
	inUse     map[T]bool
	minIdle   int
	maxTotal  int
	maxIdle   int
	cond      *sync.Cond
}

func NewObjectPool[T comparable](createFn func() (T, error), destroyFn func(T) error, validateFn func(T) bool, config *PoolTuningConfig) *ObjectPool[T] {
	if config == nil {
		config = NewPoolTuningConfig()
	}
	p := &ObjectPool[T]{
		createFn:   createFn,
		destroyFn:  destroyFn,
		validateFn: validateFn,
		idle:       make(chan T, config.MaxIdle),
		inUse:      make(map[T]bool),
		minIdle:    config.MinIdle,
		maxTotal:   config.MaxTotal,
		maxIdle:    config.MaxIdle,
		cond:       sync.NewCond(&sync.Mutex{}),
	}
	// Pre-create minIdle objects
	for i := 0; i < config.MinIdle; i++ {
		obj, err := createFn()
		if err == nil {
			p.idle <- obj
		}
	}
	return p
}

func (p *ObjectPool[T]) Get(ctx context.Context) (T, error) {
	select {
	case obj := <-p.idle:
		if p.validateFn != nil && !p.validateFn(obj) {
			if p.destroyFn != nil {
				p.destroyFn(obj)
			}
			return p.create(ctx)
		}
		p.mu.Lock()
		p.inUse[obj] = true
		p.mu.Unlock()
		return obj, nil
	default:
		return p.create(ctx)
	}
}

func (p *ObjectPool[T]) create(ctx context.Context) (T, error) {
	p.mu.Lock()
	if len(p.inUse) >= p.maxTotal {
		p.mu.Unlock()
		// Wait for an object to be returned
		select {
		case obj := <-p.idle:
			p.mu.Lock()
			p.inUse[obj] = true
			p.mu.Unlock()
			return obj, nil
		case <-ctx.Done():
			var zero T
			return zero, ctx.Err()
		}
	}
	p.mu.Unlock()

	obj, err := p.createFn()
	if err != nil {
		var zero T
		return zero, err
	}
	p.mu.Lock()
	p.inUse[obj] = true
	p.mu.Unlock()
	return obj, nil
}

func (p *ObjectPool[T]) Put(obj T) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.inUse[obj] {
		delete(p.inUse, obj)
		if len(p.idle) < p.maxIdle {
			p.idle <- obj
		} else if p.destroyFn != nil {
			p.destroyFn(obj)
		}
	}
}

func (p *ObjectPool[T]) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	close(p.idle)
	for obj := range p.idle {
		if p.destroyFn != nil {
			p.destroyFn(obj)
		}
	}
	for obj := range p.inUse {
		if p.destroyFn != nil {
			p.destroyFn(obj)
		}
	}
	p.idle = nil
	p.inUse = nil
	return nil
}

func (p *ObjectPool[T]) Stats() PoolStats {
	p.mu.Lock()
	defer p.mu.Unlock()
	return PoolStats{
		Idle:    len(p.idle),
		InUse:   len(p.inUse),
		MaxTotal: p.maxTotal,
	}
}

type PoolStats struct {
	Idle     int
	InUse    int
	MaxTotal int
}
