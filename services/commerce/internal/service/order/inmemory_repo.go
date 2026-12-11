package order

import (
	"context"
	"sync"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	"github.com/google/uuid"
)

// InMemoryOrderRepository is a simple in-memory implementation for testing
type InMemoryOrderRepository struct {
	mu       sync.RWMutex
	orders   map[int64]*order_domain.Order
	items    map[int64][]*order_domain.OrderItem
	timeline map[int64][]*order_domain.OrderTimelineEvent
	coupons  map[string]*order_domain.Coupon
	carts    map[int64]*order_domain.Cart
	cartItems map[int64][]*order_domain.CartItem
	nextID   int64
}

func NewInMemoryOrderRepository() *InMemoryOrderRepository {
	return &InMemoryOrderRepository{
		orders:     make(map[int64]*order_domain.Order),
		items:      make(map[int64][]*order_domain.OrderItem),
		timeline:   make(map[int64][]*order_domain.OrderTimelineEvent),
		coupons:    make(map[string]*order_domain.Coupon),
		carts:      make(map[int64]*order_domain.Cart),
		cartItems:  make(map[int64][]*order_domain.CartItem),
		nextID:     1,
	}
}

func (r *InMemoryOrderRepository) CreateOrder(ctx context.Context, o *order_domain.Order) (*order_domain.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	o.ID = r.nextID
	r.nextID++
	r.orders[o.ID] = o
	return o, nil
}

func (r *InMemoryOrderRepository) GetOrderByID(ctx context.Context, id int64) (*order_domain.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	order, ok := r.orders[id]
	if !ok {
		return nil, nil
	}
	return order, nil
}

func (r *InMemoryOrderRepository) UpdateOrder(ctx context.Context, o *order_domain.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.orders[o.ID] = o
	return nil
}

func (r *InMemoryOrderRepository) DeleteOrder(ctx context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.orders, id)
	return nil
}

func (r *InMemoryOrderRepository) ListOrders(ctx context.Context, filter order_domain.OrderFilter) ([]*order_domain.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*order_domain.Order
	for _, order := range r.orders {
		if filter.CustomerID != nil && order.CustomerID != *filter.CustomerID {
			continue
		}
		if filter.RestaurantID != nil && order.RestaurantID != *filter.RestaurantID {
			continue
		}
		if filter.Status != nil && order.Status != order_domain.OrderStatus(*filter.Status) {
			continue
		}
		result = append(result, order)
	}
	return result, nil
}

func (r *InMemoryOrderRepository) CreateOrderItem(ctx context.Context, item *order_domain.OrderItem) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if item.ID == 0 {
		item.ID = r.nextID
		r.nextID++
	}
	r.items[item.OrderID] = append(r.items[item.OrderID], item)
	return nil
}

func (r *InMemoryOrderRepository) GetOrderItems(ctx context.Context, orderID int64) ([]*order_domain.OrderItem, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items, ok := r.items[orderID]
	if !ok {
		return []*order_domain.OrderItem{}, nil
	}
	return items, nil
}

func (r *InMemoryOrderRepository) UpdateOrderItem(ctx context.Context, item *order_domain.OrderItem) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	items, ok := r.items[item.OrderID]
	if !ok {
		return nil
	}
	for i, it := range items {
		if it.ID == item.ID {
			items[i] = item
			break
		}
	}
	return nil
}

func (r *InMemoryOrderRepository) DeleteOrderItem(ctx context.Context, itemID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for orderID, items := range r.items {
		for i, item := range items {
			if item.ID == itemID {
				r.items[orderID] = append(items[:i], items[i+1:]...)
				return nil
			}
		}
	}
	return nil
}

func (r *InMemoryOrderRepository) CreateOrderTimelineEvent(ctx context.Context, e *order_domain.OrderTimelineEvent) (*order_domain.OrderTimelineEvent, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if e.ID == 0 {
		e.ID = r.nextID
		r.nextID++
	}
	r.timeline[e.OrderID] = append(r.timeline[e.OrderID], e)
	return e, nil
}

func (r *InMemoryOrderRepository) GetOrderTimeline(ctx context.Context, orderID int64) ([]*order_domain.OrderTimelineEvent, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	events, ok := r.timeline[orderID]
	if !ok {
		return []*order_domain.OrderTimelineEvent{}, nil
	}
	return events, nil
}

