package repository

import (
	"context"

	"github.com/bhukkad/commerce/internal/infrastructure/database"
	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"gorm.io/gorm"
)


// TimelineGORMRepository implements TimelineRepository using GORM.
type TimelineGORMRepository struct {
	client *database.GORMClient
}

// NewTimelineGORMRepository creates a new TimelineGORMRepository.
func NewTimelineGORMRepository(client *database.GORMClient) *TimelineGORMRepository {
	return &TimelineGORMRepository{client: client}
}

func (r *TimelineGORMRepository) CreateTimelineEvent(ctx context.Context, event *entity.OrderTimelineEvent) (*entity.OrderTimelineEvent, error) {
	err := r.client.Create(ctx, event)
	return event, err
}

func (r *TimelineGORMRepository) GetTimelineEventsByOrderID(ctx context.Context, orderID int64) ([]*entity.OrderTimelineEvent, error) {
	var events []*entity.OrderTimelineEvent
	err := r.client.WithContext(ctx).Where("order_id = ?", orderID).Order("created_at ASC").Find(&events).Error
	return events, err
}

func (r *TimelineGORMRepository) CreateDeliveryProof(ctx context.Context, proof *entity.OrderDeliveryProof) (*entity.OrderDeliveryProof, error) {
	err := r.client.Create(ctx, proof)
	return proof, err
}

func (r *TimelineGORMRepository) GetDeliveryProofByOrderID(ctx context.Context, orderID int64) (*entity.OrderDeliveryProof, error) {
	var proof entity.OrderDeliveryProof
	err := r.client.WithContext(ctx).Where("order_id = ?", orderID).First(&proof).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &proof, nil
}

func (r *TimelineGORMRepository) UpdateDeliveryProof(ctx context.Context, proof *entity.OrderDeliveryProof) error {
	return r.client.Save(ctx, proof)
}

func (r *TimelineGORMRepository) CreateETASnapshot(ctx context.Context, snapshot *entity.OrderETASnapshot) (*entity.OrderETASnapshot, error) {
	err := r.client.Create(ctx, snapshot)
	return snapshot, err
}

func (r *TimelineGORMRepository) GetETASnapshotsByOrderID(ctx context.Context, orderID int64) ([]*entity.OrderETASnapshot, error) {
	var snapshots []*entity.OrderETASnapshot
	err := r.client.WithContext(ctx).Where("order_id = ?", orderID).Order("created_at ASC").Find(&snapshots).Error
	return snapshots, err
}

