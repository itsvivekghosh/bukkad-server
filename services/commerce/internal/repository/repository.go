package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/bhukkad/commerce/internal/entity"
)

var ErrNotFound = errors.New("not found")

// OrderRepository provides order data access.
type OrderRepository interface {
	Create(ctx context.Context, order *entity.Order) error
	FindByID(ctx context.Context, id int64) (*entity.Order, error)
	FindByIDWithItems(ctx context.Context, id int64) (*entity.Order, error)
	FindByCustomerID(ctx context.Context, customerID int64, offset, limit int) ([]*entity.Order, error)
	FindByCustomerIDCursor(ctx context.Context, customerID int64, cursor string, limit int) ([]*entity.Order, string, error)
	FindByRestaurantID(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.Order, error)
	FindByStatus(ctx context.Context, status string, offset, limit int) ([]*entity.Order, error)
	FindByStatusAndScheduledAtLessThanEqual(ctx context.Context, status string, scheduledAt time.Time, offset, limit int) ([]*entity.Order, error)
	FindTimeline(ctx context.Context, orderID int64) ([]*entity.OrderTimelineEvent, error)
	UpdateStatus(ctx context.Context, id int64, status string) error
	CountByCustomerID(ctx context.Context, customerID int64) (int64, error)
	CountByRestaurantID(ctx context.Context, restaurantID int64) (int64, error)
	CountByStatus(ctx context.Context, status string) (int64, error)
	ExistsByID(ctx context.Context, id int64) (bool, error)
}

type orderRepository struct {
	db            *sql.DB
	orderItemRepo OrderItemRepository
}

func NewOrderRepository(db *sql.DB, oir OrderItemRepository) OrderRepository {
	return &orderRepository{db: db, orderItemRepo: oir}
}

func (r *orderRepository) Create(ctx context.Context, order *entity.Order) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO orders (customer_id, restaurant_id, status, total_amount, currency, order_number, scheduled_at, special_instructions, subtotal, delivery_fee, tax_amount, discount_amount, wallet_amount_used, estimated_delivery_time, estimated_delivery_at, delivery_address_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, now(), now())
		RETURNING id, created_at, updated_at
	`, order.CustomerID, order.RestaurantID, order.Status, order.TotalAmount, order.Currency, order.OrderNumber, order.ScheduledAt, order.SpecialInstructions, order.Subtotal, order.DeliveryFee, order.TaxAmount, order.DiscountAmount, order.WalletAmountUsed, order.EstimatedDeliveryTime, order.EstimatedDeliveryAt, order.DeliveryAddressID).Scan(&order.ID, &order.CreatedAt, &order.UpdatedAt)
	return err
}

func (r *orderRepository) FindByID(ctx context.Context, id int64) (*entity.Order, error) {
	var order entity.Order
	err := r.db.QueryRowContext(ctx, `
		SELECT id, customer_id, restaurant_id, status, total_amount, currency, order_number, delivered_at, estimated_delivery_at, delivery_agent_id, wallet_amount_used, scheduled_at, special_instructions, subtotal, delivery_fee, tax_amount, discount_amount, loyalty_points_redeemed, tip_amount, delivery_address_id, estimated_delivery_time, estimated_delivery_at, created_at, updated_at
		FROM orders WHERE id = $1
	`, id).Scan(&order.ID, &order.CustomerID, &order.RestaurantID, &order.Status, &order.TotalAmount, &order.Currency, &order.OrderNumber, &order.DeliveredAt, &order.EstimatedDeliveryAt, &order.DeliveryAgentID, &order.WalletAmountUsed, &order.ScheduledAt, &order.SpecialInstructions, &order.Subtotal, &order.TaxAmount, &order.DiscountAmount, &order.LoyaltyPointsRedeemed, &order.TipAmount, &order.DeliveryAddressID, &order.EstimatedDeliveryTime, &order.EstimatedDeliveryAt, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &order, nil
}

func (r *orderRepository) FindByCustomerID(ctx context.Context, customerID int64, offset, limit int) ([]*entity.Order, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, customer_id, restaurant_id, status, total_amount, currency, order_number, delivered_at, estimated_delivery_at, delivery_agent_id, wallet_amount_used, scheduled_at, special_instructions, subtotal, delivery_fee, tax_amount, discount_amount, loyalty_points_redeemed, tip_amount, delivery_address_id, estimated_delivery_time, estimated_delivery_at, created_at, updated_at
		FROM orders WHERE customer_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`, customerID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*entity.Order
	for rows.Next() {
		var order entity.Order
		if err := rows.Scan(&order.ID, &order.CustomerID, &order.RestaurantID, &order.Status, &order.TotalAmount, &order.Currency, &order.OrderNumber, &order.DeliveredAt, &order.EstimatedDeliveryAt, &order.DeliveryAgentID, &order.WalletAmountUsed, &order.ScheduledAt, &order.SpecialInstructions, &order.Subtotal, &order.DeliveryFee, &order.TaxAmount, &order.DiscountAmount, &order.LoyaltyPointsRedeemed, &order.TipAmount, &order.DeliveryAddressID, &order.EstimatedDeliveryTime, &order.EstimatedDeliveryAt, &order.CreatedAt, &order.UpdatedAt); err != nil {
			return nil, err
		}
		orders = append(orders, &order)
	}
	return orders, nil
}

