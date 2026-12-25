package order

import (
	"context"
	"errors"
	"testing"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Regression: CreateOrder had no validation — empty items / zero quantity
// reached the database and surfaced as 500s instead of 400s.
func TestCreateOrder_Validation(t *testing.T) {
	svc := &Service{} // validation runs before any repo/redis access
	ctx := context.Background()

	cases := []struct {
		name string
		req  *order_domain.OrderCreateRequest
	}{
		{"nil request", nil},
		{"missing customer", &order_domain.OrderCreateRequest{
			RestaurantID: 1,
			Items:        []order_domain.OrderItemRequest{{MenuItemID: 1, Quantity: 1, UnitPrice: decimal.NewFromInt(10)}},
		}},
		{"missing restaurant", &order_domain.OrderCreateRequest{
			CustomerID: 1,
			Items:      []order_domain.OrderItemRequest{{MenuItemID: 1, Quantity: 1, UnitPrice: decimal.NewFromInt(10)}},
		}},
		{"empty items", &order_domain.OrderCreateRequest{
			CustomerID: 1, RestaurantID: 1,
		}},
		{"zero quantity", &order_domain.OrderCreateRequest{
			CustomerID: 1, RestaurantID: 1,
			Items: []order_domain.OrderItemRequest{{MenuItemID: 1, Quantity: 0, UnitPrice: decimal.NewFromInt(10)}},
		}},
		{"negative price", &order_domain.OrderCreateRequest{
			CustomerID: 1, RestaurantID: 1,
			Items: []order_domain.OrderItemRequest{{MenuItemID: 1, Quantity: 1, UnitPrice: decimal.NewFromInt(-5)}},
		}},
		{"missing menu item", &order_domain.OrderCreateRequest{
			CustomerID: 1, RestaurantID: 1,
			Items: []order_domain.OrderItemRequest{{MenuItemID: 0, Quantity: 1, UnitPrice: decimal.NewFromInt(10)}},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.CreateOrder(ctx, tc.req)
			require.Error(t, err)
			assert.True(t, errors.Is(err, ErrInvalidOrderRequest), "expected validation error, got %v", err)
		})
	}
}

// Guard: a request identifying the restaurant by catalog UUID must also
// identify every item by UUID (server-validated pricing/inventory path).
func TestCreateOrder_RestaurantUUIDRequiresItemUUIDs(t *testing.T) {
	svc := &Service{} // guard runs before any repo/redis access
	ctx := context.Background()
	req := &order_domain.OrderCreateRequest{
		CustomerID:     1,
		RestaurantUUID: "6b77b5ff-2e00-4914-ae0f-eec4123f96fb",
		Items: []order_domain.OrderItemRequest{
			{MenuItemID: 1, Quantity: 1, UnitPrice: decimal.NewFromInt(10)},
		},
	}
	_, err := svc.CreateOrder(ctx, req)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "menu_item_uuid is required")
}
