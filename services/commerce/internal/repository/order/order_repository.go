package order

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"
	"time"

	order_domain "github.com/bhukkad/commerce/internal/domain/order"
	"github.com/shopspring/decimal"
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
	CreateOrderWithItems(ctx context.Context, o *order_domain.Order, items []*order_domain.OrderItem, couponID *int64, couponCustomerID int64, reserves []InventoryReserve, walletAmount float64, couponSubtotal float64, outboxEventType string, buildOutboxPayload func(*order_domain.Order) interface{}) (*order_domain.Order, error)
	UpdateOrderStatusWithInventory(ctx context.Context, id int64, status order_domain.OrderStatus, consumeInventory bool) error
	CancelOrderWithOutbox(ctx context.Context, o *order_domain.Order, eventPayload interface{}) error
	GetOrderByIdempotencyKey(ctx context.Context, key string) (*order_domain.Order, error)
	GetMenuItemPricesByUUIDs(ctx context.Context, ids []string) (map[string]MenuItemPrice, error)
	ListFailedOutboxEvents(ctx context.Context, limit int) ([]*FailedOutboxEvent, error)
	ReplayOutboxEvent(ctx context.Context, id int64) error
}

func (r *Repository) createOrderWithQuerier(ctx context.Context, q querier, o *order_domain.Order) (*order_domain.Order, error) {
	query := `
		INSERT INTO orders (customer_id, restaurant_id, restaurant_uuid, status, total_amount, currency, order_number, subtotal, delivery_fee, tax_amount, discount_amount, loyalty_points_redeemed, tip_amount, delivery_address_id, special_instructions, estimated_delivery_time, scheduled_at, live_eta_minutes, live_eta_at, wallet_amount_used, fulfillment_type, device_id, guest_phone, gift_message, recipient_name, recipient_phone, coupon_id, version, idempotency_key, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28,$29,$30,$31)
		RETURNING id
	`
	err := q.QueryRow(ctx, query,
		o.CustomerID, o.RestaurantID, o.RestaurantUUID, o.Status, o.TotalAmount, o.Currency, o.OrderNumber,
		o.Subtotal, o.DeliveryFee, o.TaxAmount, o.DiscountAmount, o.LoyaltyPointsRedeemed,
		o.TipAmount, o.DeliveryAddressID, o.SpecialInstructions, o.EstimatedDeliveryTime,
		o.ScheduledAt, o.LiveETAMinutes, o.LiveETAAt, o.WalletAmountUsed, o.FulfillmentType,
		o.DeviceID, o.GuestPhone, o.GiftMessage, o.RecipientName, o.RecipientPhone,
		o.CouponID, o.Version, o.IdempotencyKey, o.CreatedAt, o.UpdatedAt,
	).Scan(&o.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}
	return o, nil
}

func (r *Repository) CreateOrder(ctx context.Context, o *order_domain.Order) (*order_domain.Order, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()
	return r.createOrderWithQuerier(ctx, r.db, o)
}

