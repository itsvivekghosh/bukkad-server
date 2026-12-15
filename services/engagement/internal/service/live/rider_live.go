package live

import (
	"bufio"
	"context"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

// RiderLiveSseBridge manages SSE connections for rider updates.
type RiderLiveSseBridge struct {
	mu          sync.RWMutex
	connections map[string]map[string]chan []byte // riderID -> clientID -> channel
	heartbeat   time.Duration
	stopChan    chan struct{}
}

func NewRiderLiveSseBridge() *RiderLiveSseBridge {
	return &RiderLiveSseBridge{
		connections: make(map[string]map[string]chan []byte),
		heartbeat:   30 * time.Second,
	}
}

func (b *RiderLiveSseBridge) StartHeartbeat(ctx context.Context) {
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

func (b *RiderLiveSseBridge) broadcastHeartbeat() {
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

func (b *RiderLiveSseBridge) Subscribe(riderID, clientID string) chan []byte {
	b.mu.Lock()
	defer b.mu.Unlock()
	
	if _, exists := b.connections[riderID]; !exists {
		b.connections[riderID] = make(map[string]chan []byte)
	}
	
	ch := make(chan []byte, 10)
	b.connections[riderID][clientID] = ch
	return ch
}

func (b *RiderLiveSseBridge) Unsubscribe(riderID, clientID string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	
	if clients, exists := b.connections[riderID]; exists {
		if ch, ok := clients[clientID]; ok {
			close(ch)
			delete(clients, clientID)
		}
		if len(clients) == 0 {
			delete(b.connections, riderID)
		}
	}
}

func (b *RiderLiveSseBridge) BroadcastToRider(riderID, event string, data interface{}) error {
	b.mu.RLock()
	_, exists := b.connections[riderID]
	b.mu.RUnlock()
	
	if !exists {
		return nil
	}
	
	eventStr := "data: {\"event\":\"" + "rider_update" + "\",\"rider_id\":\"" + riderID + "\"}\n\n"
	
	for _, ch := range b.connections[riderID] {
		select {
		case ch <- []byte(eventStr):
		default:
		}
	}
	
	return nil
}

func (b *RiderLiveSseBridge) BroadcastToRiderTyped(riderID, event string, data interface{}) error {
	b.mu.RLock()
	_, exists := b.connections[riderID]
	b.mu.RUnlock()
	
	if !exists {
		return nil
	}
	
	eventStr := "data: {\"event\":\"" + "rider_update" + "\",\"rider_id\":\"" + riderID + "\"}\n\n"
	
	for _, ch := range b.connections[riderID] {
		select {
		case ch <- []byte(eventStr):
		default:
		}
	}
	
	return nil
}

func (b *RiderLiveSseBridge) GetConnectionCount(riderID string) int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	
	if clients, exists := b.connections[riderID]; exists {
		return len(clients)
	}
	return 0
}

func (b *RiderLiveSseBridge) GetTotalConnections() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	
	count := 0
	for _, clients := range b.connections {
		count += len(clients)
	}
	return count
}

func (b *RiderLiveSseBridge) Stop() {
	b.mu.Lock()
	defer b.mu.Unlock()
	
	for _, clients := range b.connections {
		for _, ch := range clients {
			close(ch)
		}
	}
	b.connections = make(map[string]map[string]chan []byte)
}

// SSEHandler handles SSE connections for riders.
func (b *RiderLiveSseBridge) SSEHandler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		riderID := c.Params("riderId")
		clientID := c.Query("client_id", "anonymous")
		
		c.Set("Content-Type", "text/event-stream")
		c.Set("Cache-Control", "no-cache")
		c.Set("Connection", "keep-alive")
		c.Set("X-Accel-Buffering", "no")
		
		ch := b.Subscribe(riderID, clientID)
		defer b.Unsubscribe(riderID, clientID)
		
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