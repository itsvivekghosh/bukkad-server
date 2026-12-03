package service

import (
	"context"

	"github.com/bhukkad/commerce/internal/modules/order/dto"
	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"github.com/bhukkad/commerce/pkg/exception"
)

func (s *orderServiceImpl) CreateCart(ctx context.Context, req *dto.CartCreateRequest) (*dto.CartResponse, error) {
	cart := &entity.Cart{CustomerID: req.CustomerID, RestaurantID: req.RestaurantID, Status: "ACTIVE", CouponCode: req.CouponCode}
	created, err := s.repo.CreateCart(ctx, cart)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to create cart")
	}
	return dto.ToCartResponse(created), nil
}

func (s *orderServiceImpl) GetCart(ctx context.Context, id int64) (*dto.CartResponse, error) {
	cart, err := s.repo.GetCartByID(ctx, id)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to get cart")
	}
	if cart == nil {
		return nil, exception.New(exception.ErrCodeNotFound, "cart not found")
	}
	return dto.ToCartResponse(cart), nil
}

func (s *orderServiceImpl) GetCartByCustomerID(ctx context.Context, customerID int64) (*dto.CartResponse, error) {
	cart, err := s.repo.GetCartByCustomerID(ctx, customerID)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to get cart")
	}
	if cart == nil {
		return nil, exception.New(exception.ErrCodeNotFound, "cart not found")
	}
	return dto.ToCartResponse(cart), nil
}

func (s *orderServiceImpl) UpdateCart(ctx context.Context, id int64, req *dto.CartUpdateRequest) (*dto.CartResponse, error) {
	cart, err := s.repo.GetCartByID(ctx, id)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to get cart")
	}
	if cart == nil {
		return nil, exception.New(exception.ErrCodeNotFound, "cart not found")
	}
	if req.Status != nil {
		cart.Status = *req.Status
	}
	if req.CouponCode != nil {
		cart.CouponCode = *req.CouponCode
	}
	if err := s.repo.UpdateCart(ctx, cart); err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to update cart")
	}
	return dto.ToCartResponse(cart), nil
}

func (s *orderServiceImpl) DeleteCart(ctx context.Context, id int64) error {
	if err := s.repo.DeleteCart(ctx, id); err != nil {
		return exception.Wrap(err, exception.ErrCodeInternal, "failed to delete cart")
	}
	return nil
}

func (s *orderServiceImpl) AddCartItem(ctx context.Context, cartID int64, req *dto.CartItemRequest) (*dto.CartItemResponse, error) {
	item := &entity.CartItem{CartID: cartID, MenuItemID: req.MenuItemID, ItemName: req.ItemName, UnitPrice: req.UnitPrice, Quantity: req.Quantity, SpecialInstructions: req.SpecialInstructions}
	if err := s.repo.CreateCartItems(ctx, []*entity.CartItem{item}); err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to add cart item")
	}
	return dto.ToCartItemResponse(item), nil
}

func (s *orderServiceImpl) GetCartItems(ctx context.Context, cartID int64) ([]*dto.CartItemResponse, error) {
	items, err := s.repo.GetCartItemsByCartID(ctx, cartID)
	if err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to get cart items")
	}
	result := make([]*dto.CartItemResponse, len(items))
	for i, item := range items {
		result[i] = dto.ToCartItemResponse(item)
	}
	return result, nil
}

func (s *orderServiceImpl) UpdateCartItem(ctx context.Context, id int64, req *dto.CartItemRequest) (*dto.CartItemResponse, error) {
	items, err := s.repo.GetCartItemsByCartID(ctx, id)
	if err != nil || len(items) == 0 {
		return nil, exception.New(exception.ErrCodeNotFound, "cart item not found")
	}
	item := items[0]
	item.MenuItemID = req.MenuItemID
	item.ItemName = req.ItemName
	item.UnitPrice = req.UnitPrice
	item.Quantity = req.Quantity
	item.SpecialInstructions = req.SpecialInstructions
	if err := s.repo.UpdateCartItem(ctx, item); err != nil {
		return nil, exception.Wrap(err, exception.ErrCodeInternal, "failed to update cart item")
	}
	return dto.ToCartItemResponse(item), nil
}

func (s *orderServiceImpl) DeleteCartItem(ctx context.Context, id int64) error {
	if err := s.repo.DeleteCartItem(ctx, id); err != nil {
		return exception.Wrap(err, exception.ErrCodeInternal, "failed to delete cart item")
	}
	return nil
}

