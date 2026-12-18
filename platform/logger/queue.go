package logger

import (
	"context"
	"fmt"
	"time"
)

// QueueLogger provides structured logging for message queue operations
type QueueLogger struct {
	logger *Logger
}

// NewQueueLogger creates a new queue logger
func NewQueueLogger(logger *Logger) *QueueLogger {
	return &QueueLogger{logger: logger}
}

// QueueEventType represents queue event types
type QueueEventType string

const (
	QueueEventPublish      QueueEventType = "publish"
	QueueEventConsume      QueueEventType = "consume"
	QueueEventAck          QueueEventType = "ack"
	QueueEventNack         QueueEventType = "nack"
	QueueEventRetry        QueueEventType = "retry"
	QueueEventDeadLetter   QueueEventType = "dead_letter"
	QueueEventRequeue      QueueEventType = "requeue"
	QueueEventSubscribe    QueueEventType = "subscribe"
	QueueEventUnsubscribe  QueueEventType = "unsubscribe"
	QueueEventLag          QueueEventType = "lag"
	QueueEventBackpressure QueueEventType = "backpressure"
)

// LogEvent logs a queue event with standard fields
func (q *QueueLogger) LogEvent(ctx context.Context, eventType QueueEventType, topic, partition, consumerGroup, messageID string, latency time.Duration, err error, metadata map[string]any) {
	fields := map[string]any{
		"queue_event":      string(eventType),
		"queue_topic":      topic,
		"queue_partition":  partition,
		"queue_consumer_group": consumerGroup,
		"queue_message_id":  messageID,
		"queue_latency_ms":  latency.Milliseconds(),
		"queue_latency_ns":  latency.Nanoseconds(),
	}
	
	if err != nil {
		fields["error"] = err.Error()
		fields["queue_error"] = true
	}
	
	for k, v := range metadata {
		fields[k] = v
	}
	
	ctx = SetComponent(ctx, "queue")
	
	if err != nil {
		q.logger.ErrorContext(ctx, fmt.Sprintf("queue_%s_failed", eventType), fields)
	} else if eventType == QueueEventLag || eventType == QueueEventBackpressure || eventType == QueueEventDeadLetter {
		q.logger.WarnContext(ctx, fmt.Sprintf("queue_%s", eventType), fields)
	} else {
		q.logger.DebugContext(ctx, fmt.Sprintf("queue_%s", eventType), fields)
	}
}

// Publish logs a message publish event
func (q *QueueLogger) Publish(ctx context.Context, topic, partition, messageID, key string, payloadSize int, latency time.Duration, err error, metadata map[string]any) {
	meta := map[string]any{
		"message_key":     key,
		"payload_size":    payloadSize,
	}
	for k, v := range metadata {
		meta[k] = v
	}
	q.LogEvent(ctx, QueueEventPublish, topic, partition, "", "", latency, err, meta)
}

// Consume logs a message consume event
func (q *QueueLogger) Consume(ctx context.Context, topic, partition, consumerGroup, messageID, key string, payloadSize int, latency time.Duration, err error, metadata map[string]any) {
	meta := map[string]any{
		"message_key":     key,
		"payload_size":    payloadSize,
	}
	for k, v := range metadata {
		meta[k] = v
	}
	q.LogEvent(ctx, QueueEventConsume, topic, partition, consumerGroup, "", latency, err, meta)
}

// Ack logs a message acknowledgment
func (q *QueueLogger) Ack(ctx context.Context, topic, partition, consumerGroup, messageID string, latency time.Duration, err error, metadata map[string]any) {
	q.LogEvent(ctx, QueueEventAck, topic, partition, consumerGroup, "", latency, err, metadata)
}

// Nack logs a negative acknowledgment
func (q *QueueLogger) Nack(ctx context.Context, topic, partition, consumerGroup, messageID string, requeue bool, latency time.Duration, err error, metadata map[string]any) {
	meta := map[string]any{"requeue": requeue}
	for k, v := range metadata {
		meta[k] = v
	}
	q.LogEvent(ctx, QueueEventNack, topic, partition, consumerGroup, "", latency, err, meta)
}

