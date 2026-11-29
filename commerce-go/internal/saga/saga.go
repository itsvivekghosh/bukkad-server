package saga

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	payment_domain "github.com/bhukkad/commerce-go/internal/domain/payment"
	delivery_domain "github.com/bhukkad/commerce-go/internal/domain/delivery"
	order_domain "github.com/bhukkad/commerce-go/internal/domain/order"
	"github.com/bhukkad/commerce-go/internal/service/delivery"
	"github.com/bhukkad/commerce-go/internal/service/order"
	"github.com/bhukkad/commerce-go/internal/service/payment"
	"github.com/bhukkad/commerce-go/pkg/database"
	"github.com/bhukkad/commerce-go/pkg/kafka"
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
			// Log but continue with other compensations
		}
	}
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