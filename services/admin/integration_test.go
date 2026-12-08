package admin_test

import (
	"testing"

	"github.com/bhukkad/admin/internal/model"
	adminsvc "github.com/bhukkad/admin/internal/service"
	"github.com/shopspring/decimal"
)

func TestComputeAverageOrderValue(t *testing.T) {
	got := adminsvc.ComputeAverageOrderValue(decimal.NewFromInt(1000), 10)
	if got.Cmp(decimal.NewFromInt(100)) != 0 {
		t.Fatalf("expected 100, got %s", got)
	}
}

func TestComputeAverageOrderValue_ZeroOrders(t *testing.T) {
	got := adminsvc.ComputeAverageOrderValue(decimal.NewFromInt(1000), 0)
	if got.Cmp(decimal.Zero) != 0 {
		t.Fatalf("expected 0, got %s", got)
	}
}

func TestComputeRetentionRate(t *testing.T) {
	got := adminsvc.ComputeRetentionRate(100, 50)
	if got.Cmp(decimal.NewFromFloat(0.5)) != 0 {
		t.Fatalf("expected 0.5, got %s", got)
	}
}

func TestComputeRetentionRate_Clamp(t *testing.T) {
	got := adminsvc.ComputeRetentionRate(100, 150)
	if got.Cmp(decimal.NewFromInt(1)) != 0 {
		t.Fatalf("expected 1, got %s", got)
	}
}

func TestAggregateRevenue(t *testing.T) {
	agg := &model.RevenueAggregate{
		TotalRevenue: decimal.NewFromInt(1000),
		TotalOrders:  10,
		ActiveUsers:  100,
		NewUsers:     20,
	}
	result := adminsvc.AggregateRevenue(agg)
	if result.AvgOrderValue.Cmp(decimal.NewFromInt(100)) != 0 {
		t.Fatalf("expected avg order value 100, got %s", result.AvgOrderValue)
	}
}