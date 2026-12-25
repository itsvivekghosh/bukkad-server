package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/bhukkad/commerce/internal/service/delivery"
	order_svc "github.com/bhukkad/commerce/internal/service/order"
	payment_svc "github.com/bhukkad/commerce/internal/service/payment"
	"github.com/bhukkad/commerce/pkg/kafka"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestConsumer() *Consumer {
	c := &Consumer{
		logger:   zerolog.Nop(),
		handlers: make(map[string]EventHandler),
		stopCh:   make(chan struct{}),
	}
	c.registerHandlers()
	return c
}

func TestConsumer_ProcessMessageDispatch(t *testing.T) {
	c := newTestConsumer()
	ctx := context.Background()

	assert.Len(t, c.handlers, 10)

	// unknown topic -> nil (skip)
	assert.NoError(t, c.processMessage(ctx, kafka.Message{Key: []byte("unknown.topic"), Value: []byte(`{}`)}))

	valid := []struct {
		topic string
		val   interface{}
	}{
		{"order.created", order_svc.OrderCreatedEvent{OrderID: 1, CustomerID: 2}},
		{"order.status_changed", order_svc.OrderStatusChangedEvent{OrderID: 1, OldStatus: "CREATED", NewStatus: "CONFIRMED"}},
		{"order.status_changed", order_svc.OrderStatusChangedEvent{OrderID: 1, NewStatus: "DELIVERED"}},
		{"order.cancelled", map[string]interface{}{"order_id": 1}},
		{"payment.completed", payment_svc.PaymentCompletedEvent{PaymentID: 5, OrderID: 1}},
		{"payment.failed", map[string]interface{}{"payment_id": 5}},
		{"payment.refunded", map[string]interface{}{"payment_id": 5}},
		{"assignment.created", map[string]interface{}{"assignment_id": 3}},
		{"assignment.status_changed", delivery.AssignmentStatusChangedEvent{AssignmentID: 3, Status: "PICKED_UP"}},
		{"assignment.status_changed", delivery.AssignmentStatusChangedEvent{AssignmentID: 3, Status: "DELIVERED"}},
		{"delivery.proof_created", map[string]interface{}{"id": 1}},
		{"delivery.proof_verified", map[string]interface{}{"id": 1}},
	}
	for _, tc := range valid {
		b, _ := json.Marshal(tc.val)
		assert.NoError(t, c.processMessage(ctx, kafka.Message{Key: []byte(tc.topic), Value: b}), tc.topic)
	}

	// malformed JSON for each handler -> error
	for topic := range c.handlers {
		err := c.processMessage(ctx, kafka.Message{Key: []byte(topic), Value: []byte(`{bad`)})
		assert.Error(t, err, topic)
		if topic == "order.created" {
			assert.Contains(t, err.Error(), "unmarshal order.created")
		}
	}
	_ = errors.New
	require.NotNil(t, c)
}

func TestConsumer_StartStopWithoutReader(t *testing.T) {
	// Start accesses c.reader.Config() -> nil reader would panic; construct with real reader via NewConsumer.
	c := NewConsumer(ConsumerConfig{Brokers: []string{"localhost:9092"}, GroupID: "g", Topics: []string{"t"}, MinBytes: 1, MaxBytes: 1000}, nil, nil, nil, nil, nil)
	ctx, cancel := context.WithCancel(context.Background())
	// Start spawns run loop which will try FetchMessage and fail repeatedly until ctx cancel; stop quickly.
	require.NoError(t, c.Start(ctx))
	assert.ErrorContains(t, c.Start(ctx), "already running")
	cancel()
	require.NoError(t, c.Stop())
	// second Stop: not running -> nil (note: Stop closes stopCh only when running)
	assert.NoError(t, c.Stop())
}

func TestConsumer_StopNotRunning(t *testing.T) {
	c := newTestConsumer()
	assert.NoError(t, c.Stop())
}
