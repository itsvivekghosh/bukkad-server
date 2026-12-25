package coupon

import (
	"context"
	"fmt"
	"time"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	order_repo "github.com/bhukkad/commerce/internal/repository/order"
	"github.com/bhukkad/commerce/pkg/kafka"
	"github.com/bhukkad/commerce/pkg/redis"
	"github.com/shopspring/decimal"
)

type CouponService struct {
	repo    order_repo.RepositoryInterface
	kafkaCl kafka.ProducerInterface
	redis   redis.ClientInterface
}

func NewCouponService(repo order_repo.RepositoryInterface, kafkaProducer kafka.ProducerInterface, redisClient redis.ClientInterface) *CouponService {
	return &CouponService{repo: repo, kafkaCl: kafkaProducer, redis: redisClient}
}

func (s *CouponService) CreateCoupon(ctx context.Context, c *order_domain.Coupon) (*order_domain.Coupon, error) {
	existing, err := s.repo.GetCouponByCode(ctx, c.Code)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, fmt.Errorf("coupon code already exists")
	}

	return s.repo.CreateCoupon(ctx, c)
}

func (s *CouponService) GetCoupon(ctx context.Context, code string) (*order_domain.Coupon, error) {
	return s.repo.GetCouponByCode(ctx, code)
}

func (s *CouponService) UpdateCoupon(ctx context.Context, c *order_domain.Coupon) error {
	return s.repo.UpdateCoupon(ctx, c)
}

func (s *CouponService) DeleteCoupon(ctx context.Context, id int64) error {
	return s.repo.DeleteCoupon(ctx, id)
}

func (s *CouponService) ListCoupons(ctx context.Context, filter order_domain.CouponFilter) ([]*order_domain.Coupon, error) {
	coupons, _, err := s.repo.ListCoupons(ctx, filter)
	return coupons, err
}

func (s *CouponService) ValidateCoupon(ctx context.Context, code string, subtotal decimal.Decimal, customerID int64) (*order_domain.Coupon, error) {
	coupon, err := s.repo.GetCouponByCode(ctx, code)
	if err != nil {
		return nil, err
	}
	if coupon == nil {
		return nil, fmt.Errorf("coupon not found")
	}

	if !coupon.Active {
		return nil, fmt.Errorf("coupon is not active")
	}

	now := time.Now()
	if now.Before(coupon.ValidFrom) || now.After(coupon.ValidUntil) {
		return nil, fmt.Errorf("coupon has expired or not yet valid")
	}

	if coupon.MinimumOrderAmount != nil && subtotal.LessThan(*coupon.MinimumOrderAmount) {
		return nil, fmt.Errorf("minimum order amount not met")
	}

	if coupon.UsageLimit != nil && coupon.UsedCount >= *coupon.UsageLimit {
		return nil, fmt.Errorf("coupon usage limit reached")
	}

	if coupon.PerUserLimit != nil {
		usageCount, err := s.GetCouponUsageCountByCustomer(ctx, coupon.ID, customerID)
		if err != nil {
			return nil, err
		}
		if usageCount >= *coupon.PerUserLimit {
			return nil, fmt.Errorf("per-user usage limit reached")
		}
	}

	return coupon, nil
}

func (s *CouponService) ApplyCoupon(ctx context.Context, couponID, customerID int64, orderID *int64) error {
	return s.repo.UseCoupon(ctx, couponID, customerID, orderID)
}

func (s *CouponService) GetCouponUsageCountByCustomer(ctx context.Context, couponID, customerID int64) (int, error) {
	usages, err := s.repo.GetCouponUsages(ctx, couponID)
	if err != nil {
		return 0, err
	}

	count := 0
	for _, u := range usages {
		if u.CustomerID == customerID {
			count++
		}
	}
	return count, nil
}

func (s *CouponService) GetCouponUsageCount(ctx context.Context, couponID int64) (int, error) {
	usages, err := s.repo.GetCouponUsages(ctx, couponID)
	if err != nil {
		return 0, err
	}
	return len(usages), nil
}

func (s *CouponService) CalculateDiscount(coupon *order_domain.Coupon, subtotal decimal.Decimal) decimal.Decimal {
	switch coupon.DiscountType {
	case "PERCENTAGE":
		return subtotal.Mul(coupon.DiscountValue).Div(decimal.NewFromInt(100))
	case "FIXED":
		if coupon.DiscountValue.GreaterThan(subtotal) {
			return subtotal
		}
		return coupon.DiscountValue
	default:
		return decimal.Decimal{}
	}
}
