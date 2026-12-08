package repository

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"github.com/bhukkad/commerce/pkg/pagination"
	"gorm.io/gorm"
)

// CreateCoupon creates a new coupon.
func (r *OrderGORMRepository) CreateCoupon(ctx context.Context, coupon *entity.Coupon) (*entity.Coupon, error) {
	err := r.client.Create(ctx, coupon)
	return coupon, err
}

// GetCouponByID retrieves a coupon by ID.
func (r *OrderGORMRepository) GetCouponByID(ctx context.Context, id int64) (*entity.Coupon, error) {
	var coupon entity.Coupon
	err := r.client.First(ctx, &coupon, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &coupon, nil
}

// GetCouponByCode retrieves a coupon by code.
func (r *OrderGORMRepository) GetCouponByCode(ctx context.Context, code string) (*entity.Coupon, error) {
	var coupon entity.Coupon
	err := r.client.WithContext(ctx).Where("code = ?", code).First(&coupon).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &coupon, nil
}

// UpdateCoupon updates a coupon.
func (r *OrderGORMRepository) UpdateCoupon(ctx context.Context, coupon *entity.Coupon) error {
	return r.client.Save(ctx, coupon)
}

// DeleteCoupon deletes a coupon.
func (r *OrderGORMRepository) DeleteCoupon(ctx context.Context, id int64) error {
	return r.client.Delete(ctx, &entity.Coupon{}, id)
}

// ListCoupons retrieves coupons with filtering and pagination.
func (r *OrderGORMRepository) ListCoupons(ctx context.Context, filter CouponFilter) ([]*entity.Coupon, pagination.PageResponse, error) {
	db := r.client.WithContext(ctx).Model(&entity.Coupon{})

	if filter.RestaurantID != nil {
		db = db.Where("restaurant_id = ?", *filter.RestaurantID)
	}
	if filter.Active != nil {
		db = db.Where("active = ?", *filter.Active)
	}
	if filter.Code != nil {
		db = db.Where("code = ?", *filter.Code)
	}

	db = db.Order("created_at DESC")

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, pagination.PageResponse{}, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	size := filter.Size
	if size < 1 || size > 100 {
		size = 20
	}
	offset := (page - 1) * size

	var coupons []*entity.Coupon
	if err := db.Offset(offset).Limit(size).Find(&coupons).Error; err != nil {
		return nil, pagination.PageResponse{}, err
	}

	pageResp := pagination.NewPageResponse(page, size, total)
	return coupons, pageResp, nil
}

// CreateCouponUsage creates a coupon usage record.
func (r *OrderGORMRepository) CreateCouponUsage(ctx context.Context, usage *entity.CouponUsage) error {
	return r.client.Create(ctx, usage)
}

// GetCouponUsageByCouponID retrieves coupon usages by coupon ID.
func (r *OrderGORMRepository) GetCouponUsageByCouponID(ctx context.Context, couponID int64) ([]*entity.CouponUsage, error) {
	var usages []*entity.CouponUsage
	err := r.client.WithContext(ctx).Where("coupon_id = ?", couponID).Find(&usages).Error
	return usages, err
}

// GetCouponUsageByCustomerID retrieves coupon usages by customer ID.
func (r *OrderGORMRepository) GetCouponUsageByCustomerID(ctx context.Context, customerID int64) ([]*entity.CouponUsage, error) {
	var usages []*entity.CouponUsage
	err := r.client.WithContext(ctx).Where("customer_id = ?", customerID).Find(&usages).Error
	return usages, err
}
