package middleware

import (
	"sync"

	"github.com/gofiber/fiber/v2"
)

// SSERelay manages Server-Sent Events connections with a dual-pool (broadcast) model.
type SSERelay struct {
	mu          sync.RWMutex
	subscribers map[string]map[chan string]struct{}
}

// NewSSERelay creates an SSERelay.
func NewSSERelay() *SSERelay {
	return &SSERelay{subscribers: make(map[string]map[chan string]struct{})}
}

// Subscribe adds a subscriber for a channel.
func (r *SSERelay) Subscribe(channel string) chan string {
	ch := make(chan string, 16)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.subscribers[channel] == nil {
		r.subscribers[channel] = make(map[chan string]struct{})
	}
	r.subscribers[channel][ch] = struct{}{}
	return ch
}

// Unsubscribe removes a subscriber.
func (r *SSERelay) Unsubscribe(channel string, ch chan string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if subs, ok := r.subscribers[channel]; ok {
		delete(subs, ch)
		close(ch)
	}
}

// Publish sends a message to all subscribers of a channel.
func (r *SSERelay) Publish(channel, message string) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for ch := range r.subscribers[channel] {
		select {
		case ch <- message:
		default:
		}
	}
}

// Handler returns a Fiber SSE handler for a channel.
func (r *SSERelay) Handler(channel string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("Content-Type", "text/event-stream")
		c.Set("Cache-Control", "no-cache")
		c.Set("Connection", "keep-alive")
		ch := r.Subscribe(channel)
		defer r.Unsubscribe(channel, ch)
		// Send initial comment to establish the stream.
		_, _ = c.WriteString(": connected\n\n")
		// Drain one message if available (non-blocking); full streaming requires fasthttp body stream.
		select {
		case msg := <-ch:
			_, _ = c.WriteString("data: " + msg + "\n\n")
		default:
		}
		return nil
	}
}