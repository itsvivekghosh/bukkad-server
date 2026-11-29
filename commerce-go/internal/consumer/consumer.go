package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/bhukkad/commerce-go/internal/service/delivery"
	"github.com/bhukkad/commerce-go/internal/service/order"
	"github.com/bhukkad/commerce-go/internal/service/payment"
	"github.com/bhukkad/commerce-go/pkg/kafka"
	"github.com/rs/zerolog"
)

type Consumer struct {
	reader        *kafka.Reader
	orderSvc      *order.Service
	paymentSvc    *payment.Service
	deliverySvc   *delivery.Service
	logger        zerolog.Logger
	handlers      map[string]EventHandler
	mu            sync.RWMutex
	running       bool
	stopCh        chan struct{}
}

type EventHandler func(ctx context.Context, key, value []byte) error

type ConsumerConfig struct {
	Brokers        []string
	GroupID        string
	Topics         []string
	MinBytes       int
	MaxBytes       int
	MaxWait        time.Duration
	CommitInterval time.Duration
}

func NewConsumer(cfg ConsumerConfig, orderSvc *order.Service, paymentSvc *payment.Service, deliverySvc *delivery.Service) *Consumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        cfg.Brokers,
		GroupID:        cfg.GroupID,
		Topics:         cfg.Topics,
		MinBytes:       cfg.MinBytes,
		MaxBytes:       cfg.MaxBytes,
		MaxWait:        cfg.MaxWait,
		CommitInterval: cfg.CommitInterval,
	})

	c := &Consumer{
		reader:     reader,
		orderSvc:   orderSvc,
		paymentSvc: paymentSvc,
		deliverySvc: deliverySvc,
		logger:     zerolog.New(zerolog.ConsoleWriter{Out: log.Writer()}).With().Timestamp().Logger(),
		handlers:   make(map[string]EventHandler),
		stopCh:     make(chan struct{}),
	}

	c.registerHandlers()
	return c
}

func (c *Consumer) registerHandlers() {
	// Order events
	c.handlers["order.created"] = c.handleOrderCreated
	c.handlers["order.status_changed"] = c.handleOrderStatusChanged
	c.handlers["order.cancelled"] = c.handleOrderCancelled

	// Payment events
	c.handlers["payment.completed"] = c.handlePaymentCompleted
	c.handlers["payment.failed"] = c.handlePaymentFailed
	c.handlers["payment.refunded"] = c.handlePaymentRefunded

	// Delivery events
	c.handlers["assignment.created"] = c.handleAssignmentCreated
	c.handlers["assignment.status_changed"] = c.handleAssignmentStatusChanged
	c.handlers["delivery.proof_created"] = c.handleDeliveryProofCreated
	c.handlers["delivery.proof_verified"] = c.handleDeliveryProofVerified
}

func (c *Consumer) Start(ctx context.Context) error {
	c.mu.Lock()
	if c.running {
		c.mu.Unlock()
		return fmt.Errorf("consumer already running")
	}
	c.running = true
	c.mu.Unlock()

	c.logger.Info().Str("topic", c.reader.Config().Topic).Msg("Starting Kafka consumer")

	go c.run(ctx)
	return nil
}

func (c *Consumer) Stop() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.running {
		return nil
	}

	close(c.stopCh)
	c.running = false
	c.logger.Info().Msg("Stopping Kafka consumer")
	return c.reader.Close()
}

func (c *Consumer) run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			c.logger.Info().Msg("Context cancelled, stopping consumer")
			return
		case <-c.stopCh:
			c.logger.Info().Msg("Stop signal received, stopping consumer")
			return
		default:
			msg, err := c.reader.FetchMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				c.logger.Error().Err(err).Msg("Failed to fetch message")
				time.Sleep(time.Second)
				continue
			}

			if err := c.processMessage(ctx, msg); err != nil {
				c.logger.Error().Err(err).Str("topic", msg.Topic).Int("partition", msg.Partition).Int64("offset", msg.Offset).Msg("Failed to process message")
				// Don't commit offset, let it retry
				continue
			}

			if err := c.reader.CommitMessages(ctx, msg); err != nil {
				c.logger.Error().Err(err).Msg("Failed to commit message")
			}
		}
	}
}

func (c *Consumer) processMessage(ctx context.Context, msg kafka.Message) error {
	eventType := string(msg.Key)
	c.logger.Debug().Str("event_type", eventType).Int64("offset", msg.Offset).Msg("Processing event")

	handler, ok := c.handlers[eventType]
	if !ok {
		c.logger.Warn().Str("event_type", eventType).Msg("No handler for event type")
		return nil // Don't fail, just skip unknown events
	}

	return handler(ctx, msg.Key, msg.Value)
}

// Order event handlers
func (c *Consumer) handleOrderCreated(ctx context.Context, key, value []byte) error {
	var event order.OrderCreatedEvent
	if err := json.Unmarshal(value, &event); err != nil {
		return fmt.Errorf("unmarshal order.created: %w", err)
	}

	c.logger.Info().Int64("order_id", event.OrderID).Msg("Processing order.created event")

	// Trigger delivery assignment
	// This would typically call a delivery service to assign a rider
	// For now, we'll publish an assignment event
	_ = map[string]interface{}{
		"order_id":      event.OrderID,
		"customer_id":   event.CustomerID,
		"restaurant_id": event.RestaurantID,
		"total_amount":  event.TotalAmount,
		"scheduled_at":  event.ScheduledAt,
	}

	// Publish to assignment topic
	// In a real implementation, this would be handled by a saga or orchestrator
	c.logger.Info().Int64("order_id", event.OrderID).Msg("Order created, ready for assignment")

	return nil
}

