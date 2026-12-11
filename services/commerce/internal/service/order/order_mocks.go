package order

import (
	"context"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

// MockOrderRepository is a mock implementation of the order repository
type MockOrderRepository struct {
	mock.Mock
}

func (m *MockOrderRepository) CreateOrder(ctx context.Context, o *order_domain.Order) (*order_domain.Order, error) {
	args := m.Called(ctx, o)
	return args.Get(0).(*order_domain.Order), args.Error(1)
}

func (m *MockOrderRepository) GetOrderByID(ctx context.Context, id int64) (*order_domain.Order, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*order_domain.Order), args.Error(1)
}

func (m *MockOrderRepository) UpdateOrder(ctx context.Context, o *order_domain.Order) error {
	args := m.Called(ctx, o)
	return args.Error(0)
}

func (m *MockOrderRepository) DeleteOrder(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockOrderRepository) ListOrders(ctx context.Context, filter order_domain.OrderFilter) ([]*order_domain.Order, error) {
	args := m.Called(ctx, filter)
	return args.Get(0).([]*order_domain.Order), args.Error(1)
}

func (m *MockOrderRepository) CreateOrderItem(ctx context.Context, item *order_domain.OrderItem) error {
	args := m.Called(ctx, item)
	return args.Error(0)
}

func (m *MockOrderRepository) GetOrderItems(ctx context.Context, orderID int64) ([]*order_domain.OrderItem, error) {
	args := m.Called(ctx, orderID)
	return args.Get(0).([]*order_domain.OrderItem), args.Error(1)
}

func (m *MockOrderRepository) UpdateOrderItem(ctx context.Context, item *order_domain.OrderItem) error {
	args := m.Called(ctx, item)
	return args.Error(0)
}

func (m *MockOrderRepository) DeleteOrderItem(ctx context.Context, itemID int64) error {
	args := m.Called(ctx, itemID)
	return args.Error(0)
}

func (m *MockOrderRepository) CreateOrderTimelineEvent(ctx context.Context, e *order_domain.OrderTimelineEvent) (*order_domain.OrderTimelineEvent, error) {
	args := m.Called(ctx, e)
	return args.Get(0).(*order_domain.OrderTimelineEvent), args.Error(1)
}

func (m *MockOrderRepository) GetOrderTimeline(ctx context.Context, orderID int64) ([]*order_domain.OrderTimelineEvent, error) {
	args := m.Called(ctx, orderID)
	return args.Get(0).([]*order_domain.OrderTimelineEvent), args.Error(1)
}

func (m *MockOrderRepository) CreateGiftOrder(ctx context.Context, g *order_domain.GiftOrder) (*order_domain.GiftOrder, error) {
	args := m.Called(ctx, g)
	return args.Get(0).(*order_domain.GiftOrder), args.Error(1)
}

func (m *MockOrderRepository) GetGiftOrder(ctx context.Context, id int64) (*order_domain.GiftOrder, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*order_domain.GiftOrder), args.Error(1)
}

func (m *MockOrderRepository) UpdateGiftOrder(ctx context.Context, g *order_domain.GiftOrder) error {
	args := m.Called(ctx, g)
	return args.Error(0)
}

func (m *MockOrderRepository) ListGiftOrders(ctx context.Context, customerID int64) ([]*order_domain.GiftOrder, error) {
	args := m.Called(ctx, customerID)
	return args.Get(0).([]*order_domain.GiftOrder), args.Error(1)
}

func (m *MockOrderRepository) CreateScheduledOrder(ctx context.Context, so *order_domain.ScheduledOrder) (*order_domain.ScheduledOrder, error) {
	args := m.Called(ctx, so)
	return args.Get(0).(*order_domain.ScheduledOrder), args.Error(1)
}

func (m *MockOrderRepository) GetScheduledOrder(ctx context.Context, id uuid.UUID) (*order_domain.ScheduledOrder, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*order_domain.ScheduledOrder), args.Error(1)
}

func (m *MockOrderRepository) UpdateScheduledOrder(ctx context.Context, so *order_domain.ScheduledOrder) error {
	args := m.Called(ctx, so)
	return args.Error(0)
}

func (m *MockOrderRepository) ListScheduledOrders(ctx context.Context, customerID int64) ([]*order_domain.ScheduledOrder, error) {
	args := m.Called(ctx, customerID)
	return args.Get(0).([]*order_domain.ScheduledOrder), args.Error(1)
}

func (m *MockOrderRepository) GetDueScheduledOrders(ctx context.Context) ([]*order_domain.ScheduledOrder, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*order_domain.ScheduledOrder), args.Error(1)
}

