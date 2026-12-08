package live

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

// SSEConnection represents a Server-Sent Events connection
type SSEConnection struct {
	ID       string
	Channel  string
	Key      string
	Messages chan string
	Done     chan struct{}
}

type OrderLiveSseBridge struct {
	relay       OrderLiveRelay
	replayStore OrderLiveReplayStore
	
	mu            sync.RWMutex
	connections   map[string]map[string]*SSEConnection // orderID -> connID -> connection
	heartbeatIntv time.Duration
}

func NewOrderLiveSseBridge(relay OrderLiveRelay, replayStore OrderLiveReplayStore) *OrderLiveSseBridge {
	return &OrderLiveSseBridge{
		relay:         relay,
		replayStore:   replayStore,
		connections:   make(map[string]map[string]*SSEConnection),
		heartbeatIntv: 30 * time.Second,
	}
}

func (b *OrderLiveSseBridge) HandleSSE(c *fiber.Ctx) error {
	orderID := c.Params("orderId")
	lastEventID := c.Get("Last-Event-ID")
	
	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("Transfer-Encoding", "chunked")
	
	eventCh, err := b.relay.Subscribe(c.Context(), orderID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to subscribe"})
	}
	
	conn := &SSEConnection{
		ID:       fmt.Sprintf("conn-%d", time.Now().UnixNano()),
		Channel:  "order",
		Key:      orderID,
		Messages: make(chan string, 256),
		Done:     make(chan struct{}),
	}
	
	b.mu.Lock()
	if b.connections[orderID] == nil {
		b.connections[orderID] = make(map[string]*SSEConnection)
	}
	b.connections[orderID][conn.ID] = conn
	b.mu.Unlock()
	
	defer func() {
		b.mu.Lock()
		delete(b.connections[orderID], conn.ID)
		if len(b.connections[orderID]) == 0 {
			delete(b.connections, orderID)
		}
		b.mu.Unlock()
		close(conn.Done)
	}()
	
	conn.Messages <- "event: connected\ndata: {\"order_id\":\"" + orderID + "\"}\n\n"
	
	if lastEventID != "" {
		if seq, err := strconv.ParseInt(lastEventID, 10, 64); err == nil {
			events, err := b.replayStore.GetSince(c.Context(), orderID, seq)
			if err == nil {
				for _, event := range events {
					eventData, _ := json.Marshal(event)
					conn.Messages <- fmt.Sprintf("event: %s\ndata: %s\n\n", event.EventType, eventData)
				}
			}
		}
	}
	
	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		ticker := time.NewTicker(b.heartbeatIntv)
		defer ticker.Stop()
		
		for {
			select {
			case msg := <-conn.Messages:
				if _, err := w.WriteString(msg + "\n"); err != nil {
					return
				}
				if err := w.Flush(); err != nil {
					return
				}
			case event := <-eventCh:
				eventData, _ := json.Marshal(event)
				msg := fmt.Sprintf("event: %s\ndata: %s\n\n", event.EventType, eventData)
				if _, err := w.WriteString(msg); err != nil {
					return
				}
				if err := w.Flush(); err != nil {
					return
				}
				conn.Messages <- fmt.Sprintf("event: sequence\ndata: %d\n\n", event.SequenceNum)
			case <-conn.Done:
				return
			case <-ticker.C:
				if _, err := w.WriteString(": heartbeat\n\n"); err != nil {
					return
				}
				if err := w.Flush(); err != nil {
					return
				}
			case <-c.Context().Done():
				return
			}
		}
	})
	
	return nil
}

func (b *OrderLiveSseBridge) BroadcastToOrder(orderID, eventType string, payload map[string]interface{}) error {
	event := OrderLiveEvent{
		OrderID:   orderID,
		EventType: eventType,
		Timestamp: time.Now().UnixMilli(),
		Payload:   payload,
	}
	return b.relay.Publish(context.Background(), event)
}

func (b *OrderLiveSseBridge) GetConnectionCount(orderID string) int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.connections[orderID])
}

func (b *OrderLiveSseBridge) GetTotalConnections() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	count := 0
	for _, conns := range b.connections {
		count += len(conns)
	}
	return count
}

// KitchenLiveSseBridge for kitchen order updates
type KitchenLiveSseBridge struct {
	redis       *redis.Client
	channelPrefix string
	
	mu            sync.RWMutex
	connections   map[string]map[string]*SSEConnection // restaurantID -> connID -> connection
	heartbeatIntv time.Duration
}

func NewKitchenLiveSseBridge(redis *redis.Client) *KitchenLiveSseBridge {
	return &KitchenLiveSseBridge{
		redis:         redis,
		channelPrefix: "live:kitchen:",
		connections:   make(map[string]map[string]*SSEConnection),
		heartbeatIntv: 30 * time.Second,
	}
}

