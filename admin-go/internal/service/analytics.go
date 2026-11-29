package service

import (
	"github.com/bhukkad/admin-go/internal/model"
	"github.com/shopspring/decimal"
)

// ComputeAverageOrderValue returns totalRevenue / totalOrders, or zero when
// there are no orders. It never divides by zero.
func ComputeAverageOrderValue(totalRevenue decimal.Decimal, totalOrders int) decimal.Decimal {
	if totalOrders <= 0 {
		return decimal.Zero
	}
	return totalRevenue.Div(decimal.NewFromInt(int64(totalOrders)))
}

// ComputeRetentionRate returns retained/active as a fraction in [0, 1].
// retained is clamped to [0, active].
func ComputeRetentionRate(activeUsers, retainedUsers int) decimal.Decimal {
	if activeUsers <= 0 {
		return decimal.Zero
	}
	if retainedUsers < 0 {
		retainedUsers = 0
	}
	if retainedUsers > activeUsers {
		retainedUsers = activeUsers
	}
	return decimal.NewFromInt(int64(retainedUsers)).Div(decimal.NewFromInt(int64(activeUsers)))
}

// AggregateRevenue fills the derived fields (average order value and retention
// rate) of an aggregate using pure arithmetic.
func AggregateRevenue(agg *model.RevenueAggregate) *model.RevenueAggregate {
	if agg == nil {
		return nil
	}
	agg.AvgOrderValue = ComputeAverageOrderValue(agg.TotalRevenue, agg.TotalOrders)

	retained := agg.ActiveUsers - agg.NewUsers
	agg.RetentionRate = ComputeRetentionRate(agg.ActiveUsers, retained)
	return agg
}
