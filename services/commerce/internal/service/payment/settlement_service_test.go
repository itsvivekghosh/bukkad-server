package payment

import (
	"testing"

	payment_domain "github.com/bhukkad/commerce/internal/domain/payment"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestSettlementService_NewServiceWiring(t *testing.T) {
	svc := NewSettlementService(nil, nil, nil)
	assert.NotNil(t, svc)
}

func TestSettlementService_CommissionPctForCount(t *testing.T) {
	// Test the helper function directly
	tiers := []*payment_domain.CommissionTier{
		{MinOrderCount: 0, MaxOrderCount: intPtr(10), CommissionPct: decimal.NewFromInt(10), Active: true},
		{MinOrderCount: 11, MaxOrderCount: nil, CommissionPct: decimal.NewFromInt(15), Active: true},
	}
	assert.Equal(t, "10", commissionPctForCount(tiers, 5).String())
	assert.Equal(t, "15", commissionPctForCount(tiers, 50).String())
	assert.Equal(t, "0", commissionPctForCount(nil, 5).String())
	assert.Equal(t, "0", commissionPctForCount(tiers[:1], 50).String()) // no matching tier for 50 when max is 10
}

func intPtr(i int) *int { return &i }
