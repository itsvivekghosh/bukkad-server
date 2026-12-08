package service

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/order/dto"
	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"github.com/bhukkad/commerce/internal/modules/order/repository"
	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/bhukkad/commerce/pkg/logger"
	"github.com/bhukkad/commerce/pkg/pagination"
)

// orderServiceImpl implements OrderService.
type orderServiceImpl struct {
	repo   repository.OrderRepository
	logger *logger.Logger
}

// NewOrderService creates a new OrderService.
func NewOrderService(repo repository.OrderRepository, log *logger.Logger) OrderService {
	return &orderServiceImpl{repo: repo, logger: log}
}

func (s *orderServiceImpl) CreateOrder(ctx context.Context, req *dto.OrderCreateRequest) (*dto.OrderResponse, error) {
	order := &entity.Order{
		CustomerID:          req.CustomerID,
		RestaurantID:        req.RestaurantID,
		Status:              entity.OrderStatusCreated,
		FulfillmentType:     entity.FulfillmentType(req.FulfillmentType),
		SpecialInstructions: req.SpecialInstructions,
		ScheduledAt:         req.ScheduledAt,
	}
	created, err := s.repo.CreateOrder(ctx, order)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to create order")
	}
	return dto.ToOrderResponse(created), nil
}

func (s *orderServiceImpl) GetOrder(ctx context.Context, id int64) (*dto.OrderResponse, error) {
	order, err := s.repo.GetOrderByID(ctx, id)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to get order")
	}
	if order == nil {
		return nil, exception.New(exception.ErrCodeOrderNotFound, "order not found")
	}
	return dto.ToOrderResponse(order), nil
}

func (s *orderServiceImpl) GetOrderByNumber(ctx context.Context, orderNumber string) (*dto.OrderResponse, error) {
	order, err := s.repo.GetOrderByNumber(ctx, orderNumber)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to get order")
	}
	if order == nil {
		return nil, exception.New(exception.ErrCodeOrderNotFound, "order not found")
	}
	return dto.ToOrderResponse(order), nil
}

func (s *orderServiceImpl) UpdateOrder(ctx context.Context, id int64, req *dto.OrderUpdateRequest) (*dto.OrderResponse, error) {
	order, err := s.repo.GetOrderByID(ctx, id)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to get order")
	}
	if order == nil {
		return nil, exception.New(exception.ErrCodeOrderNotFound, "order not found")
	}
	if req.Status != nil {
		order.Status = entity.OrderStatus(*req.Status)
	}
	if req.SpecialInstructions != nil {
		order.SpecialInstructions = *req.SpecialInstructions
	}
	if req.EstimatedDeliveryTime != nil {
		order.EstimatedDeliveryTime = req.EstimatedDeliveryTime
	}
	if req.ScheduledAt != nil {
		order.ScheduledAt = req.ScheduledAt
	}
	if err := s.repo.UpdateOrder(ctx, order); err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to update order")
	}
	return dto.ToOrderResponse(order), nil
}

func (s *orderServiceImpl) DeleteOrder(ctx context.Context, id int64) error {
	if err := s.repo.DeleteOrder(ctx, id); err != nil {
		return exception.Wrap(err, exception.ErrCodeInternal, "failed to delete order")
	}
	return nil
}

func (s *orderServiceImpl) ListOrders(ctx context.Context, filter dto.OrderFilter) ([]*dto.OrderResponse, pagination.PageResponse, error) {
	orders, pageResp, err := s.repo.ListOrders(ctx, toRepoOrderFilter(filter))
	if err != nil {
		return nil, pagination.PageResponse{}, exception.Wrap(err, exception.ErrCodeInternal, "failed to list orders")
	}
	return dto.ToOrderResponses(orders), pageResp, nil
}

func (s *orderServiceImpl) GetOrderItems(ctx context.Context, orderID int64) ([]*dto.OrderItemResponse, error) {
	items, err := s.repo.GetOrderItemsByOrderID(ctx, orderID)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to get order items")
	}
	return dto.ToOrderItemResponses(items), nil
}

