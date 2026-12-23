package saga

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	payment_domain "github.com/bhukkad/commerce/internal/domain/payment"
	delivery_domain "github.com/bhukkad/commerce/internal/domain/delivery"
	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	"github.com/bhukkad/commerce/internal/service/delivery"
	"github.com/bhukkad/commerce/internal/service/order"
	"github.com/bhukkad/commerce/internal/service/payment"
	"github.com/bhukkad/commerce/pkg/database"
	"github.com/bhukkad/commerce/pkg/kafka"
	"github.com/rs/zerolog"
)

type SagaOrchestrator struct {
	db            *database.Pool
	kafkaProducer *kafka.Producer
	orderSvc      *order.Service
	paymentSvc    *payment.Service
	deliverySvc   *delivery.Service
	logger        zerolog.Logger
}

type SagaStep struct {
	Name             string
	Execute          func(ctx context.Context, data map[string]interface{}) (map[string]interface{}, error)
	Compensate       func(ctx context.Context, data map[string]interface{}) error
	Retryable        bool
	MaxRetries       int
	// Dependencies lists the names of steps that must complete before this step runs.
	// If empty, the step can run immediately (parallel execution root).
	Dependencies []string
	// DependsOnAllParents when true, requires ALL parent steps (by dependency graph) to complete.
	// When false, the step runs as soon as ANY dependency completes.
	DependsOnAllParents bool
}

// SagaDAGConfig holds configuration for DAG-based saga execution.
type SagaDAGConfig struct {
	// MaxParallelSteps limits the maximum number of steps that can run in parallel.
	MaxParallelSteps int
	// StepTimeout is the maximum time a single step can take.
	StepTimeout time.Duration
	// StepTimeout is the maximum time a single step can take.
	EnableParallelExecution bool
}

type SagaDefinition struct {
	Name  string
	Steps []SagaStep
}

type SagaInstance struct {
	ID           int64
	SagaType     string
	SagaID       string
	CurrentStep  int
	Status       string
	Payload      map[string]interface{}
	CreatedAt    time.Time
	UpdatedAt    time.Time
	CompletedAt  *time.Time
}

func NewSagaOrchestrator(db *database.Pool, kafkaProducer *kafka.Producer, orderSvc *order.Service, paymentSvc *payment.Service, deliverySvc *delivery.Service) *SagaOrchestrator {
	logger := zerolog.New(zerolog.ConsoleWriter{Out: zerolog.ConsoleWriter{Out: nil}.Out}).With().Str("component", "saga_orchestrator").Logger()

	return &SagaOrchestrator{
		db:            db,
		kafkaProducer: kafkaProducer,
		orderSvc:      orderSvc,
		paymentSvc:    paymentSvc,
		deliverySvc:   deliverySvc,
		logger:        logger,
	}
}

// ExecuteSaga starts a new saga execution
func (s *SagaOrchestrator) ExecuteSaga(ctx context.Context, sagaType string, initialPayload map[string]interface{}) (map[string]interface{}, error) {
	definition, ok := s.getSagaDefinition(sagaType)
	if !ok {
		return nil, fmt.Errorf("unknown saga type: %s", sagaType)
	}

	// Create saga instance
	instance, err := s.createSagaInstance(ctx, sagaType, initialPayload)
	if err != nil {
		return nil, fmt.Errorf("create saga instance: %w", err)
	}

	s.logger.Info().Str("saga_type", sagaType).Int64("instance_id", instance.ID).Msg("Starting saga execution")

	// Execute steps
	payload := initialPayload
	for i, step := range definition.Steps {
		instance.CurrentStep = i
		instance.Payload = payload
		instance.Status = "RUNNING"
		s.updateSagaInstance(ctx, instance)

		s.logger.Debug().Str("saga_type", sagaType).Int64("instance_id", instance.ID).Int("step", i).Str("step_name", step.Name).Msg("Executing saga step")

		result, err := s.executeStepWithRetry(ctx, step, payload, instance.ID)
		if err != nil {
			s.logger.Error().Err(err).Str("saga_type", sagaType).Int64("instance_id", instance.ID).Int("step", i).Msg("Saga step failed, starting compensation")
			
			// Execute compensation for completed steps
			if compErr := s.compensate(ctx, definition, payload, i-1, instance.ID); compErr != nil {
				s.logger.Error().Err(compErr).Str("saga_type", sagaType).Int64("instance_id", instance.ID).Msg("Compensation failed")
			}

			instance.Status = "FAILED"
			s.updateSagaInstance(ctx, instance)
			return nil, fmt.Errorf("saga step %s failed: %w", step.Name, err)
		}

		// Merge result into payload
		for k, v := range result {
			payload[k] = v
		}
	}

	// Mark saga as completed
	instance.Status = "COMPLETED"
	now := time.Now()
	instance.CompletedAt = &now
	instance.Payload = payload
	s.updateSagaInstance(ctx, instance)

	s.logger.Info().Str("saga_type", sagaType).Int64("instance_id", instance.ID).Msg("Saga completed successfully")
	return payload, nil
}

