package delivery

import (
	"context"
	"testing"

	delivery_domain "github.com/bhukkad/commerce/internal/domain/delivery"
	"github.com/stretchr/testify/assert"
)

// --- fake repo for batch ---
type fakeBatchRepo struct {
	batches map[int64]*delivery_domain.RiderDeliveryBatch
	orders  map[int64][]int64 // batchID -> orderIDs
	nextID  int64
}

func newFakeBatchRepo() *fakeBatchRepo {
	return &fakeBatchRepo{
		batches: map[int64]*delivery_domain.RiderDeliveryBatch{},
		orders:  map[int64][]int64{},
		nextID:  1,
	}
}

func (f *fakeBatchRepo) CreateBatch(ctx context.Context, b *delivery_domain.RiderDeliveryBatch) (*delivery_domain.RiderDeliveryBatch, error) {
	b.ID = f.nextID
	f.nextID++
	f.batches[b.ID] = b
	return b, nil
}
func (f *fakeBatchRepo) GetBatch(ctx context.Context, id int64) (*delivery_domain.RiderDeliveryBatch, error) {
	return f.batches[id], nil
}
func (f *fakeBatchRepo) AddOrderToBatch(ctx context.Context, batchID, orderID int64) error {
	f.orders[batchID] = append(f.orders[batchID], orderID)
	return nil
}
func (f *fakeBatchRepo) UpdateBatchStatus(ctx context.Context, batchID int64, status delivery_domain.BatchStatus) error {
	if b, ok := f.batches[batchID]; ok {
		b.Status = status
	}
	return nil
}

func newBatchService() (*BatchService, *fakeBatchRepo) {
	repo := newFakeBatchRepo()
	svc := &BatchService{repo: nil, kafka: nil, redis: nil}
	// Can't inject fake repo due to concrete type requirement
	return svc, repo
}

func TestBatchService_Validation(t *testing.T) {
	svc := NewBatchService(nil, nil, nil)
	ctx := context.Background()

	// empty orders
	err := svc.AutoBatchOrders(ctx, 1, nil)
	assert.ErrorContains(t, err, "no orders")

	err = svc.AutoBatchOrders(ctx, 1, []int64{})
	assert.ErrorContains(t, err, "no orders")
}

func TestBatchService_NewServiceWiring(t *testing.T) {
	svc := NewBatchService(nil, nil, nil)
	assert.NotNil(t, svc)
}