func (m *MockOrderRepository) GetNextDelivery(ctx context.Context, planID int64) (*order_domain.SubscriptionDelivery, error) {
	args := m.Called(ctx, planID)
	return args.Get(0).(*order_domain.SubscriptionDelivery), args.Error(1)
}

func (m *MockOrderRepository) GetDueDeliveries(ctx context.Context) ([]*order_domain.SubscriptionDelivery, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*order_domain.SubscriptionDelivery), args.Error(1)
}

func (m *MockOrderRepository) GetOrderInvoice(ctx context.Context, orderID int64) (*order_domain.OrderInvoice, error) {
	args := m.Called(ctx, orderID)
	return args.Get(0).(*order_domain.OrderInvoice), args.Error(1)
}

func (m *MockOrderRepository) CreateOrderInvoice(ctx context.Context, i *order_domain.OrderInvoice) (*order_domain.OrderInvoice, error) {
	args := m.Called(ctx, i)
	return args.Get(0).(*order_domain.OrderInvoice), args.Error(1)
}

func (m *MockOrderRepository) GetOrderETA(ctx context.Context, orderID int64) (*order_domain.OrderETA, error) {
	args := m.Called(ctx, orderID)
	return args.Get(0).(*order_domain.OrderETA), args.Error(1)
}

func (m *MockOrderRepository) CreateOrderETA(ctx context.Context, e *order_domain.OrderETA) (*order_domain.OrderETA, error) {
	args := m.Called(ctx, e)
	return args.Get(0).(*order_domain.OrderETA), args.Error(1)
}

func (m *MockOrderRepository) CreateOrderDeliveryProof(ctx context.Context, dp *order_domain.OrderDeliveryProof) (*order_domain.OrderDeliveryProof, error) {
	args := m.Called(ctx, dp)
	return args.Get(0).(*order_domain.OrderDeliveryProof), args.Error(1)
}

func (m *MockOrderRepository) GetOrderDeliveryProofs(ctx context.Context, orderID int64) ([]*order_domain.OrderDeliveryProof, error) {
	args := m.Called(ctx, orderID)
	return args.Get(0).([]*order_domain.OrderDeliveryProof), args.Error(1)
}

func (m *MockOrderRepository) ClearCart(ctx context.Context, cartID int64) error {
	args := m.Called(ctx, cartID)
	return args.Error(0)
}

func (m *MockOrderRepository) CreateCart(ctx context.Context, c *order_domain.Cart) (*order_domain.Cart, error) {
	args := m.Called(ctx, c)
	return args.Get(0).(*order_domain.Cart), args.Error(1)
}

func (m *MockOrderRepository) CreateCartItem(ctx context.Context, item *order_domain.CartItem) (*order_domain.CartItem, error) {
	args := m.Called(ctx, item)
	return args.Get(0).(*order_domain.CartItem), args.Error(1)
}

func (m *MockOrderRepository) GetCart(ctx context.Context, customerID int64) (*order_domain.Cart, error) {
	args := m.Called(ctx, customerID)
	return args.Get(0).(*order_domain.Cart), args.Error(1)
}

func (m *MockOrderRepository) GetCartItems(ctx context.Context, cartID int64) ([]*order_domain.CartItem, error) {
	args := m.Called(ctx, cartID)
	return args.Get(0).([]*order_domain.CartItem), args.Error(1)
}

func (m *MockOrderRepository) UpdateCartItem(ctx context.Context, item *order_domain.CartItem) error {
	args := m.Called(ctx, item)
	return args.Error(0)
}

func (m *MockOrderRepository) DeleteCartItem(ctx context.Context, itemID int64) error {
	args := m.Called(ctx, itemID)
	return args.Error(0)
}

func (m *MockOrderRepository) UpdateCart(ctx context.Context, c *order_domain.Cart) error {
	args := m.Called(ctx, c)
	return args.Error(0)
}

func (m *MockOrderRepository) CreateCoupon(ctx context.Context, c *order_domain.Coupon) (*order_domain.Coupon, error) {
	args := m.Called(ctx, c)
	return args.Get(0).(*order_domain.Coupon), args.Error(1)
}

func (m *MockOrderRepository) GetCouponByCode(ctx context.Context, code string) (*order_domain.Coupon, error) {
	args := m.Called(ctx, code)
	return args.Get(0).(*order_domain.Coupon), args.Error(1)
}

func (m *MockOrderRepository) UseCoupon(ctx context.Context, couponID, customerID int64, orderID *int64) error {
	args := m.Called(ctx, couponID, customerID, orderID)
	return args.Error(0)
}

func (m *MockOrderRepository) UpdateCoupon(ctx context.Context, c *order_domain.Coupon) error {
	args := m.Called(ctx, c)
	return args.Error(0)
}

