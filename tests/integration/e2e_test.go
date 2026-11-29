package integration

import (
	"context"
	"testing"
	"time"

	order_domain "github.com/bhukkad/commerce-go/internal/domain/order"
	"github.com/bhukkad/commerce-go/internal/repository/order"
	"github.com/bhukkad/commerce-go/internal/service/order"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestOrderCRUD(t *testing.T) {
	suite := NewTestSuite(t)
	defer suite.Cleanup(t)

	ctx := context.Background()
	orderRepo := order.New(suite.GetPostgresDB())
	// kafkaProducer := suite.GetKafkaProducer()
	// redisClient := suite.GetRedisClient()

	// For now, test with just the repository
	orderService := order.NewService(orderRepo, nil, nil)

	t.Run("CreateOrder", func(t *testing.T) {
		req := &order_domain.OrderCreateRequest{
			CustomerID:     1,
			RestaurantID:   1,
			IdempotencyKey: uuid.New().String(),
			Items: []order_domain.OrderItemRequest{
				{
					MenuItemID:  1,
					ItemName:    "Burger",
					UnitPrice:   decimal.NewFromInt(200),
					Quantity:    2,
				},
			},
		}

		resp, err := orderService.CreateOrder(ctx, req)
		require.NoError(t, err)
		require.NotNil(t, resp)
		require.Equal(t, int64(1), resp.Order.CustomerID)
		require.Equal(t, int64(1), resp.Order.RestaurantID)
		require.Equal(t, order_domain.OrderStatusCreated, resp.Order.Status)
	})

	t.Run("GetOrder", func(t *testing.T) {
		// First create an order
		req := &order_domain.OrderCreateRequest{
			CustomerID:     1,
			RestaurantID:   1,
			IdempotencyKey: uuid.New().String(),
			Items: []order_domain.OrderItemRequest{
				{
					MenuItemID:  1,
					ItemName:    "Pizza",
					UnitPrice:   decimal.NewFromInt(300),
					Quantity:    1,
				},
			},
		}

		resp, err := orderService.CreateOrder(ctx, req)
		require.NoError(t, err)

		// Now get the order
		got, err := orderService.GetOrder(ctx, resp.Order.ID)
		require.NoError(t, err)
		require.NotNil(t, got)
		require.Equal(t, resp.Order.ID, got.Order.ID)
	})

	t.Run("UpdateOrderStatus", func(t *testing.T) {
		req := &order_domain.OrderCreateRequest{
			CustomerID:     1,
			RestaurantID:   1,
			IdempotencyKey: uuid.New().String(),
			Items: []order_domain.OrderItemRequest{
				{
					MenuItemID:  1,
					ItemName:    "Pasta",
					UnitPrice:   decimal.NewFromInt(250),
					Quantity:    1,
				},
			},
		}

		resp, err := orderService.CreateOrder(ctx, req)
		require.NoError(t, err)

		err = orderService.UpdateOrderStatus(ctx, resp.Order.ID, order_domain.OrderStatusConfirmed)
		require.NoError(t, err)

		got, err := orderService.GetOrder(ctx, resp.Order.ID)
		require.NoError(t, err)
		require.Equal(t, order_domain.OrderStatusConfirmed, got.Order.Status)
	})

	t.Run("ListOrders", func(t *testing.T) {
		// Create a few orders
		for i := 0; i < 3; i++ {
			req := &order_domain.OrderCreateRequest{
				CustomerID:     1,
				RestaurantID:   1,
				IdempotencyKey: uuid.New().String(),
				Items: []order_domain.OrderItemRequest{
					{
						MenuItemID:  1,
						ItemName:    "Item",
						UnitPrice:   decimal.NewFromInt(100),
						Quantity:    1,
					},
				},
			}
			_, err := orderService.CreateOrder(ctx, req)
			require.NoError(t, err)
		}

		filter := order_repo.OrderFilter{CustomerID: func() *int64 { v := int64(1); return &v }(), Limit: 10, Offset: 0}
		orders, err := orderService.ListOrders(ctx, filter)
		require.NoError(t, err)
		require.Len(t, orders, 3)
	})

	t.Run("CancelOrder", func(t *testing.T) {
		req := &order_domain.OrderCreateRequest{
			CustomerID:     1,
			RestaurantID:   1,
			IdempotencyKey: uuid.New().String(),
			Items: []order_domain.OrderItemRequest{
				{
					MenuItemID:  1,
					ItemName:    "Cancel Test",
					UnitPrice:   decimal.NewFromInt(100),
					Quantity:    1,
				},
			},
		}

		resp, err := orderService.CreateOrder(ctx, req)
		require.NoError(t, err)

		err = orderService.CancelOrder(ctx, resp.Order.ID, "Customer request", "customer")
		require.NoError(t, err)

		got, err := orderService.GetOrder(ctx, resp.Order.ID)
		require.NoError(t, err)
		require.Equal(t, order_domain.OrderStatusCancelled, got.Order.Status)
		require.Equal(t, "Customer request", got.Order.CancellationReason)
		require.Equal(t, "customer", got.Order.CancelledBy)
	})
}

func TestOrderIdempotency(t *testing.T) {
	suite := NewTestSuite(t)
	defer suite.Cleanup(t)

	ctx := context.Background()
	orderRepo := order.New(suite.GetPostgresDB())
	orderService := order.NewService(orderRepo, nil, nil)

	idempotencyKey := uuid.New().String()

	req := &order_domain.OrderCreateRequest{
		CustomerID:     1,
		RestaurantID:   1,
		IdempotencyKey: idempotencyKey,
		Items: []order_domain.OrderItemRequest{
			{
				MenuItemID:  1,
				ItemName:    "Idempotent Item",
				UnitPrice:   decimal.NewFromInt(100),
				Quantity:    1,
			},
		},
	}

	// First request
	resp1, err := orderService.CreateOrder(context.Background(), req)
	require.NoError(t, err)

	// Second request with same idempotency key
	resp2, err := orderService.CreateOrder(context.Background(), req)
	require.NoError(t, err)

	// Should return the same order
	require.Equal(t, resp1.Order.ID, resp2.Order.ID)
	require.Equal(t, resp1.Order.IdempotencyKey, resp2.Order.IdempotencyKey)
}

func TestConcurrentOrderCreation(t *testing.T) {
	suite := NewTestSuite(t)
	defer suite.Cleanup(t)

	ctx := context.Background()
	orderRepo := order.New(suite.GetPostgresDB())
	orderService := order.NewService(orderRepo, nil, nil)

	const numGoroutines = 10
	results := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func(i int) {
			req := &order_domain.OrderCreateRequest{
				CustomerID:     int64(i + 1),
				RestaurantID:   1,
				IdempotencyKey: uuid.New().String(),
				Items: []order_domain.OrderItemRequest{
					{
						MenuItemID:  1,
						ItemName:    "Concurrent Item",
						UnitPrice:   decimal.NewFromInt(100),
						Quantity:    1,
					},
				},
			}

			_, err := orderService.CreateOrder(ctx, req)
			results <- err
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < numGoroutines; i++ {
		err := <-results
		require.NoError(t, err)
	}

	// Verify all orders were created
	filter := order_repo.OrderFilter{Limit: 20, Offset: 0}
	orders, err := orderService.ListOrders(ctx, filter)
	require.NoError(t, err)
	require.Len(t, orders, numGoroutines)
}