func (r *orderRepository) FindByRestaurantID(ctx context.Context, restaurantID int64, offset, limit int) ([]*entity.Order, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, customer_id, restaurant_id, status, total_amount, currency, order_number, delivered_at, estimated_delivery_at, delivery_agent_id, wallet_amount_used, scheduled_at, special_instructions, subtotal, delivery_fee, tax_amount, discount_amount, loyalty_points_redeemed, tip_amount, delivery_address_id, estimated_delivery_time, estimated_delivery_at, created_at, updated_at
		FROM orders WHERE restaurant_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`, restaurantID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*entity.Order
	for rows.Next() {
		var order entity.Order
		if err := rows.Scan(&order.ID, &order.CustomerID, &order.RestaurantID, &order.Status, &order.TotalAmount, &order.Currency, &order.OrderNumber, &order.DeliveredAt, &order.EstimatedDeliveryAt, &order.DeliveryAgentID, &order.WalletAmountUsed, &order.ScheduledAt, &order.SpecialInstructions, &order.Subtotal, &order.DeliveryFee, &order.TaxAmount, &order.DiscountAmount, &order.LoyaltyPointsRedeemed, &order.TipAmount, &order.DeliveryAddressID, &order.EstimatedDeliveryTime, &order.EstimatedDeliveryAt, &order.CreatedAt, &order.UpdatedAt); err != nil {
			return nil, err
		}
		orders = append(orders, &order)
	}
	return orders, nil
}

func (r *orderRepository) FindByStatus(ctx context.Context, status string, offset, limit int) ([]*entity.Order, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, customer_id, restaurant_id, status, total_amount, currency, order_number, delivered_at, estimated_delivery_at, delivery_agent_id, wallet_amount_used, scheduled_at, special_instructions, subtotal, delivery_fee, tax_amount, discount_amount, loyalty_points_redeemed, tip_amount, delivery_address_id, estimated_delivery_time, estimated_delivery_at, created_at, updated_at
		FROM orders WHERE status = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`, status, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*entity.Order
	for rows.Next() {
		var order entity.Order
		if err := rows.Scan(&order.ID, &order.CustomerID, &order.RestaurantID, &order.Status, &order.TotalAmount, &order.Currency, &order.OrderNumber, &order.DeliveredAt, &order.EstimatedDeliveryAt, &order.DeliveryAgentID, &order.WalletAmountUsed, &order.ScheduledAt, &order.SpecialInstructions, &order.Subtotal, &order.DeliveryFee, &order.TaxAmount, &order.DiscountAmount, &order.LoyaltyPointsRedeemed, &order.TipAmount, &order.DeliveryAddressID, &order.EstimatedDeliveryTime, &order.EstimatedDeliveryAt, &order.CreatedAt, &order.UpdatedAt); err != nil {
			return nil, err
		}
		orders = append(orders, &order)
	}
	return orders, nil
}

func (r *orderRepository) FindByStatusAndScheduledAtLessThanEqual(ctx context.Context, status string, scheduledAt time.Time, offset, limit int) ([]*entity.Order, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, customer_id, restaurant_id, status, total_amount, currency, order_number, delivered_at, estimated_delivery_at, delivery_agent_id, wallet_amount_used, scheduled_at, special_instructions, subtotal, delivery_fee, tax_amount, discount_amount, loyalty_points_redeemed, tip_amount, delivery_address_id, estimated_delivery_time, estimated_delivery_at, created_at, updated_at
		FROM orders WHERE status = $1 AND scheduled_at IS NOT NULL AND scheduled_at <= $2 ORDER BY scheduled_at ASC LIMIT $3 OFFSET $4
	`, status, scheduledAt, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*entity.Order
	for rows.Next() {
		var order entity.Order
		if err := rows.Scan(&order.ID, &order.CustomerID, &order.RestaurantID, &order.Status, &order.TotalAmount, &order.Currency, &order.OrderNumber, &order.DeliveredAt, &order.EstimatedDeliveryAt, &order.DeliveryAgentID, &order.WalletAmountUsed, &order.ScheduledAt, &order.SpecialInstructions, &order.Subtotal, &order.DeliveryFee, &order.TaxAmount, &order.DiscountAmount, &order.LoyaltyPointsRedeemed, &order.TipAmount, &order.DeliveryAddressID, &order.EstimatedDeliveryTime, &order.EstimatedDeliveryAt, &order.CreatedAt, &order.UpdatedAt); err != nil {
			return nil, err
		}
		orders = append(orders, &order)
	}
	return orders, nil
}

func (r *orderRepository) UpdateStatus(ctx context.Context, id int64, status string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE orders SET status = $2, updated_at = now() WHERE id = $1`, id, status)
	return err
}

