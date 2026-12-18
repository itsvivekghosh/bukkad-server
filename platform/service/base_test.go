package service_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/bhukkad/platform/service"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewBaseServiceAndPaginate(t *testing.T) {
	svc := service.NewBaseService(nil)
	assert.NotNil(t, svc)

	cases := []struct {
		page, size         int
		wantOffset, wantLim int
	}{
		{1, 20, 0, 20},
		{2, 20, 20, 20},
		{3, 10, 20, 10},
		{0, 20, 0, 20},    // page clamped to 1
		{-5, 20, 0, 20},   // negative page clamped
		{1, 0, 0, 20},     // size -> default 20
		{1, -1, 0, 20},    // negative size -> default
		{1, 101, 0, 20},   // >100 -> default
		{2, 100, 100, 100},
		{5, 1, 4, 1},
	}
	for _, tc := range cases {
		off, lim := svc.Paginate(tc.page, tc.size)
		assert.Equalf(t, tc.wantOffset, off, "page=%d size=%d offset", tc.page, tc.size)
		assert.Equalf(t, tc.wantLim, lim, "page=%d size=%d limit", tc.page, tc.size)
	}
}

func TestServiceErrorWrapping(t *testing.T) {
	cause := errors.New("boom")
	err := service.ServiceError("E_CODE", "something failed", cause)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "E_CODE")
	assert.Contains(t, err.Error(), "something failed")
	assert.ErrorIs(t, err, cause)

	// nil cause still formats
	err2 := service.ServiceError("X", "msg", nil)
	assert.Contains(t, err2.Error(), "X: msg:")
}

func TestErrorSentinelsAndHelpers(t *testing.T) {
	cases := []struct {
		err  error
		fn   func(error) bool
		others []func(error) bool
	}{
		{service.ErrNotFound, service.IsNotFound, []func(error) bool{service.IsConflict, service.IsUnauthorized, service.IsForbidden, service.IsValidation}},
		{service.ErrConflict, service.IsConflict, []func(error) bool{service.IsNotFound}},
		{service.ErrUnauthorized, service.IsUnauthorized, []func(error) bool{service.IsForbidden}},
		{service.ErrForbidden, service.IsForbidden, []func(error) bool{service.IsUnauthorized}},
		{service.ErrValidation, service.IsValidation, []func(error) bool{service.IsNotFound}},
	}
	for _, tc := range cases {
		assert.True(t, tc.fn(tc.err), "%v", tc.err)
		assert.True(t, tc.fn(fmt.Errorf("wrapped: %w", tc.err)))
		for _, o := range tc.others {
			assert.False(t, o(tc.err))
		}
	}
	assert.False(t, service.IsNotFound(nil))
	assert.False(t, service.IsConflict(errors.New("other")))
	assert.False(t, service.IsValidation(nil))
	// ErrInternal has no helper; just check sentinel exists/non-nil and distinct.
	assert.Error(t, service.ErrInternal)
	assert.NotEqual(t, service.ErrInternal.Error(), service.ErrNotFound.Error())
}

func TestUUIDHelpers(t *testing.T) {
	id := uuid.New()
	s := service.UUIDToString(id)
	assert.Equal(t, id.String(), s)
	parsed, err := service.UUIDFromString(s)
	require.NoError(t, err)
	assert.Equal(t, id, parsed)

	_, err = service.UUIDFromString("not-a-uuid")
	assert.Error(t, err)
	_, err = service.UUIDFromString("")
	assert.Error(t, err)

	assert.Equal(t, uuid.Nil.String(), service.UUIDToString(uuid.Nil))
}

func TestTimeNow(t *testing.T) {
	before := time.Now().UTC()
	got := service.TimeNow()
	after := time.Now().UTC()
	assert.Equal(t, time.UTC, got.Location())
	assert.False(t, got.Before(before))
	assert.False(t, got.After(after))
}

// unreachablePool builds a pgxpool pointing at a closed port; Begin will
// fail (connection refused / timeout) without needing a real server.
func unreachablePool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	cfg, err := pgxpool.ParseConfig("postgres://user:pass@127.0.0.1:1/db?sslmode=disable&connect_timeout=1")
	require.NoError(t, err)
	cfg.MaxConns = 1
	cfg.MinConns = 0
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	return pool
}

func TestWithTxBeginError(t *testing.T) {
	svc := service.NewBaseService(unreachablePool(t))
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	called := false
	err := svc.WithTx(ctx, func(_ context.Context, tx pgx.Tx) error {
		called = true
		return nil
	})
	require.Error(t, err)
	assert.False(t, called)
	assert.Contains(t, err.Error(), "begin transaction")
}

func TestWithReadOnlyTxBeginError(t *testing.T) {
	svc := service.NewBaseService(unreachablePool(t))
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	called := false
	err := svc.WithReadOnlyTx(ctx, func(_ context.Context, tx pgx.Tx) error {
		called = true
		return nil
	})
	require.Error(t, err)
	assert.False(t, called)
	assert.Contains(t, err.Error(), "begin read-only transaction")
}