func (b *KitchenLiveSseBridge) HandleSSE(c *fiber.Ctx) error {
	restaurantID := c.Params("restaurantId")
	
	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("Transfer-Encoding", "chunked")
	
	channel := b.channelPrefix + restaurantID
	pubsub := b.redis.Subscribe(c.Context(), channel)
	
	conn := &SSEConnection{
		ID:       fmt.Sprintf("conn-%d", time.Now().UnixNano()),
		Channel:  "kitchen",
		Key:      restaurantID,
		Messages: make(chan string, 256),
		Done:     make(chan struct{}),
	}
	
	b.mu.Lock()
	if b.connections[restaurantID] == nil {
		b.connections[restaurantID] = make(map[string]*SSEConnection)
	}
	b.connections[restaurantID][conn.ID] = conn
	b.mu.Unlock()
	
	defer func() {
		b.mu.Lock()
		delete(b.connections[restaurantID], conn.ID)
		if len(b.connections[restaurantID]) == 0 {
			delete(b.connections, restaurantID)
		}
		b.mu.Unlock()
		pubsub.Close()
		close(conn.Done)
	}()
	
	conn.Messages <- "event: connected\ndata: {\"restaurant_id\":\"" + restaurantID + "\"}\n\n"
	
	go func() {
		for msg := range pubsub.Channel() {
			conn.Messages <- msg.Payload + "\n\n"
		}
	}()
	
	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		ticker := time.NewTicker(b.heartbeatIntv)
		defer ticker.Stop()
		
		for {
			select {
			case msg := <-conn.Messages:
				if _, err := w.WriteString(msg); err != nil {
					return
				}
				if err := w.Flush(); err != nil {
					return
				}
			case <-conn.Done:
				return
			case <-ticker.C:
				if _, err := w.WriteString(": heartbeat\n\n"); err != nil {
					return
				}
				if err := w.Flush(); err != nil {
					return
				}
			case <-c.Context().Done():
				return
			}
		}
	})
	
	return nil
}

func (b *KitchenLiveSseBridge) BroadcastToRestaurant(restaurantID, eventType string, payload map[string]interface{}) error {
	channel := b.channelPrefix + restaurantID
	data, _ := json.Marshal(map[string]interface{}{
		"event":     eventType,
		"payload":   payload,
		"timestamp": time.Now().UnixMilli(),
	})
	return b.redis.Publish(context.Background(), channel, data).Err()
}

// RiderLiveSseBridge for rider order updates
type RiderLiveSseBridge struct {
	redis       *redis.Client
	channelPrefix string
	
	mu            sync.RWMutex
	connections   map[string]map[string]*SSEConnection // agentID -> connID -> connection
	heartbeatIntv time.Duration
}

func NewRiderLiveSseBridge(redis *redis.Client) *RiderLiveSseBridge {
	return &RiderLiveSseBridge{
		redis:         redis,
		channelPrefix: "live:rider:",
		connections:   make(map[string]map[string]*SSEConnection),
		heartbeatIntv: 30 * time.Second,
	}
}

func (b *RiderLiveSseBridge) HandleSSE(c *fiber.Ctx) error {
	agentID := c.Params("agentId")
	
	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("Transfer-Encoding", "chunked")
	
	channel := b.channelPrefix + agentID
	pubsub := b.redis.Subscribe(c.Context(), channel)
	
	conn := &SSEConnection{
		ID:       fmt.Sprintf("conn-%d", time.Now().UnixNano()),
		Channel:  "rider",
		Key:      agentID,
		Messages: make(chan string, 256),
		Done:     make(chan struct{}),
	}
	
	b.mu.Lock()
	if b.connections[agentID] == nil {
		b.connections[agentID] = make(map[string]*SSEConnection)
	}
	b.connections[agentID][conn.ID] = conn
	b.mu.Unlock()
	
	defer func() {
		b.mu.Lock()
		delete(b.connections[agentID], conn.ID)
		if len(b.connections[agentID]) == 0 {
			delete(b.connections, agentID)
		}
		b.mu.Unlock()
		pubsub.Close()
		close(conn.Done)
	}()
	
	conn.Messages <- "event: connected\ndata: {\"agent_id\":\"" + agentID + "\"}\n\n"
	
	go func() {
		for msg := range pubsub.Channel() {
			conn.Messages <- msg.Payload + "\n\n"
		}
	}()
	
	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		ticker := time.NewTicker(b.heartbeatIntv)
		defer ticker.Stop()
		
		for {
			select {
			case msg := <-conn.Messages:
				if _, err := w.WriteString(msg); err != nil {
					return
				}
				if err := w.Flush(); err != nil {
					return
				}
			case <-conn.Done:
				return
			case <-ticker.C:
				if _, err := w.WriteString(": heartbeat\n\n"); err != nil {
					return
				}
				if err := w.Flush(); err != nil {
					return
				}
			case <-c.Context().Done():
				return
			}
		}
	})
	
	return nil
}

func (b *RiderLiveSseBridge) BroadcastToRider(agentID, eventType string, payload map[string]interface{}) error {
	channel := b.channelPrefix + agentID
	data, _ := json.Marshal(map[string]interface{}{
		"event":     eventType,
		"payload":   payload,
		"timestamp": time.Now().UnixMilli(),
	})
	return b.redis.Publish(context.Background(), channel, data).Err()
}