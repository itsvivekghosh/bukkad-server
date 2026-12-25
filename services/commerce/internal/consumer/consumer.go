package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	"github.com/bhukkad/commerce/internal/service/delivery"
	"github.com/bhukkad/commerce/internal/service/order"
	"github.com/bhukkad/commerce/internal/service/payment"
	"github.com/bhukkad/commerce/internal/observability"
	"github.com/bhukkad/commerce/pkg/kafka"
	"github.com/bhukkad/commerce/pkg/redis"
	"github.com/rs/zerolog"
)

type Consumer struct {
	reader        *kafka.Reader
	orderSvc      *order.Service
	paymentSvc    *payment.Service
	deliverySvc   *delivery.Service
	redis         redis.ClientInterface
	metrics       *observability.Metrics
	logger        zerolog.Logger
	handlers      map[string]EventHandler
	mu            sync.RWMutex
	running       bool
	stopCh        chan struct{}
	// committedOffsets tracks the last committed offset per partition
	committedOffsets map[int]int64
	committedMu      sync.RWMutex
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

func NewConsumer(cfg ConsumerConfig, orderSvc *order.Service, paymentSvc *payment.Service, deliverySvc *delivery.Service, redisClient redis.ClientInterface, metrics *observability.Metrics) *Consumer {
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
		redis:      redisClient,
		metrics:    metrics,
		logger:     zerolog.New(zerolog.ConsoleWriter{Out: log.Writer()}).With().Timestamp().Logger(),
		handlers:   make(map[string]EventHandler),
		stopCh:     make(chan struct{}),
		committedOffsets: make(map[int]int64),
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
	// Start lag monitoring goroutine
	go c.monitorLag(ctx)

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
			} else {
				c.committedMu.Lock()
				c.committedOffsets[msg.Partition] = msg.Offset + 1
				c.committedMu.Unlock()
			}
		}
	}
}

// monitorLag periodically records Kafka consumer lag metrics.
func (c *Consumer) monitorLag(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			c.recordConsumerLag(ctx)
		}
	}
}

// recordConsumerLag queries Kafka for partition offsets and records lag metrics.
// recordConsumerLag queries Kafka for partition offsets and records lag metrics.
// recordConsumerLag queries Kafka for partition offsets and records lag metrics.
func (c *Consumer) recordConsumerLag(ctx context.Context) {
	if c.metrics == nil {
		return
	}

	topic := c.reader.Config().Topic

	// Connect to Kafka broker to get partition high-water marks
	broker := c.reader.Config().Brokers[0]
	conn, err := kafka.DialContext(ctx, "tcp", broker)
	if err != nil {
		c.logger.Error().Err(err).Str("broker", broker).Msg("Failed to connect to Kafka for lag monitoring")
		return
	}
	defer conn.Close()

	partitions, err := conn.ReadPartitions(topic)
	if err != nil {
		c.logger.Error().Err(err).Msg("Failed to read partitions for lag monitoring")
		return
	}

	for _, partition := range partitions {
		// Connect to the partition leader to get high-water mark
		addr := net.JoinHostPort(partition.Leader.Host, fmt.Sprintf("%d", partition.Leader.Port))
		leaderConn, err := kafka.DialLeader(ctx, "tcp", addr, topic, partition.ID)
		if err != nil {
			c.logger.Debug().Err(err).Str("topic", topic).Int("partition", partition.ID).Msg("Failed to dial partition leader")
			continue
		}

		_, hwMark, err := leaderConn.ReadOffsets()
		if err != nil {
			c.logger.Debug().Err(err).Str("topic", topic).Int("partition", partition.ID).Msg("Failed to get high-water mark")
			leaderConn.Close()
			continue
		}
		leaderConn.Close()

		// Get committed offset from our local tracking
		c.committedMu.RLock()
		committedOffset := c.committedOffsets[partition.ID]
		c.committedMu.RUnlock()

		lag := float64(hwMark - committedOffset)
		if lag < 0 {
			lag = 0
		}

		c.metrics.RecordKafkaLag(topic, fmt.Sprintf("%d", partition.ID), lag)
	}
}
func (c *Consumer) processMessage(ctx context.Context, msg kafka.Message) error {
	eventType := string(msg.Key)
	c.logger.Debug().Str("event_type", eventType).Int64("offset", msg.Offset).Msg("Processing event")

	// Idempotency: skip already-processed messages
	msgID := fmt.Sprintf("%s:%d:%d:%s", msg.Topic, msg.Partition, msg.Offset, string(msg.Key))
	if c.isProcessed(ctx, msgID) {
		c.logger.Debug().Str("event_type", eventType).Int64("offset", msg.Offset).Msg("Duplicate message, skipping")
		return nil
	}

	handler, ok := c.handlers[eventType]
	if !ok {
		c.logger.Warn().Str("event_type", eventType).Msg("No handler for event type")
		return nil // Don't fail, just skip unknown events
	}

	if err := handler(ctx, msg.Key, msg.Value); err != nil {
		return err
	}

	// Mark as processed after successful handling
	if err := c.markProcessed(ctx, msgID); err != nil {
		c.logger.Warn().Err(err).Str("msg_id", msgID).Msg("Failed to mark message as processed")
	}

	return nil
}

// isProcessed checks if a message has already been processed
func (c *Consumer) isProcessed(ctx context.Context, msgID string) bool {
	if c.redis == nil {
		return false
	}
	key := fmt.Sprintf("consumer:processed:%s", msgID)
	val, err := c.redis.Get(ctx, key).Result()
	if err != nil {
		// Redis error - fail open (process the message)
		return false
	}
	return val == "1"
}

// markProcessed marks a message as processed with a 24-hour TTL
func (c *Consumer) markProcessed(ctx context.Context, msgID string) error {
	if c.redis == nil {
		return nil
	}
	key := fmt.Sprintf("consumer:processed:%s", msgID)
	return c.redis.Set(ctx, key, "1", 24*time.Hour).Err()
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