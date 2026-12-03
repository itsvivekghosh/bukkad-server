package service

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/order/dto"
	"github.com/bhukkad/commerce/pkg/pagination"
)

// GroupOrderService defines the interface for group order business logic.
type GroupOrderService interface {
	// GroupOrder operations
	CreateGroupOrder(ctx context.Context, req *dto.GroupOrderCreateRequest) (*dto.GroupOrderResponse, error)
	GetGroupOrder(ctx context.Context, id int64) (*dto.GroupOrderResponse, error)
	UpdateGroupOrder(ctx context.Context, id int64, req *dto.GroupOrderUpdateRequest) (*dto.GroupOrderResponse, error)
	DeleteGroupOrder(ctx context.Context, id int64) error
	ListGroupOrders(ctx context.Context, filter dto.GroupOrderFilter) ([]*dto.GroupOrderResponse, *pagination.PageResponse, error)

	// GroupOrderMember operations
	CreateGroupOrderMember(ctx context.Context, req *dto.GroupOrderMemberCreateRequest) (*dto.GroupOrderMemberResponse, error)
	GetGroupOrderMember(ctx context.Context, id int64) (*dto.GroupOrderMemberResponse, error)
	GetGroupOrderMembersByGroupID(ctx context.Context, groupOrderID int64) ([]*dto.GroupOrderMemberResponse, error)
	UpdateGroupOrderMember(ctx context.Context, id int64, req *dto.GroupOrderMemberUpdateRequest) (*dto.GroupOrderMemberResponse, error)
	DeleteGroupOrderMember(ctx context.Context, id int64) error
}