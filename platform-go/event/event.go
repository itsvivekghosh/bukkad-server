package event

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID            uuid.UUID              `json:"id"`
	AggregateID   uuid.UUID              `json:"aggregate_id"`
	AggregateType string                 `json:"aggregate_type"`
	EventType     string                 `json:"event_type"`
	Version       int                    `json:"version"`
	Payload       json.RawMessage        `json:"payload"`
	Metadata      map[string]interface{} `json:"metadata"`
	Timestamp     time.Time              `json:"timestamp"`
	CreatedAt     time.Time              `json:"created_at"`
}

type EventHandler func(ctx context.Context, event *Event) error

type EventBus interface {
	Publish(ctx context.Context, event *Event) error
	Subscribe(eventType string, handler EventHandler) error
	Unsubscribe(eventType string) error
	Close() error
}

type LocalEventBus struct {
	handlers map[string][]EventHandler
	mu       sync.RWMutex
}

func NewLocalEventBus() *LocalEventBus {
	return &LocalEventBus{
		handlers: make(map[string][]EventHandler),
	}
}

func (b *LocalEventBus) Publish(ctx context.Context, event *Event) error {
	b.mu.RLock()
	handlers := b.handlers[event.EventType]
	b.mu.RUnlock()

	for _, handler := range handlers {
		go func(h EventHandler) {
			if err := h(ctx, event); err != nil {
				// Log error
			}
		}(handler)
	}
	return nil
}

func (b *LocalEventBus) Subscribe(eventType string, handler EventHandler) error {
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

type EventStore struct {
	events map[uuid.UUID][]*Event
	mu     sync.RWMutex
}

func NewEventStore() *EventStore {
	return &EventStore{
		events: make(map[uuid.UUID][]*Event),
	}
}

func (s *EventStore) Save(ctx context.Context, event *Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if event.ID == uuid.Nil {
		event.ID = uuid.New()
	}
	event.CreatedAt = time.Now()
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now()
	}

	s.events[event.AggregateID] = append(s.events[event.AggregateID], event)
	return nil
}

func (s *EventStore) GetByAggregateID(ctx context.Context, aggregateID uuid.UUID) ([]*Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	events, ok := s.events[aggregateID]
	if !ok {
		return []*Event{}, nil
	}

	// Return a copy
	result := make([]*Event, len(events))
	copy(result, events)
	return result, nil
}

func (s *EventStore) GetByType(ctx context.Context, eventType string) ([]*Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*Event
	for _, events := range s.events {
		for _, event := range events {
			if event.EventType == eventType {
				result = append(result, event)
			}
		}
	}
	return result, nil
}

func (s *EventStore) Delete(ctx context.Context, aggregateID uuid.UUID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.events, aggregateID)
	return nil
}

func (s *EventStore) Clear(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = make(map[uuid.UUID][]*Event)
	return nil
}

type EventBusImpl struct {
	publisher  *EventPublisher
	subscriber *EventSubscriber
}

func NewEventBus() *EventBusImpl {
	return &EventBusImpl{
		publisher:  NewEventPublisher(),
		subscriber: NewEventSubscriber(),
	}
}

func (e *EventBusImpl) Publisher() *EventPublisher {
	return e.publisher
}

func (e *EventBusImpl) Subscriber() *EventSubscriber {
	return e.subscriber
}

type EventPublisher struct {
	mu       sync.RWMutex
	handlers map[string][]EventHandler
}

func NewEventPublisher() *EventPublisher {
	return &EventPublisher{
		handlers: make(map[string][]EventHandler),
	}
}

func (p *EventPublisher) Publish(ctx context.Context, event *Event) error {
	p.mu.RLock()
	handlers := p.handlers[event.EventType]
	p.mu.RUnlock()

	for _, handler := range handlers {
		if err := handler(ctx, event); err != nil {
			return err
		}
	}
	return nil
}

func (p *EventPublisher) Subscribe(eventType string, handler EventHandler) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.handlers[eventType] = append(p.handlers[eventType], handler)
	return nil
}

func (p *EventPublisher) Unsubscribe(eventType string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.handlers, eventType)
	return nil
}

func (p *EventPublisher) Clear(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.handlers = make(map[string][]EventHandler)
	return nil
}

type EventSubscriber struct {
	mu       sync.RWMutex
	events   map[uuid.UUID][]*Event
	handlers map[string][]EventHandler
}

func NewEventSubscriber() *EventSubscriber {
	return &EventSubscriber{
		events:   make(map[uuid.UUID][]*Event),
		handlers: make(map[string][]EventHandler),
	}
}

func (s *EventSubscriber) Subscribe(eventType string, handler EventHandler) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handlers[eventType] = append(s.handlers[eventType], handler)
	return nil
}

func (s *EventSubscriber) Unsubscribe(eventType string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.handlers, eventType)
	return nil
}

func (s *EventSubscriber) GetEvents(ctx context.Context, aggregateID uuid.UUID) ([]*Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	events, ok := s.events[aggregateID]
	if !ok {
		return []*Event{}, nil
	}

	result := make([]*Event, len(events))
	copy(result, events)
	return result, nil
}

func (s *EventSubscriber) Clear(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = make(map[uuid.UUID][]*Event)
	return nil
}

func (s *EventSubscriber) ProcessEvent(ctx context.Context, event *Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.events[event.AggregateID] == nil {
		s.events[event.AggregateID] = []*Event{}
	}
	s.events[event.AggregateID] = append(s.events[event.AggregateID], event)

	handlers := s.handlers[event.EventType]
	for _, handler := range handlers {
		if err := handler(ctx, event); err != nil {
			return err
		}
	}
	return nil
}

func NewEvent() *Event {
	return &Event{
		ID:        uuid.New(),
		Timestamp: time.Now(),
		Metadata:  make(map[string]interface{}),
	}
}

func (e *Event) SetMetadata(key string, value interface{}) {
	if e.Metadata == nil {
		e.Metadata = make(map[string]interface{})
	}
	e.Metadata[key] = value
}

func (e *Event) GetMetadata(key string) (interface{}, bool) {
	if e.Metadata == nil {
		return nil, false
	}
	value, ok := e.Metadata[key]
	return value, ok
}

func (e *Event) SetPayload(payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	e.Payload = json.RawMessage(data)
	return nil
}

func (e *Event) GetPayload(v interface{}) error {
	return json.Unmarshal(e.Payload, v)
}