func (r *orderRepository) CountByCustomerID(ctx context.Context, customerID int64) (int64, error) {
	var count int64
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM orders WHERE customer_id = $1`, customerID).Scan(&count)
	return count, err
}

func (r *orderRepository) CountByRestaurantID(ctx context.Context, restaurantID int64) (int64, error) {
	var count int64
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM orders WHERE restaurant_id = $1`, restaurantID).Scan(&count)
	return count, err
}

func (r *orderRepository) CountByStatus(ctx context.Context, status string) (int64, error) {
	var count int64
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM orders WHERE status = $1`, status).Scan(&count)
	return count, err
}

func (r *orderRepository) ExistsByID(ctx context.Context, id int64) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM orders WHERE id = $1)`, id).Scan(&exists)
	return exists, err
}

func (r *orderRepository) FindByIDWithItems(ctx context.Context, id int64) (*entity.Order, error) {
	order, err := r.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	items, err := r.orderItemRepo.FindByOrderID(ctx, id)
	if err != nil {
		return nil, err
	}
	order.Items = items
	return order, nil
}

func (r *orderRepository) FindByCustomerIDCursor(ctx context.Context, customerID int64, cursor string, limit int) ([]*entity.Order, string, error) {
	var query string
	var args []interface{}

	if cursor == "" {
		query = `
			SELECT id, customer_id, restaurant_id, status, total_amount, currency, order_number, delivered_at, estimated_delivery_at, delivery_agent_id, wallet_amount_used, scheduled_at, special_instructions, subtotal, delivery_fee, tax_amount, discount_amount, loyalty_points_redeemed, tip_amount, delivery_address_id, estimated_delivery_time, estimated_delivery_at, created_at, updated_at
			FROM orders WHERE customer_id = $1 ORDER BY created_at DESC LIMIT $2
		`
		args = []interface{}{customerID, limit + 1}
	} else {
		query = `
			SELECT id, customer_id, restaurant_id, status, total_amount, currency, order_number, delivered_at, estimated_delivery_at, delivery_agent_id, wallet_amount_used, scheduled_at, special_instructions, subtotal, delivery_fee, tax_amount, discount_amount, loyalty_points_redeemed, tip_amount, delivery_address_id, estimated_delivery_time, estimated_delivery_at, created_at, updated_at
			FROM orders WHERE customer_id = $1 AND created_at < $2 ORDER BY created_at DESC LIMIT $3
		`
		args = []interface{}{customerID, cursor, limit + 1}
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	var orders []*entity.Order
	for rows.Next() {
		var order entity.Order
		if err := rows.Scan(&order.ID, &order.CustomerID, &order.RestaurantID, &order.Status, &order.TotalAmount, &order.Currency, &order.OrderNumber, &order.DeliveredAt, &order.EstimatedDeliveryAt, &order.DeliveryAgentID, &order.WalletAmountUsed, &order.ScheduledAt, &order.SpecialInstructions, &order.Subtotal, &order.DeliveryFee, &order.TaxAmount, &order.DiscountAmount, &order.LoyaltyPointsRedeemed, &order.TipAmount, &order.DeliveryAddressID, &order.EstimatedDeliveryTime, &order.EstimatedDeliveryAt, &order.CreatedAt, &order.UpdatedAt); err != nil {
			return nil, "", err
		}
		orders = append(orders, &order)
	}

	nextCursor := ""
	if len(orders) > limit {
		orders = orders[:limit]
		nextCursor = orders[len(orders)-1].CreatedAt.Format(time.RFC3339Nano)
	}

	return orders, nextCursor, nil
}

func (r *orderRepository) FindTimeline(ctx context.Context, orderID int64) ([]*entity.OrderTimelineEvent, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, order_id, event_type, status, message, created_at
		FROM order_timeline_events WHERE order_id = $1 ORDER BY created_at ASC
	`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*entity.OrderTimelineEvent
	for rows.Next() {
		var event entity.OrderTimelineEvent
		if err := rows.Scan(&event.ID, &event.OrderID, &event.EventType, &event.Status, &event.Message, &event.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, &event)
	}
	return events, nil
}