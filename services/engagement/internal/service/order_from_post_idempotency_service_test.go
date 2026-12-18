package service

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/engagement/internal/service/testutil"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// mockRowIdempotency implements pgx.Row for testing
type mockRowIdempotency struct {
	stringVal string
	err       error
}

func (m *mockRowIdempotency) Scan(dest ...interface{}) error {
	if m.err != nil {
		return m.err
	}
	if len(dest) > 0 {
		if ptr, ok := dest[0].(*string); ok {
			*ptr = m.stringVal
		}
	}
	return nil
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestOrderFromPostIdempotencyService_New(t *testing.T) {
	mockDB := new(testutil.MockDBPool)

	service := NewOrderFromPostIdempotencyService(mockDB)
	require.NotNil(t, service)
	assert.Equal(t, 24*time.Hour, service.ttl)
}

func TestOrderFromPostIdempotencyService_CheckAndStore_NewKey(t *testing.T) {
	mockDB := new(testutil.MockDBPool)

	service := NewOrderFromPostIdempotencyService(mockDB)
	ctx := context.Background()

	mockDB.On("QueryRow", ctx, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(&mockRowIdempotency{err: pgx.ErrNoRows})
	mockDB.On("Exec", ctx, mock.MatchedBy(func(q string) bool {
		return contains(q, "INSERT INTO idempotency_keys")
	}), mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(pgconn.CommandTag{}, nil)

	orderID, err := service.CheckAndStore(ctx, "key-1", "post-1", "user-1")
	require.NoError(t, err)
	assert.Empty(t, orderID)

	mockDB.AssertExpectations(t)
}

func TestOrderFromPostIdempotencyService_CheckAndStore_ExistingKey(t *testing.T) {
	mockDB := new(testutil.MockDBPool)

	service := NewOrderFromPostIdempotencyService(mockDB)
	ctx := context.Background()

	mockDB.On("QueryRow", ctx, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(&mockRowIdempotency{stringVal: "ORD-123"})

	orderID, err := service.CheckAndStore(ctx, "key-1", "post-1", "user-1")
	require.NoError(t, err)
	assert.Equal(t, "ORD-123", orderID)

	mockDB.AssertExpectations(t)
}

func TestOrderFromPostIdempotencyService_Complete(t *testing.T) {
	mockDB := new(testutil.MockDBPool)

	service := NewOrderFromPostIdempotencyService(mockDB)
	ctx := context.Background()

	mockDB.On("Exec", ctx, mock.MatchedBy(func(q string) bool {
		return contains(q, "UPDATE idempotency_keys SET order_id")
	}), mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(pgconn.CommandTag{}, nil)

	err := service.Complete(ctx, "key-1", "post-1", "user-1", "ORD-123")
	require.NoError(t, err)

	mockDB.AssertExpectations(t)
}

func TestOrderFromPostIdempotencyService_GetOrderID(t *testing.T) {
	mockDB := new(testutil.MockDBPool)

	service := NewOrderFromPostIdempotencyService(mockDB)
	ctx := context.Background()

	mockDB.On("QueryRow", ctx, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(&mockRowIdempotency{stringVal: "ORD-123"})

	orderID, err := service.GetOrderID(ctx, "key-1", "post-1", "user-1")
	require.NoError(t, err)
	assert.Equal(t, "ORD-123", orderID)

	mockDB.AssertExpectations(t)
}

func TestOrderFromPostIdempotencyService_GetOrderID_NotFound(t *testing.T) {
	mockDB := new(testutil.MockDBPool)

	service := NewOrderFromPostIdempotencyService(mockDB)
	ctx := context.Background()

	mockDB.On("QueryRow", ctx, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(&mockRowIdempotency{err: pgx.ErrNoRows})

	_, err := service.GetOrderID(ctx, "key-1", "post-1", "user-1")
	require.Error(t, err)
	assert.Equal(t, pgx.ErrNoRows, err)

	mockDB.AssertExpectations(t)
}

func TestOrderFromPostIdempotencyService_CleanupExpired(t *testing.T) {
	mockDB := new(testutil.MockDBPool)

	service := NewOrderFromPostIdempotencyService(mockDB)
	ctx := context.Background()

	mockDB.On("Exec", ctx, mock.MatchedBy(func(q string) bool {
		return contains(q, "DELETE FROM idempotency_keys")
	}), mock.Anything).Return(pgconn.CommandTag{}, nil)

	count, err := service.CleanupExpired(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(0), count)

	mockDB.AssertExpectations(t)
}