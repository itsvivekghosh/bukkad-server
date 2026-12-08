package repository

import (
	"context"

	"github.com/bhukkad/commerce/internal/infrastructure/database"
	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"github.com/bhukkad/commerce/pkg/pagination"
	"gorm.io/gorm"
)


// GroupOrderGORMRepository implements GroupOrderRepository using GORM.
type GroupOrderGORMRepository struct {
	client *database.GORMClient
}

// NewGroupOrderGORMRepository creates a new GroupOrderGORMRepository.
func NewGroupOrderGORMRepository(client *database.GORMClient) *GroupOrderGORMRepository {
	return &GroupOrderGORMRepository{client: client}
}

func (r *GroupOrderGORMRepository) CreateGroupOrder(ctx context.Context, order *entity.GroupOrder) (*entity.GroupOrder, error) {
	err := r.client.Create(ctx, order)
	return order, err
}

func (r *GroupOrderGORMRepository) GetGroupOrderByID(ctx context.Context, id int64) (*entity.GroupOrder, error) {
	var order entity.GroupOrder
	err := r.client.First(ctx, &order, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &order, nil
}

func (r *GroupOrderGORMRepository) UpdateGroupOrder(ctx context.Context, order *entity.GroupOrder) error {
	return r.client.Save(ctx, order)
}

func (r *GroupOrderGORMRepository) DeleteGroupOrder(ctx context.Context, id int64) error {
	return r.client.Delete(ctx, &entity.GroupOrder{}, id)
}

func (r *GroupOrderGORMRepository) ListGroupOrders(ctx context.Context, filter GroupOrderFilter) ([]*entity.GroupOrder, pagination.PageResponse, error) {
	db := r.client.WithContext(ctx).Model(&entity.GroupOrder{})
	if filter.HostUserID != nil {
		db = db.Where("host_user_id = ?", *filter.HostUserID)
	}
	if filter.RestaurantID != nil {
		db = db.Where("restaurant_id = ?", *filter.RestaurantID)
	}
	if filter.Status != nil {
		db = db.Where("status = ?", *filter.Status)
	}
	db = db.Order("created_at DESC")

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, pagination.PageResponse{}, err
	}
	page, size := normalizePage(filter.Page, filter.Size)
	var orders []*entity.GroupOrder
	if err := db.Offset((page - 1) * size).Limit(size).Find(&orders).Error; err != nil {
		return nil, pagination.PageResponse{}, err
	}
	return orders, pagination.NewPageResponse(page, size, total), nil
}

func (r *GroupOrderGORMRepository) CreateGroupOrderMember(ctx context.Context, member *entity.GroupOrderMember) (*entity.GroupOrderMember, error) {
	err := r.client.Create(ctx, member)
	return member, err
}

func (r *GroupOrderGORMRepository) GetGroupOrderMemberByID(ctx context.Context, id int64) (*entity.GroupOrderMember, error) {
	var member entity.GroupOrderMember
	err := r.client.First(ctx, &member, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &member, nil
}

func (r *GroupOrderGORMRepository) GetGroupOrderMembersByGroupID(ctx context.Context, groupOrderID int64) ([]*entity.GroupOrderMember, error) {
	var members []*entity.GroupOrderMember
	err := r.client.WithContext(ctx).Where("group_order_id = ?", groupOrderID).Find(&members).Error
	return members, err
}

func (r *GroupOrderGORMRepository) UpdateGroupOrderMember(ctx context.Context, member *entity.GroupOrderMember) error {
	return r.client.Save(ctx, member)
}

func (r *GroupOrderGORMRepository) DeleteGroupOrderMember(ctx context.Context, id int64) error {
	return r.client.Delete(ctx, &entity.GroupOrderMember{}, id)
}

