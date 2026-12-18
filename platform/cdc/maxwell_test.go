package cdc

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultMaxwellConfig(t *testing.T) {
	cfg := DefaultMaxwellConfig()
	assert.Equal(t, "maxwell", cfg.MaxwellTopic)
	assert.Equal(t, "maxwell-cdc-consumer", cfg.ConsumerGroup)
	assert.Equal(t, "outbox_events", cfg.MaxwellOutboxTable)
	assert.Equal(t, 3, cfg.MaxRetries)
	assert.Equal(t, 5*time.Second, cfg.RetryInterval)
	assert.Equal(t, 100, cfg.BatchSize)
	assert.Empty(t, cfg.KafkaBrokers)
	assert.Nil(t, cfg.OutboxDB)
	assert.Nil(t, cfg.Handler)
}

func TestNewMaxwellConsumerDefaults(t *testing.T) {
	cfg := DefaultMaxwellConfig()
	cfg.KafkaBrokers = []string{"127.0.0.1:9092"}
	c, err := NewMaxwellConsumer(cfg, nil)
	require.NoError(t, err)
	assert.NotNil(t, c)
	assert.NotNil(t, c.logger, "nil logger -> slog.Default()")
	assert.NotNil(t, c.consumer)
	assert.Nil(t, c.outbox, "no OutboxDB -> no outbox client")
	assert.NotNil(t, c.stopCh)
	assert.NotNil(t, c.doneCh)

	c2, err := NewMaxwellConsumer(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	require.NoError(t, err)
	assert.NotNil(t, c2.logger)
}

func marshalEvent(t *testing.T, e MaxwellEvent) []byte {
	t.Helper()
	b, err := json.Marshal(e)
	require.NoError(t, err)
	return b
}

func TestProcessMessageInvalidJSON(t *testing.T) {
	c := &MaxwellConsumer{config: DefaultMaxwellConfig(), logger: slog.Default()}
	err := c.processMessage(context.Background(), []byte("{not json"))
	assert.ErrorContains(t, err, "failed to unmarshal Maxwell event")
	err = c.processMessage(context.Background(), []byte(""))
	assert.Error(t, err)
}

func TestProcessMessageNonCommittedSkipped(t *testing.T) {
	called := false
	cfg := DefaultMaxwellConfig()
	cfg.Handler = func(_ context.Context, _ *MaxwellEvent) error { called = true; return nil }
	c := &MaxwellConsumer{config: cfg, logger: slog.Default()}
	err := c.processMessage(context.Background(), marshalEvent(t, MaxwellEvent{Commit: false, Table: "t"}))
	require.NoError(t, err)
	assert.False(t, called)
}

func TestProcessMessageHandlerCalled(t *testing.T) {
	var got *MaxwellEvent
	cfg := DefaultMaxwellConfig()
	cfg.Handler = func(_ context.Context, e *MaxwellEvent) error { got = e; return nil }
	c := &MaxwellConsumer{config: cfg, logger: slog.Default()}
	ev := MaxwellEvent{Database: "db", Table: "users", Type: "insert", TS: 123, XID: 42, Commit: true, Data: map[string]interface{}{"id": "u1"}}
	require.NoError(t, c.processMessage(context.Background(), marshalEvent(t, ev)))
	require.NotNil(t, got)
	assert.Equal(t, "users", got.Table)
	assert.Equal(t, int64(42), got.XID)
}

func TestProcessMessageHandlerError(t *testing.T) {
	want := errors.New("handler boom")
	cfg := DefaultMaxwellConfig()
	cfg.Handler = func(_ context.Context, _ *MaxwellEvent) error { return want }
	c := &MaxwellConsumer{config: cfg, logger: slog.Default()}
	ev := MaxwellEvent{Commit: true, Table: "t"}
	err := c.processMessage(context.Background(), marshalEvent(t, ev))
	assert.ErrorIs(t, err, want)
}

func TestProcessMessageNoHandlerNoOutbox(t *testing.T) {
	c := &MaxwellConsumer{config: DefaultMaxwellConfig(), logger: slog.Default()}
	ev := MaxwellEvent{Commit: true, Database: "db", Table: "t", Type: "update"}
	require.NoError(t, c.processMessage(context.Background(), marshalEvent(t, ev)))
}

func TestExtractAggregateID(t *testing.T) {
	c := &MaxwellConsumer{}
	cases := []struct {
		data map[string]interface{}
		xid  int64
		want string
	}{
		{map[string]interface{}{"id": "abc"}, 1, "abc"},
		{map[string]interface{}{"ID": 7}, 1, "7"},
		{map[string]interface{}{"uuid": "u"}, 1, "u"},
		{map[string]interface{}{"UUID": "u2"}, 1, "u2"},
		{map[string]interface{}{"pk": "p1"}, 1, "p1"},
		{map[string]interface{}{"PK": 99}, 1, "99"},
		{map[string]interface{}{"name": "x"}, 42, "42"},
		{nil, 7, "7"},
		{map[string]interface{}{}, 0, "0"},
		// "id" wins over later keys (order in list)
		{map[string]interface{}{"pk": "p", "id": "i"}, 1, "i"},
	}
	for _, tc := range cases {
		got := c.extractAggregateID(MaxwellEvent{Data: tc.data, XID: tc.xid})
		assert.Equal(t, tc.want, got, "data=%v", tc.data)
	}
}

func TestRunWithCancelledContext(t *testing.T) {
	cfg := DefaultMaxwellConfig()
	cfg.KafkaBrokers = []string{"127.0.0.1:9092"}
	c, err := NewMaxwellConsumer(cfg, nil)
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err = c.Run(ctx)
	// ctx.Done branch returns ctx.Err()
	assert.ErrorIs(t, err, context.Canceled)
	select {
	case <-c.doneCh:
	default:
		t.Fatal("doneCh should be closed after Run returns")
	}
}

func TestTableRouter(t *testing.T) {
	ctx := context.Background()
	var defaultCalls int
	r := NewTableRouter(func(_ context.Context, e *MaxwellEvent) error {
		defaultCalls++
		assert.Equal(t, "fallback-db", e.Database)
		return nil
	})
	var routed string
	r.Register("db", "users", func(_ context.Context, e *MaxwellEvent) error {
		routed = e.Table
		return nil
	})
	require.NoError(t, r.Route(ctx, &MaxwellEvent{Database: "db", Table: "users"}))
	assert.Equal(t, "users", routed)
	assert.Zero(t, defaultCalls)

	require.NoError(t, r.Route(ctx, &MaxwellEvent{Database: "fallback-db", Table: "orders"}))
	assert.Equal(t, 1, defaultCalls)

	// handler error propagates
	r.Register("db", "bad", func(_ context.Context, _ *MaxwellEvent) error { return errors.New("route fail") })
	assert.ErrorContains(t, r.Route(ctx, &MaxwellEvent{Database: "db", Table: "bad"}), "route fail")

	// overwrite registration
	r.Register("db", "users", func(_ context.Context, _ *MaxwellEvent) error { routed = "overwritten"; return nil })
	require.NoError(t, r.Route(ctx, &MaxwellEvent{Database: "db", Table: "users"}))
	assert.Equal(t, "overwritten", routed)
}

func TestTableRouterNilDefault(t *testing.T) {
	r := NewTableRouter(nil)
	assert.NoError(t, r.Route(context.Background(), &MaxwellEvent{Database: "x", Table: "y"}))
}

func TestSchemaTracker(t *testing.T) {
	st := NewSchemaTracker()
	_, ok := st.GetSchema("db", "users")
	assert.False(t, ok)

	st.TrackSchema(&MaxwellEvent{
		Type: "bootstrap", Database: "db", Table: "users",
		Data: map[string]interface{}{
			"columns": []interface{}{"id", "name", 123, "email"},
			"pk":      []interface{}{"id", true},
		},
	})
	schema, ok := st.GetSchema("db", "users")
	require.True(t, ok)
	assert.Equal(t, "db", schema.Database)
	assert.Equal(t, "users", schema.Table)
	assert.Equal(t, []string{"id", "name", "email"}, schema.Columns, "non-string columns skipped")
	assert.Equal(t, []string{"id"}, schema.PK, "non-string pk skipped")

	// "schema" type also tracked, overwrites
	st.TrackSchema(&MaxwellEvent{
		Type: "schema", Database: "db", Table: "users",
		Data: map[string]interface{}{"columns": []interface{}{"id"}},
	})
	schema, _ = st.GetSchema("db", "users")
	assert.Equal(t, []string{"id"}, schema.Columns)
	assert.Empty(t, schema.PK)

	// other types ignored
	st.TrackSchema(&MaxwellEvent{Type: "insert", Database: "db", Table: "orders"})
	_, ok = st.GetSchema("db", "orders")
	assert.False(t, ok)

	// nil Data does not panic
	st.TrackSchema(&MaxwellEvent{Type: "bootstrap", Database: "db", Table: "empty"})
	schema, ok = st.GetSchema("db", "empty")
	assert.True(t, ok)
	assert.Empty(t, schema.Columns)
}

func TestMaxwellEventJSONRoundTrip(t *testing.T) {
	ev := MaxwellEvent{
		Database: "db", Table: "t", Type: "update", TS: 100, XID: 9, Commit: true,
		Data: map[string]interface{}{"id": float64(5)},
		Old:  map[string]interface{}{"id": float64(5)},
	}
	b := marshalEvent(t, ev)
	var out MaxwellEvent
	require.NoError(t, json.Unmarshal(b, &out))
	assert.Equal(t, ev.Database, out.Database)
	assert.Equal(t, ev.Type, out.Type)
	assert.True(t, out.Commit)
}