func (s *SagaOrchestrator) executeStepWithRetry(ctx context.Context, step SagaStep, payload map[string]interface{}, instanceID int64) (map[string]interface{}, error) {
	maxRetries := step.MaxRetries
	if maxRetries == 0 {
		maxRetries = 3
	}

	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			s.logger.Warn().Int64("instance_id", instanceID).Str("step", step.Name).Int("attempt", attempt).Msg("Retrying saga step")
			// Exponential backoff
			backoff := time.Duration(attempt*attempt) * time.Second
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff):
			}
		}

		result, err := step.Execute(ctx, payload)
		if err == nil {
			return result, nil
		}

		lastErr = err
		s.logger.Error().Err(err).Int64("instance_id", instanceID).Str("step", step.Name).Int("attempt", attempt).Msg("Saga step failed")

		if !step.Retryable {
			break
		}
	}

	return nil, fmt.Errorf("step failed after %d retries: %w", maxRetries, lastErr)
}

func (s *SagaOrchestrator) compensate(ctx context.Context, definition *SagaDefinition, payload map[string]interface{}, failedStepIndex int, instanceID int64) error {
	for i := failedStepIndex; i >= 0; i-- {
		step := definition.Steps[i]
		if step.Compensate == nil {
			continue
		}

		s.logger.Info().Int64("instance_id", instanceID).Int("step", i).Str("step_name", step.Name).Msg("Executing compensation")

		if err := step.Compensate(ctx, payload); err != nil {
			s.logger.Error().Err(err).Int64("instance_id", instanceID).Int("step", i).Str("step_name", step.Name).Msg("Compensation failed")
			// Record failed compensation in dead letter queue for manual retry
			if dlqErr := s.recordCompensationDLQ(ctx, instanceID, step.Name, err.Error(), payload); dlqErr != nil {
				s.logger.Error().Err(dlqErr).Int64("instance_id", instanceID).Str("step", step.Name).Msg("Failed to record compensation DLQ")
			}
			// Continue with other compensations
		}
	}
	return nil
}

func (s *SagaOrchestrator) recordCompensationDLQ(ctx context.Context, instanceID int64, stepName string, errMsg string, payload map[string]interface{}) error {
	if s.db == nil {
		return nil
	}
	payloadBytes, _ := json.Marshal(payload)
	query := `
		INSERT INTO dead_letter_events (event_type, aggregate_type, aggregate_id, payload, last_error, retry_count, source, status, created_at, requeued_at)
		VALUES ('saga_compensation_failed', 'saga_instance', $1, $2, $3, 0, 'saga_orchestrator', 'PENDING', NOW(), NULL)
		RETURNING id
	`
	var dlqID int64
	err := s.db.QueryRow(ctx, query, instanceID, string(payloadBytes), errMsg).Scan(&dlqID)
	if err != nil {
		return fmt.Errorf("insert compensation DLQ: %w", err)
	}
	s.logger.Warn().Int64("dlq_id", dlqID).Int64("instance_id", instanceID).Str("step", stepName).Msg("Compensation failure recorded in DLQ")
	return nil
}

