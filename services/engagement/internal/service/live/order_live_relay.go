package live

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

// OrderLiveRelay defines the interface for publishing order events.
type OrderLiveRelay interface {
	Publish(ctx context.Context, event OrderLiveEvent) error
}

// OrderLiveEvent represents an event for live order updates.
type OrderLiveEvent struct {
	OrderID   string                 `json:"order_id"`
	EventType string                 `json:"event_type"`
	Timestamp int64                  `json:"timestamp"`
	Payload   map[string]interface{} `json:"payload"`
}

// OrderLiveSseBridge manages SSE connections for order updates.
type OrderLiveSseBridge struct {
	mu            sync.RWMutex
	connections   map[string]map[string]chan []byte // orderID -> clientID -> channel
	heartbeat     time.Duration
	stopHeartbeat chan struct{}
}

func NewOrderLiveSseBridge() *OrderLiveSseBridge {
	bridge := &OrderLiveSseBridge{
		connections:   make(map[string]map[string]chan []byte),
		heartbeat:     30 * time.Second,
		stopHeartbeat: make(chan struct{}),
	}
	return bridge
}

// StartHeartbeat starts the SSE heartbeat mechanism.
func (b *OrderLiveSseBridge) StartHeartbeat(ctx context.Context) {
	ticker := time.NewTicker(b.heartbeat)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-b.stopHeartbeat:
			return
		case <-ticker.C:
			b.broadcastHeartbeat()
		}
	}
}

func (b *OrderLiveSseBridge) broadcastHeartbeat() {
	b.mu.RLock()
	defer b.mu.RUnlock()

	heartbeat := []byte("data: {\"type\":\"heartbeat\"}\n\n")
	for _, clients := range b.connections {
		for _, ch := range clients {
			select {
			case ch <- heartbeat:
			default:
				// Client buffer full, skip
			}
		}
	}
}

// Subscribe creates a new SSE connection for an order.
func (b *OrderLiveSseBridge) Subscribe(orderID, clientID string) chan []byte {
	b.mu.Lock()
	defer b.mu.Unlock()

	if _, exists := b.connections[orderID]; !exists {
		b.connections[orderID] = make(map[string]chan []byte)
	}

	ch := make(chan []byte, 10)
	b.connections[orderID][clientID] = ch
	return ch
}

// Unsubscribe removes an SSE connection.
func (b *OrderLiveSseBridge) Unsubscribe(orderID, clientID string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if clients, exists := b.connections[orderID]; exists {
		if ch, ok := clients[clientID]; ok {
			close(ch)
			delete(clients, clientID)
		}
		if len(clients) == 0 {
			delete(b.connections, orderID)
		}
	}
}

// BroadcastToOrder sends an event to all clients subscribed to an order.
func (b *OrderLiveSseBridge) BroadcastToOrder(orderID, eventType string, data interface{}) error {
	b.mu.RLock()
	_, exists := b.connections[orderID]
	b.mu.RUnlock()

	if !exists {
		return nil // No subscribers
	}

	// Create SSE event
	eventStr := "data: {\"event\":\"" + "order_update" + "\",\"order_id\":\"" + orderID + "\"}\n\n"

	// Send to all clients
	for _, ch := range b.connections[orderID] {
		select {
		case ch <- []byte(eventStr):
		default:
			// Buffer full, skip
		}
	}

	return nil
}

// BroadcastToOrderTyped broadcasts a typed event to order subscribers.
func (b *OrderLiveSseBridge) BroadcastToOrderTyped(orderID, event string, data interface{}) error {
	b.mu.RLock()
	_, exists := b.connections[orderID]
	b.mu.RUnlock()

	if !exists {
		return nil
	}

	// Simple JSON serialization for SSE
	eventStr := "data: {\"event\":\"" + "order_update" + "\",\"order_id\":\"" + orderID + "\"}\n\n"

	for _, ch := range b.connections[orderID] {
		select {
		case ch <- []byte(eventStr):
		default:
		}
	}

	return nil
}

// GetConnectionCount returns the number of active connections for an order.
func (b *OrderLiveSseBridge) GetConnectionCount(orderID string) int {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if clients, exists := b.connections[orderID]; exists {
		return len(clients)
	}
	return 0
}

