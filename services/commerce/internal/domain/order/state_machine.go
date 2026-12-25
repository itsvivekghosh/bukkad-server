package order

import (
	"fmt"
	"time"
)

// OrderStateMachine enforces valid order status transitions.
// All transitions must pass through this state machine to maintain
// business integrity and prevent invalid state changes.
//
// Valid transitions:
//   CREATED → CONFIRMED, CANCELLED, SCHEDULED
//   CONFIRMED → PREPARING, CANCELLED
//   PREPARING → READY, CANCELLED
//   READY → PICKED_UP, CANCELLED
//   PICKED_UP → DELIVERED, CANCELLED
//   DELIVERED → REFUNDED
//   SCHEDULED → CREATED, CANCELLED
//   CANCELLED → (terminal)
//   REFUNDED → (terminal)
type StateMachine struct {
	transitions map[OrderStatus][]OrderStatus
}

// NewStateMachine creates a new state machine with all valid transitions.
func NewStateMachine() *StateMachine {
	return &StateMachine{
		transitions: map[OrderStatus][]OrderStatus{
			OrderStatusCreated:    {OrderStatusConfirmed, OrderStatusCancelled, OrderStatusScheduled},
			OrderStatusConfirmed:  {OrderStatusPreparing, OrderStatusCancelled},
			OrderStatusPreparing:  {OrderStatusReady, OrderStatusCancelled},
			OrderStatusReady:      {OrderStatusPickedUp, OrderStatusCancelled},
			OrderStatusPickedUp:   {OrderStatusDelivered, OrderStatusCancelled},
			OrderStatusDelivered:  {OrderStatusRefunded},
			OrderStatusScheduled:  {OrderStatusCreated, OrderStatusCancelled},
			OrderStatusCancelled:  {},
			OrderStatusRefunded:   {},
		},
	}
}

// CanTransition validates that a transition from `from` to `to` is allowed.
// Returns an error if the transition is not valid.
func (sm *StateMachine) CanTransition(from, to OrderStatus) error {
	if from == to {
		return nil // No-op transition is allowed
	}
	allowed, exists := sm.transitions[from]
	if !exists {
		return fmt.Errorf("invalid order status: %s", from)
	}
	for _, allowedStatus := range allowed {
		if allowedStatus == to {
			return nil
		}
	}
	return fmt.Errorf("invalid transition from %s to %s", from, to)
}

// ValidTransitions returns all valid target states for a given source state.
func (sm *StateMachine) ValidTransitions(from OrderStatus) ([]OrderStatus, error) {
	allowed, exists := sm.transitions[from]
	if !exists {
		return nil, fmt.Errorf("invalid order status: %s", from)
	}
	return allowed, nil
}

// IsTerminal returns true if the status is a terminal state (no further transitions).
func (sm *StateMachine) IsTerminal(status OrderStatus) bool {
	allowed, exists := sm.transitions[status]
	return exists && len(allowed) == 0
}

// OrderStatusTransition represents a historical status change for audit trail.
type OrderStatusTransition struct {
	ID          int64           `json:"id" db:"id"`
	OrderID     int64           `json:"order_id" db:"order_id"`
	FromStatus  OrderStatus     `json:"from_status" db:"from_status"`
	ToStatus    OrderStatus     `json:"to_status" db:"to_status"`
	ChangedBy   string          `json:"changed_by" db:"changed_by"`
	ChangedAt   time.Time       `json:"changed_at" db:"changed_at"`
	Reason      string          `json:"reason,omitempty" db:"reason"`
}

// OrderTransitionHistory tracks all status transitions for an order.
// Added as a field to the Order domain entity for audit purposes.
type OrderTransitionHistory struct {
	transitions []OrderStatusTransition
}

// NewOrderTransitionHistory creates a new transition history tracker.
func NewOrderTransitionHistory() *OrderTransitionHistory {
	return &OrderTransitionHistory{
		transitions: make([]OrderStatusTransition, 0),
	}
}

// Add records a new status transition.
func (h *OrderTransitionHistory) Add(transition OrderStatusTransition) {
	h.transitions = append(h.transitions, transition)
}

// GetAll returns all recorded transitions in chronological order.
func (h *OrderTransitionHistory) GetAll() []OrderStatusTransition {
	result := make([]OrderStatusTransition, len(h.transitions))
	copy(result, h.transitions)
	return result
}

// GetByStatus returns all transitions where FromStatus or ToStatus matches the given status.
func (h *OrderTransitionHistory) GetByStatus(status OrderStatus) []OrderStatusTransition {
	var result []OrderStatusTransition
	for _, t := range h.transitions {
		if t.FromStatus == status || t.ToStatus == status {
			result = append(result, t)
		}
	}
	return result
}
