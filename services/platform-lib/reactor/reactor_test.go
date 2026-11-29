package reactor

import (
	"context"
	"sync/atomic"
	"testing"
)

func TestBus_PublishAndSubscribe(t *testing.T) {
	bus := NewBus[int]()
	var count int32

	sub := &countSubscriber[int]{count: &count}
	bus.Subscribe(sub)
	if bus.SubscriberCount() != 1 {
		t.Fatalf("expected 1 subscriber, got %d", bus.SubscriberCount())
	}

	bus.Publish(42)
	if got := atomic.LoadInt32(&count); got != 1 {
		t.Fatalf("expected 1 notification, got %d", got)
	}

	bus.Unsubscribe(sub)
	if bus.SubscriberCount() != 0 {
		t.Fatalf("expected 0 subscribers, got %d", bus.SubscriberCount())
	}

	bus.Publish(100)
	if got := atomic.LoadInt32(&count); got != 1 {
		t.Fatalf("expected still 1 notification after unsubscribe, got %d", got)
	}
}

type countSubscriber[T any] struct {
	count *int32
}

func (s *countSubscriber[T]) OnNext(item T)   { atomic.AddInt32(s.count, 1) }
func (s *countSubscriber[T]) OnError(err error) {}
func (s *countSubscriber[T]) OnComplete()       {}

func TestStreamProcessor(t *testing.T) {
	input := NewBus[string]()
	output := NewBus[int]()

	var count int32
	outSub := &countSubscriber[int]{count: &count}
	output.Subscribe(outSub)

	processor := NewStreamProcessor(func(ctx context.Context, item string) (int, error) {
		return len(item), nil
	})
	processor.Process(context.Background(), input, output)

	input.Publish("hello")
	input.Publish("world")

	// Wait a bit for async processing
	for i := 0; i < 100 && atomic.LoadInt32(&count) < 2; i++ {
		// spin wait
	}
	if got := atomic.LoadInt32(&count); got != 2 {
		t.Fatalf("expected 2 processed items, got %d", got)
	}
}

func TestVar(t *testing.T) {
	v := NewVar("initial")
	if got := v.Get(); got != "initial" {
		t.Fatalf("expected 'initial', got %q", got)
	}

	var count int32
	sub := &stringSubscriber{count: &count, values: make([]string, 0)}
	v.Subscribe(sub)
	if count != 1 {
		t.Fatalf("expected immediate notification on subscribe, got %d", count)
	}

	v.Set("updated")
	if got := v.Get(); got != "updated" {
		t.Fatalf("expected 'updated', got %q", got)
	}
	if count != 2 {
		t.Fatalf("expected 2 notifications, got %d", count)
	}

	v.Unsubscribe(sub)
	v.Set("after-unsubscribe")
	if count != 2 {
		t.Fatalf("expected still 2 notifications after unsubscribe, got %d", count)
	}
}

type stringSubscriber struct {
	count  *int32
	values []string
}

func (s *stringSubscriber) OnNext(item string) {
	atomic.AddInt32(s.count, 1)
	s.values = append(s.values, item)
}
func (s *stringSubscriber) OnError(err error)  {}
func (s *stringSubscriber) OnComplete()        {}