// GetTotalConnections returns total active connections.
func (b *OrderLiveSseBridge) GetTotalConnections() int {
	b.mu.RLock()
	defer b.mu.RUnlock()

	count := 0
	for _, clients := range b.connections {
		count += len(clients)
	}
	return count
}

// Stop stops the bridge.
func (b *OrderLiveSseBridge) Stop() {
	close(b.stopHeartbeat)

	b.mu.Lock()
	defer b.mu.Unlock()

	for _, clients := range b.connections {
		for _, ch := range clients {
			close(ch)
		}
	}
	b.connections = make(map[string]map[string]chan []byte)
}

// Publish implements OrderLiveRelay interface.
func (b *OrderLiveSseBridge) Publish(ctx context.Context, event OrderLiveEvent) error {
	// Broadcast to order subscribers
	return b.BroadcastToOrder(event.OrderID, event.EventType, event.Payload)
}

// SSEHandler handles SSE connections for orders.
func (b *OrderLiveSseBridge) SSEHandler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		clientID := c.Query("client_id", "anonymous")

		c.Set("Content-Type", "text/event-stream")
		c.Set("Cache-Control", "no-cache")
		c.Set("Connection", "keep-alive")
		c.Set("X-Accel-Buffering", "no")

		orderID := c.Params("orderId")
		ch := b.Subscribe(orderID, clientID)
		defer b.Unsubscribe(orderID, clientID)

		done := c.Context().Done()
		c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
			for {
				select {
				case data := <-ch:
					if _, err := w.Write(data); err != nil {
						return
					}
					if err := w.Flush(); err != nil {
						return
					}
				case <-done:
					return
				}
			}
		})

		return nil
	}
}

// RedisOrderLiveRelay is a Redis-backed implementation for distributed deployments.
type RedisOrderLiveRelay struct {
	redisClient interface {
		Publish(ctx context.Context, channel string, message interface{}) error
		Subscribe(ctx context.Context, channels ...string) interface {
			ReceiveMessage(ctx context.Context) (string, error)
			Close() error
		}
	}

	localBridge *OrderLiveSseBridge
}

func NewRedisOrderLiveRelay(redisClient interface {
	Publish(ctx context.Context, channel string, message interface{}) error
	Subscribe(ctx context.Context, channels ...string) interface {
		ReceiveMessage(ctx context.Context) (string, error)
		Close() error
	}
}) *RedisOrderLiveRelay {
	return &RedisOrderLiveRelay{
		redisClient: redisClient,
		localBridge: NewOrderLiveSseBridge(),
	}
}

func (r *RedisOrderLiveRelay) BroadcastToOrder(ctx context.Context, orderID, event string, data interface{}) error {
	channel := "order:" + orderID

	message := map[string]interface{}{
		"event":     "order_update",
		"order_id":  orderID,
		"timestamp": time.Now().UnixMilli(),
		"data":      data,
	}

	return r.redisClient.Publish(ctx, channel, message)
}

func (r *RedisOrderLiveRelay) Subscribe(ctx context.Context, orderID string) error {
	channel := "order:" + orderID
	pubsub := r.redisClient.Subscribe(ctx, channel)

	go func() {
		for {
			msg, err := pubsub.ReceiveMessage(ctx)
			if err != nil {
				return
			}
			// Forward to local bridge
			r.localBridge.BroadcastToOrderTyped(orderID, "order_update", map[string]interface{}{
				"payload": msg,
			})
		}
	}()

	return nil
}

func (r *RedisOrderLiveRelay) LocalBridge() *OrderLiveSseBridge {
	return r.localBridge
}

// OrderLiveReplayStore stores order events for replay, backed by Redis
// when configured so replay works across replicas.
type OrderLiveReplayStore struct {
	mu      sync.RWMutex
	events  map[string][]OrderEvent
	maxSize int
	redis   *redis.Client
}

type OrderEvent struct {
	OrderID   string      `json:"order_id"`
	EventType string      `json:"event_type"`
	Data      interface{} `json:"data"`
	Timestamp int64       `json:"timestamp"`
	EventID   string      `json:"event_id"`
}

