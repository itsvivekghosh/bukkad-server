package audit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

// Event represents an audit event.
type Event struct {
	ID              string                 `json:"id"`
	AggregateID     string                 `json:"aggregate_id"`
	AggregateType   string                 `json:"aggregate_type"`
	EventType       string                 `json:"event_type"`
	ActorID         string                 `json:"actor_id"`
	ActorType       string                 `json:"actor_type"`
	Action          string                 `json:"action"`
	Details         string                 `json:"details,omitempty"`
	Metadata        map[string]interface{} `json:"metadata,omitempty"`
	Timestamp       time.Time              `json:"timestamp"`
	CreatedAt       time.Time              `json:"created_at"`
	CorrelationID   string                 `json:"correlation_id,omitempty"`
	CausationID     string                 `json:"causation_id,omitempty"`
	PreviousEventID string                 `json:"previous_event_id,omitempty"`
	Hash            string                 `json:"hash,omitempty"`
}

// EventHandler handles audit events.
type EventHandler interface {
	Handle(ctx context.Context, event *Event) error
}

// Logger writes audit events to a backend.
type Logger interface {
	Log(ctx context.Context, event *Event) error
}

// LoggerFunc is a function-based logger.
type LoggerFunc func(ctx context.Context, event *Event) error

func (f LoggerFunc) Handle(ctx context.Context, event *Event) error {
	return f(ctx, event)
}

// Service manages audit event logging.
type Service struct {
	handlers   []EventHandler
	mu         sync.Mutex
	buffer     []*Event
	bufferSize int
	flushTick  time.Duration
	stopCh     chan struct{}
	done       chan struct{}
}

// NewService creates a new audit service.
func NewService(bufferSize int, flushInterval time.Duration) *Service {
	return &Service{
		handlers:   make([]EventHandler, 0),
		buffer:     make([]*Event, 0, bufferSize),
		bufferSize: bufferSize,
		flushTick:  flushInterval,
		stopCh:     make(chan struct{}),
		done:       make(chan struct{}),
	}
}

// RegisterHandler registers an event handler.
func (s *Service) RegisterHandler(h EventHandler) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.handlers = append(s.handlers, h)
}

// Log records an audit event.
func (s *Service) Log(ctx context.Context, event *Event) error {
	s.mu.Lock()
	s.buffer = append(s.buffer, event)
	shouldFlush := len(s.buffer) >= s.bufferSize
	s.mu.Unlock()

	if shouldFlush {
		return s.flush(ctx)
	}
	return nil
}

// Flush flushes all buffered events to handlers.
func (s *Service) Flush(ctx context.Context) error {
	s.mu.Lock()
	return s.flush(ctx)
}

// flush flushes buffered events (must be called with lock held).
func (s *Service) flush(ctx context.Context) error {
	if len(s.buffer) == 0 {
		return nil
	}

	events := make([]*Event, len(s.buffer))
	copy(events, s.buffer)
	s.buffer = s.buffer[:0]
	s.mu.Unlock()

	for _, h := range s.handlers {
		for _, e := range events {
			if err := h.Handle(ctx, e); err != nil {
				// Log error but continue
			}
		}
	}
	s.mu.Lock()
	return nil
}

// Start starts the background flush goroutine.
func (s *Service) Start(ctx context.Context) {
	go s.run(ctx)
}

// run processes the flush ticker.
func (s *Service) run(ctx context.Context) {
	ticker := time.NewTicker(s.flushTick)
	defer ticker.Stop()
	defer close(s.done)

	for {
		select {
		case <-ctx.Done():
			s.flush(ctx)
			return
		case <-s.stopCh:
			s.flush(ctx)
			return
		case <-ticker.C:
			s.flush(ctx)
		}
	}
}

// Stop stops the service.
func (s *Service) Stop() {
	close(s.stopCh)
	<-s.done
}

// NewEvent creates a new audit event.
func NewEvent(aggregateID, aggregateType, eventType, actorID, actorType, action, details string) *Event {
	return &Event{
		ID:            generateID(),
		AggregateID:   aggregateID,
		AggregateType: aggregateType,
		EventType:     eventType,
		ActorID:       actorID,
		ActorType:     actorType,
		Action:        action,
		Details:       details,
		Timestamp:     time.Now(),
		CreatedAt:     time.Now(),
	}
}

// EventAction represents the action type.
type EventAction string

const (
	ActionCreate EventAction = "CREATE"
	ActionRead   EventAction = "READ"
	ActionUpdate EventAction = "UPDATE"
	ActionDelete EventAction = "DELETE"
	ActionAccess EventAction = "ACCESS"
	ActionExport EventAction = "EXPORT"
	ActionImport EventAction = "IMPORT"
)

// AuditDecision represents an audit decision.
type AuditDecision string

const (
	DecisionAllow AuditDecision = "ALLOW"
	DecisionDeny  AuditDecision = "DENY"
	DecisionWarn  AuditDecision = "WARN"
)

// AuditChainVerifier verifies audit chain integrity.
type AuditChainVerifier struct {
	mu       sync.RWMutex
	events   map[string]*Event
	lastHash string
}

