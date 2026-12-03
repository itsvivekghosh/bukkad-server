package repository

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"github.com/bhukkad/commerce/pkg/pagination"
)

// GroupOrderRepository defines the interface for group order data access.
type GroupOrderRepository interface {
	// GroupOrder operations
	CreateGroupOrder(ctx context.Context, order *entity.GroupOrder) (*entity.GroupOrder, error)
	GetGroupOrderByID(ctx context.Context, id int64) (*entity.GroupOrder, error)
	UpdateGroupOrder(ctx context.Context, order *entity.GroupOrder) error
	DeleteGroupOrder(ctx context.Context, id int64) error
	ListGroupOrders(ctx context.Context, filter GroupOrderFilter) ([]*entity.GroupOrder, pagination.PageResponse, error)

	// GroupOrderMember operations
	CreateGroupOrderMember(ctx context.Context, member *entity.GroupOrderMember) (*entity.GroupOrderMember, error)
	GetGroupOrderMemberByID(ctx context.Context, id int64) (*entity.GroupOrderMember, error)
	GetGroupOrderMembersByGroupID(ctx context.Context, groupOrderID int64) ([]*entity.GroupOrderMember, error)
	UpdateGroupOrderMember(ctx context.Context, member *entity.GroupOrderMember) error
	DeleteGroupOrderMember(ctx context.Context, id int64) error
}

// GroupOrderFilter represents filter parameters for group order queries.
type GroupOrderFilter struct {
	HostUserID   *int64
	RestaurantID *int64
	Status       *string
	Page         int
	Size         int
}