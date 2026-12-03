package dto

import (

	"github.com/bhukkad/commerce/internal/modules/order/entity"
)

// ToOrderResponse converts an Order entity to OrderResponse.
func ToOrderResponse(o *entity.Order) *OrderResponse {
	if o == nil {
		return nil
	}
	return &OrderResponse{
		ID:                    o.ID,
		CustomerID:            o.CustomerID,
		RestaurantID:          o.RestaurantID,
		Status:                string(o.Status),
		TotalAmount:           o.TotalAmount,
		Currency:              o.Currency,
		OrderNumber:           o.OrderNumber,
		Subtotal:              o.Subtotal,
		DeliveryFee:           o.DeliveryFee,
		TaxAmount:             o.TaxAmount,
		DiscountAmount:        o.DiscountAmount,
		LoyaltyPointsRedeemed: o.LoyaltyPointsRedeemed,
		TipAmount:             o.TipAmount,
		DeliveryAddressID:     o.DeliveryAddressID,
		SpecialInstructions:   o.SpecialInstructions,
		EstimatedDeliveryTime: o.EstimatedDeliveryTime,
		ScheduledAt:           o.ScheduledAt,
		LiveETAMinutes:        o.LiveETAMinutes,
		LiveETAAt:             o.LiveETAAt,
		WalletAmountUsed:      o.WalletAmountUsed,
		FulfillmentType:       string(o.FulfillmentType),
		DeviceID:              o.DeviceID,
		GuestPhone:            o.GuestPhone,
		GiftMessage:           o.GiftMessage,
		RecipientName:         o.RecipientName,
		RecipientPhone:        o.RecipientPhone,
		CancellationReason:    o.CancellationReason,
		CancelledBy:           o.CancelledBy,
		CouponID:              o.CouponID,
		Version:               o.Version,
		CreatedAt:             o.CreatedAt,
		UpdatedAt:             o.UpdatedAt,
		DeliveredAt:           o.DeliveredAt,
		EstimatedDeliveryAt:   o.EstimatedDeliveryAt,
	}
}

// ToOrderResponses converts a slice of Order entities to OrderResponses.
func ToOrderResponses(orders []*entity.Order) []*OrderResponse {
	if orders == nil {
		return nil
	}
	responses := make([]*OrderResponse, len(orders))
	for i, o := range orders {
		responses[i] = ToOrderResponse(o)
	}
	return responses
}

// ToOrderItemResponse converts an OrderItem entity to OrderItemResponse.
func ToOrderItemResponse(item *entity.OrderItem) *OrderItemResponse {
	if item == nil {
		return nil
	}
	return &OrderItemResponse{
		ID:                   item.ID,
		OrderID:              item.OrderID,
		MenuItemID:           item.MenuItemID,
		ItemName:             item.ItemName,
		UnitPrice:            item.UnitPrice,
		Quantity:             item.Quantity,
		SpecialInstructions:  item.SpecialInstructions,
		CreatedAt:            item.CreatedAt,
	}
}

// ToOrderItemResponses converts a slice of OrderItem entities to OrderItemResponses.
func ToOrderItemResponses(items []*entity.OrderItem) []*OrderItemResponse {
	if items == nil {
		return nil
	}
	responses := make([]*OrderItemResponse, len(items))
	for i, item := range items {
		responses[i] = ToOrderItemResponse(item)
	}
	return responses
}
