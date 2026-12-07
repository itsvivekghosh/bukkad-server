package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/bhukkad/commerce/internal/entity"
)

// ============================================================================
// CART SERVICE
// ============================================================================

// CartService handles shopping cart business logic.
type CartService struct {
	cartRepo CartRepository
	itemRepo CartItemRepository
}

// CartRepository provides cart data access.
type CartRepository interface {
	Create(ctx context.Context, cart *entity.Cart) error
	FindByCustomerID(ctx context.Context, customerID string) (*entity.Cart, error)
	Update(ctx context.Context, cart *entity.Cart) error
}

// CartItemRepository provides cart item data access.
type CartItemRepository interface {
	Create(ctx context.Context, item *entity.CartItem) error
	FindByCartID(ctx context.Context, cartID int64) ([]*entity.CartItem, error)
	DeleteByCartID(ctx context.Context, cartID int64) error
	DeleteItem(ctx context.Context, cartID, menuItemID int64) error
	UpdateQuantity(ctx context.Context, cartID, menuItemID int64, quantity int) error
}

// NewCartService creates a new CartService.
func NewCartService(cartRepo CartRepository, itemRepo CartItemRepository) *CartService {
	return &CartService{cartRepo: cartRepo, itemRepo: itemRepo}
}

// AddToCartRequest represents an add-to-cart request.
type AddToCartRequest struct {
	CustomerID string  `json:"customer_id"`
	MenuItemID int64   `json:"menu_item_id"`
	ItemName   string  `json:"item_name"`
	Quantity   int     `json:"quantity"`
	UnitPrice  float64 `json:"unit_price"`
}

// CartResponse represents a cart response.
type CartResponse struct {
	ID         int64             `json:"id"`
	CustomerID string            `json:"customer_id"`
	Items      []CartItemResponse `json:"items"`
	Total      float64           `json:"total"`
}

// CartItemResponse represents a cart item response.
type CartItemResponse struct {
	ID         int64   `json:"id"`
	MenuItemID int64   `json:"menu_item_id"`
	ItemName   string  `json:"item_name"`
	Quantity   int     `json:"quantity"`
	UnitPrice  float64 `json:"unit_price"`
	TotalPrice float64 `json:"total_price"`
}

// AddToCart adds an item to the cart (or creates a cart if none exists).
func (s *CartService) AddToCart(ctx context.Context, req AddToCartRequest) (*CartResponse, error) {
	if req.CustomerID == "" {
		return nil, errors.New("customer ID is required")
	}
	if req.MenuItemID <= 0 {
		return nil, errors.New("menu item ID is required")
	}
	if req.Quantity <= 0 {
		return nil, errors.New("quantity must be positive")
	}
	if req.UnitPrice <= 0 {
		return nil, errors.New("unit price must be positive")
	}

	cart, err := s.cartRepo.FindByCustomerID(ctx, req.CustomerID)
	if err != nil {
		// Create new cart
		cart = &entity.Cart{
			CustomerID: req.CustomerID,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		}
		if err := s.cartRepo.Create(ctx, cart); err != nil {
			return nil, fmt.Errorf("failed to create cart: %w", err)
		}
	}

	// Check if item already exists in cart
	items, err := s.itemRepo.FindByCartID(ctx, cart.ID)
	if err != nil {
		return nil, err
	}

	for _, item := range items {
		if item.MenuItemID == req.MenuItemID {
			// Update quantity
			newQty := item.Quantity + req.Quantity
			if err := s.itemRepo.UpdateQuantity(ctx, cart.ID, req.MenuItemID, newQty); err != nil {
				return nil, err
			}
			return s.GetCart(ctx, req.CustomerID)
		}
	}

	// Add new item
	cartItem := &entity.CartItem{
		CartID:     cart.ID,
		MenuItemID: req.MenuItemID,
		ItemName:   req.ItemName,
		Quantity:   req.Quantity,
		UnitPrice:  req.UnitPrice,
		TotalPrice: req.UnitPrice * float64(req.Quantity),
		CreatedAt:  time.Now(),
	}
	if err := s.itemRepo.Create(ctx, cartItem); err != nil {
		return nil, err
	}

	return s.GetCart(ctx, req.CustomerID)
}