func (m *MockOrderRepository) DeleteCoupon(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockOrderRepository) ListCoupons(ctx context.Context, filter order_domain.CouponFilter) ([]*order_domain.Coupon, int64, error) {
	args := m.Called(ctx, filter)
	return args.Get(0).([]*order_domain.Coupon), args.Get(1).(int64), args.Error(2)
}

func (m *MockOrderRepository) GetCouponUsageCount(ctx context.Context, couponID int64) (int64, error) {
	args := m.Called(ctx, couponID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockOrderRepository) GetCouponUsage(ctx context.Context, couponID, customerID int64) (*order_domain.CouponUsage, error) {
	args := m.Called(ctx, couponID, customerID)
	return args.Get(0).(*order_domain.CouponUsage), args.Error(1)
}

func (m *MockOrderRepository) GetCouponUsages(ctx context.Context, couponID int64) ([]*order_domain.CouponUsage, error) {
	args := m.Called(ctx, couponID)
	return args.Get(0).([]*order_domain.CouponUsage), args.Error(1)
}

func (m *MockOrderRepository) CreateGroupOrder(ctx context.Context, g *order_domain.GroupOrder) (*order_domain.GroupOrder, error) {
	args := m.Called(ctx, g)
	return args.Get(0).(*order_domain.GroupOrder), args.Error(1)
}

func (m *MockOrderRepository) GetGroupOrder(ctx context.Context, id int64) (*order_domain.GroupOrder, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*order_domain.GroupOrder), args.Error(1)
}

func (m *MockOrderRepository) UpdateGroupOrder(ctx context.Context, g *order_domain.GroupOrder) error {
	args := m.Called(ctx, g)
	return args.Error(0)
}

func (m *MockOrderRepository) CreateGroupOrderMember(ctx context.Context, member *order_domain.GroupOrderMember) (*order_domain.GroupOrderMember, error) {
	args := m.Called(ctx, member)
	return args.Get(0).(*order_domain.GroupOrderMember), args.Error(1)
}

func (m *MockOrderRepository) GetGroupOrderMembers(ctx context.Context, groupOrderID int64) ([]*order_domain.GroupOrderMember, error) {
	args := m.Called(ctx, groupOrderID)
	return args.Get(0).([]*order_domain.GroupOrderMember), args.Error(1)
}

func (m *MockOrderRepository) UpdateGroupOrderMember(ctx context.Context, member *order_domain.GroupOrderMember) error {
	args := m.Called(ctx, member)
	return args.Error(0)
}

func (m *MockOrderRepository) GetGroupOrderMember(ctx context.Context, id int64) (*order_domain.GroupOrderMember, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*order_domain.GroupOrderMember), args.Error(1)
}

func (m *MockOrderRepository) PlaceGroupOrder(ctx context.Context, groupOrderID int64) error {
	args := m.Called(ctx, groupOrderID)
	return args.Error(0)
}

func (m *MockOrderRepository) CreateGiftCard(ctx context.Context, g *order_domain.GiftCard) (*order_domain.GiftCard, error) {
	args := m.Called(ctx, g)
	return args.Get(0).(*order_domain.GiftCard), args.Error(1)
}

func (m *MockOrderRepository) GetGiftCardByCode(ctx context.Context, code string) (*order_domain.GiftCard, error) {
	args := m.Called(ctx, code)
	return args.Get(0).(*order_domain.GiftCard), args.Error(1)
}

func (m *MockOrderRepository) RedeemGiftCard(ctx context.Context, code string, customerID int64) (*order_domain.GiftCard, error) {
	args := m.Called(ctx, code, customerID)
	return args.Get(0).(*order_domain.GiftCard), args.Error(1)
}

func (m *MockOrderRepository) ListGiftCards(ctx context.Context, customerID int64) ([]*order_domain.GiftCard, error) {
	args := m.Called(ctx, customerID)
	return args.Get(0).([]*order_domain.GiftCard), args.Error(1)
}

func (m *MockOrderRepository) CreateSubscriptionPlan(ctx context.Context, p *order_domain.SubscriptionPlan) (*order_domain.SubscriptionPlan, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(*order_domain.SubscriptionPlan), args.Error(1)
}

func (m *MockOrderRepository) ListSubscriptionPlans(ctx context.Context, userID int64) ([]*order_domain.SubscriptionPlan, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]*order_domain.SubscriptionPlan), args.Error(1)
}

func (m *MockOrderRepository) GetSubscriptionPlan(ctx context.Context, id int64) (*order_domain.SubscriptionPlan, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*order_domain.SubscriptionPlan), args.Error(1)
}

