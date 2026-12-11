package order

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
)

// OrderRepositoryInterface defines order-specific repository operations.
type OrderRepositoryInterface interface {
	CreateOrder(ctx context.Context, o *order_domain.Order) (*order_domain.Order, error)
	GetOrderByID(ctx context.Context, id int64) (*order_domain.Order, error)
	GetOrderWithItems(ctx context.Context, id int64) (*order_domain.Order, []*order_domain.OrderItem, error)
	ListOrdersByCustomerOptimized(ctx context.Context, customerID int64, offset, limit int) ([]*order_domain.Order, error)
	UpdateOrder(ctx context.Context, o *order_domain.Order) error
	DeleteOrder(ctx context.Context, id int64) error
	ListOrders(ctx context.Context, filter order_domain.OrderFilter) ([]*order_domain.Order, error)
	GetOrderByNumber(ctx context.Context, orderNumber string) (*order_domain.Order, error)
	UpdateOrderStatus(ctx context.Context, id int64, status order_domain.OrderStatus) error
	GetPaymentsByOrderID(ctx context.Context, orderID int64) ([]*order_domain.Payment, error)
}

func (r *Repository) CreateOrder(ctx context.Context, o *order_domain.Order) (*order_domain.Order, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		INSERT INTO orders (customer_id, restaurant_id, restaurant_uuid, status, total_amount, currency, order_number, subtotal, delivery_fee, tax_amount, discount_amount, loyalty_points_redeemed, tip_amount, delivery_address_id, special_instructions, estimated_delivery_time, scheduled_at, live_eta_minutes, live_eta_at, wallet_amount_used, fulfillment_type, device_id, guest_phone, gift_message, recipient_name, recipient_phone, coupon_id, version, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28,$29)
		RETURNING id
	`
	err := r.db.QueryRow(ctx, query,
		o.CustomerID, o.RestaurantID, o.RestaurantUUID, o.Status, o.TotalAmount, o.Currency, o.OrderNumber,
		o.Subtotal, o.DeliveryFee, o.TaxAmount, o.DiscountAmount, o.LoyaltyPointsRedeemed,
		o.TipAmount, o.DeliveryAddressID, o.SpecialInstructions, o.EstimatedDeliveryTime,
		o.ScheduledAt, o.LiveETAMinutes, o.LiveETAAt, o.WalletAmountUsed, o.FulfillmentType,
		o.DeviceID, o.GuestPhone, o.GiftMessage, o.RecipientName, o.RecipientPhone,
		o.CouponID, o.Version, o.CreatedAt, o.UpdatedAt,
	).Scan(&o.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}
	return o, nil
}

func (r *Repository) GetOrderByID(ctx context.Context, id int64) (*order_domain.Order, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		SELECT id, customer_id, restaurant_id, restaurant_uuid::text, status, total_amount, currency, created_at, updated_at,
			order_number, subtotal, delivery_fee, tax_amount, discount_amount, loyalty_points_redeemed,
			tip_amount, delivery_address_id, special_instructions, estimated_delivery_time,
			scheduled_at, live_eta_minutes, live_eta_at, wallet_amount_used, fulfillment_type,
			device_id, guest_phone, gift_message, recipient_name, recipient_phone, coupon_id, version
		FROM orders WHERE id = $1
	`
	var o order_domain.Order
	err := r.db.QueryRow(ctx, query, id).Scan(
		&o.ID, &o.CustomerID, &o.RestaurantID, &o.RestaurantUUID, &o.Status, &o.TotalAmount, &o.Currency,
		&o.CreatedAt, &o.UpdatedAt, &o.OrderNumber, &o.Subtotal, &o.DeliveryFee,
		&o.TaxAmount, &o.DiscountAmount, &o.LoyaltyPointsRedeemed, &o.TipAmount,
		&o.DeliveryAddressID, &o.SpecialInstructions, &o.EstimatedDeliveryTime,
		&o.ScheduledAt, &o.LiveETAMinutes, &o.LiveETAAt, &o.WalletAmountUsed,
		&o.FulfillmentType, &o.DeviceID, &o.GuestPhone, &o.GiftMessage,
		&o.RecipientName, &o.RecipientPhone, &o.CouponID, &o.Version,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get order: %w", err)
	}
	return &o, nil
}

