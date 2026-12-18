package di

import (
	"context"
	"errors"
	"sync"
)

var (
	ErrNotRegistered = errors.New("service not registered")
	ErrCircularDependency = errors.New("circular dependency detected")
)

type FactoryFunc func(ctx context.Context, c *Container) (interface{}, error)

type Container struct {
	mu        sync.RWMutex
	services  map[string]interface{}
	factories map[string]FactoryFunc
	initialized map[string]bool
	resolving map[string]bool // For circular dependency detection
}

func NewContainer() *Container {
	return &Container{
		services:    make(map[string]interface{}),
		factories:   make(map[string]FactoryFunc),
		initialized: make(map[string]bool),
		resolving:   make(map[string]bool),
	}
}

func (c *Container) Register(name string, factory FactoryFunc) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.factories[name]; exists {
		panic("service already registered: " + name)
	}
	c.factories[name] = factory
}

func (c *Container) Get(ctx context.Context, name string) (interface{}, error) {
	c.mu.RLock()
	initialized := c.initialized[name]
	service := c.services[name]
	factory := c.factories[name]
	resolving := c.resolving[name]
	c.mu.RUnlock()

	if initialized {
		return service, nil
	}

	if resolving {
		return nil, ErrCircularDependency
	}

	if factory == nil {
		return nil, ErrNotRegistered
	}

	c.mu.Lock()
	c.resolving[name] = true
	c.mu.Unlock()

	svc, err := factory(ctx, c)

	c.mu.Lock()
	c.resolving[name] = false
	c.mu.Unlock()

	if err != nil {
		return nil, err
	}

	c.mu.Lock()
	c.services[name] = svc
	c.initialized[name] = true
	c.mu.Unlock()

	return svc, nil
}

func (c *Container) MustGet(ctx context.Context, name string) interface{} {
	svc, err := c.Get(ctx, name)
	if err != nil {
		panic(err)
	}
	return svc
}

func (c *Container) IsInitialized(name string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.initialized[name]
}

func (c *Container) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.services = make(map[string]interface{})
	c.initialized = make(map[string]bool)
	c.resolving = make(map[string]bool)
}