// Retry logs a message retry
func (q *QueueLogger) Retry(ctx context.Context, topic, partition, consumerGroup, messageID string, attempt int, latency time.Duration, err error, metadata map[string]any) {
	meta := map[string]any{"retry_attempt": attempt}
	for k, v := range metadata {
		meta[k] = v
	}
	q.LogEvent(ctx, QueueEventRetry, topic, partition, consumerGroup, "", latency, err, meta)
}

// DeadLetter logs a dead letter event
func (q *QueueLogger) DeadLetter(ctx context.Context, topic, partition, consumerGroup, messageID, reason string, metadata map[string]any) {
	meta := map[string]any{"dead_letter_reason": reason}
	for k, v := range metadata {
		meta[k] = v
	}
	q.LogEvent(ctx, QueueEventDeadLetter, topic, partition, consumerGroup, "", 0, nil, meta)
}

// Requeue logs a message requeue event
func (q *QueueLogger) Requeue(ctx context.Context, topic, partition, consumerGroup, messageID, reason string, metadata map[string]any) {
	meta := map[string]any{"requeue_reason": reason}
	for k, v := range metadata {
		meta[k] = v
	}
	q.LogEvent(ctx, QueueEventRequeue, topic, partition, consumerGroup, "", 0, nil, meta)
}

// Subscribe logs a consumer subscription
func (q *QueueLogger) Subscribe(ctx context.Context, topic, consumerGroup string, partitions []int, metadata map[string]any) {
	meta := map[string]any{"partitions": partitions}
	for k, v := range metadata {
		meta[k] = v
	}
	q.LogEvent(ctx, QueueEventSubscribe, topic, "", "", "", 0, nil, meta)
}

// Unsubscribe logs a consumer unsubscription
func (q *QueueLogger) Unsubscribe(ctx context.Context, topic, consumerGroup string, metadata map[string]any) {
	q.LogEvent(ctx, QueueEventUnsubscribe, topic, "", consumerGroup, "", 0, nil, metadata)
}

// Lag logs consumer lag metrics
func (q *QueueLogger) Lag(ctx context.Context, topic, partition, consumerGroup string, lag int64, latency time.Duration, metadata map[string]any) {
	meta := map[string]any{"consumer_lag": lag}
	for k, v := range metadata {
		meta[k] = v
	}
	q.LogEvent(ctx, QueueEventLag, topic, partition, consumerGroup, "", latency, nil, meta)
}

// Backpressure logs backpressure events
func (q *QueueLogger) Backpressure(ctx context.Context, topic, consumerGroup string, pendingCount int, maxPending int, metadata map[string]any) {
	meta := map[string]any{
		"pending_count":  pendingCount,
		"max_pending":    maxPending,
		"utilization_pct": float64(pendingCount) / float64(maxPending) * 100,
	}
	for k, v := range metadata {
		meta[k] = v
	}
	q.LogEvent(ctx, QueueEventBackpressure, topic, "", consumerGroup, "", 0, nil, meta)
}

// CommitOffset logs offset commit
func (q *QueueLogger) CommitOffset(ctx context.Context, topic, partition, consumerGroup string, offset int64, latency time.Duration, err error, metadata map[string]any) {
	meta := map[string]any{"committed_offset": offset}
	for k, v := range metadata {
		meta[k] = v
	}
	q.LogEvent(ctx, QueueEventAck, topic, partition, consumerGroup, "", latency, err, meta)
}

// ConsumerLagAlert logs a consumer lag alert
func (q *QueueLogger) ConsumerLagAlert(ctx context.Context, topic, consumerGroup string, currentLag, threshold int64, metadata map[string]any) {
	meta := map[string]any{
		"current_lag":  currentLag,
		"threshold":    threshold,
		"severity":     "warning",
	}
	for k, v := range metadata {
		meta[k] = v
	}
	q.LogEvent(ctx, QueueEventLag, topic, "", consumerGroup, "", 0, nil, meta)
}

// MessageTooLarge logs oversized message
func (q *QueueLogger) MessageTooLarge(ctx context.Context, topic, partition string, messageID string, size, maxSize int, metadata map[string]any) {
	meta := map[string]any{
		"message_size": size,
		"max_size":     maxSize,
		"severity":     "error",
	}
	for k, v := range metadata {
		meta[k] = v
	}
	q.LogEvent(ctx, QueueEventPublish, topic, partition, "", "", 0, fmt.Errorf("message too large: %d bytes (max: %d)", size, maxSize), meta)
}