// GetOrderWithItems returns a single order together with its items using one JOIN query,
// avoiding the N+1 pattern of fetching the order and then its items separately.
//
// Recommended composite indexes:
//
//	CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_orders_pk ON orders(id);
//	CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_order_items_order_id ON order_items(order_id);
func (r *Repository) GetOrderWithItems(ctx context.Context, id int64) (*order_domain.Order, []*order_domain.OrderItem, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		SELECT o.id, o.customer_id, o.restaurant_id, o.status, o.total_amount, o.currency,
			o.created_at, o.updated_at, o.order_number, o.subtotal, o.delivery_fee,
			o.tax_amount, o.discount_amount, o.loyalty_points_redeemed, o.tip_amount,
			o.delivery_address_id, o.special_instructions, o.estimated_delivery_time,
			o.scheduled_at, o.live_eta_minutes, o.live_eta_at, o.wallet_amount_used,
			o.fulfillment_type, o.device_id, o.guest_phone, o.gift_message,
			o.recipient_name, o.recipient_phone, o.coupon_id, o.version,
			i.id, i.order_id, i.menu_item_id, i.item_name, i.unit_price, i.quantity,
			i.special_instructions, i.created_at
		FROM orders o
		LEFT JOIN order_items i ON i.order_id = o.id
		WHERE o.id = $1
	`
	rows, err := r.db.Query(ctx, query, id)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var order *order_domain.Order
	items := make([]*order_domain.OrderItem, 0, 8)
	seen := make(map[int64]bool)

	for rows.Next() {
		var o order_domain.Order
		var itemID sql.NullInt64
		var menuItemID sql.NullInt64
		var itemName sql.NullString
		var unitPrice sql.NullFloat64
		var quantity sql.NullInt64
		var itemSpecial sql.NullString
		var itemCreatedAt sql.NullTime

		if err := rows.Scan(
			&o.ID, &o.CustomerID, &o.RestaurantID, &o.Status, &o.TotalAmount, &o.Currency,
			&o.CreatedAt, &o.UpdatedAt, &o.OrderNumber, &o.Subtotal, &o.DeliveryFee,
			&o.TaxAmount, &o.DiscountAmount, &o.LoyaltyPointsRedeemed, &o.TipAmount,
			&o.DeliveryAddressID, &o.SpecialInstructions, &o.EstimatedDeliveryTime,
			&o.ScheduledAt, &o.LiveETAMinutes, &o.LiveETAAt, &o.WalletAmountUsed,
			&o.FulfillmentType, &o.DeviceID, &o.GuestPhone, &o.GiftMessage,
			&o.RecipientName, &o.RecipientPhone, &o.CouponID, &o.Version,
			&itemID, &menuItemID, &itemName, &unitPrice, &quantity,
			&itemSpecial, &itemCreatedAt,
		); err != nil {
			return nil, nil, err
		}

		if order == nil {
			order = &o
		}

		if itemID.Valid && itemID.Int64 != 0 && !seen[itemID.Int64] {
			seen[itemID.Int64] = true
			items = append(items, &order_domain.OrderItem{
				ID:                  itemID.Int64,
				OrderID:             id,
				MenuItemID:          menuItemID.Int64,
				ItemName:            itemName.String,
				UnitPrice:           unitPrice.Float64,
				Quantity:            int(quantity.Int64),
				SpecialInstructions: itemSpecial.String,
				CreatedAt:           itemCreatedAt.Time,
			})
		}
	}
	if order == nil {
		return nil, nil, nil
	}
	return order, items, nil
}

func (r *Repository) ListOrdersByCustomerOptimized(ctx context.Context, customerID int64, offset, limit int) ([]*order_domain.Order, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		SELECT id, customer_id, restaurant_id, status, total_amount, currency, created_at, updated_at,
			order_number, subtotal, delivery_fee, tax_amount, discount_amount, loyalty_points_redeemed,
			tip_amount, delivery_address_id, special_instructions, estimated_delivery_time,
			scheduled_at, live_eta_minutes, live_eta_at, wallet_amount_used, fulfillment_type,
			device_id, guest_phone, gift_message, recipient_name, recipient_phone, coupon_id, version
		FROM orders WHERE customer_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`
	rows, err := r.db.Query(ctx, query, customerID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list orders: %w", err)
	}
	defer rows.Close()

	var orders []*order_domain.Order
	for rows.Next() {
		var o order_domain.Order
		err := rows.Scan(
			&o.ID, &o.CustomerID, &o.RestaurantID, &o.Status, &o.TotalAmount, &o.Currency,
			&o.CreatedAt, &o.UpdatedAt, &o.OrderNumber, &o.Subtotal, &o.DeliveryFee,
			&o.TaxAmount, &o.DiscountAmount, &o.LoyaltyPointsRedeemed, &o.TipAmount,
			&o.DeliveryAddressID, &o.SpecialInstructions, &o.EstimatedDeliveryTime,
			&o.ScheduledAt, &o.LiveETAMinutes, &o.LiveETAAt, &o.WalletAmountUsed,
			&o.FulfillmentType, &o.DeviceID, &o.GuestPhone, &o.GiftMessage,
			&o.RecipientName, &o.RecipientPhone, &o.CouponID, &o.Version,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order: %w", err)
		}
		orders = append(orders, &o)
	}
	return orders, nil
}

