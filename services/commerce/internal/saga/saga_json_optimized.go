package saga

import (
	"encoding/json"
	"sync"
	"time"
)

// OptimizedSagaInstance keeps payload in memory and only marshals when needed
type OptimizedSagaInstance struct {
	ID           int64
	SagaType     string
	SagaID       string
	CurrentStep  int
	Status       string
	Payload      map[string]interface{} // Keep in memory
	payloadBytes []byte                 // Cached marshaled version
	dirty        bool                   // Needs remarshal
	mu           sync.RWMutex
	CreatedAt    time.Time
	UpdatedAt    time.Time
	CompletedAt  *time.Time
}

func (s *OptimizedSagaInstance) ensureMarshaled() []byte {
	s.mu.RLock()
	if !s.dirty && len(s.payloadBytes) > 0 {
		defer s.mu.RUnlock()
		return s.payloadBytes
	}
	s.mu.RUnlock()

	s.mu.Lock()
	defer s.mu.Unlock()

	// Double-check after acquiring write lock
	if !s.dirty && len(s.payloadBytes) > 0 {
		return s.payloadBytes
	}

	s.payloadBytes, _ = json.Marshal(s.Payload)
	s.dirty = false
	return s.payloadBytes
}

func (s *OptimizedSagaInstance) SetPayload(key string, value interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Payload[key] = value
	s.dirty = true
}

func (s *OptimizedSagaInstance) GetPayload() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.Payload
}

func (s *OptimizedSagaInstance) MarkDirty() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.dirty = true
}

func (s *OptimizedSagaInstance) MarshalPayload() ([]byte, error) {
	return s.ensureMarshaled(), nil
}

// ToSagaInstance converts to the standard SagaInstance for compatibility
func (s *OptimizedSagaInstance) ToSagaInstance() *SagaInstance {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return &SagaInstance{
		ID:          s.ID,
		SagaType:    s.SagaType,
		SagaID:      s.SagaID,
		CurrentStep: s.CurrentStep,
		Status:      s.Status,
		Payload:     s.Payload,
		CreatedAt:   s.CreatedAt,
		UpdatedAt:   s.UpdatedAt,
		CompletedAt: s.CompletedAt,
	}
}

// FromSagaInstance creates an OptimizedSagaInstance from a standard one
func FromSagaInstance(inst *SagaInstance) *OptimizedSagaInstance {
	return &OptimizedSagaInstance{
		ID:           inst.ID,
		SagaType:     inst.SagaType,
		SagaID:       inst.SagaID,
		CurrentStep:  inst.CurrentStep,
		Status:       inst.Status,
		Payload:      inst.Payload,
		CreatedAt:    inst.CreatedAt,
		UpdatedAt:    inst.UpdatedAt,
		CompletedAt:  inst.CompletedAt,
	}
}