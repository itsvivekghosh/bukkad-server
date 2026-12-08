package service

import (
	"context"
	"testing"
	"time"
)

func TestLogEventPublisher_Publish(t *testing.T) {
	p := &LogEventPublisher{}
	if err := p.Publish(context.Background(), "topic", []byte("key"), []byte("payload")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNewKafkaConfigFromEnv(t *testing.T) {
	c := NewKafkaConfigFromEnv("localhost:9092", "orders")
	if len(c.Brokers) != 1 || c.Brokers[0] != "localhost:9092" || c.Topic != "orders" {
		t.Fatalf("unexpected config: %+v", c)
	}
}

func TestNewRedisConfigFromEnv(t *testing.T) {
	c := NewRedisConfigFromEnv("localhost:6379", "pass", 2)
	if c.Addr != "localhost:6379" || c.Password != "pass" || c.DB != 2 {
		t.Fatalf("unexpected config: %+v", c)
	}
}

// memIdempotencyBackend is a simple in-memory IdempotencyBackend for tests.
type memIdempotencyBackend struct {
	m map[string]interface{}
}

func (b *memIdempotencyBackend) Get(ctx context.Context, key string) (interface{}, bool) {
	v, ok := b.m[key]
	return v, ok
}
func (b *memIdempotencyBackend) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) {
	b.m[key] = value
}
func (b *memIdempotencyBackend) Delete(ctx context.Context, key string) { delete(b.m, key) }

func TestIdempotencyBackend_Interface(t *testing.T) {
	var b IdempotencyBackend = &memIdempotencyBackend{m: make(map[string]interface{})}
	ctx := context.Background()
	b.Set(ctx, "k", "v", time.Hour)
	if v, ok := b.Get(ctx, "k"); !ok || v != "v" {
		t.Fatalf("expected v, got %v ok=%v", v, ok)
	}
	b.Delete(ctx, "k")
	if _, ok := b.Get(ctx, "k"); ok {
		t.Fatal("expected miss after delete")
	}
}