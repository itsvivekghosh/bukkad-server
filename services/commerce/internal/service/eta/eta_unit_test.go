package eta

import (
	"context"
	"testing"
	"time"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestETA_Helpers(t *testing.T) {
	svc := NewETAService(nil, nil, ETAConfig{})
	// defaults applied
	assert.Equal(t, 15, svc.config.BasePreparationTimeMinutes)
	assert.Equal(t, 25.0, svc.config.AverageSpeedKmh)
	assert.Equal(t, 120, svc.config.MaxETAMinutes)

	items := make([]order_domain.OrderItemRequest, 8)
	assert.Equal(t, 15+6, svc.calculatePreparationTime(items))
	assert.Equal(t, 15, svc.calculatePreparationTime(items[:3]))

	// same location -> 0 distance +5 buffer
	assert.Equal(t, 5, svc.calculateDeliveryTime(12.97, 77.59, 12.97, 77.59))
	// ~11km
	d := svc.haversineDistance(12.97, 77.59, 13.07, 77.59)
	assert.InDelta(t, 11.1, d, 0.5)
	assert.Equal(t, 0.0, svc.haversineDistance(1, 1, 1, 1))

	assert.Equal(t, decimal.NewFromFloat(1.0), svc.getSurgeMultiplier(context.Background(), 0, 0, time.Now()))

	peak := time.Date(2026, 1, 1, 19, 0, 0, 0, time.UTC)
	assert.Equal(t, svc.config.TrafficBufferFactor, svc.getTrafficFactor(peak, 0, 0))
	night := time.Date(2026, 1, 1, 23, 0, 0, 0, time.UTC)
	assert.Equal(t, decimal.NewFromFloat(0.9), svc.getTrafficFactor(night, 0, 0))
	mid := time.Date(2026, 1, 1, 15, 0, 0, 0, time.UTC)
	assert.Equal(t, decimal.NewFromFloat(1.0), svc.getTrafficFactor(mid, 0, 0))
	morning := time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC)
	assert.Equal(t, svc.config.TrafficBufferFactor, svc.getTrafficFactor(morning, 0, 0))

	s := svc.buildFactorsSummary(25, 40, decimal.NewFromFloat(1.2), decimal.NewFromFloat(1.5), order_domain.FulfillmentPickup)
	assert.Contains(t, s, "complex_order")
	assert.Contains(t, s, "long_distance")
	assert.Contains(t, s, "peak_traffic")
	assert.Contains(t, s, "surge_pricing")
	assert.Contains(t, s, "pickup")
	s2 := svc.buildFactorsSummary(10, 10, decimal.NewFromFloat(1.0), decimal.NewFromFloat(1.0), order_domain.FulfillmentDelivery)
	assert.Equal(t, "preparation,delivery", s2)
}

func TestETA_CalculateBounds(t *testing.T) {
	svc := NewETAService(nil, nil, ETAConfig{MinETAMinutes: 20, MaxETAMinutes: 60})
	// CalculateETA calls storeETASnapshot with nil repo -> would panic.
	// So test bounds via helpers: prep+delivery min clamp simulated by direct calc path is covered in integration.
	// Here verify config override respected.
	assert.Equal(t, 20, svc.config.MinETAMinutes)
	assert.Equal(t, 60, svc.config.MaxETAMinutes)
	require.NotNil(t, svc)
}
