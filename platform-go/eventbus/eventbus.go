package eventbus

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

type Event struct {
	ID          string          `json:"id"`
	Type        string          `json:"type"`
	AggregateID string          `json:"aggregate_id"`
	Payload     json.RawMessage `json:"payload"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	Timestamp   time.Time       `json:"timestamp"`
}

type Handler func(ctx context.Context, event *Event) error

type EventBus interface {
	Publish(event *Event) error
	Subscribe(eventType string, handler Handler) error
	Unsubscribe(eventType string) error
	Close() error
}

type LocalEventBus struct {
	handlers map[string][]Handler
	mu       sync.RWMutex
}

func NewLocalEventBus() *LocalEventBus {
	return &LocalEventBus{
		handlers: make(map[string][]Handler),
	}
}

func (b *LocalEventBus) Publish(event *Event) error {
	b.mu.RLock()
	handlers := b.handlers[event.Type]
	b.mu.RUnlock()

	for _, handler := range handlers {
		go func(h Handler) {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			if err := h(ctx, event); err != nil {
				// Log error
			}
		}(handler)
	}
	return nil
}

func (b *LocalEventBus) Subscribe(eventType string, handler Handler) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[eventType] = append(b.handlers[eventType], handler)
	return nil
}

func (b *LocalEventBus) Unsubscribe(eventType string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.handlers, eventType)
	return nil
}

func (b *LocalEventBus) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers = nil
	return nil
}

type RedisEventBus struct {
	client   *redis.Client
	handlers map[string][]Handler
	mu       sync.RWMutex
	pubsub   *redis.PubSub
	stopCh   chan struct{}
}

func NewRedisEventBus(client *redis.Client) *RedisEventBus {
	return &RedisEventBus{
		client:   client,
		handlers: make(map[string][]Handler),
		stopCh:   make(chan struct{}),
	}
}

func (b *RedisEventBus) Publish(event *Event) error {
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return b.client.Publish(context.Background(), "events:"+event.Type, data).Err()
}

func (b *RedisEventBus) Subscribe(eventType string, handler Handler) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[eventType] = append(b.handlers[eventType], handler)

	if b.pubsub == nil {
		b.pubsub = b.client.Subscribe(context.Background(), "events:"+eventType)
		go b.listen()
	} else {
		b.pubsub.Subscribe(context.Background(), "events:"+eventType)
	}
	return nil
}

func (b *RedisEventBus) listen() {
	ch := b.pubsub.Channel()
	for {
		select {
		case msg := <-ch:
			var event Event
			if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
				continue
			}
			b.mu.RLock()
			handlers := b.handlers[event.Type]
			b.mu.RUnlock()
			for _, handler := range handlers {
go func(h Handler) {
				h(context.Background(), &event)
			}(handler)
			}
		case <-b.stopCh:
			return
		}
	}
}

func (b *RedisEventBus) Unsubscribe(eventType string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.handlers, eventType)
	if b.pubsub != nil {
		b.pubsub.Unsubscribe(context.Background(), "events:"+eventType)
	}
	return nil
}

func (b *RedisEventBus) Close() error {
	close(b.stopCh)
	if b.pubsub != nil {
		b.pubsub.Close()
	}
	return nil
}

type HybridEventBus struct {
	local *LocalEventBus
	redis *RedisEventBus
}

func NewHybridEventBus(redisClient *redis.Client) *HybridEventBus {
	return &HybridEventBus{
		local: NewLocalEventBus(),
		redis: NewRedisEventBus(redisClient),
	}
}

func (b *HybridEventBus) Publish(event *Event) error {
	err := b.local.Publish(event)
	if err != nil {
		return err
	}
	return b.redis.Publish(event)
}

func (b *HybridEventBus) Subscribe(eventType string, handler Handler) error {
	err := b.local.Subscribe(eventType, handler)
	if err != nil {
		return err
	}
	return b.redis.Subscribe(eventType, handler)
}

func (b *HybridEventBus) Unsubscribe(eventType string) error {
	b.local.Unsubscribe(eventType)
	return b.redis.Unsubscribe(eventType)
}

func (b *HybridEventBus) Close() error {
	b.local.Close()
	return b.redis.Close()
}

type EventPublisher struct {
	bus EventBus
}

func NewEventPublisher(bus EventBus) *EventPublisher {
	return &EventPublisher{bus: bus}
}

func (p *EventPublisher) PublishOrderCreated(ctx context.Context, orderID, customerID string, payload interface{}) error {
	data, _ := json.Marshal(payload)
	return p.bus.Publish(&Event{
		ID:          fmt.Sprintf("order-%s-%d", "created", time.Now().UnixNano()),
		Type:        "order.created",
		AggregateID: orderID,
		Payload:     json.RawMessage(data),
		Metadata:    map[string]string{"customer_id": customerID},
		Timestamp:   time.Now().UTC(),
	})
}

func (p *EventPublisher) PublishOrderUpdated(ctx context.Context, orderID, customerID string, payload interface{}) error {
	data, _ := json.Marshal(payload)
	return p.bus.Publish(&Event{
		ID:          fmt.Sprintf("order-%s-%d", "updated", time.Now().UnixNano()),
		Type:        "order.updated",
		AggregateID: orderID,
		Payload:     json.RawMessage(data),
		Metadata:    map[string]string{"customer_id": customerID},
		Timestamp:   time.Now().UTC(),
	})
}

func (p *EventPublisher) PublishPaymentProcessed(ctx context.Context, paymentID, orderID string, payload interface{}) error {
	return p.bus.Publish(&Event{
		ID:          fmt.Sprintf("payment-%s-%d", "processed", time.Now().UnixNano()),
		Type:        "payment.processed",
		AggregateID: paymentID,
		Payload:     json.RawMessage(json.RawMessage{}),
		Metadata:    map[string]string{"order_id": orderID},
		Timestamp:   time.Now().UTC(),
	})
}