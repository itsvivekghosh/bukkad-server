package delivery

import (
	"context"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDelivery_Helpers(t *testing.T) {
	assert.Equal(t, 0.0, haversineKm(12.9, 77.5, 12.9, 77.5))
	assert.InDelta(t, 11.1, haversineKm(12.97, 77.59, 13.07, 77.59), 0.5)
	assert.Equal(t, 10, estimateMinutes(0))
	assert.Equal(t, 70, estimateMinutes(30))
	assert.Equal(t, 1.23, round2(1.234))
	assert.Equal(t, 1.24, round2(1.236))
}

func TestDelivery_PublishEventNilKafka(t *testing.T) {
	svc := NewService(nil, nil, nil)
	// publishEvent nil-checks kafka
	assert.NoError(t, svc.publishEvent(context.Background(), "x", map[string]string{"a": "b"}))
}

func TestDelivery_BatchServiceEmpty(t *testing.T) {
	bs := NewBatchService(nil, nil, nil)
	err := bs.AutoBatchOrders(context.Background(), 1, nil)
	assert.ErrorContains(t, err, "no orders")
	_ = decimal.Zero
	require.NotNil(t, bs)
}
