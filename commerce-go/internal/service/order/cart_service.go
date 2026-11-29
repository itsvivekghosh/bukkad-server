package order

import (
	"context"
	"fmt"

	order_domain "github.com/bhukkad/commerce-go/internal/domain/order"
	order_repo "github.com/bhukkad/commerce-go/internal/repository/order"
	"github.com/bhukkad/commerce-go/pkg/kafka"
	"github.com/bhukkad/commerce-go/pkg/redis"
	"github.com/shopspring/decimal"
)

type CartService struct {
	repo  *order_repo.Repository
	kafka *kafka.Producer
	redis *redis.Client
}

func NewCartService(repo *order_repo.Repository, kafkaProducer *kafka.Producer, redisClient *redis.Client) *CartService {
	return &CartService{repo: repo, kafka: kafkaProducer, redis: redisClient}
}

func (s *CartService) CreateCart(ctx context.Context, customerID int64) (*order_domain.Cart, error) {
	c := &order_domain.Cart{
		CustomerID: customerID,
		Status:     "ACTIVE",
	}
	return s.repo.CreateCart(ctx, c)
}

func (s *CartService) GetCart(ctx context.Context, customerID int64) (*order_domain.Cart, error) {
	return s.repo.GetCart(ctx, customerID)
}

func (s *CartService) AddToCart(ctx context.Context, customerID int64, item *order_domain.CartItem) (*order_domain.CartItem, error) {
	cart, err := s.repo.GetCart(ctx, customerID)
	if err != nil {
		return nil, err
	}
	if cart == nil {
		cart, _ = s.CreateCart(ctx, customerID)
	}

	item.CartID = cart.ID
	return s.repo.CreateCartItem(ctx, item)
}

func (s *CartService) UpdateCartItem(ctx context.Context, customerID int64, itemID int64, quantity int) error {
	cart, err := s.repo.GetCart(ctx, customerID)
	if err != nil || cart == nil {
		return fmt.Errorf("cart not found")
	}

	items, err := s.repo.GetCartItems(ctx, cart.ID)
	if err != nil {
		return err
	}

	for _, item := range items {
		if item.ID == itemID {
			item.Quantity = quantity
			return s.repo.UpdateCartItem(ctx, item)
		}
	}
	return fmt.Errorf("item not found in cart")
}

func (s *CartService) RemoveFromCart(ctx context.Context, customerID int64, itemID int64) error {
	cart, err := s.repo.GetCart(ctx, customerID)
	if err != nil || cart == nil {
		return fmt.Errorf("cart not found")
	}

	items, err := s.repo.GetCartItems(ctx, cart.ID)
	if err != nil {
		return err
	}

	found := false
	for _, item := range items {
		if item.ID == itemID {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("item not found in cart")
	}

	return s.repo.DeleteCartItem(ctx, itemID)
}

func (s *CartService) ClearCart(ctx context.Context, customerID int64) error {
	cart, err := s.repo.GetCart(ctx, customerID)
	if err != nil || cart == nil {
		return fmt.Errorf("cart not found")
	}

	return s.repo.ClearCart(ctx, cart.ID)
}

func (s *CartService) ApplyCoupon(ctx context.Context, customerID int64, couponCode string) error {
	cart, err := s.repo.GetCart(ctx, customerID)
	if err != nil || cart == nil {
		return fmt.Errorf("cart not found")
	}

	coupon, err := s.repo.GetCouponByCode(ctx, couponCode)
	if err != nil {
		return err
	}
	if coupon == nil {
		return fmt.Errorf("coupon not found")
	}

	if !coupon.Active {
		return fmt.Errorf("coupon is not active")
	}

	items, err := s.repo.GetCartItems(ctx, cart.ID)
	if err != nil {
		return err
	}

	var subtotal decimal.Decimal
	for _, item := range items {
		subtotal = subtotal.Add(item.UnitPrice.Mul(decimal.NewFromInt(int64(item.Quantity))))
	}

	if coupon.MinimumOrderAmount != nil && subtotal.LessThan(*coupon.MinimumOrderAmount) {
		return fmt.Errorf("minimum order amount not met")
	}

	cart.CouponCode = couponCode
	return s.repo.UpdateCart(ctx, &order_domain.Cart{ID: cart.ID, CouponCode: couponCode})
}

func (s *CartService) RemoveCoupon(ctx context.Context, customerID int64) error {
	cart, err := s.repo.GetCart(ctx, customerID)
	if err != nil || cart == nil {
		return fmt.Errorf("cart not found")
	}

	cart.CouponCode = ""
	return s.repo.UpdateCart(ctx, cart)
}

func (s *CartService) GetCartWithItems(ctx context.Context, customerID int64) (*order_domain.Cart, []*order_domain.CartItem, error) {
	cart, err := s.repo.GetCart(ctx, customerID)
	if err != nil || cart == nil {
		return nil, nil, fmt.Errorf("cart not found")
	}

	items, err := s.repo.GetCartItems(ctx, cart.ID)
	if err != nil {
		return nil, nil, err
	}

	for _, item := range items {
		customizations, _ := s.repo.GetCartItemCustomizations(ctx, item.ID)
		// Convert []*CartItemCustomization to []CartItemCustomization
		if customizations != nil {
			item.Customizations = make([]order_domain.CartItemCustomization, len(customizations))
			for i, c := range customizations {
				item.Customizations[i] = *c
			}
		}
	}

	return cart, items, nil
}

func (s *CartService) ConvertCartToOrder(ctx context.Context, customerID int64, req *order_domain.OrderCreateRequest) (*order_domain.OrderResponse, error) {
	cart, items, err := s.GetCartWithItems(ctx, customerID)
	if err != nil {
		return nil, err
	}
	if cart == nil || len(items) == 0 {
		return nil, fmt.Errorf("cart is empty")
	}

	// Handle nil RestaurantID
	var restaurantID int64
	if cart.RestaurantID != nil {
		restaurantID = *cart.RestaurantID
	}

	itemsReq := make([]order_domain.OrderItemRequest, len(items))
	for i, item := range items {
		customizations := make([]order_domain.CustomizationRequest, len(item.Customizations))
		for j, c := range item.Customizations {
			customizations[j] = order_domain.CustomizationRequest{
				CustomizationChoiceID: c.CustomizationChoiceID,
				AdditionalPrice:       c.AdditionalPrice,
			}
		}

		itemsReq[i] = order_domain.OrderItemRequest{
			MenuItemID:          item.MenuItemID,
			ItemName:            item.ItemName,
			UnitPrice:           item.UnitPrice,
			Quantity:            item.Quantity,
			SpecialInstructions: item.SpecialInstructions,
			Customizations:      customizations,
		}
	}

	_ = &order_domain.OrderCreateRequest{
		CustomerID:        customerID,
		RestaurantID:      restaurantID,
		Items:             itemsReq,
		DeliveryAddressID: req.DeliveryAddressID,
		SpecialInstructions: req.SpecialInstructions,
		ScheduledAt:       req.ScheduledAt,
		FulfillmentType:   req.FulfillmentType,
		CouponCode:        cart.CouponCode,
		WalletAmountUsed:  req.WalletAmountUsed,
		TipAmount:         req.TipAmount,
		DeviceID:          req.DeviceID,
		GuestPhone:        req.GuestPhone,
		GiftMessage:       req.GiftMessage,
		RecipientName:     req.RecipientName,
		RecipientPhone:    req.RecipientPhone,
		IdempotencyKey:    req.IdempotencyKey,
	}

	return nil, fmt.Errorf("order service not injected")
}