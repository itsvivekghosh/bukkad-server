//go:build integration

package payment

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/commerce/internal/domain/payment"
	"github.com/bhukkad/commerce/pkg/database"
	"github.com/bhukkad/platform/testutil"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPaymentRepository_Integration(t *testing.T) {
	testutil.RequireDocker(t)

	pgDSN, pgCleanup := testutil.SetupPostgres(t)
	defer pgCleanup()

	config, err := pgxpool.ParseConfig(pgDSN)
	require.NoError(t, err)
	config.MaxConns = 10
	config.MinConns = 0
	config.MaxConnLifetime = time.Hour

	dbPool, err := pgxpool.NewWithConfig(context.Background(), config)
	require.NoError(t, err)
	defer dbPool.Close()

	pool := &database.Pool{Pool: dbPool}
	repo := New(pool)
	ctx := context.Background()

	t.Run("CreatePayment", func(t *testing.T) {
		p := &payment.Payment{
			OrderID:       1,
			CustomerID:    1,
			Amount:        decimal.NewFromInt(100),
			Currency:      "INR",
			Status:        payment.PaymentStatusPending,
			Purpose:       payment.PaymentPurposeOrder,
			PaymentMethod: payment.PaymentMethodUPI,
			IdempotencyKey: "test-key-1",
		}

		created, err := repo.CreatePayment(ctx, p)
		require.NoError(t, err)
		assert.NotZero(t, created.ID)
		assert.Equal(t, p.CustomerID, created.CustomerID)
		assert.Equal(t, p.Amount, created.Amount)
	})

	t.Run("GetPaymentByID", func(t *testing.T) {
		p := &payment.Payment{
			OrderID:       1,
			CustomerID:    1,
			Amount:        decimal.NewFromInt(100),
			Currency:      "INR",
			Status:        payment.PaymentStatusPending,
			Purpose:       payment.PaymentPurposeOrder,
			PaymentMethod: payment.PaymentMethodUPI,
			IdempotencyKey: "test-key-2",
		}
		created, err := repo.CreatePayment(ctx, p)
		require.NoError(t, err)

		got, err := repo.GetPaymentByID(ctx, created.ID)
		require.NoError(t, err)
		assert.NotNil(t, got)
		assert.Equal(t, created.ID, got.ID)
	})

	t.Run("GetPaymentByID_NotFound", func(t *testing.T) {
		got, err := repo.GetPaymentByID(ctx, 999999)
		require.NoError(t, err)
		assert.Nil(t, got)
	})

	t.Run("UpdatePayment", func(t *testing.T) {
		p := &payment.Payment{
			OrderID:       1,
			CustomerID:    1,
			Amount:        decimal.NewFromInt(100),
			Currency:      "INR",
			Status:        payment.PaymentStatusPending,
			Purpose:       payment.PaymentPurposeOrder,
			PaymentMethod: payment.PaymentMethodUPI,
			IdempotencyKey: "test-key-3",
		}
		created, err := repo.CreatePayment(ctx, p)
		require.NoError(t, err)

		created.Status = payment.PaymentStatusCompleted
		created.Provider = "RAZORPAY"
		now := time.Now()
		created.CompletedAt = &now
		err = repo.UpdatePayment(ctx, created)
		require.NoError(t, err)

		updated, err := repo.GetPaymentByID(ctx, created.ID)
		require.NoError(t, err)
		assert.Equal(t, payment.PaymentStatusCompleted, updated.Status)
		assert.Equal(t, "RAZORPAY", updated.Provider)
	})

	t.Run("ListPayments", func(t *testing.T) {
		filter := PaymentFilter{CustomerID: func() *int64 { v := int64(1); return &v }(), Limit: 10, Offset: 0}
		payments, err := repo.ListPayments(ctx, filter)
		require.NoError(t, err)
		assert.NotEmpty(t, payments)
		for _, p := range payments {
			assert.Equal(t, int64(1), p.CustomerID)
		}
	})

	t.Run("CreateWalletBalance", func(t *testing.T) {
		err := repo.CreateWalletBalance(ctx, 1)
		require.NoError(t, err)

		bal, err := repo.GetWalletBalance(ctx, 1)
		require.NoError(t, err)
		assert.NotNil(t, bal)
	})

	t.Run("UpdateWalletBalance", func(t *testing.T) {
		err := repo.CreateWalletBalance(ctx, 2)
		require.NoError(t, err)

		amt := decimal.NewFromInt(100)
		err = repo.UpdateWalletBalance(ctx, 2, amt)
		require.NoError(t, err)

		bal, err := repo.GetWalletBalance(ctx, 2)
		require.NoError(t, err)
		assert.Equal(t, amt, *bal)
	})

	t.Run("CreateWalletTransaction", func(t *testing.T) {
		tx := &payment.WalletTransaction{
			CustomerID:   1,
			Type:         "CREDIT",
			Amount:       decimal.NewFromInt(100),
			BalanceAfter: decimal.NewFromInt(100),
			Reference:    "TEST",
		}
		err := repo.CreateWalletTransaction(ctx, tx)
		require.NoError(t, err)
		assert.NotZero(t, tx.ID)

		txs, err := repo.GetWalletTransactions(ctx, 1, 10, 0)
		require.NoError(t, err)
		assert.NotEmpty(t, txs)
	})

	t.Run("CreateIdempotencyRecord", func(t *testing.T) {
		rec := &payment.IdempotencyRecord{
			IdempotencyKey:  "idem-key-1",
			Scope:           "UPI",
			OwnerID:         func() *int64 { v := int64(1); return &v }(),
			Status:          "COMPLETED",
			ResponsePayload: `{"payment_id":1}`,
			ExpiresAt:       time.Now().Add(24 * time.Hour),
		}
		err := repo.CreateIdempotencyRecord(ctx, rec)
		require.NoError(t, err)

		got, err := repo.GetIdempotencyRecord(ctx, "UPI", "idem-key-1")
		require.NoError(t, err)
		assert.NotNil(t, got)
		assert.Equal(t, "idem-key-1", got.IdempotencyKey)
	})

	t.Run("CreateDispute", func(t *testing.T) {
		d := &payment.Dispute{
			PaymentID:  1,
			CustomerID: 1,
			OrderID:    1,
			Reason:     "Test dispute",
			Status:     "OPEN",
			Amount:     decimal.NewFromInt(50),
		}
		created, err := repo.CreateDispute(ctx, d)
		require.NoError(t, err)
		assert.NotZero(t, created.ID)
	})

	t.Run("GetDispute", func(t *testing.T) {
		d := &payment.Dispute{
			PaymentID:  1,
			CustomerID: 1,
			OrderID:    1,
			Reason:     "Test dispute 2",
			Status:     "OPEN",
			Amount:     decimal.NewFromInt(50),
		}
		created, err := repo.CreateDispute(ctx, d)
		require.NoError(t, err)

		got, err := repo.GetDispute(ctx, created.ID)
		require.NoError(t, err)
		assert.NotNil(t, got)
		assert.Equal(t, created.ID, got.ID)
	})

	t.Run("CreateSettlementRun", func(t *testing.T) {
		s := &payment.SettlementRun{
			RunDate:    time.Now(),
			Status:     "PENDING",
			TotalAmount: decimal.NewFromInt(1000),
		}
		created, err := repo.CreateSettlementRun(ctx, s)
		require.NoError(t, err)
		assert.NotZero(t, created.ID)
	})

	t.Run("CreateRestaurantSettlement", func(t *testing.T) {
		// First create a settlement run
		s := &payment.SettlementRun{
			RunDate:    time.Now(),
			Status:     "PENDING",
			TotalAmount: decimal.NewFromInt(1000),
		}
		run, err := repo.CreateSettlementRun(ctx, s)
		require.NoError(t, err)

		rs := &payment.RestaurantSettlement{
			SettlementRunID: run.ID,
			RestaurantID:    1,
			OrderCount:      10,
			GrossAmount:     decimal.NewFromInt(1000),
			Commission:      decimal.NewFromInt(100),
			NetAmount:       decimal.NewFromInt(900),
			Status:          "PENDING",
		}
		created, err := repo.CreateRestaurantSettlement(ctx, rs)
		require.NoError(t, err)
		assert.NotZero(t, created.ID)
	})

	t.Run("CreateCommissionTier", func(t *testing.T) {
		c := &payment.CommissionTier{
			MinOrderCount: 0,
			MaxOrderCount: func() *int { v := 10; return &v }(),
			CommissionPct: decimal.NewFromInt(10),
			Active:        true,
		}
		created, err := repo.CreateCommissionTier(ctx, c)
		require.NoError(t, err)
		assert.NotZero(t, created.ID)
	})

	t.Run("GetCommissionTiers", func(t *testing.T) {
		tiers, err := repo.GetCommissionTiers(ctx)
		require.NoError(t, err)
		assert.NotEmpty(t, tiers)
	})
}
