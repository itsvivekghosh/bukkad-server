package reactor

import (
	"context"
	"sync"
)

// Publisher emits items to subscribers.
type Publisher[T any] interface {
	Publish(item T)
	Subscribe(subscriber Subscriber[T])
	Unsubscribe(subscriber Subscriber[T])
}

// Subscriber receives items from a publisher.
type Subscriber[T any] interface {
	OnNext(item T)
	OnError(err error)
	OnComplete()
}

// Bus is a simple in-memory publish-subscribe bus.
type Bus[T any] struct {
	mu            sync.RWMutex
	subscribers   map[Subscriber[T]]struct{}
	buffered      bool
	bufferSize    int
	itemBuffer    []T
}

// NewBus creates a new event bus.
func NewBus[T any]() *Bus[T] {
	return &Bus[T]{
		subscribers: make(map[Subscriber[T]]struct{}),
	}
}

// Publish publishes an item to all subscribers.
func (b *Bus[T]) Publish(item T) {
	b.mu.RLock()
	subs := make([]Subscriber[T], 0, len(b.subscribers))
	for s := range b.subscribers {
		subs = append(subs, s)
	}
	b.mu.RUnlock()

	for _, s := range subs {
		s.OnNext(item)
	}
}

// Subscribe registers a subscriber.
func (b *Bus[T]) Subscribe(subscriber Subscriber[T]) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subscribers[subscriber] = struct{}{}
}

// Unsubscribe removes a subscriber.
func (b *Bus[T]) Unsubscribe(subscriber Subscriber[T]) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.subscribers, subscriber)
}

// SubscriberCount returns the number of active subscribers.
func (b *Bus[T]) SubscriberCount() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.subscribers)
}

// StreamProcessor processes items from a context stream.
type StreamProcessor[T any, R any] struct {
	fn func(ctx context.Context, item T) (R, error)
}

// NewStreamProcessor creates a stream processor with the given function.
func NewStreamProcessor[T any, R any](fn func(ctx context.Context, item T) (R, error)) *StreamProcessor[T, R] {
	return &StreamProcessor[T, R]{fn: fn}
}

// Process applies the function to each item from the publisher and publishes results to the output bus.
func (p *StreamProcessor[T, R]) Process(ctx context.Context, input *Bus[T], output *Bus[R]) {
	input.Subscribe(&streamAdapter[T, R]{
		processor: p,
		output:    output,
		ctx:       ctx,
	})
}

type streamAdapter[T any, R any] struct {
	processor *StreamProcessor[T, R]
	output    *Bus[R]
	ctx       context.Context
}

func (a *streamAdapter[T, R]) OnNext(item T) {
	result, err := a.processor.fn(a.ctx, item)
	if err != nil {
		// In a real implementation, errors would be routed to an error bus.
		_ = err
		return
	}
	a.output.Publish(result)
}

func (a *streamAdapter[T, R]) OnError(err error) {
	_ = err
}

func (a *streamAdapter[T, R]) OnComplete() {}

// Var holds a reactive value that notifies subscribers on change.
type Var[T any] struct {
	mu         sync.RWMutex
	value      T
	subscribers map[Subscriber[T]]struct{}
}

// NewVar creates a reactive variable with the given initial value.
func NewVar[T any](value T) *Var[T] {
	return &Var[T]{
		value:        value,
		subscribers:  make(map[Subscriber[T]]struct{}),
	}
}

// Get returns the current value.
func (v *Var[T]) Get() T {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return v.value
}

// Set updates the value and notifies all subscribers.
func (v *Var[T]) Set(value T) {
	v.mu.Lock()
	v.value = value
	subs := make([]Subscriber[T], 0, len(v.subscribers))
	for s := range v.subscribers {
		subs = append(subs, s)
	}
	v.mu.Unlock()

	for _, s := range subs {
		s.OnNext(value)
	}
}

// Subscribe registers a subscriber and immediately notifies with current value.
func (v *Var[T]) Subscribe(subscriber Subscriber[T]) {
	v.mu.Lock()
	v.subscribers[subscriber] = struct{}{}
	current := v.value
	v.mu.Unlock()

	subscriber.OnNext(current)
}

// Unsubscribe removes a subscriber.
func (v *Var[T]) Unsubscribe(subscriber Subscriber[T]) {
	v.mu.Lock()
	defer v.mu.Unlock()
	delete(v.subscribers, subscriber)
}
