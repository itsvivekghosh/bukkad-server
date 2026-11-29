package order

import (
	"context"
	"testing"
	"time"

	order_domain "github.com/bhukkad/commerce-go/internal/domain/order"
	"github.com/bhukkad/commerce-go/pkg/kafka"
	redislib "github.com/redis/go-redis/v9"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockKafkaProducer is a mock implementation of kafka.Producer
type MockKafkaProducer struct {
	mock.Mock
}

func (m *MockKafkaProducer) Write(ctx context.Context, key, value []byte) error {
	args := m.Called(ctx, key, value)
	return args.Error(0)
}

func (m *MockKafkaProducer) WriteBatch(ctx context.Context, messages ...kafka.Message) error {
	args := m.Called(ctx, messages)
	return args.Error(0)
}

func (m *MockKafkaProducer) Close() error {
	args := m.Called()
	return args.Error(0)
}

// MockRedisClient is a mock implementation of redis.Client
type MockRedisClient struct {
	mock.Mock
}

func (m *MockRedisClient) Get(ctx context.Context, key string) *redislib.StringCmd {
	args := m.Called(ctx, key)
	if args.Get(0) == nil {
		return redislib.NewStringResult("", redislib.Nil)
	}
	return args.Get(0).(*redislib.StringCmd)
}

func (m *MockRedisClient) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) *redislib.StatusCmd {
	args := m.Called(ctx, key, value, expiration)
	if args.Get(0) == nil {
		return redislib.NewStatusResult("OK", nil)
	}
	return args.Get(0).(*redislib.StatusCmd)
}

func (m *MockRedisClient) Del(ctx context.Context, keys ...string) *redislib.IntCmd {
	args := m.Called(ctx, keys)
	if args.Get(0) == nil {
		return redislib.NewIntResult(0, nil)
	}
	return args.Get(0).(*redislib.IntCmd)
}

func (m *MockRedisClient) Exists(ctx context.Context, keys ...string) *redislib.IntCmd {
	args := m.Called(ctx, keys)
	if args.Get(0) == nil {
		return redislib.NewIntResult(0, nil)
	}
	return args.Get(0).(*redislib.IntCmd)
}

func (m *MockRedisClient) Expire(ctx context.Context, key string, expiration time.Duration) *redislib.BoolCmd {
	args := m.Called(ctx, key, expiration)
	if args.Get(0) == nil {
		return redislib.NewBoolResult(false, nil)
	}
	return args.Get(0).(*redislib.BoolCmd)
}

func (m *MockRedisClient) GetUnderlyingClient() interface{} {
	args := m.Called()
	return args.Get(0)
}