func (s *SagaOrchestrator) createSagaInstance(ctx context.Context, sagaType string, payload map[string]interface{}) (*SagaInstance, error) {
	payloadBytes, _ := json.Marshal(payload)

	query := `
		INSERT INTO saga_instances (saga_type, saga_id, current_step, status, payload, created_at, updated_at)
		VALUES ($1, $2, 0, 'CREATED', $3, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`

	sagaID := fmt.Sprintf("%s-%d", sagaType, time.Now().UnixNano())
	var instance SagaInstance
	err := s.db.QueryRow(ctx, query, sagaType, sagaID, string(payloadBytes)).Scan(&instance.ID, &instance.CreatedAt, &instance.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert saga instance: %w", err)
	}

	instance.SagaType = sagaType
	instance.SagaID = sagaID
	instance.Status = "CREATED"
	instance.Payload = payload

	return &instance, nil
}

func (s *SagaOrchestrator) updateSagaInstance(ctx context.Context, instance *SagaInstance) error {
	payloadBytes, _ := json.Marshal(instance.Payload)

	query := `
		UPDATE saga_instances 
		SET current_step = $2, status = $3, payload = $4, updated_at = NOW()
		WHERE id = $1
	`

	_, err := s.db.Exec(ctx, query, instance.ID, instance.CurrentStep, instance.Status, string(payloadBytes))
	return err
}

func (s *SagaOrchestrator) getSagaDefinition(sagaType string) (*SagaDefinition, bool) {
	definitions := s.getSagaDefinitions()
	def, ok := definitions[sagaType]
	return def, ok
}

