package order

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	order_repo "github.com/bhukkad/commerce/internal/repository/order"
	"github.com/bhukkad/commerce/pkg/kafka"
	"github.com/bhukkad/commerce/pkg/redis"
)

type CartService struct {
	repo    order_repo.RepositoryInterface
	kafkaCl kafka.ProducerInterface
	redis   redis.ClientInterface
}

func NewCartService(repo order_repo.RepositoryInterface, kafkaProducer kafka.ProducerInterface, redisClient redis.ClientInterface) *CartService {
	return &CartService{repo: repo, kafkaCl: kafkaProducer, redis: redisClient}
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
		return order_domain.ErrCartNotFound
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
		return order_domain.ErrCartNotFound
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
		return order_domain.ErrCartNotFound
	}

	return s.repo.ClearCart(ctx, cart.ID)
}

func (s *CartService) ApplyCoupon(ctx context.Context, customerID int64, couponCode string) error {
	cart, err := s.repo.GetCart(ctx, customerID)
	if err != nil || cart == nil {
		return order_domain.ErrCartNotFound
	}

	coupon, err := s.repo.GetCouponByCode(ctx, couponCode)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("coupon not found")
		}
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

	var subtotal float64
	for _, item := range items {
		subtotal = subtotal + item.UnitPrice*float64(item.Quantity)
	}

	if coupon.MinimumOrderAmount != nil && subtotal < *coupon.MinimumOrderAmount {
		return fmt.Errorf("minimum order amount not met")
	}

	cart.CouponCode = couponCode
	return s.repo.UpdateCart(ctx, &order_domain.Cart{ID: cart.ID, CouponCode: couponCode})
}

func (s *CartService) RemoveCoupon(ctx context.Context, customerID int64) error {
	cart, err := s.repo.GetCart(ctx, customerID)
	if err != nil || cart == nil {
		return order_domain.ErrCartNotFound
	}

	cart.CouponCode = ""
	return s.repo.UpdateCart(ctx, cart)
}

func (s *CartService) GetCartWithItems(ctx context.Context, customerID int64) (*order_domain.Cart, []*order_domain.CartItem, error) {
	cart, err := s.repo.GetCart(ctx, customerID)
	if err != nil || cart == nil {
		return nil, nil, order_domain.ErrCartNotFound
	}

	items, err := s.repo.GetCartItems(ctx, cart.ID)
	if err != nil {
		return nil, nil, err
	}

	return cart, items, nil
}

func (s *CartService) GetCartSubtotal(ctx context.Context, customerID int64) (float64, error) {
	cart, err := s.repo.GetCart(ctx, customerID)
	if err != nil || cart == nil {
		return 0, order_domain.ErrCartNotFound
	}

	items, err := s.repo.GetCartItems(ctx, cart.ID)
	if err != nil {
		return 0, err
	}

	var subtotal float64
	for _, item := range items {
		subtotal = subtotal + item.UnitPrice*float64(item.Quantity)
	}

	return subtotal, nil
}

func (s *CartService) MergeGuestCart(ctx context.Context, customerID int64, guestCartID int64) error {
	guestCart, err := s.repo.GetCart(ctx, guestCartID)
	if err != nil || guestCart == nil {
		return fmt.Errorf("guest cart not found")
	}

	if guestCart.CustomerID != 0 {
		return fmt.Errorf("not a guest cart")
	}

	userCart, err := s.repo.GetCart(ctx, customerID)
	if err != nil {
		return err
	}
	if userCart == nil {
		userCart, _ = s.CreateCart(ctx, customerID)
	}

	guestItems, err := s.repo.GetCartItems(ctx, guestCart.ID)
	if err != nil {
		return err
	}

	for _, item := range guestItems {
		item.CartID = userCart.ID
		if _, err := s.repo.CreateCartItem(ctx, item); err != nil {
			return err
		}
	}

	return s.repo.DeleteCart(ctx, guestCart.ID)
}