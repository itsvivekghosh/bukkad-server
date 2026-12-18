//go:build integration

package order

import (
	"context"
	"testing"
	"time"

	"github.com/bhukkad/commerce/internal/domain/order"
	"github.com/bhukkad/commerce/pkg/database"
	"github.com/bhukkad/platform/testutil"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOrderRepository_Integration(t *testing.T) {
	testutil.RequireDocker(t)

	pgDSN, pgCleanup := testutil.SetupPostgres(t)
	defer pgCleanup()

	config, err := pgxpool.ParseConfig(pgDSN)
	require.NoError(t, err)
	config.MaxConns = 10
	config.MinConns = 0
	config.MaxConnLifetime = time.Hour

	dbPool, err := pgxpool.NewWithConfig(context.Background(), config)
	require.NoError(t, err)
	defer dbPool.Close()

	pool := &database.Pool{Pool: dbPool}
	repo := New(pool)
	ctx := context.Background()

	t.Run("CreateOrder", func(t *testing.T) {
		o := &order.Order{
			CustomerID:      1,
			RestaurantID:    2,
			Status:          order.OrderStatusCreated,
			TotalAmount:     100.0,
			Currency:        "INR",
			OrderNumber:     "ORD-TEST-1",
			Subtotal:        85.0,
			DeliveryFee:     15.0,
			TaxAmount:       15.3,
			FulfillmentType: order.FulfillmentDelivery,
		}

		created, err := repo.CreateOrder(ctx, o)
		require.NoError(t, err)
		assert.NotZero(t, created.ID)
		assert.Equal(t, o.CustomerID, created.CustomerID)
		assert.Equal(t, o.RestaurantID, created.RestaurantID)
		assert.Equal(t, o.Status, created.Status)
	})

	t.Run("GetOrderByID", func(t *testing.T) {
		o := &order.Order{
			CustomerID:   1,
			RestaurantID: 2,
			Status:       order.OrderStatusCreated,
			TotalAmount:  100.0,
			Currency:     "INR",
			OrderNumber:  "ORD-TEST-2",
		}
		created, err := repo.CreateOrder(ctx, o)
		require.NoError(t, err)

		got, err := repo.GetOrderByID(ctx, created.ID)
		require.NoError(t, err)
		assert.NotNil(t, got)
		assert.Equal(t, created.ID, got.ID)
		assert.Equal(t, created.OrderNumber, got.OrderNumber)
	})

	t.Run("GetOrderByID_NotFound", func(t *testing.T) {
		got, err := repo.GetOrderByID(ctx, 999999)
		require.NoError(t, err)
		assert.Nil(t, got)
	})

	t.Run("UpdateOrder", func(t *testing.T) {
		o := &order.Order{
			CustomerID:   1,
			RestaurantID: 2,
			Status:       order.OrderStatusCreated,
			TotalAmount:  100.0,
			Currency:     "INR",
			OrderNumber:  "ORD-TEST-3",
		}
		created, err := repo.CreateOrder(ctx, o)
		require.NoError(t, err)

		created.Status = order.OrderStatusConfirmed
		created.TotalAmount = 150.0
		err = repo.UpdateOrder(ctx, created)
		require.NoError(t, err)

		updated, err := repo.GetOrderByID(ctx, created.ID)
		require.NoError(t, err)
		assert.Equal(t, order.OrderStatusConfirmed, updated.Status)
		assert.Equal(t, 150.0, updated.TotalAmount)
	})

	t.Run("ListOrders", func(t *testing.T) {
		filter := order.OrderFilter{CustomerID: func() *int64 { v := int64(1); return &v }(), Limit: 10, Offset: 0}
		orders, err := repo.ListOrders(ctx, filter)
		require.NoError(t, err)
		assert.NotEmpty(t, orders)
		for _, o := range orders {
			assert.Equal(t, int64(1), o.CustomerID)
		}
	})

	t.Run("CreateOrderItem", func(t *testing.T) {
		o := &order.Order{
			CustomerID:   1,
			RestaurantID: 2,
			Status:       order.OrderStatusCreated,
			TotalAmount:  100.0,
			Currency:     "INR",
			OrderNumber:  "ORD-TEST-4",
		}
		created, err := repo.CreateOrder(ctx, o)
		require.NoError(t, err)

		item := &order.OrderItem{
			OrderID:   created.ID,
			MenuItemID: 10,
			ItemName:   "Pizza",
			UnitPrice:  100.0,
			Quantity:   1,
		}
		err = repo.CreateOrderItem(ctx, item)
		require.NoError(t, err)
		assert.NotZero(t, item.ID)

		items, err := repo.GetOrderItems(ctx, created.ID)
		require.NoError(t, err)
		assert.Len(t, items, 1)
		assert.Equal(t, "Pizza", items[0].ItemName)
	})

	t.Run("CreateCoupon", func(t *testing.T) {
		c := &order.Coupon{
			Code:           "TEST10",
			DiscountType:   "PERCENTAGE",
			DiscountValue:  10,
			Active:         true,
			ValidFrom:      time.Now().Add(-time.Hour),
			ValidUntil:     time.Now().Add(time.Hour),
		}
		created, err := repo.CreateCoupon(ctx, c)
		require.NoError(t, err)
		assert.NotZero(t, created.ID)
		assert.Equal(t, "TEST10", created.Code)
	})

	t.Run("GetCouponByCode", func(t *testing.T) {
		c := &order.Coupon{
			Code:           "TEST20",
			DiscountType:   "FIXED",
			DiscountValue:  20,
			Active:         true,
			ValidFrom:      time.Now().Add(-time.Hour),
			ValidUntil:     time.Now().Add(time.Hour),
		}
		_, err := repo.CreateCoupon(ctx, c)
		require.NoError(t, err)

		got, err := repo.GetCouponByCode(ctx, "TEST20")
		require.NoError(t, err)
		assert.NotNil(t, got)
		assert.Equal(t, "TEST20", got.Code)
	})

	t.Run("CreateCart", func(t *testing.T) {
		c := &order.Cart{
			CustomerID: 1,
			Status:     "ACTIVE",
		}
		created, err := repo.CreateCart(ctx, c)
		require.NoError(t, err)
		assert.NotZero(t, created.ID)
		assert.Equal(t, int64(1), created.CustomerID)
	})

	t.Run("GetCart", func(t *testing.T) {
		c := &order.Cart{
			CustomerID: 2,
			Status:     "ACTIVE",
		}
		created, err := repo.CreateCart(ctx, c)
		require.NoError(t, err)

		got, err := repo.GetCart(ctx, 2)
		require.NoError(t, err)
		assert.NotNil(t, got)
		assert.Equal(t, created.ID, got.ID)
	})

	t.Run("CreateOrderTimelineEvent", func(t *testing.T) {
		e := &order.OrderTimelineEvent{
			OrderID:   1,
			EventType: "CREATED",
			Message:   "Order created",
		}
		created, err := repo.CreateOrderTimelineEvent(ctx, e)
		require.NoError(t, err)
		assert.NotZero(t, created.ID)
		assert.Equal(t, "CREATED", created.EventType)
	})

	t.Run("GetOrderTimeline", func(t *testing.T) {
		// Create order first
		o := &order.Order{
			CustomerID:   1,
			RestaurantID: 2,
			Status:       order.OrderStatusCreated,
			TotalAmount:  100.0,
			Currency:     "INR",
			OrderNumber:  "ORD-TEST-5",
		}
		created, err := repo.CreateOrder(ctx, o)
		require.NoError(t, err)

		// Add timeline events
		e1 := &order.OrderTimelineEvent{
			OrderID:   created.ID,
			EventType: "CREATED",
			Message:   "Order created",
		}
		_, err = repo.CreateOrderTimelineEvent(ctx, e1)
		require.NoError(t, err)

		e2 := &order.OrderTimelineEvent{
			OrderID:   created.ID,
			EventType: "CONFIRMED",
			Message:   "Order confirmed",
		}
		_, err = repo.CreateOrderTimelineEvent(ctx, e2)
		require.NoError(t, err)

		timeline, err := repo.GetOrderTimeline(ctx, created.ID)
		require.NoError(t, err)
		assert.Len(t, timeline, 2)
	})
}