func (m *MockOrderRepository) UpdateSubscriptionPlan(ctx context.Context, p *order_domain.SubscriptionPlan) error {
	args := m.Called(ctx, p)
	return args.Error(0)
}

func (m *MockOrderRepository) CreateSubscriptionDelivery(ctx context.Context, d *order_domain.SubscriptionDelivery) (*order_domain.SubscriptionDelivery, error) {
	args := m.Called(ctx, d)
	return args.Get(0).(*order_domain.SubscriptionDelivery), args.Error(1)
}

func (m *MockOrderRepository) GetSubscriptionDeliveries(ctx context.Context, planID int64) ([]*order_domain.SubscriptionDelivery, error) {
	args := m.Called(ctx, planID)
	return args.Get(0).([]*order_domain.SubscriptionDelivery), args.Error(1)
}

func (m *MockOrderRepository) UpdateSubscriptionDelivery(ctx context.Context, d *order_domain.SubscriptionDelivery) error {
	args := m.Called(ctx, d)
	return args.Error(0)
}

func (m *MockOrderRepository) GetLatestRiderLocation(ctx context.Context, agentID int64) (map[string]interface{}, error) {
	args := m.Called(ctx, agentID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockOrderRepository) GetOrderAgentID(ctx context.Context, orderID int64) (*int64, error) {
	args := m.Called(ctx, orderID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*int64), args.Error(1)
}

func (m *MockOrderRepository) GetDeliveryProofByOrderID(ctx context.Context, orderID int64) (*order_domain.OrderDeliveryProof, error) {
	args := m.Called(ctx, orderID)
	return args.Get(0).(*order_domain.OrderDeliveryProof), args.Error(1)
}

func (m *MockOrderRepository) UpdateDeliveryProof(ctx context.Context, dp *order_domain.OrderDeliveryProof) error {
	args := m.Called(ctx, dp)
	return args.Error(0)
}

func (m *MockOrderRepository) UpdateOrderDeliveryProof(ctx context.Context, dp *order_domain.OrderDeliveryProof) error {
	args := m.Called(ctx, dp)
	return args.Error(0)
}

func (m *MockOrderRepository) CreateOrderETASnapshot(ctx context.Context, e *order_domain.OrderETASnapshot) (*order_domain.OrderETASnapshot, error) {
	args := m.Called(ctx, e)
	return args.Get(0).(*order_domain.OrderETASnapshot), args.Error(1)
}

func (m *MockOrderRepository) GetOrderETASnapshots(ctx context.Context, orderID int64) ([]*order_domain.OrderETASnapshot, error) {
	args := m.Called(ctx, orderID)
	return args.Get(0).([]*order_domain.OrderETASnapshot), args.Error(1)
}

func (m *MockOrderRepository) CreateRestaurantSettlement(ctx context.Context, s *order_domain.RestaurantSettlement) (*order_domain.RestaurantSettlement, error) {
	args := m.Called(ctx, s)
	return args.Get(0).(*order_domain.RestaurantSettlement), args.Error(1)
}

func (m *MockOrderRepository) GetRestaurantSettlements(ctx context.Context, filter order_domain.RestaurantSettlementFilter) ([]*order_domain.RestaurantSettlement, int64, error) {
	args := m.Called(ctx, filter)
	return args.Get(0).([]*order_domain.RestaurantSettlement), args.Get(1).(int64), args.Error(2)
}

func (m *MockOrderRepository) ProcessRestaurantSettlement(ctx context.Context, settlementID int64) error {
	args := m.Called(ctx, settlementID)
	return args.Error(0)
}

func (m *MockOrderRepository) CreateRestaurantCommission(ctx context.Context, c *order_domain.RestaurantCommission) (*order_domain.RestaurantCommission, error) {
	args := m.Called(ctx, c)
	return args.Get(0).(*order_domain.RestaurantCommission), args.Error(1)
}

func (m *MockOrderRepository) ListRestaurantCommissions(ctx context.Context, filter order_domain.RestaurantCommissionFilter) ([]*order_domain.RestaurantCommission, int64, error) {
	args := m.Called(ctx, filter)
	return args.Get(0).([]*order_domain.RestaurantCommission), args.Get(1).(int64), args.Error(2)
}

func (m *MockOrderRepository) GetRestaurantCommission(ctx context.Context, id int64) (*order_domain.RestaurantCommission, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*order_domain.RestaurantCommission), args.Error(1)
}

func (m *MockOrderRepository) UpdateRestaurantCommission(ctx context.Context, c *order_domain.RestaurantCommission) error {
	args := m.Called(ctx, c)
	return args.Error(0)
}

func (m *MockOrderRepository) DeleteRestaurantCommission(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}