func NewAuditChainVerifier() *AuditChainVerifier {
	return &AuditChainVerifier{
		events: make(map[string]*Event),
	}
}

func (v *AuditChainVerifier) AddEvent(event *Event) error {
	v.mu.Lock()
	defer v.mu.Unlock()

	// Compute hash
	hash := v.computeHash(event)
	event.Hash = hash
	event.PreviousEventID = v.lastHash

	v.events[event.ID] = event
	v.lastHash = hash
	return nil
}

func (v *AuditChainVerifier) computeHash(event *Event) string {
	data := fmt.Sprintf("%s%s%s%s%s", event.ID, event.AggregateID, event.EventType, event.Timestamp, v.lastHash)
	sum := sha256.Sum256([]byte(data))
	return hex.EncodeToString(sum[:])
}

func (v *AuditChainVerifier) VerifyChain() (bool, error) {
	v.mu.RLock()
	defer v.mu.RUnlock()

	var prevHash string
	for _, event := range v.events {
		computed := v.computeHashForVerify(event, prevHash)
		if computed != event.Hash {
			return false, fmt.Errorf("chain broken at event %s", event.ID)
		}
		prevHash = event.Hash
	}
	return true, nil
}

func (v *AuditChainVerifier) computeHashForVerify(event *Event, prevHash string) string {
	data := fmt.Sprintf("%s%s%s%s%s", event.ID, event.AggregateID, event.EventType, event.Timestamp, prevHash)
	sum := sha256.Sum256([]byte(data))
	return hex.EncodeToString(sum[:])
}

func (v *AuditChainVerifier) GetEvent(id string) (*Event, bool) {
	v.mu.RLock()
	defer v.mu.RUnlock()
	e, ok := v.events[id]
	return e, ok
}

// SecurityAuditLog logs security-relevant events.
type SecurityAuditLog struct {
	service *Service
}

func NewSecurityAuditLog(service *Service) *SecurityAuditLog {
	return &SecurityAuditLog{service: service}
}

func (s *SecurityAuditLog) LogAuth(ctx context.Context, actorID, action, details string) error {
	event := &Event{
		ID:            generateID(),
		AggregateID:   actorID,
		AggregateType: "user",
		EventType:     "security.auth",
		ActorID:       actorID,
		ActorType:     "user",
		Action:        action,
		Details:       details,
		Timestamp:     time.Now(),
		CreatedAt:     time.Now(),
	}
	return s.service.Log(ctx, event)
}

func (s *SecurityAuditLog) LogAccess(ctx context.Context, actorID, resource, action string, allowed bool) error {
	event := &Event{
		ID:            generateID(),
		AggregateID:   resource,
		AggregateType: "resource",
		EventType:     "security.access",
		ActorID:       actorID,
		ActorType:     "user",
		Action:        action,
		Details:       fmt.Sprintf("allowed=%v resource=%s", allowed, resource),
		Timestamp:     time.Now(),
		CreatedAt:     time.Now(),
	}
	return s.service.Log(ctx, event)
}

func (s *SecurityAuditLog) LogDataChange(ctx context.Context, actorID, entityType, entityID, action, details string) error {
	event := &Event{
		ID:            generateID(),
		AggregateID:   entityID,
		AggregateType: entityType,
		EventType:     "security.data_change",
		ActorID:       actorID,
		ActorType:     "user",
		Action:        action,
		Details:       details,
		Timestamp:     time.Now(),
		CreatedAt:     time.Now(),
	}
	return s.service.Log(ctx, event)
}

// EventRepository stores audit events.
type EventRepository interface {
	Save(ctx context.Context, event *Event) error
	FindByID(ctx context.Context, id string) (*Event, error)
	FindByAggregate(ctx context.Context, aggregateType, aggregateID string) ([]*Event, error)
	FindByActor(ctx context.Context, actorID string, limit int) ([]*Event, error)
	FindByTimeRange(ctx context.Context, start, end time.Time, limit int) ([]*Event, error)
}

// EventService provides audit event management.
type EventService struct {
	repo  EventRepository
	verifier *AuditChainVerifier
}

func NewEventService(repo EventRepository) *EventService {
	return &EventService{
		repo:     repo,
		verifier: NewAuditChainVerifier(),
	}
}

func (s *EventService) Record(ctx context.Context, event *Event) error {
	if err := s.repo.Save(ctx, event); err != nil {
		return err
	}
	return s.verifier.AddEvent(event)
}

func (s *EventService) Get(ctx context.Context, id string) (*Event, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *EventService) Query(ctx context.Context, aggregateType, aggregateID string) ([]*Event, error) {
	return s.repo.FindByAggregate(ctx, aggregateType, aggregateID)
}

func (s *EventService) VerifyIntegrity() (bool, error) {
	return s.verifier.VerifyChain()
}

func generateID() string {
	return fmt.Sprintf("%d-%s", time.Now().UnixNano(), randomString(12))
}

func randomString(n int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = letters[i%len(letters)]
	}
	return string(b)
}