// CreateOrderWithItems creates an order, its items, optional coupon usage
// and inventory reservations in a single transaction. A unique-violation
// on idempotency_key surfaces as the underlying pgconn error (23505).
func (r *Repository) CreateOrderWithItems(ctx context.Context, o *order_domain.Order, items []*order_domain.OrderItem, couponID *int64, couponCustomerID int64, reserves []InventoryReserve, walletAmount float64, couponSubtotal float64, outboxEventType string, buildOutboxPayload func(*order_domain.Order) interface{}) (*order_domain.Order, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := r.createOrderWithQuerier(ctx, tx, o); err != nil {
		return nil, err
	}
	for _, item := range items {
		item.OrderID = o.ID
		if err := r.createOrderItemWithQuerier(ctx, tx, item); err != nil {
			return nil, err
		}
	}
	if couponID != nil {
		// Optimistic locking with CAS for coupon validation (replaces FOR UPDATE)
		// Retry up to 3 times on version conflict
		var active bool
		var validFrom, validUntil time.Time
		var usageLimit, perUserLimit *int
		var usedCount int
		var minOrderAmount *float64
		var version int64
		
		for attempt := 0; attempt < 3; attempt++ {
			err := tx.QueryRow(ctx, `SELECT active, valid_from, valid_until, usage_limit, used_count, per_user_limit, minimum_order_amount, version FROM coupons WHERE id = $1`, *couponID).
				Scan(&active, &validFrom, &validUntil, &usageLimit, &usedCount, &perUserLimit, &minOrderAmount, &version)
			if err != nil {
				return nil, fmt.Errorf("lock coupon: %w", err)
			}
			now := time.Now()
			if !active || now.Before(validFrom) || now.After(validUntil) {
				return nil, ErrCouponInvalid
			}
			if usageLimit != nil && usedCount >= *usageLimit {
				return nil, ErrCouponInvalid
			}
			if minOrderAmount != nil && couponSubtotal < *minOrderAmount {
				return nil, ErrCouponInvalid
			}
			if perUserLimit != nil {
				var userUses int
				if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM coupon_usage WHERE coupon_id = $1 AND customer_id = $2`, *couponID, couponCustomerID).Scan(&userUses); err != nil {
					return nil, fmt.Errorf("count coupon usage: %w", err)
				}
				if userUses >= *perUserLimit {
					return nil, ErrCouponInvalid
				}
			}
			
			// Try CAS update for coupon usage
			result, err := tx.Exec(ctx, `
				UPDATE coupons 
				SET used_count = used_count + 1, 
				    version = version + 1
				WHERE id = $1 AND version = $2
			`, *couponID, version)
			if err != nil {
				return nil, fmt.Errorf("CAS coupon usage: %w", err)
			}
			
			rowsAffected := result.RowsAffected()
			if rowsAffected == 1 {
				break // Success
			}
			
			// Version mismatch - retry
			time.Sleep(time.Duration(attempt+1) * time.Millisecond)
			if attempt == 2 {
				return nil, fmt.Errorf("optimistic lock failed for coupon after 3 attempts")
			}
		}
		
		if _, err := tx.Exec(ctx, `INSERT INTO coupon_usage (coupon_id, customer_id, order_id, used_at) VALUES ($1, $2, $3, NOW())`, *couponID, couponCustomerID, o.ID); err != nil {
			return nil, fmt.Errorf("use coupon: %w", err)
		}
	}
	if walletAmount > 0 {
		var balance float64
		err := tx.QueryRow(ctx, `SELECT balance FROM wallet_balances WHERE customer_id = $1 FOR UPDATE`, couponCustomerID).Scan(&balance)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrInsufficientWallet
			}
			return nil, fmt.Errorf("lock wallet: %w", err)
		}
		if balance < walletAmount {
			return nil, ErrInsufficientWallet
		}
		balanceAfter := balance - walletAmount
		if _, err := tx.Exec(ctx, `UPDATE wallet_balances SET balance = $2, updated_at = NOW() WHERE customer_id = $1`, couponCustomerID, balanceAfter); err != nil {
			return nil, fmt.Errorf("debit wallet: %w", err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO wallet_transactions (customer_id, type, amount, balance_after, reference) VALUES ($1, 'DEBIT', $2, $3, $4)`, couponCustomerID, walletAmount, balanceAfter, fmt.Sprintf("order:%d", o.ID)); err != nil {
			return nil, fmt.Errorf("record wallet transaction: %w", err)
		}
	}
	for _, res := range reserves {
		var qty, reserved int
		var tracked bool
		err := tx.QueryRow(ctx, `SELECT quantity, reserved_qty, is_tracked FROM inventory WHERE menu_item_id = $1::uuid FOR UPDATE`, res.MenuItemUUID).Scan(&qty, &reserved, &tracked)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				continue // no inventory row: nothing to reserve against
			}
			return nil, fmt.Errorf("lock inventory: %w", err)
		}
		if tracked && qty-reserved < res.Quantity {
			return nil, ErrInsufficientStock
		}
		if _, err := tx.Exec(ctx, `UPDATE inventory SET reserved_qty = reserved_qty + $2, updated_at = NOW() WHERE menu_item_id = $1::uuid`, res.MenuItemUUID, res.Quantity); err != nil {
			return nil, fmt.Errorf("reserve inventory: %w", err)
		}
	}
	if outboxEventType != "" && buildOutboxPayload != nil {
		payload, err := json.Marshal(buildOutboxPayload(o))
		if err != nil {
			return nil, fmt.Errorf("marshal outbox payload: %w", err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO outbox_events (event_type, aggregate_type, aggregate_id, payload, status, retry_count, created_at) VALUES ($1, 'order', $2, $3, 'PENDING', 0, NOW())`, outboxEventType, o.ID, string(payload)); err != nil {
			return nil, fmt.Errorf("insert outbox event: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit order tx: %w", err)
	}
	return o, nil
}

// CancelOrderWithOutbox cancels an order and enqueues its outbox event atomically.
func (r *Repository) CancelOrderWithOutbox(ctx context.Context, o *order_domain.Order, eventPayload interface{}) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// cancelled_by actor may be a free-form string ("customer", "") while the
	// column is BIGINT — bind NULL instead of failing with 22P02.
	var cancelledByArg interface{}
	if n, perr := strconv.ParseInt(o.CancelledBy, 10, 64); perr == nil {
		cancelledByArg = n
	}
	if _, err := tx.Exec(ctx, `UPDATE orders SET status = $1, cancellation_reason = $2, cancelled_by = $3, updated_at = NOW() WHERE id = $4`,
		o.Status, o.CancellationReason, cancelledByArg, o.ID); err != nil {
		return fmt.Errorf("cancel order: %w", err)
	}
	// Release inventory reservations made at creation time.
	if err := releaseInventoryTx(ctx, tx, o.ID, false); err != nil {
		return err
	}
	payload, err := json.Marshal(eventPayload)
	if err != nil {
		return fmt.Errorf("marshal outbox payload: %w", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO outbox_events (event_type, aggregate_type, aggregate_id, payload, status, retry_count, created_at) VALUES ('order.cancelled', 'order', $1, $2, 'PENDING', 0, NOW())`, o.ID, string(payload)); err != nil {
		return fmt.Errorf("insert outbox event: %w", err)
	}
	return tx.Commit(ctx)
}

// GetOrderByIdempotencyKey returns the order created under an idempotency key.
func (r *Repository) GetOrderByIdempotencyKey(ctx context.Context, key string) (*order_domain.Order, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()
	var id int64
	err := r.getReadQuerier().QueryRow(ctx, `SELECT id FROM orders WHERE idempotency_key = $1`, key).Scan(&id)
	if err != nil {
		return nil, err
	}
	return r.GetOrderByID(ctx, id)
}

// GetMenuItemPricesByUUIDs loads catalog-authoritative names/prices for
// menu items by UUID (shared menu_items table).
func (r *Repository) GetMenuItemPricesByUUIDs(ctx context.Context, ids []string) (map[string]MenuItemPrice, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()
	out := make(map[string]MenuItemPrice, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.getReadQuerier().Query(ctx, `SELECT id::text, name, price, restaurant_id::text FROM menu_items WHERE id = ANY($1::uuid[])`, ids)
	if err != nil {
		return nil, fmt.Errorf("load menu item prices: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var mp MenuItemPrice
		var price decimal.Decimal
		if err := rows.Scan(&mp.ID, &mp.Name, &price, &mp.RestaurantID); err != nil {
			return nil, fmt.Errorf("scan menu item price: %w", err)
		}
		mp.Price = price
		out[mp.ID] = mp
	}
	return out, rows.Err()
}

func (r *Repository) GetOrderByID(ctx context.Context, id int64) (*order_domain.Order, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		SELECT id, customer_id, restaurant_id, restaurant_uuid::text, COALESCE(status,''), total_amount, COALESCE(currency,''), created_at, updated_at,
			COALESCE(order_number,''), COALESCE(subtotal,0), COALESCE(delivery_fee,0), COALESCE(tax_amount,0), COALESCE(discount_amount,0), COALESCE(loyalty_points_redeemed,0),
			COALESCE(tip_amount,0), delivery_address_id, COALESCE(special_instructions,''), estimated_delivery_time,
			scheduled_at, live_eta_minutes, live_eta_at, COALESCE(wallet_amount_used,0), COALESCE(fulfillment_type,''),
			COALESCE(device_id,''), COALESCE(guest_phone,''), COALESCE(gift_message,''), COALESCE(recipient_name,''), COALESCE(recipient_phone,''), coupon_id, COALESCE(version,0), idempotency_key
		FROM orders WHERE id = $1
	`
	var o order_domain.Order
	err := r.getReadQuerier().QueryRow(ctx, query, id).Scan(
		&o.ID, &o.CustomerID, &o.RestaurantID, &o.RestaurantUUID, &o.Status, &o.TotalAmount, &o.Currency,
		&o.CreatedAt, &o.UpdatedAt, &o.OrderNumber, &o.Subtotal, &o.DeliveryFee,
		&o.TaxAmount, &o.DiscountAmount, &o.LoyaltyPointsRedeemed, &o.TipAmount,
		&o.DeliveryAddressID, &o.SpecialInstructions, &o.EstimatedDeliveryTime,
		&o.ScheduledAt, &o.LiveETAMinutes, &o.LiveETAAt, &o.WalletAmountUsed,
		&o.FulfillmentType, &o.DeviceID, &o.GuestPhone, &o.GiftMessage,
		&o.RecipientName, &o.RecipientPhone, &o.CouponID, &o.Version, &o.IdempotencyKey,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
			return nil, sql.ErrNoRows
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
		SELECT o.id, o.customer_id, o.restaurant_id, COALESCE(o.status,''), o.total_amount, COALESCE(o.currency,''),
			o.created_at, o.updated_at, COALESCE(o.order_number,''), COALESCE(o.subtotal,0), COALESCE(o.delivery_fee,0),
			COALESCE(o.tax_amount,0), COALESCE(o.discount_amount,0), COALESCE(o.loyalty_points_redeemed,0), COALESCE(o.tip_amount,0),
			o.delivery_address_id, COALESCE(o.special_instructions,''), o.estimated_delivery_time,
			o.scheduled_at, o.live_eta_minutes, o.live_eta_at, COALESCE(o.wallet_amount_used,0),
			COALESCE(o.fulfillment_type,''), COALESCE(o.device_id,''), COALESCE(o.guest_phone,''), COALESCE(o.gift_message,''),
			COALESCE(o.recipient_name,''), COALESCE(o.recipient_phone,''), o.coupon_id, COALESCE(o.version,0),
			i.id, i.order_id, i.menu_item_id, i.item_name, i.unit_price, i.quantity,
			i.special_instructions, i.created_at
		FROM orders o
		LEFT JOIN order_items i ON i.order_id = o.id
		WHERE o.id = $1
	`
	rows, err := r.getReadQuerier().Query(ctx, query, id)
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
		var itemOrderID sql.NullInt64
		var menuItemID sql.NullInt64
		var itemName sql.NullString
		var unitPriceStr sql.NullString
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
			&itemID, &itemOrderID, &menuItemID, &itemName, &unitPriceStr, &quantity,
			&itemSpecial, &itemCreatedAt,
		); err != nil {
			return nil, nil, err
		}

		if order == nil {
			order = &o
		}

		if itemID.Valid && itemID.Int64 != 0 && !seen[itemID.Int64] {
			seen[itemID.Int64] = true
			var itemUnitPrice decimal.Decimal
			if unitPriceStr.Valid {
				var err error
				itemUnitPrice, err = decimal.NewFromString(unitPriceStr.String)
				if err != nil {
					return nil, nil, fmt.Errorf("parse unit price: %w", err)
				}
			}
			items = append(items, &order_domain.OrderItem{
				ID:                  itemID.Int64,
				OrderID:             id,
				MenuItemID:          menuItemID.Int64,
				ItemName:            itemName.String,
				UnitPrice:           itemUnitPrice,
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

	if limit <= 0 {
		limit = 100
	}

	query := `
		SELECT id, customer_id, restaurant_id, COALESCE(status,''), total_amount, COALESCE(currency,''), created_at, updated_at,
			COALESCE(order_number,''), COALESCE(subtotal,0), COALESCE(delivery_fee,0), COALESCE(tax_amount,0), COALESCE(discount_amount,0), COALESCE(loyalty_points_redeemed,0),
			COALESCE(tip_amount,0), delivery_address_id, COALESCE(special_instructions,''), estimated_delivery_time,
			scheduled_at, live_eta_minutes, live_eta_at, COALESCE(wallet_amount_used,0), COALESCE(fulfillment_type,''),
			COALESCE(device_id,''), COALESCE(guest_phone,''), COALESCE(gift_message,''), COALESCE(recipient_name,''), COALESCE(recipient_phone,''), coupon_id, COALESCE(version,0)
		FROM orders WHERE customer_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`
	rows, err := r.getReadQuerier().Query(ctx, query, customerID, limit, offset)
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
		WHERE id=$29 AND version=$27
	`
	cmdTag, err := r.db.Exec(ctx, query,
		o.CustomerID, o.RestaurantID, o.Status, o.TotalAmount, o.Currency,
		o.OrderNumber, o.Subtotal, o.DeliveryFee, o.TaxAmount, o.DiscountAmount,
		o.LoyaltyPointsRedeemed, o.TipAmount, o.DeliveryAddressID, o.SpecialInstructions,
		o.EstimatedDeliveryTime, o.ScheduledAt, o.LiveETAMinutes, o.LiveETAAt,
		o.WalletAmountUsed, o.FulfillmentType, o.DeviceID, o.GuestPhone,
		o.GiftMessage, o.RecipientName, o.RecipientPhone, o.CouponID,
		o.Version, o.UpdatedAt, o.ID,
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
		SELECT id, customer_id, restaurant_id, COALESCE(status,''), total_amount, COALESCE(currency,''), created_at, updated_at,
			COALESCE(order_number,''), COALESCE(subtotal,0), COALESCE(delivery_fee,0), COALESCE(tax_amount,0), COALESCE(discount_amount,0), COALESCE(loyalty_points_redeemed,0),
			COALESCE(tip_amount,0), delivery_address_id, COALESCE(special_instructions,''), estimated_delivery_time,
			scheduled_at, live_eta_minutes, live_eta_at, COALESCE(wallet_amount_used,0), COALESCE(fulfillment_type,''),
			COALESCE(device_id,''), COALESCE(guest_phone,''), COALESCE(gift_message,''), COALESCE(recipient_name,''), COALESCE(recipient_phone,''), coupon_id, COALESCE(version,0)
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

	if filter.CursorID > 0 {
		query += fmt.Sprintf(" AND id < $%d", argIdx)
		args = append(args, filter.CursorID)
		argIdx++
	}

	if filter.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIdx)
		args = append(args, filter.Limit)
		argIdx++
	} else {
		// Default limit to prevent unbounded queries
		query += fmt.Sprintf(" LIMIT $%d", argIdx)
		args = append(args, 100)
		argIdx++
	}

	if filter.Offset > 0 && filter.CursorID == 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIdx)
		args = append(args, filter.Offset)
		argIdx++
	}

	rows, err := r.getReadQuerier().Query(ctx, query, args...)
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
		SELECT id, customer_id, restaurant_id, COALESCE(status,''), total_amount, COALESCE(currency,''), created_at, updated_at,
			COALESCE(order_number,''), COALESCE(subtotal,0), COALESCE(delivery_fee,0), COALESCE(tax_amount,0), COALESCE(discount_amount,0), COALESCE(loyalty_points_redeemed,0),
			COALESCE(tip_amount,0), delivery_address_id, COALESCE(special_instructions,''), estimated_delivery_time,
			scheduled_at, live_eta_minutes, live_eta_at, COALESCE(wallet_amount_used,0), COALESCE(fulfillment_type,''),
			COALESCE(device_id,''), COALESCE(guest_phone,''), COALESCE(gift_message,''), COALESCE(recipient_name,''), COALESCE(recipient_phone,''), coupon_id, COALESCE(version,0)
		FROM orders WHERE order_number = $1
	`
	var o order_domain.Order
	err := r.getReadQuerier().QueryRow(ctx, query, orderNumber).Scan(
		&o.ID, &o.CustomerID, &o.RestaurantID, &o.Status, &o.TotalAmount, &o.Currency,
		&o.CreatedAt, &o.UpdatedAt, &o.OrderNumber, &o.Subtotal, &o.DeliveryFee,
		&o.TaxAmount, &o.DiscountAmount, &o.LoyaltyPointsRedeemed, &o.TipAmount,
		&o.DeliveryAddressID, &o.SpecialInstructions, &o.EstimatedDeliveryTime,
		&o.ScheduledAt, &o.LiveETAMinutes, &o.LiveETAAt, &o.WalletAmountUsed,
		&o.FulfillmentType, &o.DeviceID, &o.GuestPhone, &o.GiftMessage,
		&o.RecipientName, &o.RecipientPhone, &o.CouponID, &o.Version,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
			return nil, sql.ErrNoRows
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
		SELECT id, order_id, customer_id, amount, COALESCE(currency,''), COALESCE(payment_method,''), COALESCE(status,''),
			COALESCE(transaction_id,''), COALESCE(provider,''), created_at, updated_at, paid_at
		FROM payments WHERE order_id = $1 ORDER BY created_at DESC
	`
	rows, err := r.getReadQuerier().Query(ctx, query, orderID)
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

// releaseInventoryTx adjusts inventory for an order's UUID items.
// consume=false releases reservations (cancel); consume=true converts
// reservations into consumed stock (delivery completion).
func releaseInventoryTx(ctx context.Context, tx pgx.Tx, orderID int64, consume bool) error {
	rows, err := tx.Query(ctx, `SELECT menu_item_uuid::text, quantity FROM order_items WHERE order_id = $1 AND menu_item_uuid IS NOT NULL`, orderID)
	if err != nil {
		return fmt.Errorf("load order items for inventory: %w", err)
	}
	type line struct {
		uuid string
		qty  int
	}
	var lines []line
	for rows.Next() {
		var l line
		if err := rows.Scan(&l.uuid, &l.qty); err != nil {
			rows.Close()
			return fmt.Errorf("scan order item inventory: %w", err)
		}
		lines = append(lines, l)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, l := range lines {
		var uerr error
		if consume {
			_, uerr = tx.Exec(ctx, `UPDATE inventory SET quantity = GREATEST(quantity - $2, 0), reserved_qty = GREATEST(reserved_qty - $2, 0), updated_at = NOW() WHERE menu_item_id = $1::uuid`, l.uuid, l.qty)
		} else {
			_, uerr = tx.Exec(ctx, `UPDATE inventory SET reserved_qty = GREATEST(reserved_qty - $2, 0), updated_at = NOW() WHERE menu_item_id = $1::uuid`, l.uuid, l.qty)
		}
		if uerr != nil {
			return fmt.Errorf("release inventory: %w", uerr)
		}
	}
	return nil
}

// UpdateOrderStatusWithInventory updates status and, when consumeInventory
// is true, converts this order's inventory reservations into consumption.
func (r *Repository) UpdateOrderStatusWithInventory(ctx context.Context, id int64, status order_domain.OrderStatus, consumeInventory bool) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `UPDATE orders SET status = $1, updated_at = NOW() WHERE id = $2`, status, id); err != nil {
		return fmt.Errorf("update order status: %w", err)
	}
	if consumeInventory {
		if err := releaseInventoryTx(ctx, tx, id, true); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// FailedOutboxEvent represents a failed outbox event for DLQ replay.
type FailedOutboxEvent struct {
	ID            int64     `json:"id"`
	EventType     string    `json:"event_type"`
	AggregateType string    `json:"aggregate_type"`
	AggregateID   int64     `db:"aggregate_id" json:"aggregate_id"`
	Payload       string    `db:"payload" json:"payload"`
	Status        string    `db:"status" json:"status"`
	RetryCount    int       `db:"retry_count" json:"retry_count"`
	LastError     string    `db:"last_error" json:"last_error"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
}

// ListFailedOutboxEvents lists failed outbox events for DLQ replay.
func (r *Repository) ListFailedOutboxEvents(ctx context.Context, limit int) ([]*FailedOutboxEvent, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	rows, err := r.db.Query(ctx, `
		SELECT id, event_type, aggregate_type, aggregate_id, payload, status, retry_count, last_error, created_at
		FROM outbox_events
		WHERE status = 'FAILED'
		ORDER BY created_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("query failed outbox events: %w", err)
	}
	defer rows.Close()

	var events []*FailedOutboxEvent
	for rows.Next() {
		var e FailedOutboxEvent
		if err := rows.Scan(
			&e.ID, &e.EventType, &e.AggregateType, &e.AggregateID,
			&e.Payload, &e.Status, &e.RetryCount, &e.LastError, &e.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan failed outbox event: %w", err)
		}
		events = append(events, &e)
	}
	return events, rows.Err()
}

// ReplayOutboxEvent resets a failed outbox event to PENDING for reprocessing.
func (r *Repository) ReplayOutboxEvent(ctx context.Context, id int64) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	result, err := r.db.Exec(ctx, `
		UPDATE outbox_events
		SET status = 'PENDING', retry_count = 0, last_error = NULL, processing_started_at = NULL
		WHERE id = $1 AND status = 'FAILED'
	`, id)
	if err != nil {
		return fmt.Errorf("replay outbox event: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("outbox event %d not found or not in FAILED status", id)
	}
	return nil
}