func (r *InMemoryOrderRepository) CreateCoupon(ctx context.Context, c *order_domain.Coupon) (*order_domain.Coupon, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.coupons[c.Code] = c
	return c, nil
}

func (r *InMemoryOrderRepository) GetCouponByCode(ctx context.Context, code string) (*order_domain.Coupon, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	coupon, ok := r.coupons[code]
	if !ok {
		return nil, nil
	}
	return coupon, nil
}

func (r *InMemoryOrderRepository) UseCoupon(ctx context.Context, couponID, customerID int64, orderID *int64) error {
	return nil
}

func (r *InMemoryOrderRepository) UpdateCoupon(ctx context.Context, c *order_domain.Coupon) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.coupons[c.Code] = c
	return nil
}

func (r *InMemoryOrderRepository) DeleteCoupon(ctx context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for code, coupon := range r.coupons {
		if coupon.ID == id {
			delete(r.coupons, code)
			return nil
		}
	}
	return nil
}

func (r *InMemoryOrderRepository) ListCoupons(ctx context.Context, filter order_domain.CouponFilter) ([]*order_domain.Coupon, int64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*order_domain.Coupon
	for _, coupon := range r.coupons {
		result = append(result, coupon)
	}
	return result, int64(len(result)), nil
}

func (r *InMemoryOrderRepository) GetCouponUsageCount(ctx context.Context, couponID int64) (int64, error) {
	return 0, nil
}

func (r *InMemoryOrderRepository) GetCouponUsage(ctx context.Context, couponID, customerID int64) (*order_domain.CouponUsage, error) {
	return nil, nil
}

func (r *InMemoryOrderRepository) CreateScheduledOrder(ctx context.Context, so *order_domain.ScheduledOrder) (*order_domain.ScheduledOrder, error) {
	return so, nil
}

func (r *InMemoryOrderRepository) GetScheduledOrder(ctx context.Context, id uuid.UUID) (*order_domain.ScheduledOrder, error) {
	return nil, nil
}

func (r *InMemoryOrderRepository) UpdateScheduledOrder(ctx context.Context, so *order_domain.ScheduledOrder) error {
	return nil
}

func (r *InMemoryOrderRepository) ListScheduledOrders(ctx context.Context, customerID int64) ([]*order_domain.ScheduledOrder, error) {
	return []*order_domain.ScheduledOrder{}, nil
}

func (r *InMemoryOrderRepository) GetDueScheduledOrders(ctx context.Context) ([]*order_domain.ScheduledOrder, error) {
	return []*order_domain.ScheduledOrder{}, nil
}

func (r *InMemoryOrderRepository) CreateGiftOrder(ctx context.Context, g *order_domain.GiftOrder) (*order_domain.GiftOrder, error) {
	return g, nil
}

func (r *InMemoryOrderRepository) GetGiftOrder(ctx context.Context, id int64) (*order_domain.GiftOrder, error) {
	return nil, nil
}

func (r *InMemoryOrderRepository) UpdateGiftOrder(ctx context.Context, g *order_domain.GiftOrder) error {
	return nil
}

func (r *InMemoryOrderRepository) ListGiftOrders(ctx context.Context, customerID int64) ([]*order_domain.GiftOrder, error) {
	return []*order_domain.GiftOrder{}, nil
}

func (r *InMemoryOrderRepository) GetGiftCardByCode(ctx context.Context, code string) (*order_domain.GiftCard, error) {
	return nil, nil
}

func (r *InMemoryOrderRepository) CreateGiftCard(ctx context.Context, g *order_domain.GiftCard) (*order_domain.GiftCard, error) {
	return g, nil
}

func (r *InMemoryOrderRepository) RedeemGiftCard(ctx context.Context, code string, customerID int64) (*order_domain.GiftCard, error) {
	return nil, nil
}

func (r *InMemoryOrderRepository) ListGiftCards(ctx context.Context, customerID int64) ([]*order_domain.GiftCard, error) {
	return []*order_domain.GiftCard{}, nil
}

func (r *InMemoryOrderRepository) GetNextDelivery(ctx context.Context, planID int64) (*order_domain.SubscriptionDelivery, error) {
	return nil, nil
}

func (r *InMemoryOrderRepository) GetDueDeliveries(ctx context.Context) ([]*order_domain.SubscriptionDelivery, error) {
	return []*order_domain.SubscriptionDelivery{}, nil
}