func NewOrderLiveReplayStore(maxSize int) *OrderLiveReplayStore {
	if maxSize <= 0 {
		maxSize = 1000
	}
	return &OrderLiveReplayStore{
		events:  make(map[string][]OrderEvent),
		maxSize: maxSize,
	}
}

// NewInMemoryOrderLiveReplayStore is an alias for NewOrderLiveReplayStore for backward compatibility.
func NewInMemoryOrderLiveReplayStore() *OrderLiveReplayStore {
	return NewOrderLiveReplayStore(1000)
}

// NewRedisOrderLiveReplayStore creates a replay store backed by Redis
// lists (key live:replay:{orderID}, newest first, capped + 1h TTL).
func NewRedisOrderLiveReplayStore(client *redis.Client, maxSize int) *OrderLiveReplayStore {
	s := NewOrderLiveReplayStore(maxSize)
	s.redis = client
	return s
}

func (s *OrderLiveReplayStore) redisKey(orderID string) string {
	return "live:replay:" + orderID
}

func (s *OrderLiveReplayStore) redisEvents(ctx context.Context, orderID string) []OrderEvent {
	if s.redis == nil {
		return nil
	}
	vals, err := s.redis.ZRange(ctx, s.redisKey(orderID), 0, -1).Result()
	if err != nil || len(vals) == 0 {
		return nil
	}
	events := make([]OrderEvent, 0, len(vals))
	for _, v := range vals {
		var e OrderEvent
		if err := json.Unmarshal([]byte(v), &e); err == nil {
			events = append(events, e)
		}
	}
	return events
}

// redisEventsSince returns Redis events with timestamp > since using a
// sorted-set range-by-score query.
func (s *OrderLiveReplayStore) redisEventsSince(orderID string, since int64) []OrderEvent {
	if s.redis == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	min := "(" + fmt.Sprintf("%d", since)
	vals, err := s.redis.ZRangeByScore(ctx, s.redisKey(orderID), &redis.ZRangeBy{Min: min, Max: "+inf"}).Result()
	if err != nil || len(vals) == 0 {
		return nil
	}
	events := make([]OrderEvent, 0, len(vals))
	for _, v := range vals {
		var e OrderEvent
		if err := json.Unmarshal([]byte(v), &e); err == nil {
			events = append(events, e)
		}
	}
	return events
}

// mergedEvents unions local and Redis events (deduped by EventID),
// sorted ascending by timestamp.
func (s *OrderLiveReplayStore) mergedEvents(orderID string) []OrderEvent {
	s.mu.RLock()
	local := s.events[orderID]
	s.mu.RUnlock()
	remote := s.redisEvents(context.Background(), orderID)
	if len(remote) == 0 {
		result := make([]OrderEvent, len(local))
		copy(result, local)
		return result
	}
	seen := make(map[string]struct{})
	merged := make([]OrderEvent, 0, len(local)+len(remote))
	all := append(append([]OrderEvent{}, local...), remote...)
	for _, e := range all {
		key := e.EventID
		if key == "" {
			key = e.OrderID + "/" + e.EventType + "/" + string(rune(e.Timestamp))
		}
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		merged = append(merged, e)
	}
	sort.SliceStable(merged, func(i, j int) bool { return merged[i].Timestamp < merged[j].Timestamp })
	return merged
}

func (s *OrderLiveReplayStore) Store(event OrderEvent) {
	s.mu.Lock()

	events := s.events[event.OrderID]
	events = append(events, event)

	// Trim to max size
	if len(events) > s.maxSize {
		events = events[len(events)-s.maxSize:]
	}

	s.events[event.OrderID] = events
	s.mu.Unlock()

	if s.redis != nil {
		if data, err := json.Marshal(event); err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			pipe := s.redis.Pipeline()
			// Sorted set scored by event timestamp: range-by-score reads
			// fetch only events after `since` instead of the whole list.
			pipe.ZAdd(ctx, s.redisKey(event.OrderID), redis.Z{Score: float64(event.Timestamp), Member: data})
			pipe.ZRemRangeByRank(ctx, s.redisKey(event.OrderID), 0, int64(-s.maxSize-1))
			pipe.Expire(ctx, s.redisKey(event.OrderID), time.Hour)
			_, _ = pipe.Exec(ctx)
		}
	}
}

