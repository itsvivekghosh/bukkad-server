package dto

import (
	"time"

	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"github.com/shopspring/decimal"
)

// CartResponse represents a cart response.
type CartResponse struct {
	ID           int64           `json:"id"`
	CustomerID   int64           `json:"customer_id"`
	RestaurantID *int64          `json:"restaurant_id,omitempty"`
	Status       string          `json:"status"`
	CouponCode   string          `json:"coupon_code,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
	Items        []*CartItemResponse `json:"items,omitempty"`
}

// CartItemResponse represents a cart item response.
type CartItemResponse struct {
	ID                   int64           `json:"id"`
	CartID               int64           `json:"cart_id"`
	MenuItemID           int64           `json:"menu_item_id"`
	ItemName             string          `json:"item_name"`
	UnitPrice            decimal.Decimal `json:"unit_price"`
	Quantity             int             `json:"quantity"`
	SpecialInstructions  string          `json:"special_instructions,omitempty"`
	CreatedAt            time.Time       `json:"created_at"`
	Customizations       []*CartItemCustomizationResponse `json:"customizations,omitempty"`
}

// CartItemCustomizationResponse represents a cart item customization response.
type CartItemCustomizationResponse struct {
	ID                    int64           `json:"id"`
	CartItemID            int64           `json:"cart_item_id"`
	CustomizationChoiceID int64           `json:"customization_choice_id"`
	AdditionalPrice       decimal.Decimal `json:"additional_price"`
}

// CouponResponse represents a coupon response.
type CouponResponse struct {
	ID                    int64            `json:"id"`
	Code                  string           `json:"code"`
	Description           string           `json:"description,omitempty"`
	DiscountType          string           `json:"discount_type"`
	DiscountValue         decimal.Decimal  `json:"discount_value"`
	MinimumOrderAmount    *decimal.Decimal `json:"minimum_order_amount,omitempty"`
	MaximumDiscountAmount *decimal.Decimal `json:"maximum_discount_amount,omitempty"`
	ValidFrom             time.Time        `json:"valid_from"`
	ValidUntil            time.Time        `json:"valid_until"`
	UsageLimit            *int             `json:"usage_limit,omitempty"`
	UsedCount             int              `json:"used_count"`
	PerUserLimit          *int             `json:"per_user_limit,omitempty"`
	Active                bool             `json:"active"`
	RestaurantID          *int64           `json:"restaurant_id,omitempty"`
	CreatedAt             time.Time        `json:"created_at"`
	UpdatedAt             time.Time        `json:"updated_at"`
}

// ToCartResponse converts a Cart entity to CartResponse.
func ToCartResponse(c *entity.Cart) *CartResponse {
	if c == nil {
		return nil
	}
	return &CartResponse{
		ID:           c.ID,
		CustomerID:   c.CustomerID,
		RestaurantID: c.RestaurantID,
		Status:       c.Status,
		CouponCode:   c.CouponCode,
		CreatedAt:    c.CreatedAt,
		UpdatedAt:    c.UpdatedAt,
	}
}

// ToCartItemResponse converts a CartItem entity to CartItemResponse.
func ToCartItemResponse(item *entity.CartItem) *CartItemResponse {
	if item == nil {
		return nil
	}
	return &CartItemResponse{
		ID:                   item.ID,
		CartID:               item.CartID,
		MenuItemID:           item.MenuItemID,
		ItemName:             item.ItemName,
		UnitPrice:            item.UnitPrice,
		Quantity:             item.Quantity,
		SpecialInstructions:  item.SpecialInstructions,
		CreatedAt:            item.CreatedAt,
	}
}

// ToCartItemCustomizationResponse converts a CartItemCustomization entity to CartItemCustomizationResponse.
func ToCartItemCustomizationResponse(c *entity.CartItemCustomization) *CartItemCustomizationResponse {
	if c == nil {
		return nil
	}
	return &CartItemCustomizationResponse{
		ID:                    c.ID,
		CartItemID:            c.CartItemID,
		CustomizationChoiceID: c.CustomizationChoiceID,
		AdditionalPrice:       c.AdditionalPrice,
	}
}

// ToCouponResponse converts a Coupon entity to CouponResponse.
func ToCouponResponse(c *entity.Coupon) *CouponResponse {
	if c == nil {
		return nil
	}
	return &CouponResponse{
		ID:                    c.ID,
		Code:                  c.Code,
		Description:           c.Description,
		DiscountType:          c.DiscountType,
		DiscountValue:         c.DiscountValue,
		MinimumOrderAmount:    c.MinimumOrderAmount,
		MaximumDiscountAmount: c.MaximumDiscountAmount,
		ValidFrom:             c.ValidFrom,
		ValidUntil:            c.ValidUntil,
		UsageLimit:            c.UsageLimit,
		UsedCount:             c.UsedCount,
		PerUserLimit:          c.PerUserLimit,
		Active:                c.Active,
		RestaurantID:          c.RestaurantID,
		CreatedAt:             c.CreatedAt,
		UpdatedAt:             c.UpdatedAt,
	}
}

// ToCouponResponses converts a slice of Coupon entities to CouponResponses.
func ToCouponResponses(coupons []*entity.Coupon) []*CouponResponse {
	if coupons == nil {
		return nil
	}
	responses := make([]*CouponResponse, len(coupons))
	for i, c := range coupons {
		responses[i] = ToCouponResponse(c)
	}
	return responses
}