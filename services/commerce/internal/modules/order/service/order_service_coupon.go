package service

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/order/dto"
	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"github.com/bhukkad/commerce/internal/modules/order/repository"
	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/bhukkad/commerce/pkg/pagination"
	"github.com/shopspring/decimal"
)

func (s *orderServiceImpl) CreateCoupon(ctx context.Context, req *dto.CouponCreateRequest) (*dto.CouponResponse, error) {
	coupon := &entity.Coupon{Code: req.Code, Description: req.Description, DiscountType: req.DiscountType, DiscountValue: req.DiscountValue, ValidFrom: req.ValidFrom, ValidUntil: req.ValidUntil, Active: req.Active, RestaurantID: req.RestaurantID}
	created, err := s.repo.CreateCoupon(ctx, coupon)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to create coupon")
	}
	return dto.ToCouponResponse(created), nil
}

func (s *orderServiceImpl) GetCoupon(ctx context.Context, id int64) (*dto.CouponResponse, error) {
	coupon, err := s.repo.GetCouponByID(ctx, id)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to get coupon")
	}
	if coupon == nil {
		return nil, exception.New(exception.ErrCodeCouponNotFound, "coupon not found")
	}
	return dto.ToCouponResponse(coupon), nil
}

func (s *orderServiceImpl) GetCouponByCode(ctx context.Context, code string) (*dto.CouponResponse, error) {
	coupon, err := s.repo.GetCouponByCode(ctx, code)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to get coupon")
	}
	if coupon == nil {
		return nil, exception.New(exception.ErrCodeCouponNotFound, "coupon not found")
	}
	return dto.ToCouponResponse(coupon), nil
}

func (s *orderServiceImpl) UpdateCoupon(ctx context.Context, id int64, req *dto.CouponUpdateRequest) (*dto.CouponResponse, error) {
	coupon, err := s.repo.GetCouponByID(ctx, id)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to get coupon")
	}
	if coupon == nil {
		return nil, exception.New(exception.ErrCodeCouponNotFound, "coupon not found")
	}
	if req.Description != nil {
		coupon.Description = *req.Description
	}
	if req.DiscountType != nil {
		coupon.DiscountType = *req.DiscountType
	}
	if req.DiscountValue != nil {
		coupon.DiscountValue = *req.DiscountValue
	}
	if req.Active != nil {
		coupon.Active = *req.Active
	}
	if err := s.repo.UpdateCoupon(ctx, coupon); err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to update coupon")
	}
	return dto.ToCouponResponse(coupon), nil
}

func (s *orderServiceImpl) DeleteCoupon(ctx context.Context, id int64) error {
	if err := s.repo.DeleteCoupon(ctx, id); err != nil {
		return exception.Wrap(err, exception.ErrCodeInternal, "failed to delete coupon")
	}
	return nil
}

func (s *orderServiceImpl) ListCoupons(ctx context.Context, filter dto.CouponFilter) ([]*dto.CouponResponse, pagination.PageResponse, error) {
	coupons, pageResp, err := s.repo.ListCoupons(ctx, repository.CouponFilter{
		RestaurantID: filter.RestaurantID,
		Active:       filter.Active,
		Code:         filter.Code,
		Page:         filter.Page,
		Size:         filter.Size,
	})
	if err != nil {
		return nil, pagination.PageResponse{}, exception.Wrap(err, exception.ErrCodeInternal, "failed to list coupons")
	}
	return dto.ToCouponResponses(coupons), pageResp, nil
}

func (s *orderServiceImpl) ValidateCoupon(ctx context.Context, code string, subtotal decimal.Decimal) (*dto.CouponResponse, error) {
	coupon, err := s.repo.GetCouponByCode(ctx, code)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to get coupon")
	}
	if coupon == nil {
		return nil, exception.New(exception.ErrCodeCouponNotFound, "coupon not found")
	}
	return dto.ToCouponResponse(coupon), nil
}

func (s *orderServiceImpl) GetOrderTimeline(ctx context.Context, orderID int64) ([]*dto.TimelineEventResponse, error) {
	return []*dto.TimelineEventResponse{}, nil
}

func (s *orderServiceImpl) AddTimelineEvent(ctx context.Context, orderID int64, eventType, status, message string, actorID *int64, actorRole string) (*dto.TimelineEventResponse, error) {
	return &dto.TimelineEventResponse{OrderID: orderID, EventType: eventType, Status: status, Message: message, ActorID: actorID, ActorRole: actorRole}, nil
}

func (s *orderServiceImpl) GetDeliveryProof(ctx context.Context, orderID int64) (*dto.DeliveryProofResponse, error) {
	return nil, exception.New(exception.ErrCodeNotFound, "delivery proof not found")
}

func (s *orderServiceImpl) UpdateDeliveryProof(ctx context.Context, orderID int64, req *dto.DeliveryProofUpdateRequest) (*dto.DeliveryProofResponse, error) {
	return nil, exception.New(exception.ErrCodeNotFound, "delivery proof not found")
}

func (s *orderServiceImpl) GetOrderETAs(ctx context.Context, orderID int64) ([]*dto.ETASnapshotResponse, error) {
	return []*dto.ETASnapshotResponse{}, nil
}

func toRepoOrderFilter(f dto.OrderFilter) repository.OrderFilter {
	return repository.OrderFilter{
		CustomerID:   f.CustomerID,
		RestaurantID: f.RestaurantID,
		Status:       f.Status,
		Page:         f.Page,
		Size:         f.Size,
		Sort:         f.Sort,
	}
}
