package live

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

type OrderLiveEvent struct {
	OrderID     string                 `json:"order_id"`
	EventType   string                 `json:"event_type"` // STATUS_CHANGE, DRIVER_ASSIGNED, DRIVER_LOCATION, ETA_UPDATE, etc.
	Timestamp   int64                  `json:"timestamp"`
	Payload     map[string]interface{} `json:"payload"`
	SequenceNum int64                  `json:"sequence_num"`
}

type OrderLiveRelay interface {
	Publish(ctx context.Context, event OrderLiveEvent) error
	Subscribe(ctx context.Context, orderID string) (<-chan OrderLiveEvent, error)
	Replay(ctx context.Context, orderID string, fromSequence int64) ([]OrderLiveEvent, error)
	GetActiveSubscriptions() int
}

type RedisOrderLiveRelay struct {
	redis       *redis.Client
	sequenceKey string
	channelPrefix string
	replayStore *RedisOrderLiveReplayStore
	
	mu              sync.RWMutex
	subscriptions   map[string]map[string]chan OrderLiveEvent // orderID -> subID -> channel
}

func NewRedisOrderLiveRelay(redis *redis.Client, replayStore *RedisOrderLiveReplayStore) *RedisOrderLiveRelay {
	return &RedisOrderLiveRelay{
		redis:           redis,
		sequenceKey:     "live:order:sequence",
		channelPrefix:   "live:order:",
		replayStore:     replayStore,
		subscriptions:   make(map[string]map[string]chan OrderLiveEvent),
	}
}

func (r *RedisOrderLiveRelay) Publish(ctx context.Context, event OrderLiveEvent) error {
	// Get next sequence number
	seq, err := r.redis.Incr(ctx, r.sequenceKey+":"+event.OrderID).Result()
	if err != nil {
		return err
	}
	event.SequenceNum = seq
	event.Timestamp = time.Now().UnixMilli()
	
	// Store in replay store
	if r.replayStore != nil {
		r.replayStore.Store(ctx, event)
	}
	
	// Publish to Redis channel
	channel := r.channelPrefix + event.OrderID
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	
	return r.redis.Publish(ctx, channel, data).Err()
}

func (r *RedisOrderLiveRelay) Subscribe(ctx context.Context, orderID string) (<-chan OrderLiveEvent, error) {
	channel := r.channelPrefix + orderID
	pubsub := r.redis.Subscribe(ctx, channel)
	
	ch := make(chan OrderLiveEvent, 100)
	subID := fmt.Sprintf("sub-%d", time.Now().UnixNano())
	
	r.mu.Lock()
	if r.subscriptions[orderID] == nil {
		r.subscriptions[orderID] = make(map[string]chan OrderLiveEvent)
	}
	r.subscriptions[orderID][subID] = ch
	r.mu.Unlock()
	
	go func() {
		defer close(ch)
		for msg := range pubsub.Channel() {
			var event OrderLiveEvent
			if err := json.Unmarshal([]byte(msg.Payload), &event); err == nil {
				select {
				case ch <- event:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	
	return ch, nil
}

func (r *RedisOrderLiveRelay) Unsubscribe(orderID, subID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if subs, ok := r.subscriptions[orderID]; ok {
		if ch, ok := subs[subID]; ok {
			close(ch)
			delete(subs, subID)
		}
		if len(subs) == 0 {
			delete(r.subscriptions, orderID)
		}
	}
}

func (r *RedisOrderLiveRelay) Replay(ctx context.Context, orderID string, fromSequence int64) ([]OrderLiveEvent, error) {
	if r.replayStore != nil {
		return r.replayStore.GetSince(ctx, orderID, fromSequence)
	}
	return nil, nil
}

func (r *RedisOrderLiveRelay) GetActiveSubscriptions() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	count := 0
	for _, subs := range r.subscriptions {
		count += len(subs)
	}
	return count
}

// OrderLiveEventConsumer consumes order events from Kafka and publishes to relay
type OrderLiveEventConsumer struct {
	relay       OrderLiveRelay
	consumer    KafkaConsumer
	topic       string
}

type KafkaConsumer interface {
	Subscribe(topics []string) error
	Poll(ctx context.Context) (string, error)
	Close() error
}

func NewOrderLiveEventConsumer(relay OrderLiveRelay, consumer KafkaConsumer, topic string) *OrderLiveEventConsumer {
	return &OrderLiveEventConsumer{
		relay:    relay,
		consumer: consumer,
		topic:    topic,
	}
}

func (c *OrderLiveEventConsumer) Start(ctx context.Context) error {
	err := c.consumer.Subscribe([]string{c.topic})
	if err != nil {
		return err
	}
	
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				msg, err := c.consumer.Poll(ctx)
				if err != nil {
					continue
				}
				
				var event OrderLiveEvent
				if err := json.Unmarshal([]byte(msg), &event); err != nil {
					continue
				}
				
				c.relay.Publish(ctx, event)
			}
		}
	}()
	
	return nil
}