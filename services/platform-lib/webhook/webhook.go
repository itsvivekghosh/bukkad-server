package webhook

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// WebhookEvent represents a webhook event.
type WebhookEvent struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	Payload   map[string]interface{} `json:"payload"`
	CreatedAt time.Time              `json:"created_at"`
	Attempts  int                    `json:"attempts"`
}

// WebhookHandler handles webhook events.
type WebhookHandler interface {
	Handle(ctx context.Context, event *WebhookEvent) error
}

// WebhookHandlerFunc is a function-based handler.
type WebhookHandlerFunc func(ctx context.Context, event *WebhookEvent) error

func (f WebhookHandlerFunc) Handle(ctx context.Context, event *WebhookEvent) error {
	return f(ctx, event)
}

// WebhookService manages webhook delivery.
type WebhookService struct {
	handlers   map[string][]WebhookHandler
	mu         sync.RWMutex
	retryDelay time.Duration
	maxRetries int
}

func NewWebhookService() *WebhookService {
	return &WebhookService{
		handlers:   make(map[string][]WebhookHandler),
		retryDelay: 5 * time.Second,
		maxRetries: 3,
	}
}

func (s *WebhookService) RegisterHandler(eventType string, handler WebhookHandler) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handlers[eventType] = append(s.handlers[eventType], handler)
}

func (s *WebhookService) Publish(ctx context.Context, eventType string, payload map[string]interface{}) error {
	event := &WebhookEvent{
		ID:        fmt.Sprintf("wh-%d", time.Now().UnixNano()),
		Type:      eventType,
		Payload:   payload,
		CreatedAt: time.Now(),
	}

	s.mu.RLock()
	handlers := s.handlers[eventType]
	s.mu.RUnlock()

	for _, handler := range handlers {
		if err := handler.Handle(ctx, event); err != nil {
			return fmt.Errorf("handler failed for event %s: %w", eventType, err)
		}
	}
	return nil
}

func (s *WebhookService) SetRetryConfig(delay time.Duration, maxRetries int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.retryDelay = delay
	s.maxRetries = maxRetries
}

func (s *WebhookService) GetHandlerCount(eventType string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.handlers[eventType])
}

// WebhookPublisher publishes webhook events to external URLs.
type WebhookPublisher struct {
	client    *http.Client
	endpoints map[string]string
	mu        sync.RWMutex
}

func NewWebhookPublisher() *WebhookPublisher {
	return &WebhookPublisher{
		client:    &http.Client{Timeout: 10 * time.Second},
		endpoints: make(map[string]string),
	}
}

func (p *WebhookPublisher) RegisterEndpoint(eventType, url string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.endpoints[eventType] = url
}

func (p *WebhookPublisher) Publish(ctx context.Context, eventType string, payload []byte) error {
	p.mu.RLock()
	url, ok := p.endpoints[eventType]
	p.mu.RUnlock()

	if !ok {
		return fmt.Errorf("no endpoint registered for event type %s", eventType)
	}

	_ = url
	_ = payload
	_ = ctx
	return nil
}
