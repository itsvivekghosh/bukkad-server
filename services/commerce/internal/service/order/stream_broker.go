package order

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// OrderEventBroker fans order lifecycle events out to SSE subscribers.
// Delivery is in-process by default; when a Redis client is attached,
// events are also published to Redis Pub/Sub so subscribers on other
// replicas receive them (replacing per-connection DB polling).
type OrderEventBroker struct {
	mu      sync.RWMutex
	subs    map[string]map[chan []byte]struct{} // topic -> subscriber chans
	redis   *redis.Client
	bridge  sync.Once
	topicFn func(orderID, restaurantID int64, status string) []string
}

func NewOrderEventBroker() *OrderEventBroker {
	return &OrderEventBroker{
		subs: make(map[string]map[chan []byte]struct{}),
	}
}

// OrderTopics returns the broker topics for an order lifecycle event.
func OrderTopics(orderID, restaurantID int64, status string) []string {
	topics := []string{
		fmt.Sprintf("order:%d", orderID),
		fmt.Sprintf("restaurant:%d", restaurantID),
		"*",
	}
	if status == "READY" || status == "ready" {
		topics = append(topics, "ready")
	}
	return topics
}

// Subscribe registers a buffered channel for the given topics. The
// returned cancel func unregisters it.
func (b *OrderEventBroker) Subscribe(topics ...string) (<-chan []byte, func()) {
	ch := make(chan []byte, 64)
	b.mu.Lock()
	for _, t := range topics {
		if b.subs[t] == nil {
			b.subs[t] = make(map[chan []byte]struct{})
		}
		b.subs[t][ch] = struct{}{}
	}
	b.mu.Unlock()
	cancel := func() {
		b.mu.Lock()
		for _, t := range topics {
			delete(b.subs[t], ch)
		}
		b.mu.Unlock()
	}
	return ch, cancel
}

func (b *OrderEventBroker) publishLocal(topics []string, payload []byte) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	seen := make(map[chan []byte]struct{})
	for _, t := range topics {
		for ch := range b.subs[t] {
			if _, dup := seen[ch]; dup {
				continue
			}
			seen[ch] = struct{}{}
			select {
			case ch <- payload:
			default:
				// Slow consumer: drop rather than block publishers.
			}
		}
	}
}

// Publish delivers an event to local subscribers and (when bridged) to
// other replicas via Redis Pub/Sub.
func (b *OrderEventBroker) Publish(topics []string, payload interface{}) {
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}
	b.publishLocal(topics, data)
	if b.redis != nil {
		env, mErr := json.Marshal(map[string]interface{}{
			"topics":  topics,
			"payload": json.RawMessage(data),
		})
		if mErr == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			_ = b.redis.Publish(ctx, "commerce:order_events", env).Err()
			cancel()
		}
	}
}

// AttachRedis enables cross-replica fan-out via Redis Pub/Sub (once).
func (b *OrderEventBroker) AttachRedis(client *redis.Client) {
	if client == nil {
		return
	}
	b.redis = client
	b.bridge.Do(func() {
		go func() {
			backoff := time.Second
			for {
				pubsub := client.Subscribe(context.Background(), "commerce:order_events")
				ch := pubsub.Channel()
				for msg := range ch {
					var env struct {
						Topics  []string        `json:"topics"`
						Payload json.RawMessage `json:"payload"`
					}
					if err := json.Unmarshal([]byte(msg.Payload), &env); err == nil && len(env.Topics) > 0 && len(env.Payload) > 0 {
						b.publishLocal(env.Topics, env.Payload)
					} else {
						// Raw payloads without envelope: broadcast to wildcard subs.
						b.publishLocal([]string{"*"}, []byte(msg.Payload))
					}
				}
				pubsub.Close()
				// Channel closed (Redis restart/network): reconnect with backoff.
				time.Sleep(backoff)
				if backoff < 30*time.Second {
					backoff *= 2
				}
			}
		}()
	})
}

// PublishOrderEvent is a convenience wrapper used by the service layer.
func (b *OrderEventBroker) PublishOrderEvent(orderID, restaurantID int64, status string, payload interface{}) {
	b.Publish(OrderTopics(orderID, restaurantID, status), payload)
}