func (r *Repository) UpdateOrder(ctx context.Context, o *order_domain.Order) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		UPDATE orders SET customer_id=$1, restaurant_id=$2, status=$3, total_amount=$4, currency=$5,
			order_number=$6, subtotal=$7, delivery_fee=$8, tax_amount=$9, discount_amount=$10,
			loyalty_points_redeemed=$11, tip_amount=$12, delivery_address_id=$13,
			special_instructions=$14, estimated_delivery_time=$15, scheduled_at=$16,
			live_eta_minutes=$17, live_eta_at=$18, wallet_amount_used=$19, fulfillment_type=$20,
			device_id=$21, guest_phone=$22, gift_message=$23, recipient_name=$24,
			recipient_phone=$25, coupon_id=$26, version=$27, updated_at=$28
		WHERE id=$29 AND version=$26
	`
	cmdTag, err := r.db.Exec(ctx, query,
		o.CustomerID, o.RestaurantID, o.Status, o.TotalAmount, o.Currency,
		o.OrderNumber, o.Subtotal, o.DeliveryFee, o.TaxAmount, o.DiscountAmount,
		o.LoyaltyPointsRedeemed, o.TipAmount, o.DeliveryAddressID, o.SpecialInstructions,
		o.EstimatedDeliveryTime, o.ScheduledAt, o.LiveETAMinutes, o.LiveETAAt,
		o.WalletAmountUsed, o.FulfillmentType, o.DeviceID, o.GuestPhone,
		o.GiftMessage, o.RecipientName, o.RecipientPhone, o.CouponID,
		o.Version, o.UpdatedAt, o.ID, o.Version,
	)
	if err != nil {
		return fmt.Errorf("failed to update order: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *Repository) DeleteOrder(ctx context.Context, id int64) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `DELETE FROM orders WHERE id = $1`
	cmdTag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete order: %w", err)
	}
	if cmdTag.RowsAffected() == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *Repository) ListOrders(ctx context.Context, filter order_domain.OrderFilter) ([]*order_domain.Order, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		SELECT id, customer_id, restaurant_id, status, total_amount, currency, created_at, updated_at,
			order_number, subtotal, delivery_fee, tax_amount, discount_amount, loyalty_points_redeemed,
			tip_amount, delivery_address_id, special_instructions, estimated_delivery_time,
			scheduled_at, live_eta_minutes, live_eta_at, wallet_amount_used, fulfillment_type,
			device_id, guest_phone, gift_message, recipient_name, recipient_phone, coupon_id, version
		FROM orders WHERE 1=1
	`
	args := []interface{}{}
	argIdx := 1

	if filter.CustomerID != nil {
		query += fmt.Sprintf(" AND customer_id = $%d", argIdx)
		args = append(args, *filter.CustomerID)
		argIdx++
	}
	if filter.RestaurantID != nil {
		query += fmt.Sprintf(" AND restaurant_id = $%d", argIdx)
		args = append(args, *filter.RestaurantID)
		argIdx++
	}
	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, *filter.Status)
		argIdx++
	}

	query += " ORDER BY created_at DESC"
	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIdx)
		args = append(args, filter.Limit)
		argIdx++
	}
	if filter.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIdx)
		args = append(args, filter.Offset)
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list orders: %w", err)
	}
	defer rows.Close()

	var orders []*order_domain.Order
	for rows.Next() {
		var o order_domain.Order
		err := rows.Scan(
			&o.ID, &o.CustomerID, &o.RestaurantID, &o.Status, &o.TotalAmount, &o.Currency,
			&o.CreatedAt, &o.UpdatedAt, &o.OrderNumber, &o.Subtotal, &o.DeliveryFee,
			&o.TaxAmount, &o.DiscountAmount, &o.LoyaltyPointsRedeemed, &o.TipAmount,
			&o.DeliveryAddressID, &o.SpecialInstructions, &o.EstimatedDeliveryTime,
			&o.ScheduledAt, &o.LiveETAMinutes, &o.LiveETAAt, &o.WalletAmountUsed,
			&o.FulfillmentType, &o.DeviceID, &o.GuestPhone, &o.GiftMessage,
			&o.RecipientName, &o.RecipientPhone, &o.CouponID, &o.Version,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order: %w", err)
		}
		orders = append(orders, &o)
	}
	return orders, nil
}

