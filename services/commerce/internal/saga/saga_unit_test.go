package saga

import (
	"context"
	"errors"
	"testing"

	"github.com/rs/zerolog"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSaga_UnknownAndDefinitions(t *testing.T) {
	s := NewSagaOrchestrator(nil, nil, nil, nil, nil)
	def, ok := s.getSagaDefinition("order_payment_delivery")
	require.True(t, ok)
	assert.Len(t, def.Steps, 4)
	def2, ok := s.getSagaDefinition("order_refund")
	require.True(t, ok)
	assert.Len(t, def2.Steps, 2)
	_, ok = s.getSagaDefinition("nope")
	assert.False(t, ok)

	// ExecuteSaga unknown type errors before DB
	_, err := s.ExecuteSaga(context.Background(), "nope", map[string]interface{}{})
	assert.ErrorContains(t, err, "unknown saga type")
}

func TestSaga_ExecuteStepWithRetry(t *testing.T) {
	s := NewSagaOrchestrator(nil, nil, nil, nil, nil)
	s.logger = zerolog.Nop() // constructor logger has nil writer (bug) - avoid panic on log
	ctx := context.Background()

	// success first try
	calls := 0
	step := SagaStep{Name: "ok", Execute: func(ctx context.Context, data map[string]interface{}) (map[string]interface{}, error) {
		calls++
		return map[string]interface{}{"x": 1}, nil
	}}
	out, err := s.executeStepWithRetry(ctx, step, map[string]interface{}{}, 1)
	require.NoError(t, err)
	assert.Equal(t, 1, out["x"])
	assert.Equal(t, 1, calls)

	// non-retryable fails immediately
	calls = 0
	step2 := SagaStep{Name: "bad", Retryable: false, Execute: func(ctx context.Context, data map[string]interface{}) (map[string]interface{}, error) {
		calls++
		return nil, errors.New("boom")
	}}
	_, err = s.executeStepWithRetry(ctx, step2, map[string]interface{}{}, 1)
	assert.ErrorContains(t, err, "step failed after")
	assert.Equal(t, 1, calls)

	// cancelled ctx during backoff: retryable step fails, then ctx cancelled
	// Use small retries: attempt0 fails, then wait 1s backoff^... cancel beforehand not deterministic;
	// instead cancelled ctx: first Execute still runs (attempt 0) then ctx.Done in backoff select.
	cctx, cancel := context.WithCancel(context.Background())
	cancel()
	step3 := SagaStep{Name: "retry", Retryable: true, MaxRetries: 2, Execute: func(ctx context.Context, data map[string]interface{}) (map[string]interface{}, error) {
		return nil, errors.New("fail")
	}}
	_, err = s.executeStepWithRetry(cctx, step3, map[string]interface{}{}, 1)
	assert.ErrorIs(t, err, context.Canceled)
}

func TestSaga_Compensate(t *testing.T) {
	s := NewSagaOrchestrator(nil, nil, nil, nil, nil)
	s.logger = zerolog.Nop()
	ctx := context.Background()
	var order []string
	def := &SagaDefinition{Steps: []SagaStep{
		{Name: "a", Compensate: func(ctx context.Context, data map[string]interface{}) error { order = append(order, "a"); return nil }},
		{Name: "b"}, // nil compensate skipped
		{Name: "c", Compensate: func(ctx context.Context, data map[string]interface{}) error { order = append(order, "c"); return errors.New("comp fail") }},
	}}
	assert.NoError(t, s.compensate(ctx, def, map[string]interface{}{}, 2, 1))
	assert.Equal(t, []string{"c", "a"}, order) // reverse, continues past error
	assert.NoError(t, s.compensate(ctx, def, map[string]interface{}{}, -1, 1))
}

func TestSaga_OrderPaymentDeliveryStepsDirect(t *testing.T) {
	// The create_order step just verifies payload cast (panics on missing - avoid).
	// Compensate funcs are no-ops / safe.
	s := NewSagaOrchestrator(nil, nil, nil, nil, nil)
	def, _ := s.getSagaDefinition("order_payment_delivery")
	out, err := def.Steps[0].Execute(context.Background(), map[string]interface{}{"order_id": int64(7)})
	require.NoError(t, err)
	assert.Equal(t, true, out["order_verified"])
	assert.NoError(t, def.Steps[0].Compensate(context.Background(), map[string]interface{}{}))
	assert.NoError(t, def.Steps[3].Compensate(context.Background(), map[string]interface{}{}))
	// process_payment compensate with no payment_id -> safe; with id it calls nil paymentSvc.FailPayment -> skip that branch
	assert.NoError(t, def.Steps[1].Compensate(context.Background(), map[string]interface{}{}))
	assert.NoError(t, def.Steps[2].Compensate(context.Background(), map[string]interface{}{}))

	defR, _ := s.getSagaDefinition("order_refund")
	assert.NoError(t, defR.Steps[0].Compensate(context.Background(), map[string]interface{}{}))
	assert.NoError(t, defR.Steps[1].Compensate(context.Background(), map[string]interface{}{}))
}