func (m *MockRedisClient) PingError(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func (m *MockRedisClient) Close() error {
	args := m.Called()
	return args.Error(0)
}

// Helper functions to create redis command results
func newStringResult(val string, err error) *redislib.StringCmd {
	cmd := redislib.NewStringCmd(context.Background(), "get", "key")
	cmd.SetVal(val)
	if err != nil {
		cmd.SetErr(err)
	}
	return cmd
}

func newStatusResult(val string, err error) *redislib.StatusCmd {
	cmd := redislib.NewStatusCmd(context.Background(), "set", "key", "val")
	cmd.SetVal(val)
	if err != nil {
		cmd.SetErr(err)
	}
	return cmd
}

func newIntResult(val int64, err error) *redislib.IntCmd {
	cmd := redislib.NewIntCmd(context.Background(), "del", "key")
	cmd.SetVal(val)
	if err != nil {
		cmd.SetErr(err)
	}
	return cmd
}

func newBoolResult(val bool, err error) *redislib.BoolCmd {
	cmd := redislib.NewBoolCmd(context.Background(), "expire", "key", "1")
	cmd.SetVal(val)
	if err != nil {
		cmd.SetErr(err)
	}
	return cmd
}

func TestCreateOrder(t *testing.T) {
	repo := NewInMemoryOrderRepository()
	mockKafka := new(MockKafkaProducer)
	mockRedis := new(MockRedisClient)

	svc := NewService(repo, mockKafka, mockRedis)

	req := &order_domain.OrderCreateRequest{
		CustomerID:     123,
		RestaurantID:   456,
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

	// Mock Redis Get for idempotency check - returns nil (not found)
	mockRedis.On("Get", mock.Anything, mock.AnythingOfType("string")).Return(newStringResult("", redislib.Nil)).Once()

	// Mock Kafka Write for event publishing
	mockKafka.On("Write", mock.Anything, mock.Anything, mock.Anything).Return(nil).Once()

	// Mock Redis Set for idempotency key storage
	mockRedis.On("Set", mock.Anything, mock.AnythingOfType("string"), mock.Anything, mock.Anything).Return(newStatusResult("OK", nil)).Once()

	resp, err := svc.CreateOrder(context.Background(), req)

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, int64(123), resp.Order.CustomerID)
	assert.Equal(t, int64(456), resp.Order.RestaurantID)
	assert.Equal(t, order_domain.OrderStatusCreated, resp.Order.Status)

	mockKafka.AssertExpectations(t)
	mockRedis.AssertExpectations(t)
}

func TestGetOrder(t *testing.T) {
	repo := NewInMemoryOrderRepository()
	mockKafka := new(MockKafkaProducer)
	mockRedis := new(MockRedisClient)

	svc := NewService(repo, mockKafka, mockRedis)

	// First create an order
	order := &order_domain.Order{
		CustomerID:  123,
		RestaurantID: 456,
		Status:       order_domain.OrderStatusCreated,
		TotalAmount:  decimal.NewFromInt(400),
		OrderNumber:  "ORD-123",
	}
	_, err := repo.CreateOrder(context.Background(), order)
	require.NoError(t, err)

	items := []*order_domain.OrderItem{
		{ID: 1, OrderID: order.ID, MenuItemID: 1, ItemName: "Burger", UnitPrice: decimal.NewFromInt(200), Quantity: 2},
	}
	for _, item := range items {
		err = repo.CreateOrderItem(context.Background(), item)
		require.NoError(t, err)
	}

	timeline := []*order_domain.OrderTimelineEvent{
		{ID: 1, OrderID: order.ID, EventType: "CREATED", Status: "CREATED", Message: "Order created"},
	}
	for _, event := range timeline {
		_, err = repo.CreateOrderTimelineEvent(context.Background(), event)
		require.NoError(t, err)
	}

	resp, err := svc.GetOrder(context.Background(), order.ID)

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, order.ID, resp.Order.ID)
	assert.Len(t, resp.Items, 1)
	assert.Len(t, resp.Timeline, 1)
}

func TestListOrders(t *testing.T) {
	repo := NewInMemoryOrderRepository()
	mockKafka := new(MockKafkaProducer)
	mockRedis := new(MockRedisClient)

	svc := NewService(repo, mockKafka, mockRedis)

	// Create a few orders
	for i := 0; i < 3; i++ {
		order := &order_domain.Order{
			CustomerID:   123,
			RestaurantID: int64(456 + i),
			Status:       order_domain.OrderStatusCreated,
			TotalAmount:  decimal.NewFromInt(400 + int64(i)*100),
			OrderNumber:  "ORD-123",
		}
		_, err := repo.CreateOrder(context.Background(), order)
		require.NoError(t, err)
	}

	filter := order_domain.OrderFilter{CustomerID: func() *int64 { v := int64(123); return &v }(), Limit: 10, Offset: 0}
	resp, err := svc.ListOrders(context.Background(), filter)

	require.NoError(t, err)
	assert.Len(t, resp, 3)
}