func (r *Repository) GetOrderByNumber(ctx context.Context, orderNumber string) (*order_domain.Order, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		SELECT id, customer_id, restaurant_id, status, total_amount, currency, created_at, updated_at,
			order_number, subtotal, delivery_fee, tax_amount, discount_amount, loyalty_points_redeemed,
			tip_amount, delivery_address_id, special_instructions, estimated_delivery_time,
			scheduled_at, live_eta_minutes, live_eta_at, wallet_amount_used, fulfillment_type,
			device_id, guest_phone, gift_message, recipient_name, recipient_phone, coupon_id, version
		FROM orders WHERE order_number = $1
	`
	var o order_domain.Order
	err := r.db.QueryRow(ctx, query, orderNumber).Scan(
		&o.ID, &o.CustomerID, &o.RestaurantID, &o.Status, &o.TotalAmount, &o.Currency,
		&o.CreatedAt, &o.UpdatedAt, &o.OrderNumber, &o.Subtotal, &o.DeliveryFee,
		&o.TaxAmount, &o.DiscountAmount, &o.LoyaltyPointsRedeemed, &o.TipAmount,
		&o.DeliveryAddressID, &o.SpecialInstructions, &o.EstimatedDeliveryTime,
		&o.ScheduledAt, &o.LiveETAMinutes, &o.LiveETAAt, &o.WalletAmountUsed,
		&o.FulfillmentType, &o.DeviceID, &o.GuestPhone, &o.GiftMessage,
		&o.RecipientName, &o.RecipientPhone, &o.CouponID, &o.Version,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get order by number: %w", err)
	}
	return &o, nil
}

func (r *Repository) UpdateOrderStatus(ctx context.Context, id int64, status order_domain.OrderStatus) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `UPDATE orders SET status = $1, updated_at = $2 WHERE id = $3`
	_, err := r.db.Exec(ctx, query, status, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}
	return nil
}

func (r *Repository) GetPaymentsByOrderID(ctx context.Context, orderID int64) ([]*order_domain.Payment, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		SELECT id, order_id, customer_id, amount, currency, method, status,
			transaction_id, provider, created_at, updated_at, paid_at
		FROM payments WHERE order_id = $1 ORDER BY created_at DESC
	`
	rows, err := r.db.Query(ctx, query, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get payments: %w", err)
	}
	defer rows.Close()

	var payments []*order_domain.Payment
	for rows.Next() {
		var p order_domain.Payment
		err := rows.Scan(
			&p.ID, &p.OrderID, &p.CustomerID, &p.Amount, &p.Currency,
			&p.Method, &p.Status, &p.TransactionID, &p.Provider,
			&p.CreatedAt, &p.UpdatedAt, &p.PaidAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan payment: %w", err)
		}
		payments = append(payments, &p)
	}
	return payments, nil
}