func (s *OrderLiveReplayStore) GetEvents(orderID string, since int64, limit int) []OrderEvent {
	if s.redis != nil {
		if remote := s.redisEventsSince(orderID, since); remote != nil {
			// Merge with local (deduped, sorted) but remote range is
			// already score-filtered, avoiding full-list scans.
			s.mu.RLock()
			local := s.events[orderID]
			s.mu.RUnlock()
			seen := make(map[string]struct{})
			merged := make([]OrderEvent, 0, len(remote))
			for _, e := range append(append([]OrderEvent{}, local...), remote...) {
				if e.Timestamp <= since {
					continue
				}
				key := e.EventID
				if key == "" {
					key = e.OrderID + "/" + e.EventType + "/" + string(rune(e.Timestamp))
				}
				if _, dup := seen[key]; dup {
					continue
				}
				seen[key] = struct{}{}
				merged = append(merged, e)
			}
			sort.SliceStable(merged, func(i, j int) bool { return merged[i].Timestamp < merged[j].Timestamp })
			if limit > 0 && len(merged) > limit {
				merged = merged[len(merged)-limit:]
			}
			return merged
		}
	}
	events := s.mergedEvents(orderID)
	if len(events) == 0 {
		return []OrderEvent{}
	}

	// Filter by timestamp
	filtered := make([]OrderEvent, 0)
	for _, e := range events {
		if e.Timestamp > since {
			filtered = append(filtered, e)
		}
	}

	// Limit
	if limit > 0 && len(filtered) > limit {
		filtered = filtered[len(filtered)-limit:]
	}

	return filtered
}

func (s *OrderLiveReplayStore) GetLatest(orderID string) (*OrderEvent, error) {
	events := s.mergedEvents(orderID)
	if len(events) == 0 {
		return nil, nil
	}

	return &events[len(events)-1], nil
}

func (s *OrderLiveReplayStore) GetAllEvents(orderID string) []OrderEvent {
	return s.mergedEvents(orderID)
}

// GetSince returns events since a given timestamp (for replay functionality).
func (s *OrderLiveReplayStore) GetSince(ctx context.Context, key string, since int64) ([]OrderEvent, error) {
	return s.GetEvents(key, since, 0), nil
}

// SseHeartbeatScheduler manages SSE heartbeats.
type SseHeartbeatScheduler struct {
	bridge   *OrderLiveSseBridge
	interval time.Duration
	stopChan chan struct{}
}

func NewSseHeartbeatScheduler(bridge *OrderLiveSseBridge, interval time.Duration) *SseHeartbeatScheduler {
	if interval <= 0 {
		interval = 30 * time.Second
	}
	return &SseHeartbeatScheduler{
		bridge:   bridge,
		interval: interval,
		stopChan: make(chan struct{}),
	}
}

func (s *SseHeartbeatScheduler) Start(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stopChan:
			return
		case <-ticker.C:
			s.bridge.broadcastHeartbeat()
		}
	}
}

func (s *SseHeartbeatScheduler) Stop() {
	close(s.stopChan)
}

// OrderLiveEventConsumer consumes order events and broadcasts them.
type OrderLiveEventConsumer struct {
	bridge   *OrderLiveSseBridge
	replay   *OrderLiveReplayStore
	consumer interface {
		Consume(ctx context.Context, handler func(OrderEvent) error) error
	}
}

func NewOrderLiveEventConsumer(
	bridge *OrderLiveSseBridge,
	replay *OrderLiveReplayStore,
	consumer interface {
		Consume(ctx context.Context, handler func(OrderEvent) error) error
	},
) *OrderLiveEventConsumer {
	return &OrderLiveEventConsumer{
		bridge:   bridge,
		replay:   replay,
		consumer: consumer,
	}
}

func (c *OrderLiveEventConsumer) Start(ctx context.Context) error {
	return c.consumer.Consume(ctx, func(event OrderEvent) error {
		// Store in replay store
		c.replay.Store(event)

		// Broadcast to live connections
		return c.bridge.BroadcastToOrder(event.OrderID, event.EventType, event.Data)
	})
}