// GetCart returns the cart for a customer.
func (s *CartService) GetCart(ctx context.Context, customerID string) (*CartResponse, error) {
	cart, err := s.cartRepo.FindByCustomerID(ctx, customerID)
	if err != nil {
		return nil, err
	}

	items, err := s.itemRepo.FindByCartID(ctx, cart.ID)
	if err != nil {
		return nil, err
	}

	cartItems := make([]CartItemResponse, 0, len(items))
	total := 0.0
	for _, item := range items {
		cartItems = append(cartItems, CartItemResponse{
			ID:         item.ID,
			MenuItemID: item.MenuItemID,
			ItemName:   item.ItemName,
			Quantity:   item.Quantity,
			UnitPrice:  item.UnitPrice,
			TotalPrice: item.TotalPrice,
		})
		total += item.TotalPrice
	}

	return &CartResponse{
		ID:         cart.ID,
		CustomerID: cart.CustomerID,
		Items:      cartItems,
		Total:      total,
	}, nil
}

// RemoveFromCart removes an item from the cart.
func (s *CartService) RemoveFromCart(ctx context.Context, customerID string, menuItemID int64) error {
	cart, err := s.cartRepo.FindByCustomerID(ctx, customerID)
	if err != nil {
		return err
	}
	return s.itemRepo.DeleteItem(ctx, cart.ID, menuItemID)
}

// ClearCart clears all items from the cart.
func (s *CartService) ClearCart(ctx context.Context, customerID string) error {
	cart, err := s.cartRepo.FindByCustomerID(ctx, customerID)
	if err != nil {
		return err
	}
	return s.itemRepo.DeleteByCartID(ctx, cart.ID)
}

// UpdateCartItem updates the quantity of a cart item.
func (s *CartService) UpdateCartItem(ctx context.Context, customerID string, menuItemID int64, quantity int) (*CartResponse, error) {
	if quantity <= 0 {
		return nil, errors.New("quantity must be positive")
	}

	cart, err := s.cartRepo.FindByCustomerID(ctx, customerID)
	if err != nil {
		return nil, err
	}

	if err := s.itemRepo.UpdateQuantity(ctx, cart.ID, menuItemID, quantity); err != nil {
		return nil, err
	}

	return s.GetCart(ctx, customerID)
}

// GetCartSummary returns a summary of the cart (item count and total).
func (s *CartService) GetCartSummary(ctx context.Context, customerID string) (int, float64, error) {
	cart, err := s.cartRepo.FindByCustomerID(ctx, customerID)
	if err != nil {
		return 0, 0, err
	}

	items, err := s.itemRepo.FindByCartID(ctx, cart.ID)
	if err != nil {
		return 0, 0, err
	}

	itemCount := 0
	total := 0.0
	for _, item := range items {
		itemCount += item.Quantity
		total += item.TotalPrice
	}

	return itemCount, total, nil
}

// MergeCarts merges a guest cart into a user cart.
func (s *CartService) MergeCarts(ctx context.Context, guestCustomerID, userCustomerID string) (*CartResponse, error) {
	guestCart, err := s.cartRepo.FindByCustomerID(ctx, guestCustomerID)
	if err != nil {
		// No guest cart to merge
		return s.GetCart(ctx, userCustomerID)
	}

	userCart, err := s.cartRepo.FindByCustomerID(ctx, userCustomerID)
	if err != nil {
		// Create new cart for user
		userCart = &entity.Cart{
			CustomerID: userCustomerID,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		}
		if err := s.cartRepo.Create(ctx, userCart); err != nil {
			return nil, fmt.Errorf("failed to create user cart: %w", err)
		}
	}

	// Move items from guest cart to user cart
	guestItems, err := s.itemRepo.FindByCartID(ctx, guestCart.ID)
	if err != nil {
		return nil, err
	}

	for _, item := range guestItems {
		// Check if item already exists in user cart
		userItems, err := s.itemRepo.FindByCartID(ctx, userCart.ID)
		if err != nil {
			return nil, err
		}

		found := false
		for _, userItem := range userItems {
			if userItem.MenuItemID == item.MenuItemID {
				// Update quantity
				newQty := userItem.Quantity + item.Quantity
				if err := s.itemRepo.UpdateQuantity(ctx, userCart.ID, item.MenuItemID, newQty); err != nil {
					return nil, err
				}
				found = true
				break
			}
		}

		if !found {
			// Add new item
			newItem := &entity.CartItem{
				CartID:     userCart.ID,
				MenuItemID: item.MenuItemID,
				ItemName:   item.ItemName,
				Quantity:   item.Quantity,
				UnitPrice:  item.UnitPrice,
				TotalPrice: item.TotalPrice,
				CreatedAt:  time.Now(),
			}
			if err := s.itemRepo.Create(ctx, newItem); err != nil {
				return nil, err
			}
		}
	}

	// Clear guest cart
	if err := s.itemRepo.DeleteByCartID(ctx, guestCart.ID); err != nil {
		return nil, err
	}

	return s.GetCart(ctx, userCustomerID)
}