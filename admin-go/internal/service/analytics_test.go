package service

import (
	"testing"

	"github.com/bhukkad/admin-go/internal/model"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestComputeAverageOrderValue(t *testing.T) {
	tests := []struct {
		name         string
		totalRevenue decimal.Decimal
		totalOrders  int
		want         string
	}{
		{name: "even split", totalRevenue: decimal.NewFromInt(100), totalOrders: 4, want: "25"},
		{name: "fractional", totalRevenue: decimal.NewFromInt(10), totalOrders: 3, want: "3.3333333333333333"},
		{name: "zero orders", totalRevenue: decimal.NewFromInt(100), totalOrders: 0, want: "0"},
		{name: "negative orders", totalRevenue: decimal.NewFromInt(100), totalOrders: -1, want: "0"},
		{name: "zero revenue", totalRevenue: decimal.Zero, totalOrders: 5, want: "0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ComputeAverageOrderValue(tt.totalRevenue, tt.totalOrders)
			want, err := decimal.NewFromString(tt.want)
			assert.NoError(t, err)
			assert.True(t, want.Equal(got), "want %s got %s", want.String(), got.String())
		})
	}
}

func TestComputeRetentionRate(t *testing.T) {
	tests := []struct {
		name          string
		activeUsers   int
		retainedUsers int
		want          string
	}{
		{name: "half retained", activeUsers: 100, retainedUsers: 50, want: "0.5"},
		{name: "all retained", activeUsers: 40, retainedUsers: 40, want: "1"},
		{name: "none retained", activeUsers: 40, retainedUsers: 0, want: "0"},
		{name: "no active users", activeUsers: 0, retainedUsers: 0, want: "0"},
		{name: "negative retained clamps", activeUsers: 40, retainedUsers: -5, want: "0"},
		{name: "retained above active clamps", activeUsers: 40, retainedUsers: 80, want: "1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ComputeRetentionRate(tt.activeUsers, tt.retainedUsers)
			want, err := decimal.NewFromString(tt.want)
			assert.NoError(t, err)
			assert.True(t, want.Equal(got), "want %s got %s", want.String(), got.String())
		})
	}
}

func TestAggregateRevenue(t *testing.T) {
	agg := &model.RevenueAggregate{
		TotalRevenue: decimal.NewFromInt(100),
		TotalOrders:  4,
		NewUsers:     40,
		ActiveUsers:  100,
	}
	out := AggregateRevenue(agg)
	assert.True(t, decimal.NewFromInt(25).Equal(out.AvgOrderValue))
	retention, err := decimal.NewFromString("0.6")
	assert.NoError(t, err)
	assert.True(t, retention.Equal(out.RetentionRate))
}