func (c *Consumer) handleOrderStatusChanged(ctx context.Context, key, value []byte) error {
	var event order.OrderStatusChangedEvent
	if err := json.Unmarshal(value, &event); err != nil {
		return fmt.Errorf("unmarshal order.status_changed: %w", err)
	}

	c.logger.Info().
		Int64("order_id", event.OrderID).
		Str("old_status", event.OldStatus).
		Str("new_status", event.NewStatus).
		Msg("Processing order.status_changed event")

	// If order is confirmed, trigger payment processing
	if event.NewStatus == "CONFIRMED" {
		c.logger.Info().Int64("order_id", event.OrderID).Msg("Order confirmed, payment should be processed")
	}

	// If order is delivered, trigger settlement
	if event.NewStatus == "DELIVERED" {
		c.logger.Info().Int64("order_id", event.OrderID).Msg("Order delivered, trigger settlement")
	}

	return nil
}

func (c *Consumer) handleOrderCancelled(ctx context.Context, key, value []byte) error {
	var event map[string]interface{}
	if err := json.Unmarshal(value, &event); err != nil {
		return fmt.Errorf("unmarshal order.cancelled: %w", err)
	}

	c.logger.Info().Interface("event", event).Msg("Processing order.cancelled event")

	// Trigger refund if payment was made
	// This would be handled by saga orchestrator

	return nil
}

// Payment event handlers
func (c *Consumer) handlePaymentCompleted(ctx context.Context, key, value []byte) error {
	var event payment.PaymentCompletedEvent
	if err := json.Unmarshal(value, &event); err != nil {
		return fmt.Errorf("unmarshal payment.completed: %w", err)
	}

	c.logger.Info().
		Int64("payment_id", event.PaymentID).
		Int64("order_id", event.OrderID).
		Str("provider", event.Provider).
		Msg("Processing payment.completed event")

	// Update order status to CONFIRMED
	// This would be done via order service

	return nil
}

func (c *Consumer) handlePaymentFailed(ctx context.Context, key, value []byte) error {
	var event map[string]interface{}
	if err := json.Unmarshal(value, &event); err != nil {
		return fmt.Errorf("unmarshal payment.failed: %w", err)
	}

	c.logger.Info().Interface("event", event).Msg("Processing payment.failed event")

	// Update order status to PAYMENT_FAILED or CANCELLED
	// Trigger retry or cancellation

	return nil
}

func (c *Consumer) handlePaymentRefunded(ctx context.Context, key, value []byte) error {
	var event map[string]interface{}
	if err := json.Unmarshal(value, &event); err != nil {
		return fmt.Errorf("unmarshal payment.refunded: %w", err)
	}

	c.logger.Info().Interface("event", event).Msg("Processing payment.refunded event")

	// Update order status to REFUNDED

	return nil
}

// Delivery event handlers
func (c *Consumer) handleAssignmentCreated(ctx context.Context, key, value []byte) error {
	var event map[string]interface{}
	if err := json.Unmarshal(value, &event); err != nil {
		return fmt.Errorf("unmarshal assignment.created: %w", err)
	}

	c.logger.Info().Interface("event", event).Msg("Processing assignment.created event")

	return nil
}

func (c *Consumer) handleAssignmentStatusChanged(ctx context.Context, key, value []byte) error {
	var event delivery.AssignmentStatusChangedEvent
	if err := json.Unmarshal(value, &event); err != nil {
		return fmt.Errorf("unmarshal assignment.status_changed: %w", err)
	}

	c.logger.Info().
		Int64("assignment_id", event.AssignmentID).
		Str("status", event.Status).
		Msg("Processing assignment.status_changed event")

	// If assignment is picked up, update order status
	if event.Status == "PICKED_UP" {
		c.logger.Info().Int64("assignment_id", event.AssignmentID).Msg("Order picked up by rider")
	}

	// If assignment is delivered, update order status
	if event.Status == "DELIVERED" {
		c.logger.Info().Int64("assignment_id", event.AssignmentID).Msg("Order delivered by rider")
	}

	return nil
}

func (c *Consumer) handleDeliveryProofCreated(ctx context.Context, key, value []byte) error {
	var event map[string]interface{}
	if err := json.Unmarshal(value, &event); err != nil {
		return fmt.Errorf("unmarshal delivery.proof_created: %w", err)
	}

	c.logger.Info().Interface("event", event).Msg("Processing delivery.proof_created event")

	return nil
}

func (c *Consumer) handleDeliveryProofVerified(ctx context.Context, key, value []byte) error {
	var event map[string]interface{}
	if err := json.Unmarshal(value, &event); err != nil {
		return fmt.Errorf("unmarshal delivery.proof_verified: %w", err)
	}

	c.logger.Info().Interface("event", event).Msg("Processing delivery.proof_verified event")

	return nil
}