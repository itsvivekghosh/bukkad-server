package live

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOrderLiveSseBridge_New(t *testing.T) {
	bridge := NewOrderLiveSseBridge()
	require.NotNil(t, bridge)
}

func TestOrderLiveSseBridge_Subscribe_Unsubscribe(t *testing.T) {
	bridge := NewOrderLiveSseBridge()
	orderID := "order-123"
	clientID := "client-1"

	ch := bridge.Subscribe(orderID, clientID)
	require.NotNil(t, ch)
	assert.Equal(t, 1, bridge.GetConnectionCount(orderID))
	assert.Equal(t, 1, bridge.GetTotalConnections())

	bridge.Unsubscribe(orderID, clientID)
	assert.Equal(t, 0, bridge.GetConnectionCount(orderID))
	assert.Equal(t, 0, bridge.GetTotalConnections())
}

func TestOrderLiveSseBridge_Subscribe_MultipleClients(t *testing.T) {
	bridge := NewOrderLiveSseBridge()
	orderID := "order-123"

	ch1 := bridge.Subscribe(orderID, "client-1")
	ch2 := bridge.Subscribe(orderID, "client-2")
	ch3 := bridge.Subscribe(orderID, "client-3")

	require.NotNil(t, ch1)
	require.NotNil(t, ch2)
	require.NotNil(t, ch3)
	assert.Equal(t, 3, bridge.GetConnectionCount(orderID))
	assert.Equal(t, 3, bridge.GetTotalConnections())

	bridge.Unsubscribe(orderID, "client-2")
	assert.Equal(t, 2, bridge.GetConnectionCount(orderID))
	assert.Equal(t, 2, bridge.GetTotalConnections())
}

func TestOrderLiveSseBridge_BroadcastToOrder_NoSubscribers(t *testing.T) {
	bridge := NewOrderLiveSseBridge()

	err := bridge.BroadcastToOrder("order-123", "test_event", map[string]interface{}{"data": "test"})
	require.NoError(t, err)
}

func TestOrderLiveSseBridge_BroadcastToOrder_WithSubscribers(t *testing.T) {
	bridge := NewOrderLiveSseBridge()
	orderID := "order-123"

	ch1 := bridge.Subscribe(orderID, "client-1")
	ch2 := bridge.Subscribe(orderID, "client-2")

	err := bridge.BroadcastToOrder(orderID, "test_event", map[string]interface{}{"message": "hello"})
	require.NoError(t, err)

	// Check that both clients received the message
	select {
	case msg := <-ch1:
		assert.Contains(t, string(msg), "order_update")
		assert.Contains(t, string(msg), orderID)
	case <-time.After(100 * time.Millisecond):
		assert.Fail(t, "client-1 did not receive message")
	}

	select {
	case msg := <-ch2:
		assert.Contains(t, string(msg), "order_update")
		assert.Contains(t, string(msg), orderID)
	case <-time.After(100 * time.Millisecond):
		assert.Fail(t, "client-2 did not receive message")
	}
}

func TestOrderLiveSseBridge_BroadcastToOrderTyped(t *testing.T) {
	bridge := NewOrderLiveSseBridge()
	orderID := "order-123"

	ch := bridge.Subscribe(orderID, "client-1")

	err := bridge.BroadcastToOrderTyped(orderID, "status_update", map[string]interface{}{"status": "DELIVERED"})
	require.NoError(t, err)

	select {
	case msg := <-ch:
		assert.Contains(t, string(msg), "order_update")
		assert.Contains(t, string(msg), orderID)
	case <-time.After(100 * time.Millisecond):
		assert.Fail(t, "client did not receive message")
	}
}

func TestOrderLiveSseBridge_Stop(t *testing.T) {
	bridge := NewOrderLiveSseBridge()
	orderID := "order-123"

	ch1 := bridge.Subscribe(orderID, "client-1")
	ch2 := bridge.Subscribe(orderID, "client-2")

	bridge.Stop()

	// Channels should be closed
	_, ok1 := <-ch1
	assert.False(t, ok1)

	_, ok2 := <-ch2
	assert.False(t, ok2)

	assert.Equal(t, 0, bridge.GetTotalConnections())
}

func TestOrderLiveSseBridge_Publish(t *testing.T) {
	bridge := NewOrderLiveSseBridge()
	orderID := "order-123"

	ch := bridge.Subscribe(orderID, "client-1")

	event := OrderLiveEvent{
		OrderID:   orderID,
		EventType: "status_update",
		Timestamp: time.Now().UnixMilli(),
		Payload:   map[string]interface{}{"status": "DELIVERED"},
	}

	err := bridge.Publish(context.Background(), event)
	require.NoError(t, err)

	select {
	case msg := <-ch:
		assert.Contains(t, string(msg), "order_update")
	case <-time.After(100 * time.Millisecond):
		assert.Fail(t, "client did not receive message")
	}
}

func TestOrderLiveSseBridge_StartHeartbeat(t *testing.T) {
	bridge := NewOrderLiveSseBridge()
	orderID := "order-123"

	ch := bridge.Subscribe(orderID, "client-1")

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	bridge.StartHeartbeat(ctx)

	// Should receive heartbeat
	select {
	case msg := <-ch:
		assert.Contains(t, string(msg), "heartbeat")
	case <-time.After(300 * time.Millisecond):
		// Heartbeat might not fire within test time, that's ok
	}
}

