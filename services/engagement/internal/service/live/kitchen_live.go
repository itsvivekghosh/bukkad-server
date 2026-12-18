package live

import (
	"bufio"
	"context"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

// KitchenLiveSseBridge manages SSE connections for kitchen updates.
type KitchenLiveSseBridge struct {
	mu          sync.RWMutex
	connections map[string]map[string]chan []byte // restaurantID -> clientID -> channel
	heartbeat   time.Duration
	stopChan    chan struct{}
}

func NewKitchenLiveSseBridge() *KitchenLiveSseBridge {
	return &KitchenLiveSseBridge{
		connections: make(map[string]map[string]chan []byte),
		heartbeat:   30 * time.Second,
	}
}

func (b *KitchenLiveSseBridge) StartHeartbeat(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			b.broadcastHeartbeat()
		}
	}
}

func (b *KitchenLiveSseBridge) broadcastHeartbeat() {
	b.mu.RLock()
	defer b.mu.RUnlock()
	
	heartbeat := []byte("data: {\"type\":\"heartbeat\"}\n\n")
	for _, clients := range b.connections {
		for _, ch := range clients {
			select {
			case ch <- heartbeat:
			default:
			}
		}
	}
}

func (b *KitchenLiveSseBridge) Subscribe(restaurantID, clientID string) chan []byte {
	b.mu.Lock()
	defer b.mu.Unlock()
	
	if _, exists := b.connections[restaurantID]; !exists {
		b.connections[restaurantID] = make(map[string]chan []byte)
	}
	
	ch := make(chan []byte, 10)
	b.connections[restaurantID][clientID] = ch
	return ch
}

func (b *KitchenLiveSseBridge) Unsubscribe(restaurantID, clientID string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	
	if clients, exists := b.connections[restaurantID]; exists {
		if ch, ok := clients[clientID]; ok {
			close(ch)
			delete(clients, clientID)
		}
		if len(clients) == 0 {
			delete(b.connections, restaurantID)
		}
	}
}

func (b *KitchenLiveSseBridge) BroadcastToRestaurant(restaurantID, event string, data interface{}) error {
	b.mu.RLock()
	_, exists := b.connections[restaurantID]
	b.mu.RUnlock()
	
	if !exists {
		return nil
	}
	
	eventStr := "data: {\"event\":\"" + "kitchen_update" + "\",\"restaurant_id\":\"" + restaurantID + "\"}\n\n"
	
	for _, ch := range b.connections[restaurantID] {
		select {
		case ch <- []byte(eventStr):
		default:
		}
	}
	
	return nil
}

func (b *KitchenLiveSseBridge) BroadcastToRestaurantTyped(restaurantID, event string, data interface{}) error {
	b.mu.RLock()
	_, exists := b.connections[restaurantID]
	b.mu.RUnlock()
	
	if !exists {
		return nil
	}
	
	eventStr := "data: {\"event\":\"" + "kitchen_update" + "\",\"restaurant_id\":\"" + restaurantID + "\"}\n\n"
	
	for _, ch := range b.connections[restaurantID] {
		select {
		case ch <- []byte(eventStr):
		default:
		}
	}
	
	return nil
}

func (b *KitchenLiveSseBridge) GetConnectionCount(restaurantID string) int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	
	if clients, exists := b.connections[restaurantID]; exists {
		return len(clients)
	}
	return 0
}

func (b *KitchenLiveSseBridge) GetTotalConnections() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	
	count := 0
	for _, clients := range b.connections {
		count += len(clients)
	}
	return count
}

func (b *KitchenLiveSseBridge) Stop() {
	b.mu.Lock()
	defer b.mu.Unlock()
	
	for _, clients := range b.connections {
		for _, ch := range clients {
			close(ch)
		}
	}
	b.connections = make(map[string]map[string]chan []byte)
}

// SSEHandler handles SSE connections for kitchen.
func (b *KitchenLiveSseBridge) SSEHandler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		restaurantID := c.Params("restaurantId")
		clientID := c.Query("client_id", "anonymous")
		
		c.Set("Content-Type", "text/event-stream")
		c.Set("Cache-Control", "no-cache")
		c.Set("Connection", "keep-alive")
		c.Set("X-Accel-Buffering", "no")
		
		ch := b.Subscribe(restaurantID, clientID)
		defer b.Unsubscribe(restaurantID, clientID)
		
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