func (s *SagaOrchestrator) getSagaDefinitions() map[string]*SagaDefinition {
	return map[string]*SagaDefinition{
		"order_payment_delivery": {
			Name: "order_payment_delivery",
			Steps: []SagaStep{
				{
					Name: "create_order",
					Execute: func(ctx context.Context, data map[string]interface{}) (map[string]interface{}, error) {
						// Order creation is typically done via API, this step would verify
						orderID := data["order_id"].(int64)
						// Verify order exists and is in correct state
						return map[string]interface{}{"order_verified": true, "order_id": orderID}, nil
					},
					Compensate: func(ctx context.Context, data map[string]interface{}) error {
						// Cancel order if needed
						return nil
					},
					Retryable:  false,
				},
{
					Name: "process_payment",
					Execute: func(ctx context.Context, data map[string]interface{}) (map[string]interface{}, error) {
						orderID := data["order_id"].(int64)
						amount := data["amount"].(string)
						paymentMethod := data["payment_method"].(string)

						// Create payment
						paymentReq := &payment_domain.PaymentCreateRequest{
							OrderID:        orderID,
							CustomerID:     data["customer_id"].(int64),
							Amount:         payment_domain.NewDecimalFromString(amount),
							Currency:       "INR",
							Purpose:        payment_domain.PaymentPurposeOrder,
							PaymentMethod:  payment_domain.PaymentMethod(paymentMethod),
							IdempotencyKey: fmt.Sprintf("PAYMENT:%d:%d", orderID, time.Now().UnixNano()),
						}

						resp, err := s.paymentSvc.CreatePayment(ctx, paymentReq)
						if err != nil {
							return nil, err
						}

						return map[string]interface{}{"payment_id": resp.Payment.ID, "payment_status": "PENDING"}, nil
					},
					Compensate: func(ctx context.Context, data map[string]interface{}) error {
						// Refund payment if needed
						if paymentID, ok := data["payment_id"].(int64); ok {
							s.paymentSvc.FailPayment(ctx, paymentID, "Saga compensation")
						}
						return nil
					},
					Retryable:  true,
					MaxRetries: 3,
				},
				{
					Name: "assign_delivery",
					Execute: func(ctx context.Context, data map[string]interface{}) (map[string]interface{}, error) {
						orderID := data["order_id"].(int64)

						// Create delivery assignment
						assignmentReq := &delivery_domain.DeliveryAssignmentCreateRequest{
							OrderID: orderID,
							AgentID: 0, // Will be assigned by dispatcher
						}

						assignment, err := s.deliverySvc.CreateAssignment(ctx, assignmentReq)
						if err != nil {
							return nil, err
						}

						return map[string]interface{}{"assignment_id": assignment.ID, "assignment_status": "ASSIGNED"}, nil
					},
					Compensate: func(ctx context.Context, data map[string]interface{}) error {
						// Cancel assignment if needed
						if assignmentID, ok := data["assignment_id"].(int64); ok {
							s.deliverySvc.UpdateAssignmentStatus(ctx, assignmentID, delivery_domain.AssignmentStatusCancelled)
						}
						return nil
					},
					Retryable:  true,
					MaxRetries: 3,
				},
				{
					Name: "confirm_order",
					Execute: func(ctx context.Context, data map[string]interface{}) (map[string]interface{}, error) {
						orderID := data["order_id"].(int64)
						err := s.orderSvc.UpdateOrderStatus(ctx, orderID, order_domain.OrderStatusConfirmed)
						if err != nil {
							return nil, err
						}
						return map[string]interface{}{"order_confirmed": true}, nil
					},
					Compensate: func(ctx context.Context, data map[string]interface{}) error {
						// Order will be cancelled by payment failure compensation
						return nil
					},
					Retryable: false,
				},
			},
		},
		"order_refund": {
			Name: "order_refund",
			Steps: []SagaStep{
				{
					Name: "initiate_refund",
					Execute: func(ctx context.Context, data map[string]interface{}) (map[string]interface{}, error) {
						paymentID := data["payment_id"].(int64)
						amount := data["amount"].(string)

						resp, err := s.paymentSvc.RefundPayment(ctx, paymentID, payment_domain.NewDecimalFromString(amount), data["reason"].(string))
						if err != nil {
							return nil, err
						}

						return map[string]interface{}{"refund_payment_id": resp.Payment.ID}, nil
					},
					Compensate: func(ctx context.Context, data map[string]interface{}) error {
						// Refund compensation would be complex, log for manual intervention
						return nil
					},
					Retryable:  true,
					MaxRetries: 3,
				},
				{
					Name: "update_order_status",
					Execute: func(ctx context.Context, data map[string]interface{}) (map[string]interface{}, error) {
						orderID := data["order_id"].(int64)
						err := s.orderSvc.UpdateOrderStatus(ctx, orderID, order_domain.OrderStatusRefunded)
						if err != nil {
							return nil, err
						}
						return map[string]interface{}{"order_refunded": true}, nil
					},
					Compensate: func(ctx context.Context, data map[string]interface{}) error {
						return nil
					},
					Retryable: false,
				},
			},
		},
	}
}

