package order

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	order_repo "github.com/bhukkad/commerce/internal/repository/order"
	"github.com/bhukkad/commerce/pkg/kafka"
	"github.com/bhukkad/commerce/pkg/redis"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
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

func (s *CartService) AddToCart(ctx context.Context, customerID int64, item *order_domain.CartItem, idempotencyKey string) (*order_domain.CartItem, error) {
	// Check idempotency key if provided
	if idempotencyKey != "" {
		idempotencyKey := fmt.Sprintf("cart:add:%s", idempotencyKey)
		cached, hit, err := s.redis.CheckAndSetIdempotency(ctx, idempotencyKey, nil, 24*time.Hour)
		if err != nil {
			return nil, err
		}
		if hit && len(cached) > 0 {
			var item order_domain.CartItem
			if unmarshalErr := json.Unmarshal(cached, &item); unmarshalErr == nil {
				return &item, nil
			}
		}
	}

	cart, err := s.repo.GetCart(ctx, customerID)
	if err != nil {
		return nil, err
	}
	if cart == nil {
		cart, _ = s.CreateCart(ctx, customerID)
	}

	item.CartID = cart.ID
	createdItem, err := s.repo.CreateCartItem(ctx, item)
	if err != nil {
		return nil, err
	}

	// Cache the result for idempotency
	if idempotencyKey != "" {
		idempotencyKey := fmt.Sprintf("cart:add:%s", idempotencyKey)
		itemJSON, _ := json.Marshal(createdItem)
		s.redis.CheckAndSetIdempotency(ctx, idempotencyKey, itemJSON, 24*time.Hour)
	}

	return createdItem, nil
}

func (s *CartService) UpdateCartItem(ctx context.Context, customerID int64, itemID int64, quantity int, idempotencyKey string) error {
	// Check idempotency key if provided
	if idempotencyKey != "" {
		idempotencyKey := fmt.Sprintf("cart:update:%s", idempotencyKey)
		cached, hit, err := s.redis.CheckAndSetIdempotency(ctx, idempotencyKey, nil, 24*time.Hour)
		if err != nil {
			return err
		}
		if hit && len(cached) > 0 {
			return nil // Already processed
		}
	}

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

func (s *CartService) RemoveFromCart(ctx context.Context, customerID int64, itemID int64, idempotencyKey string) error {
	// Check idempotency key if provided
	if idempotencyKey != "" {
		idempotencyKey := fmt.Sprintf("cart:remove:%s", idempotencyKey)
		cached, hit, err := s.redis.CheckAndSetIdempotency(ctx, idempotencyKey, nil, 24*time.Hour)
		if err != nil {
			return err
		}
		if hit && len(cached) > 0 {
			return nil // Already processed
		}
	}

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

func (s *CartService) ClearCart(ctx context.Context, customerID int64, idempotencyKey string) error {
	// Check idempotency key if provided
	if idempotencyKey != "" {
		idempotencyKey := fmt.Sprintf("cart:clear:%s", idempotencyKey)
		cached, hit, err := s.redis.CheckAndSetIdempotency(ctx, idempotencyKey, nil, 24*time.Hour)
		if err != nil {
			return err
		}
		if hit && len(cached) > 0 {
			return nil // Already processed
		}
	}

	cart, err := s.repo.GetCart(ctx, customerID)
	if err != nil || cart == nil {
		return order_domain.ErrCartNotFound
	}

	return s.repo.ClearCart(ctx, cart.ID)
}

func (s *CartService) ApplyCoupon(ctx context.Context, customerID int64, couponCode string, idempotencyKey string) error {
	// Check idempotency key if provided
	if idempotencyKey != "" {
		idempotencyKey := fmt.Sprintf("cart:coupon:%s", idempotencyKey)
		cached, hit, err := s.redis.CheckAndSetIdempotency(ctx, idempotencyKey, nil, 24*time.Hour)
		if err != nil {
			return err
		}
		if hit && len(cached) > 0 {
			return nil // Already processed
		}
	}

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

func (s *CartService) RemoveCoupon(ctx context.Context, customerID int64, idempotencyKey string) error {
	// Check idempotency key if provided
	if idempotencyKey != "" {
		idempotencyKey := fmt.Sprintf("cart:removecoupon:%s", idempotencyKey)
		cached, hit, err := s.redis.CheckAndSetIdempotency(ctx, idempotencyKey, nil, 24*time.Hour)
		if err != nil {
			return err
		}
		if hit && len(cached) > 0 {
			return nil // Already processed
		}
	}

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

func (s *CartService) GetCartSubtotal(ctx context.Context, customerID int64) (decimal.Decimal, error) {
	cart, err := s.repo.GetCart(ctx, customerID)
	if err != nil || cart == nil {
		return decimal.Zero, order_domain.ErrCartNotFound
	}

	items, err := s.repo.GetCartItems(ctx, cart.ID)
	if err != nil {
		return decimal.Zero, err
	}

	var subtotal decimal.Decimal
	for _, item := range items {
		subtotal = subtotal.Add(item.UnitPrice.Mul(decimal.NewFromInt(int64(item.Quantity))))
	}

	return subtotal, nil
}

func (s *CartService) MergeGuestCart(ctx context.Context, customerID int64, guestCartID int64) error {
	return s.repo.Transaction(ctx, func(ctx context.Context, tx pgx.Tx) error {
		guestCart, err := s.repo.GetCartTx(tx, ctx, guestCartID)
		if err != nil || guestCart == nil {
			return fmt.Errorf("guest cart not found")
		}

		if guestCart.CustomerID != 0 {
			return fmt.Errorf("not a guest cart")
		}

		userCart, err := s.repo.GetCartTx(tx, ctx, customerID)
		if err != nil {
			return err
		}
		if userCart == nil {
			userCart, err = s.repo.CreateCartTx(tx, ctx, &order_domain.Cart{CustomerID: customerID, Status: "ACTIVE"})
			if err != nil {
				return fmt.Errorf("failed to create cart: %w", err)
			}
		}

		guestItems, err := s.repo.GetCartItemsTx(tx, ctx, guestCart.ID)
		if err != nil {
			return err
		}

		for _, item := range guestItems {
			item.CartID = userCart.ID
			if _, err := s.repo.CreateCartItemTx(tx, ctx, item); err != nil {
				return err
			}
		}

		return s.repo.DeleteCartTx(tx, ctx, guestCart.ID)
	})
}