package pricing

import (
	"context"
	"testing"
	"time"

	delivery_domain "github.com/bhukkad/commerce/internal/domain/delivery"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func intPtr(v int) *int { return &v }

func TestSurge_Helpers(t *testing.T) {
	svc := NewSurgePricingService(nil, SurgeConfig{})
	assert.Equal(t, 1.0, svc.config.BaseMultiplier)
	assert.Equal(t, 3.0, svc.config.MaxMultiplier)
	assert.Equal(t, 0.8, svc.config.MinMultiplier)

	// dynamic
	assert.Equal(t, svc.config.MaxMultiplier, svc.calculateDynamicMultiplier(10, 0))
	assert.Greater(t, svc.calculateDynamicMultiplier(100, 2), 1.0)
	assert.Less(t, svc.calculateDynamicMultiplier(1, 100), 1.0)
	assert.Equal(t, 1.0, svc.calculateDynamicMultiplier(5, 5)) // ratio 1.0 not < low(1.0) nor > high

	// rule multiplier: pick a Monday 12:00
	at := time.Date(2026, 1, 5, 12, 0, 0, 0, time.UTC) // Monday, weekday 1
	rules := []*delivery_domain.ZoneSurgeRule{
		{Active: false, StartTime: "00:00", EndTime: "23:59", Multiplier: 9},
		{Active: true, DayOfWeek: intPtr(2), StartTime: "00:00", EndTime: "23:59", Multiplier: 8},
		{Active: true, DayOfWeek: intPtr(1), StartTime: "00:00", EndTime: "11:00", Multiplier: 7},
		{Active: true, DayOfWeek: intPtr(1), StartTime: "11:00", EndTime: "13:00", Multiplier: 1.8},
	}
	assert.Equal(t, 1.8, svc.getRuleMultiplier(rules, at))
	assert.Equal(t, 1.0, svc.getRuleMultiplier(nil, at))
	assert.Equal(t, 1.0, svc.getRuleMultiplier(rules[:3], at))

	// factors
	f := svc.getFactorsApplied(1.5, 0.9, 25, 3)
	assert.Contains(t, f, "time_based_surge")
	assert.Contains(t, f, "supply_surplus_discount")
	assert.Contains(t, f, "high_volume")
	assert.Contains(t, f, "low_supply")
	f2 := svc.getFactorsApplied(0.9, 1.4, 1, 10)
	assert.Contains(t, f2, "time_based_discount")
	assert.Contains(t, f2, "demand_surge")
	assert.Empty(t, svc.getFactorsApplied(1, 1, 5, 10))

	// updateSurgeRule no-op near 1.0 and safe above
	svc.updateSurgeRule(context.Background(), 1, 1.05, nil)
	svc.updateSurgeRule(context.Background(), 1, 2.0, []string{"x"})

	// history stub
	hist, err := svc.GetSurgeHistory(context.Background(), 1, time.Now(), time.Now())
	require.NoError(t, err)
	assert.Empty(t, hist)
}