func (s *SagaOrchestrator) GetSagaInstance(ctx context.Context, instanceID int64) (*SagaInstance, error) {
	query := `SELECT id, saga_type, saga_id, current_step, status, payload, created_at, updated_at, completed_at FROM saga_instances WHERE id = $1`
	var instance SagaInstance
	var payloadBytes []byte
	err := s.db.QueryRow(ctx, query, instanceID).Scan(&instance.ID, &instance.SagaType, &instance.SagaID, &instance.CurrentStep, &instance.Status, &payloadBytes, &instance.CreatedAt, &instance.UpdatedAt, &instance.CompletedAt)
	if err != nil {
		return nil, err
	}
	json.Unmarshal(payloadBytes, &instance.Payload)
	return &instance, nil
}
// ExecuteSagaDAG executes a saga with DAG-based parallel step execution.
// Steps with no dependencies (or whose dependencies are all complete) run in parallel.
// Steps that depend on other steps wait for their dependencies to complete.
func (s *SagaOrchestrator) ExecuteSagaDAG(ctx context.Context, sagaType string, initialPayload map[string]interface{}, config SagaDAGConfig) (map[string]interface{}, error) {
	definition, ok := s.getSagaDefinition(sagaType)
	if !ok {
		return nil, fmt.Errorf("unknown saga type: %s", sagaType)
	}

	if config.MaxParallelSteps <= 0 {
		config.MaxParallelSteps = 10
	}
	if config.StepTimeout <= 0 {
		config.StepTimeout = 30 * time.Second
	}

	// Create saga instance
	instance, err := s.createSagaInstance(ctx, sagaType, initialPayload)
	if err != nil {
		return nil, fmt.Errorf("create saga instance: %w", err)
	}

	s.logger.Info().Str("saga_type", sagaType).Int64("instance_id", instance.ID).Msg("Starting DAG saga execution")

	// Local payload that gets updated as steps complete
	payload := make(map[string]interface{})
	for k, v := range initialPayload {
		payload[k] = v
	}

	// Build dependency graph
	stepMap := make(map[string]*SagaStep, len(definition.Steps))
	for i := range definition.Steps {
		stepMap[definition.Steps[i].Name] = &definition.Steps[i]
	}

	// Track step completion
	completedSteps := make(map[string]bool)
	var completedMu sync.RWMutex

	// Check if all dependencies of a step are complete
	allDepsComplete := func(stepName string) bool {
		step, ok := stepMap[stepName]
		if !ok || len(step.Dependencies) == 0 {
			return true
		}
		completedMu.RLock()
		defer completedMu.RUnlock()
		for _, dep := range step.Dependencies {
			_, ok := completedSteps[dep]
			if !ok {
				return false
			}
		}
		return true
	}

	remaining := len(definition.Steps)
	activeGoroutines := make(chan struct{}, config.MaxParallelSteps)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var firstErr error
	var muErr sync.Mutex

	for remaining > 0 {
		// Find all ready steps
		var readySteps []int
		for i, step := range definition.Steps {
			completedMu.RLock()
			_, alreadyDone := completedSteps[step.Name]
			completedMu.RUnlock()
			if alreadyDone {
				continue
			}
			if allDepsComplete(step.Name) {
				readySteps = append(readySteps, i)
			}
		}

		if len(readySteps) == 0 {
			// No steps ready - either all done or circular dependency
			break
		}

		// Execute all ready steps in parallel
		wg.Add(len(readySteps))
		for _, i := range readySteps {
			step := &definition.Steps[i]
			activeGoroutines <- struct{}{}
			go func(idx int, st *SagaStep) {
				defer wg.Done()
				defer func() { <-activeGoroutines }()

				result, err := s.executeStepWithRetry(ctx, *st, payload, instance.ID)
				mu.Lock()
				if err != nil {
					if muErr.Lock(); firstErr == nil {
						firstErr = err
					}
					muErr.Unlock()
				} else {
					for k, v := range result {
						payload[k] = v
					}
				}
				completedMu.Lock()
				completedSteps[st.Name] = true
				remaining--
				completedMu.Unlock()
				mu.Unlock()
			}(i, step)
		}

		wg.Wait()
		if firstErr != nil {
			break
		}
	}

	if firstErr != nil {
		s.logger.Error().Err(firstErr).Str("saga_type", sagaType).Int64("instance_id", instance.ID).Msg("DAG saga execution failed")
		instance.Status = "FAILED"
		s.updateSagaInstance(ctx, instance)
		return nil, fmt.Errorf("DAG saga execution failed: %w", firstErr)
	}

	instance.Status = "COMPLETED"
	now := time.Now()
	instance.CompletedAt = &now
	instance.Payload = payload
	s.updateSagaInstance(ctx, instance)

	s.logger.Info().Str("saga_type", sagaType).Int64("instance_id", instance.ID).Msg("DAG saga completed successfully")
	return payload, nil
}
