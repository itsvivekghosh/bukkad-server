package service

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Promotion operations
func (s *CatalogService) isPromotionEligible(ctx context.Context, p *model.RestaurantPromotion, req model.PromotionEvaluateRequest) bool {
	if p.MinOrderAmount.GreaterThan(decimal.Zero) && req.Subtotal.LessThan(p.MinOrderAmount) {
		return false
	}
	if p.RestaurantID != nil && *p.RestaurantID != req.RestaurantID {
		return false
	}
	if s.promotionRepo != nil {
		if p.UsageLimit != nil {
			used, err := s.promotionRepo.CountUsageByCampaign(ctx, p.ID)
			if err == nil && used >= *p.UsageLimit {
				return false
			}
		}
		perUser := p.PerUserLimit
		if perUser <= 0 {
			perUser = 1
		}
		if req.CustomerID != nil {
			used, err := s.promotionRepo.CountUsageByCampaignAndUser(ctx, p.ID, *req.CustomerID)
			if err == nil && used >= perUser {
				return false
			}
		}
	}
	return true
}

func (s *CatalogService) CreatePromotion(ctx context.Context, promotion *model.RestaurantPromotion) error {
	if s.promotionRepo == nil {
		return fmt.Errorf("promotion repository not configured")
	}
	promotion.ID = uuid.New()
	promotion.CreatedAt = time.Now()
	promotion.UpdatedAt = time.Now()
	if promotion.CampaignType == "" {
		promotion.CampaignType = "PERCENTAGE"
	}
	if promotion.PerUserLimit <= 0 {
		promotion.PerUserLimit = 1
	}
	promotion.IsActive = true
	return s.promotionRepo.CreatePromotion(ctx, promotion)
}

func (s *CatalogService) GetPromotion(ctx context.Context, id uuid.UUID) (*model.RestaurantPromotion, error) {
	if s.promotionRepo == nil {
		return nil, fmt.Errorf("promotion repository not configured")
	}
	return s.promotionRepo.GetPromotionByID(ctx, id)
}

func (s *CatalogService) ListPromotions(ctx context.Context, restaurantID uuid.UUID) ([]*model.RestaurantPromotion, error) {
	if s.promotionRepo == nil {
		return nil, fmt.Errorf("promotion repository not configured")
	}
	return s.promotionRepo.ListPromotionsByRestaurant(ctx, restaurantID)
}

func (s *CatalogService) UpdatePromotion(ctx context.Context, promotion *model.RestaurantPromotion) error {
	if s.promotionRepo == nil {
		return fmt.Errorf("promotion repository not configured")
	}
	promotion.UpdatedAt = time.Now()
	return s.promotionRepo.UpdatePromotion(ctx, promotion)
}

func (s *CatalogService) DeletePromotion(ctx context.Context, id uuid.UUID) error {
	if s.promotionRepo == nil {
		return fmt.Errorf("promotion repository not configured")
	}
	return s.promotionRepo.DeletePromotion(ctx, id)
}

// EvaluateBestDiscount returns the best discount across all active promotions
// eligible for the request.
func (s *CatalogService) EvaluateBestDiscount(ctx context.Context, req model.PromotionEvaluateRequest) (*model.PromotionDiscountResult, error) {
	if s.promotionRepo == nil {
		return nil, fmt.Errorf("promotion repository not configured")
	}
	promotions, err := s.promotionRepo.FindActivePromotions(ctx, time.Now())
	if err != nil {
		return nil, err
	}

	var best *model.RestaurantPromotion
	bestDiscount := decimal.Zero
	for _, p := range promotions {
		if !s.isPromotionEligible(ctx, p, req) {
			continue
		}
		discount := calculateCampaignDiscount(p, req.Subtotal, req.CartItems)
		if best == nil || discount.GreaterThan(bestDiscount) {
			best = p
			bestDiscount = discount
		}
	}

	if best == nil {
		return &model.PromotionDiscountResult{DiscountAmount: decimal.Zero, FreeDelivery: false}, nil
	}
	return &model.PromotionDiscountResult{
		CampaignID:     &best.ID,
		DiscountAmount: bestDiscount,
		FreeDelivery:   best.FreeDelivery,
	}, nil
}

// calculatePercentageDiscount computes subtotal * pct / 100.
func calculatePercentageDiscount(subtotal, pct decimal.Decimal) decimal.Decimal {
	return subtotal.Mul(pct).Div(decimal.NewFromInt(100))
}

// roundToTwoDecimals rounds a decimal to two fractional digits.
func roundToTwoDecimals(value decimal.Decimal) decimal.Decimal {
	return value.Round(2)
}

// isBuyXGetY reports whether a promotion is a buy-X-get-Y offer.
func isBuyXGetY(p *model.RestaurantPromotion) bool {
	return p != nil && p.BuyQuantity != nil && *p.BuyQuantity > 0 && p.GetQuantity != nil && *p.GetQuantity > 0
}