func (r *InMemoryOrderRepository) GetOrderInvoice(ctx context.Context, orderID int64) (*order_domain.OrderInvoice, error) {
	return nil, nil
}

func (r *InMemoryOrderRepository) CreateOrderInvoice(ctx context.Context, i *order_domain.OrderInvoice) (*order_domain.OrderInvoice, error) {
	return i, nil
}

func (r *InMemoryOrderRepository) GetOrderETA(ctx context.Context, orderID int64) (*order_domain.OrderETA, error) {
	return nil, nil
}

func (r *InMemoryOrderRepository) CreateOrderETA(ctx context.Context, e *order_domain.OrderETA) (*order_domain.OrderETA, error) {
	return e, nil
}

func (r *InMemoryOrderRepository) CreateOrderETASnapshot(ctx context.Context, e *order_domain.OrderETASnapshot) (*order_domain.OrderETASnapshot, error) {
	return e, nil
}

func (r *InMemoryOrderRepository) GetOrderETASnapshots(ctx context.Context, orderID int64) ([]*order_domain.OrderETASnapshot, error) {
	return []*order_domain.OrderETASnapshot{}, nil
}

func (r *InMemoryOrderRepository) CreateOrderDeliveryProof(ctx context.Context, dp *order_domain.OrderDeliveryProof) (*order_domain.OrderDeliveryProof, error) {
	return dp, nil
}

func (r *InMemoryOrderRepository) GetOrderDeliveryProofs(ctx context.Context, orderID int64) ([]*order_domain.OrderDeliveryProof, error) {
	return []*order_domain.OrderDeliveryProof{}, nil
}

func (r *InMemoryOrderRepository) UpdateOrderDeliveryProof(ctx context.Context, proof *order_domain.OrderDeliveryProof) error {
	return nil
}

func (r *InMemoryOrderRepository) CreateGroupOrder(ctx context.Context, g *order_domain.GroupOrder) (*order_domain.GroupOrder, error) {
	return g, nil
}

func (r *InMemoryOrderRepository) GetGroupOrder(ctx context.Context, id int64) (*order_domain.GroupOrder, error) {
	return nil, nil
}

func (r *InMemoryOrderRepository) UpdateGroupOrder(ctx context.Context, g *order_domain.GroupOrder) error {
	return nil
}

func (r *InMemoryOrderRepository) CreateGroupOrderMember(ctx context.Context, m *order_domain.GroupOrderMember) (*order_domain.GroupOrderMember, error) {
	return m, nil
}

func (r *InMemoryOrderRepository) GetGroupOrderMembers(ctx context.Context, groupOrderID int64) ([]*order_domain.GroupOrderMember, error) {
	return []*order_domain.GroupOrderMember{}, nil
}

func (r *InMemoryOrderRepository) UpdateGroupOrderMember(ctx context.Context, m *order_domain.GroupOrderMember) error {
	return nil
}

func (r *InMemoryOrderRepository) GetGroupOrderMember(ctx context.Context, id int64) (*order_domain.GroupOrderMember, error) {
	return nil, nil
}

func (r *InMemoryOrderRepository) PlaceGroupOrder(ctx context.Context, groupOrderID int64) error {
	return nil
}

func (r *InMemoryOrderRepository) CreateCart(ctx context.Context, c *order_domain.Cart) (*order_domain.Cart, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if c.ID == 0 {
		c.ID = r.nextID
		r.nextID++
	}
	r.carts[c.CustomerID] = c
	return c, nil
}

func (r *InMemoryOrderRepository) GetCart(ctx context.Context, customerID int64) (*order_domain.Cart, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	cart, ok := r.carts[customerID]
	if !ok {
		return nil, nil
	}
	return cart, nil
}

func (r *InMemoryOrderRepository) CreateCartItem(ctx context.Context, item *order_domain.CartItem) (*order_domain.CartItem, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if item.ID == 0 {
		item.ID = r.nextID
		r.nextID++
	}
	r.cartItems[item.CartID] = append(r.cartItems[item.CartID], item)
	return item, nil
}

func (r *InMemoryOrderRepository) GetCartItems(ctx context.Context, cartID int64) ([]*order_domain.CartItem, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	items, ok := r.cartItems[cartID]
	if !ok {
		return []*order_domain.CartItem{}, nil
	}
	return items, nil
}