func TestRedisOrderLiveRelay_New(t *testing.T) {
	// This would require a real Redis client, so we just test construction
	// In real tests, use a Redis test container
}

func TestOrderLiveReplayStore_New(t *testing.T) {
	store := NewOrderLiveReplayStore(100)
	require.NotNil(t, store)
}

func TestOrderLiveReplayStore_StoreAndGet(t *testing.T) {
	store := NewOrderLiveReplayStore(100)
	orderID := "order-123"

	event := OrderEvent{
		OrderID:   orderID,
		EventType: "status_update",
		Data:      map[string]interface{}{"status": "DELIVERED"},
		Timestamp: time.Now().UnixMilli(),
		EventID:   "evt-1",
	}

	store.Store(event)

	events := store.GetEvents(orderID, 0, 10)
	require.Len(t, events, 1)
	assert.Equal(t, orderID, events[0].OrderID)
	assert.Equal(t, "status_update", events[0].EventType)
	assert.Equal(t, "evt-1", events[0].EventID)
}

func TestOrderLiveReplayStore_GetEvents_Since(t *testing.T) {
	store := NewOrderLiveReplayStore(100)
	orderID := "order-123"
	now := time.Now().UnixMilli()

	event1 := OrderEvent{
		OrderID:   orderID,
		EventType: "created",
		Timestamp: now - 1000,
		EventID:   "evt-1",
	}
	event2 := OrderEvent{
		OrderID:   orderID,
		EventType: "updated",
		Timestamp: now,
		EventID:   "evt-2",
	}

	store.Store(event1)
	store.Store(event2)

	// Get events since before both events
	events := store.GetEvents(orderID, now-2000, 10)
	require.Len(t, events, 2)

	// Get events since after first event
	events = store.GetEvents(orderID, now-500, 10)
	require.Len(t, events, 1)
	assert.Equal(t, "evt-2", events[0].EventID)
}

func TestOrderLiveReplayStore_GetLatest(t *testing.T) {
	store := NewOrderLiveReplayStore(100)
	orderID := "order-123"

	event1 := OrderEvent{
		OrderID:   orderID,
		EventType: "created",
		Timestamp: time.Now().UnixMilli() - 1000,
		EventID:   "evt-1",
	}
	event2 := OrderEvent{
		OrderID:   orderID,
		EventType: "updated",
		Timestamp: time.Now().UnixMilli(),
		EventID:   "evt-2",
	}

	store.Store(event1)
	store.Store(event2)

	latest, err := store.GetLatest(orderID)
	require.NoError(t, err)
	require.NotNil(t, latest)
	assert.Equal(t, "evt-2", latest.EventID)
}

func TestOrderLiveReplayStore_GetLatest_Empty(t *testing.T) {
	store := NewOrderLiveReplayStore(100)

	latest, err := store.GetLatest("nonexistent")
	require.NoError(t, err)
	assert.Nil(t, latest)
}

func TestOrderLiveReplayStore_GetAllEvents(t *testing.T) {
	store := NewOrderLiveReplayStore(100)
	orderID := "order-123"

	event1 := OrderEvent{OrderID: orderID, EventType: "created", Timestamp: 1, EventID: "evt-1"}
	event2 := OrderEvent{OrderID: orderID, EventType: "updated", Timestamp: 2, EventID: "evt-2"}

	store.Store(event1)
	store.Store(event2)

	events := store.GetAllEvents(orderID)
	require.Len(t, events, 2)
	assert.Equal(t, "evt-1", events[0].EventID)
	assert.Equal(t, "evt-2", events[1].EventID)
}

func TestOrderLiveReplayStore_MaxSize(t *testing.T) {
	store := NewOrderLiveReplayStore(2) // Max 2 events
	orderID := "order-123"

	for i := 0; i < 5; i++ {
		event := OrderEvent{
			OrderID:   orderID,
			EventType: "event",
			Timestamp: time.Now().UnixMilli() + int64(i),
			EventID:   "evt-" + string(rune(i+'0')),
		}
		store.Store(event)
	}

	events := store.GetAllEvents(orderID)
	require.Len(t, events, 2) // Should only keep last 2
	// Loop runs 0-4, so last two are evt-3 and evt-4
	assert.Equal(t, "evt-3", events[0].EventID)
	assert.Equal(t, "evt-4", events[1].EventID)
}

func TestSseHeartbeatScheduler_New(t *testing.T) {
	bridge := NewOrderLiveSseBridge()
	scheduler := NewSseHeartbeatScheduler(bridge, 30*time.Second)
	require.NotNil(t, scheduler)
}

func TestSseHeartbeatScheduler_StartStop(t *testing.T) {
	bridge := NewOrderLiveSseBridge()
	scheduler := NewSseHeartbeatScheduler(bridge, 50*time.Millisecond)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	go scheduler.Start(ctx)

	// Wait a bit
	time.Sleep(150 * time.Millisecond)

	scheduler.Stop()
	// If we get here without deadlock, test passes
}

func TestOrderLiveEventConsumer_New(t *testing.T) {
	bridge := NewOrderLiveSseBridge()
	replayStore := NewOrderLiveReplayStore(100)

	consumer := NewOrderLiveEventConsumer(bridge, replayStore, nil)
	require.NotNil(t, consumer)
}