// computeBuyXGetYDiscount computes the discount granted by a buy-X-get-Y
// promotion across the cart lines.
func computeBuyXGetYDiscount(p *model.RestaurantPromotion, items []model.CartItem) decimal.Decimal {
	discount := decimal.Zero
	if p == nil || !isBuyXGetY(p) || len(items) == 0 {
		return discount
	}
	buyQty := *p.BuyQuantity
	getQty := *p.GetQuantity
	percentOff := p.GetDiscountPercent.Div(decimal.NewFromInt(100))
	for _, item := range items {
		if p.ApplicableMenuItemID != nil && *p.ApplicableMenuItemID != item.MenuItemID {
			continue
		}
		if item.Quantity < buyQty {
			continue
		}
		cycles := item.Quantity / buyQty
		freeUnits := getQty * cycles
		if freeUnits > item.Quantity {
			freeUnits = item.Quantity
		}
		discount = discount.Add(item.Price.Mul(decimal.NewFromInt(int64(freeUnits))).Mul(percentOff))
	}
	return discount
}

// calculateCampaignDiscount computes the raw discount a single promotion
// grants for a given subtotal and cart.
func calculateCampaignDiscount(p *model.RestaurantPromotion, subtotal decimal.Decimal, items []model.CartItem) decimal.Decimal {
	discount := decimal.Zero
	if p == nil {
		return discount
	}
	switch {
	case isBuyXGetY(p):
		discount = computeBuyXGetYDiscount(p, items)
	case p.FlatDiscountAmount.GreaterThan(decimal.Zero):
		discount = p.FlatDiscountAmount
	case p.DiscountPercent.GreaterThan(decimal.Zero):
		discount = calculatePercentageDiscount(subtotal, p.DiscountPercent)
		if p.MaxDiscountAmount.GreaterThan(decimal.Zero) && discount.GreaterThan(p.MaxDiscountAmount) {
			discount = p.MaxDiscountAmount
		}
	}
	return roundToTwoDecimals(discount)
}

// Promo banner operations
func (s *CatalogService) CreatePromoBanner(ctx context.Context, banner *model.PromoBanner) error {
	if s.promoBannerRepo == nil {
		return fmt.Errorf("promo banner repository not configured")
	}
	banner.ID = uuid.New()
	banner.CreatedAt = time.Now()
	banner.UpdatedAt = time.Now()
	return s.promoBannerRepo.CreatePromoBanner(ctx, banner)
}

func (s *CatalogService) GetPromoBanner(ctx context.Context, id uuid.UUID) (*model.PromoBanner, error) {
	if s.promoBannerRepo == nil {
		return nil, fmt.Errorf("promo banner repository not configured")
	}
	return s.promoBannerRepo.GetPromoBannerByID(ctx, id)
}

func (s *CatalogService) UpdatePromoBanner(ctx context.Context, banner *model.PromoBanner) error {
	if s.promoBannerRepo == nil {
		return fmt.Errorf("promo banner repository not configured")
	}
	banner.UpdatedAt = time.Now()
	return s.promoBannerRepo.UpdatePromoBanner(ctx, banner)
}

func (s *CatalogService) DeletePromoBanner(ctx context.Context, id uuid.UUID) error {
	if s.promoBannerRepo == nil {
		return fmt.Errorf("promo banner repository not configured")
	}
	return s.promoBannerRepo.DeletePromoBanner(ctx, id)
}

func (s *CatalogService) ListActivePromoBanners(ctx context.Context) ([]*model.PromoBanner, error) {
	if s.promoBannerRepo == nil {
		return nil, fmt.Errorf("promo banner repository not configured")
	}
	return s.promoBannerRepo.ListActivePromoBanners(ctx)
}

// Pricing rule operations
func (s *CatalogService) CreatePricingRule(ctx context.Context, rule *model.DynamicPricingRule) error {
	if s.extendedRepo == nil {
		return fmt.Errorf("extended repo not configured")
	}
	return s.extendedRepo.CreatePricingRule(ctx, rule)
}

func (s *CatalogService) ListPricingRules(ctx context.Context, restaurantID uuid.UUID) ([]*model.DynamicPricingRule, error) {
	if s.extendedRepo == nil {
		return nil, fmt.Errorf("extended repo not configured")
	}
	return s.extendedRepo.ListPricingRules(ctx, restaurantID)
}

func (s *CatalogService) GetPricingRule(ctx context.Context, id uuid.UUID) (*model.DynamicPricingRule, error) {
	if s.extendedRepo == nil {
		return nil, fmt.Errorf("extended repo not configured")
	}
	return s.extendedRepo.GetPricingRule(ctx, id)
}

func (s *CatalogService) UpdatePricingRule(ctx context.Context, rule *model.DynamicPricingRule) error {
	if s.extendedRepo == nil {
		return fmt.Errorf("extended repo not configured")
	}
	return s.extendedRepo.UpdatePricingRule(ctx, rule)
}

func (s *CatalogService) DeletePricingRule(ctx context.Context, id uuid.UUID) error {
	if s.extendedRepo == nil {
		return fmt.Errorf("extended repo not configured")
	}
	return s.extendedRepo.DeletePricingRule(ctx, id)
}