func (r *InMemoryOrderRepository) UpdateCartItem(ctx context.Context, item *order_domain.CartItem) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	items, ok := r.cartItems[item.CartID]
	if !ok {
		return nil
	}
	for i, it := range items {
		if it.ID == item.ID {
			items[i] = item
			break
		}
	}
	return nil
}

func (r *InMemoryOrderRepository) DeleteCartItem(ctx context.Context, itemID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for cartID, items := range r.cartItems {
		for i, item := range items {
			if item.ID == itemID {
				r.cartItems[cartID] = append(items[:i], items[i+1:]...)
				return nil
			}
		}
	}
	return nil
}

func (r *InMemoryOrderRepository) ClearCart(ctx context.Context, cartID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.cartItems, cartID)
	return nil
}

func (r *InMemoryOrderRepository) UpdateCart(ctx context.Context, c *order_domain.Cart) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.carts[c.CustomerID] = c
	return nil
}

func (r *InMemoryOrderRepository) CreateRestaurantSettlement(ctx context.Context, s *order_domain.RestaurantSettlement) (*order_domain.RestaurantSettlement, error) {
	return s, nil
}

func (r *InMemoryOrderRepository) GetRestaurantSettlements(ctx context.Context, filter order_domain.RestaurantSettlementFilter) ([]*order_domain.RestaurantSettlement, int64, error) {
	return []*order_domain.RestaurantSettlement{}, 0, nil
}

func (r *InMemoryOrderRepository) ProcessRestaurantSettlement(ctx context.Context, settlementID int64) error {
	return nil
}

func (r *InMemoryOrderRepository) CreateRestaurantCommission(ctx context.Context, c *order_domain.RestaurantCommission) (*order_domain.RestaurantCommission, error) {
	return c, nil
}

func (r *InMemoryOrderRepository) ListRestaurantCommissions(ctx context.Context, filter order_domain.RestaurantCommissionFilter) ([]*order_domain.RestaurantCommission, int64, error) {
	return []*order_domain.RestaurantCommission{}, 0, nil
}

func (r *InMemoryOrderRepository) GetRestaurantCommission(ctx context.Context, id int64) (*order_domain.RestaurantCommission, error) {
	return nil, nil
}

func (r *InMemoryOrderRepository) UpdateRestaurantCommission(ctx context.Context, c *order_domain.RestaurantCommission) error {
	return nil
}

func (r *InMemoryOrderRepository) DeleteRestaurantCommission(ctx context.Context, id int64) error {
	return nil
}

func (r *InMemoryOrderRepository) CreateSubscriptionPlan(ctx context.Context, p *order_domain.SubscriptionPlan) (*order_domain.SubscriptionPlan, error) {
	return p, nil
}

func (r *InMemoryOrderRepository) ListSubscriptionPlans(ctx context.Context, userID int64) ([]*order_domain.SubscriptionPlan, error) {
	return []*order_domain.SubscriptionPlan{}, nil
}

func (r *InMemoryOrderRepository) GetSubscriptionPlan(ctx context.Context, id int64) (*order_domain.SubscriptionPlan, error) {
	return nil, nil
}

func (r *InMemoryOrderRepository) UpdateSubscriptionPlan(ctx context.Context, p *order_domain.SubscriptionPlan) error {
	return nil
}

func (r *InMemoryOrderRepository) CreateSubscriptionDelivery(ctx context.Context, d *order_domain.SubscriptionDelivery) (*order_domain.SubscriptionDelivery, error) {
	return d, nil
}

func (r *InMemoryOrderRepository) GetSubscriptionDeliveries(ctx context.Context, planID int64) ([]*order_domain.SubscriptionDelivery, error) {
	return []*order_domain.SubscriptionDelivery{}, nil
}

func (r *InMemoryOrderRepository) UpdateSubscriptionDelivery(ctx context.Context, d *order_domain.SubscriptionDelivery) error {
	return nil
}

func (r *InMemoryOrderRepository) GetLatestRiderLocation(ctx context.Context, agentID int64) (map[string]interface{}, error) {
	return nil, nil
}

func (r *InMemoryOrderRepository) GetOrderAgentID(ctx context.Context, orderID int64) (*int64, error) {
	return nil, nil
}

func (r *InMemoryOrderRepository) GetDeliveryProofByOrderID(ctx context.Context, orderID int64) (*order_domain.OrderDeliveryProof, error) {
	return nil, nil
}