func TestUpdateOrderStatus(t *testing.T) {
	repo := NewInMemoryOrderRepository()
	mockKafka := new(MockKafkaProducer)
	mockRedis := new(MockRedisClient)

	svc := NewService(repo, mockKafka, mockRedis)

	order := &order_domain.Order{
		CustomerID:  123,
		RestaurantID: 456,
		Status:       order_domain.OrderStatusCreated,
		TotalAmount:  decimal.NewFromInt(400),
	}
	_, err := repo.CreateOrder(context.Background(), order)
	require.NoError(t, err)

	// Mock Kafka Write for event publishing
	mockKafka.On("Write", mock.Anything, mock.Anything, mock.Anything).Return(nil).Once()

	err = svc.UpdateOrderStatus(context.Background(), order.ID, order_domain.OrderStatusConfirmed)

	require.NoError(t, err)

	updated, err := repo.GetOrderByID(context.Background(), order.ID)
	require.NoError(t, err)
	assert.Equal(t, order_domain.OrderStatusConfirmed, updated.Status)

	mockKafka.AssertExpectations(t)
}

func TestCancelOrder(t *testing.T) {
	repo := NewInMemoryOrderRepository()
	mockKafka := new(MockKafkaProducer)
	mockRedis := new(MockRedisClient)

	svc := NewService(repo, mockKafka, mockRedis)

	order := &order_domain.Order{
		CustomerID:  123,
		RestaurantID: 456,
		Status:       order_domain.OrderStatusCreated,
		TotalAmount:  decimal.NewFromInt(400),
	}
	_, err := repo.CreateOrder(context.Background(), order)
	require.NoError(t, err)

	err = svc.CancelOrder(context.Background(), order.ID, "Customer request", "customer")

	require.NoError(t, err)

	updated, err := repo.GetOrderByID(context.Background(), order.ID)
	require.NoError(t, err)
	assert.Equal(t, order_domain.OrderStatusCancelled, updated.Status)
	assert.Equal(t, "Customer request", updated.CancellationReason)
	assert.Equal(t, "customer", updated.CancelledBy)
}

func TestConfirmOrder(t *testing.T) {
	repo := NewInMemoryOrderRepository()
	mockKafka := new(MockKafkaProducer)
	mockRedis := new(MockRedisClient)

	svc := NewService(repo, mockKafka, mockRedis)

	order := &order_domain.Order{
		CustomerID:  123,
		RestaurantID: 456,
		Status:       order_domain.OrderStatusCreated,
		TotalAmount:  decimal.NewFromInt(400),
	}
	_, err := repo.CreateOrder(context.Background(), order)
	require.NoError(t, err)

	err = svc.ConfirmOrder(context.Background(), order.ID)

	require.NoError(t, err)

	updated, err := repo.GetOrderByID(context.Background(), order.ID)
	require.NoError(t, err)
	assert.Equal(t, order_domain.OrderStatusConfirmed, updated.Status)
}

func TestCreateCart(t *testing.T) {
	repo := NewInMemoryOrderRepository()
	mockKafka := new(MockKafkaProducer)
	mockRedis := new(MockRedisClient)

	svc := NewService(repo, mockKafka, mockRedis)

	resp, err := svc.CreateCart(context.Background(), 123)

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, int64(123), resp.CustomerID)
	assert.Equal(t, "ACTIVE", resp.Status)
}

func TestCreateCoupon(t *testing.T) {
	repo := NewInMemoryOrderRepository()
	mockKafka := new(MockKafkaProducer)
	mockRedis := new(MockRedisClient)

	svc := NewService(repo, mockKafka, mockRedis)

	coupon := &order_domain.Coupon{
		Code:          "TEST10",
		Description:   "Test coupon",
		DiscountType:  "PERCENTAGE",
		DiscountValue: decimal.NewFromInt(10),
		Active:        true,
	}

	resp, err := svc.CreateCoupon(context.Background(), coupon)

	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, "TEST10", resp.Code)
	assert.Equal(t, "PERCENTAGE", resp.DiscountType)
	assert.Equal(t, decimal.NewFromInt(10), resp.DiscountValue)
}