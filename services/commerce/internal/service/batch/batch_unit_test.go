package batch

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestBatch_HelpersAndErrors(t *testing.T) {
	svc := NewBatchOptimizationService(nil, BatchConfig{})
	assert.Equal(t, 5, svc.config.MaxOrdersPerBatch)
	assert.Equal(t, 10.0, svc.config.MaxDistanceKm)

	ctx := context.Background()
	_, err := svc.OptimizeBatch(ctx, BatchOptimizationRequest{})
	assert.ErrorContains(t, err, "no orders")

	future := time.Now().Add(2 * time.Hour)
	_, err = svc.OptimizeBatch(ctx, BatchOptimizationRequest{
		Orders: []BatchOrder{{OrderID: 1, ReadyAt: future}},
	})
	assert.ErrorContains(t, err, "no eligible")

	now := time.Now()
	orders := []BatchOrder{
		{OrderID: 1, Priority: 1, ReadyAt: now, RestaurantLat: 13.0, RestaurantLng: 77.6, CustomerLat: 13.01, CustomerLng: 77.61},
		{OrderID: 2, Priority: 5, ReadyAt: now.Add(time.Minute), RestaurantLat: 12.98, RestaurantLng: 77.59, CustomerLat: 12.97, CustomerLng: 77.58},
		{OrderID: 3, Priority: 5, ReadyAt: now, RestaurantLat: 12.99, RestaurantLng: 77.60, CustomerLat: 13.02, CustomerLng: 77.62},
	}
	eligible := svc.filterEligibleOrders(orders, now)
	assert.Len(t, eligible, 3)
	assert.Equal(t, int64(3), eligible[0].OrderID) // priority 5, earlier ready first among prio5? order3 ready now, order2 ready+1m

	seq := svc.optimizeSequence(eligible, BatchLocation{Latitude: 12.97, Longitude: 77.59})
	assert.Len(t, seq, 3)
	assert.Equal(t, int64(2), seq[0]) // nearest restaurant to start

	assert.Empty(t, svc.optimizeSequence(nil, BatchLocation{}))
	assert.Equal(t, []int64{9}, svc.optimizeSequence([]BatchOrder{{OrderID: 9}}, BatchLocation{}))
	assert.Equal(t, 0.0, svc.calculateTotalDistance(nil, BatchLocation{}))
	assert.Equal(t, 9.0, svc.calculateTotalDistance([]int64{1, 2, 3}, BatchLocation{}))
	assert.Equal(t, 15, svc.estimateDeliveryTime(6.25)) // 6.25/25*60=15
	assert.Equal(t, 0.0, svc.haversineDistance(10, 20, 10, 20))
	assert.InDelta(t, 11.1, svc.haversineDistance(12.97, 77.59, 13.07, 77.59), 0.5)
	_ = ctx
}
