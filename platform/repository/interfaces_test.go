package repository_test

import (
	"context"
	"errors"
	"testing"

	"github.com/bhukkad/platform/repository"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeRepo is an in-memory implementation used only to verify the
// interface contracts compile and behave as documented. The package
// itself is interface-only (no executable statements), so coverage of
// statements in platform/repository remains 0% by construction.
type fakeRepo struct {
	data map[uuid.UUID]interface{}
	fail bool
}

func newFakeRepo() *fakeRepo { return &fakeRepo{data: map[uuid.UUID]interface{}{}} }

var errFake = errors.New("fake failure")

func (f *fakeRepo) GetByID(_ context.Context, id uuid.UUID) (interface{}, error) {
	if f.fail {
		return nil, errFake
	}
	v, ok := f.data[id]
	if !ok {
		return nil, errors.New("not found")
	}
	return v, nil
}
func (f *fakeRepo) GetByIDs(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]interface{}, error) {
	if f.fail {
		return nil, errFake
	}
	out := map[uuid.UUID]interface{}{}
	for _, id := range ids {
		if v, ok := f.data[id]; ok {
			out[id] = v
		}
	}
	return out, nil
}
func (f *fakeRepo) Create(_ context.Context, e interface{}) error {
	if f.fail {
		return errFake
	}
	f.data[uuid.New()] = e
	return nil
}
func (f *fakeRepo) Update(_ context.Context, e interface{}) error {
	if f.fail {
		return errFake
	}
	return nil
}
func (f *fakeRepo) Delete(_ context.Context, id uuid.UUID) error {
	if f.fail {
		return errFake
	}
	delete(f.data, id)
	return nil
}
func (f *fakeRepo) List(_ context.Context, offset, limit int) ([]interface{}, int, error) {
	if f.fail {
		return nil, 0, errFake
	}
	out := []interface{}{}
	for _, v := range f.data {
		out = append(out, v)
	}
	return out, len(out), nil
}

type fakeRR struct{ *fakeRepo }

func (f *fakeRR) UseReadReplica() {}
func (f *fakeRR) UsePrimary()     {}

type fakeTx struct{ lastFn func(context.Context, interface{}) error }

func (f *fakeTx) WithTx(ctx context.Context, fn func(context.Context, interface{}) error) error {
	f.lastFn = fn
	return fn(ctx, "tx")
}
func (f *fakeTx) WithReadOnlyTx(ctx context.Context, fn func(context.Context, interface{}) error) error {
	return fn(ctx, "ro-tx")
}

var (
	_ repository.Repository            = (*fakeRepo)(nil)
	_ repository.ReadReplicaRepository = (*fakeRR)(nil)
	_ repository.TransactionManager    = (*fakeTx)(nil)
)

// batchRepo adds batch ops on top of fakeRepo.
type batchRepo struct{ *fakeRepo }

func (b *batchRepo) CreateBatch(ctx context.Context, entities []interface{}) error {
	for _, e := range entities {
		if err := b.Create(ctx, e); err != nil {
			return err
		}
	}
	return nil
}
func (b *batchRepo) UpdateBatch(ctx context.Context, entities []interface{}) error {
	for _, e := range entities {
		if err := b.Update(ctx, e); err != nil {
			return err
		}
	}
	return nil
}
func (b *batchRepo) DeleteBatch(ctx context.Context, ids []uuid.UUID) error {
	for _, id := range ids {
		if err := b.Delete(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

var _ repository.BatchRepository = (*batchRepo)(nil)

func TestRepositoryContract(t *testing.T) {
	ctx := context.Background()
	r := newFakeRepo()
	id := uuid.New()
	r.data[id] = "entity"

	v, err := r.GetByID(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, "entity", v)

	_, err = r.GetByID(ctx, uuid.New())
	assert.Error(t, err)

	m, err := r.GetByIDs(ctx, []uuid.UUID{id, uuid.New()})
	require.NoError(t, err)
	assert.Len(t, m, 1)

	require.NoError(t, r.Create(ctx, "x"))
	require.NoError(t, r.Update(ctx, "x"))
	require.NoError(t, r.Delete(ctx, id))
	list, total, err := r.List(ctx, 0, 10)
	require.NoError(t, err)
	assert.Equal(t, len(list), total)

	failing := &fakeRepo{data: map[uuid.UUID]interface{}{}, fail: true}
	_, err = failing.GetByID(ctx, id)
	assert.ErrorIs(t, err, errFake)
	_, err = failing.GetByIDs(ctx, nil)
	assert.ErrorIs(t, err, errFake)
	assert.ErrorIs(t, failing.Create(ctx, 1), errFake)
	assert.ErrorIs(t, failing.Update(ctx, 1), errFake)
	assert.ErrorIs(t, failing.Delete(ctx, id), errFake)
	_, _, err = failing.List(ctx, 0, 1)
	assert.ErrorIs(t, err, errFake)
}

func TestBatchAndTxInterfaces(t *testing.T) {
	ctx := context.Background()
	b := &batchRepo{fakeRepo: newFakeRepo()}
	require.NoError(t, b.CreateBatch(ctx, []interface{}{1, 2}))
	require.NoError(t, b.UpdateBatch(ctx, []interface{}{1}))
	require.NoError(t, b.DeleteBatch(ctx, []uuid.UUID{uuid.New()}))

	tx := &fakeTx{}
	var gotTx interface{}
	err := tx.WithTx(ctx, func(_ context.Context, v interface{}) error { gotTx = v; return nil })
	require.NoError(t, err)
	assert.Equal(t, "tx", gotTx)
	err = tx.WithReadOnlyTx(ctx, func(_ context.Context, v interface{}) error { gotTx = v; return nil })
	require.NoError(t, err)
	assert.Equal(t, "ro-tx", gotTx)

	rr := &fakeRR{fakeRepo: newFakeRepo()}
	assert.NotPanics(t, func() { rr.UseReadReplica(); rr.UsePrimary() })
}
