package order

import (
	"context"
	"encoding/json"
	"fmt"

	order_domain "github.com/bhukkad/commerce-go/internal/domain/order"
	"github.com/bhukkad/commerce-go/pkg/database"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RepositoryInterface interface {
	CreateOrder(ctx context.Context, o *order_domain.Order) (*order_domain.Order, error)
	GetOrderByID(ctx context.Context, id int64) (*order_domain.Order, error)
	UpdateOrder(ctx context.Context, o *order_domain.Order) error
	DeleteOrder(ctx context.Context, id int64) error
	ListOrders(ctx context.Context, filter order_domain.OrderFilter) ([]*order_domain.Order, error)
	CreateOrderItem(ctx context.Context, item *order_domain.OrderItem) error
	GetOrderItems(ctx context.Context, orderID int64) ([]*order_domain.OrderItem, error)
	UpdateOrderItem(ctx context.Context, item *order_domain.OrderItem) error
	DeleteOrderItem(ctx context.Context, itemID int64) error
	GetOrderTimeline(ctx context.Context, orderID int64) ([]*order_domain.OrderTimelineEvent, error)
	CreateOrderTimelineEvent(ctx context.Context, e *order_domain.OrderTimelineEvent) (*order_domain.OrderTimelineEvent, error)

	CreateCoupon(ctx context.Context, c *order_domain.Coupon) (*order_domain.Coupon, error)
	GetCouponByCode(ctx context.Context, code string) (*order_domain.Coupon, error)
	UseCoupon(ctx context.Context, couponID, customerID int64, orderID *int64) error
	UpdateCoupon(ctx context.Context, c *order_domain.Coupon) error
	DeleteCoupon(ctx context.Context, id int64) error
	ListCoupons(ctx context.Context, filter order_domain.CouponFilter) ([]*order_domain.Coupon, int64, error)
	GetCouponUsageCount(ctx context.Context, couponID int64) (int64, error)
	GetCouponUsage(ctx context.Context, couponID, customerID int64) (*order_domain.CouponUsage, error)

	CreateScheduledOrder(ctx context.Context, so *order_domain.ScheduledOrder) (*order_domain.ScheduledOrder, error)
	GetScheduledOrder(ctx context.Context, id uuid.UUID) (*order_domain.ScheduledOrder, error)
	UpdateScheduledOrder(ctx context.Context, so *order_domain.ScheduledOrder) error
	ListScheduledOrders(ctx context.Context, customerID int64) ([]*order_domain.ScheduledOrder, error)
	GetDueScheduledOrders(ctx context.Context) ([]*order_domain.ScheduledOrder, error)

	CreateGiftOrder(ctx context.Context, g *order_domain.GiftOrder) (*order_domain.GiftOrder, error)
	GetGiftOrder(ctx context.Context, id int64) (*order_domain.GiftOrder, error)
	UpdateGiftOrder(ctx context.Context, g *order_domain.GiftOrder) error
	ListGiftOrders(ctx context.Context, customerID int64) ([]*order_domain.GiftOrder, error)

	GetGiftCardByCode(ctx context.Context, code string) (*order_domain.GiftCard, error)
	CreateGiftCard(ctx context.Context, g *order_domain.GiftCard) (*order_domain.GiftCard, error)
	RedeemGiftCard(ctx context.Context, code string, customerID int64) (*order_domain.GiftCard, error)
	ListGiftCards(ctx context.Context, customerID int64) ([]*order_domain.GiftCard, error)

	GetNextDelivery(ctx context.Context, planID int64) (*order_domain.SubscriptionDelivery, error)
	GetDueDeliveries(ctx context.Context) ([]*order_domain.SubscriptionDelivery, error)

	GetOrderInvoice(ctx context.Context, orderID int64) (*order_domain.OrderInvoice, error)
	CreateOrderInvoice(ctx context.Context, i *order_domain.OrderInvoice) (*order_domain.OrderInvoice, error)

	GetOrderETA(ctx context.Context, orderID int64) (*order_domain.OrderETA, error)
	CreateOrderETA(ctx context.Context, e *order_domain.OrderETA) (*order_domain.OrderETA, error)

	CreateOrderETASnapshot(ctx context.Context, e *order_domain.OrderETASnapshot) (*order_domain.OrderETASnapshot, error)
	GetOrderETASnapshots(ctx context.Context, orderID int64) ([]*order_domain.OrderETASnapshot, error)

	CreateOrderDeliveryProof(ctx context.Context, dp *order_domain.OrderDeliveryProof) (*order_domain.OrderDeliveryProof, error)
	GetOrderDeliveryProofs(ctx context.Context, orderID int64) ([]*order_domain.OrderDeliveryProof, error)
	UpdateOrderDeliveryProof(ctx context.Context, proof *order_domain.OrderDeliveryProof) error

	CreateGroupOrder(ctx context.Context, g *order_domain.GroupOrder) (*order_domain.GroupOrder, error)
	GetGroupOrder(ctx context.Context, id int64) (*order_domain.GroupOrder, error)
	UpdateGroupOrder(ctx context.Context, g *order_domain.GroupOrder) error
	CreateGroupOrderMember(ctx context.Context, m *order_domain.GroupOrderMember) (*order_domain.GroupOrderMember, error)
	GetGroupOrderMembers(ctx context.Context, groupOrderID int64) ([]*order_domain.GroupOrderMember, error)
	UpdateGroupOrderMember(ctx context.Context, m *order_domain.GroupOrderMember) error
	GetGroupOrderMember(ctx context.Context, id int64) (*order_domain.GroupOrderMember, error)
	PlaceGroupOrder(ctx context.Context, groupOrderID int64) error

	CreateCart(ctx context.Context, c *order_domain.Cart) (*order_domain.Cart, error)
	GetCart(ctx context.Context, customerID int64) (*order_domain.Cart, error)
	CreateCartItem(ctx context.Context, item *order_domain.CartItem) (*order_domain.CartItem, error)
	GetCartItems(ctx context.Context, cartID int64) ([]*order_domain.CartItem, error)
	UpdateCartItem(ctx context.Context, item *order_domain.CartItem) error
	DeleteCartItem(ctx context.Context, itemID int64) error
	ClearCart(ctx context.Context, cartID int64) error
	UpdateCart(ctx context.Context, c *order_domain.Cart) error

	CreateRestaurantSettlement(ctx context.Context, s *order_domain.RestaurantSettlement) (*order_domain.RestaurantSettlement, error)
	GetRestaurantSettlements(ctx context.Context, filter order_domain.RestaurantSettlementFilter) ([]*order_domain.RestaurantSettlement, int64, error)
	ProcessRestaurantSettlement(ctx context.Context, settlementID int64) error

	CreateRestaurantCommission(ctx context.Context, c *order_domain.RestaurantCommission) (*order_domain.RestaurantCommission, error)
	ListRestaurantCommissions(ctx context.Context, filter order_domain.RestaurantCommissionFilter) ([]*order_domain.RestaurantCommission, int64, error)
	GetRestaurantCommission(ctx context.Context, id int64) (*order_domain.RestaurantCommission, error)
	UpdateRestaurantCommission(ctx context.Context, c *order_domain.RestaurantCommission) error
	DeleteRestaurantCommission(ctx context.Context, id int64) error

	CreateSubscriptionPlan(ctx context.Context, p *order_domain.SubscriptionPlan) (*order_domain.SubscriptionPlan, error)
	ListSubscriptionPlans(ctx context.Context, userID int64) ([]*order_domain.SubscriptionPlan, error)
	GetSubscriptionPlan(ctx context.Context, id int64) (*order_domain.SubscriptionPlan, error)
	UpdateSubscriptionPlan(ctx context.Context, p *order_domain.SubscriptionPlan) error

	CreateSubscriptionDelivery(ctx context.Context, d *order_domain.SubscriptionDelivery) (*order_domain.SubscriptionDelivery, error)
	GetSubscriptionDeliveries(ctx context.Context, planID int64) ([]*order_domain.SubscriptionDelivery, error)
	UpdateSubscriptionDelivery(ctx context.Context, d *order_domain.SubscriptionDelivery) error

	GetDeliveryProofByOrderID(ctx context.Context, orderID int64) (*order_domain.OrderDeliveryProof, error)
}

type Repository struct {
	db *pgxpool.Pool
}

func New(db *database.Pool) *Repository {
	return &Repository{db: db.Pool}
}

func (r *Repository) CreateOrder(ctx context.Context, o *order_domain.Order) (*order_domain.Order, error) {
	query := `
		INSERT INTO orders (
			customer_id, restaurant_id, status, total_amount, currency,
			order_number, subtotal, delivery_fee, tax_amount, discount_amount,
			loyalty_points_redeemed, tip_amount, delivery_address_id,
			special_instructions, estimated_delivery_time, scheduled_at,
			wallet_amount_used, fulfillment_type, device_id, guest_phone,
			gift_message, recipient_name, recipient_phone, coupon_id
		) VALUES (
			$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24
		) RETURNING id, created_at, updated_at, version
	`

	err := r.db.QueryRow(ctx, query,
		o.CustomerID, o.RestaurantID, o.Status, o.TotalAmount, o.Currency,
		o.OrderNumber, o.Subtotal, o.DeliveryFee, o.TaxAmount, o.DiscountAmount,
		o.LoyaltyPointsRedeemed, o.TipAmount, o.DeliveryAddressID,
		o.SpecialInstructions, o.EstimatedDeliveryTime, o.ScheduledAt,
		o.WalletAmountUsed, o.FulfillmentType, o.DeviceID, o.GuestPhone,
		o.GiftMessage, o.RecipientName, o.RecipientPhone, o.CouponID,
	).Scan(&o.ID, &o.CreatedAt, &o.UpdatedAt, &o.Version)

	if err != nil {
		return nil, fmt.Errorf("create order: %w", err)
	}

	return o, nil
}

func (r *Repository) GetOrderByID(ctx context.Context, id int64) (*order_domain.Order, error) {
	query := `SELECT * FROM orders WHERE id = $1`
	var o order_domain.Order
	err := r.db.QueryRow(ctx, query, id).Scan(
		&o.ID, &o.CustomerID, &o.RestaurantID, &o.Status, &o.TotalAmount,
		&o.Currency, &o.CreatedAt, &o.UpdatedAt, &o.OrderNumber, &o.DeliveredAt,
		&o.EstimatedDeliveryAt, &o.Subtotal, &o.DeliveryFee, &o.TaxAmount,
		&o.DiscountAmount, &o.LoyaltyPointsRedeemed, &o.TipAmount,
		&o.DeliveryAddressID, &o.SpecialInstructions, &o.EstimatedDeliveryTime,
		&o.ScheduledAt, &o.WalletAmountUsed, &o.FulfillmentType, &o.DeviceID,
		&o.GuestPhone, &o.GiftMessage, &o.RecipientName, &o.RecipientPhone,
		&o.CouponID, &o.Version,
	)

	if err != nil {
		return nil, err
	}

	return &o, nil
}

func (r *Repository) UpdateOrder(ctx context.Context, o *order_domain.Order) error {
	query := `
		UPDATE orders SET
			status = $2,
			total_amount = $3,
			updated_at = NOW(),
			version = version + 1
		WHERE id = $1 AND version = $16
	`
	_, err := r.db.Exec(ctx, query, o.ID, o.Status, o.TotalAmount, o.Version)
	return err
}

func (r *Repository) DeleteOrder(ctx context.Context, id int64) error {
	query := `DELETE FROM orders WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *Repository) ListOrders(ctx context.Context, filter order_domain.OrderFilter) ([]*order_domain.Order, error) {
	query := `SELECT * FROM orders WHERE 1=1`
	args := []interface{}{}

	if filter.CustomerID != nil {
		args = append(args, *filter.CustomerID)
		filter.CustomerID = nil
	}
	if filter.RestaurantID != nil {
		args = append(args, *filter.RestaurantID)
		filter.RestaurantID = nil
	}
	if filter.Status != nil {
		args = append(args, *filter.Status)
		filter.Status = nil
	}

	if len(args) > 0 {
		query += " AND ("
		for i := range args {
			if i > 0 {
				query += " OR "
			}
			query += fmt.Sprintf("customer_id = $%d OR restaurant_id = $%d", len(args)-1, len(args))
		}
		query += ")"
	}

	query += " ORDER BY created_at DESC LIMIT $1 OFFSET $2"
	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*order_domain.Order
	for rows.Next() {
		var o order_domain.Order
		err := rows.Scan(
			&o.ID, &o.CustomerID, &o.RestaurantID, &o.Status, &o.TotalAmount,
			&o.Currency, &o.CreatedAt, &o.UpdatedAt, &o.OrderNumber, &o.DeliveredAt,
			&o.EstimatedDeliveryAt, &o.Subtotal, &o.DeliveryFee, &o.TaxAmount,
			&o.DiscountAmount, &o.LoyaltyPointsRedeemed, &o.TipAmount,
			&o.DeliveryAddressID, &o.SpecialInstructions, &o.EstimatedDeliveryTime,
			&o.ScheduledAt, &o.WalletAmountUsed, &o.FulfillmentType, &o.DeviceID,
			&o.GuestPhone, &o.GiftMessage, &o.RecipientName, &o.RecipientPhone,
			&o.CouponID, &o.Version,
		)
		if err != nil {
			return nil, err
		}
		orders = append(orders, &o)
	}

	return orders, rows.Err()
}

func (r *Repository) CreateOrderItem(ctx context.Context, item *order_domain.OrderItem) error {
	query := `
		INSERT INTO order_items (
			order_id, menu_item_id, item_name, unit_price, quantity,
			special_instructions, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, NOW())
		RETURNING id, created_at
	`
	return r.db.QueryRow(ctx, query,
		item.OrderID, item.MenuItemID, item.ItemName, item.UnitPrice, item.Quantity,
		item.SpecialInstructions,
	).Scan(&item.ID, &item.CreatedAt)
}

func (r *Repository) GetOrderItems(ctx context.Context, orderID int64) ([]*order_domain.OrderItem, error) {
	query := `SELECT * FROM order_items WHERE order_id = $1`
	rows, err := r.db.Query(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*order_domain.OrderItem
	for rows.Next() {
		var item order_domain.OrderItem
		err := rows.Scan(
			&item.ID, &item.OrderID, &item.MenuItemID, &item.ItemName,
			&item.UnitPrice, &item.Quantity, &item.SpecialInstructions,
			&item.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		items = append(items, &item)
	}

	return items, rows.Err()
}

func (r *Repository) UpdateOrderItem(ctx context.Context, item *order_domain.OrderItem) error {
	query := `
		UPDATE order_items SET
			quantity = $2,
			special_instructions = $3
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, item.ID, item.Quantity, item.SpecialInstructions)
	return err
}

func (r *Repository) DeleteOrderItem(ctx context.Context, itemID int64) error {
	query := `DELETE FROM order_items WHERE id = $1`
	_, err := r.db.Exec(ctx, query, itemID)
	return err
}

func (r *Repository) GetOrderTimeline(ctx context.Context, orderID int64) ([]*order_domain.OrderTimelineEvent, error) {
	query := `SELECT * FROM order_timeline_events WHERE order_id = $1 ORDER BY created_at ASC`
	rows, err := r.db.Query(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*order_domain.OrderTimelineEvent
	for rows.Next() {
		var e order_domain.OrderTimelineEvent
		err := rows.Scan(
			&e.ID, &e.OrderID, &e.EventType, &e.Status,
			&e.Message, &e.ActorID, &e.ActorRole, &e.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		events = append(events, &e)
	}
	return events, rows.Err()
}

func (r *Repository) CreateOrderTimelineEvent(ctx context.Context, e *order_domain.OrderTimelineEvent) (*order_domain.OrderTimelineEvent, error) {
	query := `
		INSERT INTO order_timeline_events (
			order_id, event_type, status, message, actor_id, actor_role, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, NOW())
		RETURNING id, created_at
	`
	err := r.db.QueryRow(ctx, query,
		e.OrderID, e.EventType, e.Status, e.Message, e.ActorID, e.ActorRole,
	).Scan(&e.ID, &e.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("create order timeline event: %w", err)
	}

	return e, nil
}

func (r *Repository) CreateOrderDeliveryProof(ctx context.Context, dp *order_domain.OrderDeliveryProof) (*order_domain.OrderDeliveryProof, error) {
	query := `
		INSERT INTO order_delivery_proofs (
			order_id, agent_id, proof_type, status, otp_code_hash, otp_issued_at,
			otp_expires_at, otp_attempts, verified_at, photo_storage_key,
			photo_uploaded_at, recipient_name, capture_latitude, capture_longitude,
			notes, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, NOW())
		RETURNING id, created_at
	`
	err := r.db.QueryRow(ctx, query,
		dp.OrderID, dp.AgentID, dp.ProofType, dp.Status, dp.OTPCodeHash, dp.OTPIssuedAt,
		dp.OTPExpiresAt, dp.OTPAttempts, dp.VerifiedAt, dp.PhotoStorageKey,
		dp.PhotoUploadedAt, dp.RecipientName, dp.CaptureLatitude, dp.CaptureLongitude,
		dp.Notes,
	).Scan(&dp.ID, &dp.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create order delivery proof: %w", err)
	}
	return dp, nil
}

func (r *Repository) CreateOrderInvoice(ctx context.Context, i *order_domain.OrderInvoice) (*order_domain.OrderInvoice, error) {
	query := `
		INSERT INTO order_invoices (
			order_id, invoice_number, gst_amount, total, subtotal, delivery_fee,
			tax_amount, cgst_amount, sgst_amount, discount_amount, total_amount,
			restaurant_gstin, issued_at, pdf_storage_key, pdf_generated_at,
			emailed_at, email_recipient, email_attempts, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		i.OrderID, i.InvoiceNumber, i.GSTAmount, i.Total, i.Subtotal, i.DeliveryFee,
		i.TaxAmount, i.CGSTAmount, i.SGSTAmount, i.DiscountAmount, i.TotalAmount,
		i.RestaurantGSTIN, i.IssuedAt, i.PDFStorageKey, i.PDFGeneratedAt,
		i.EmailedAt, i.EmailRecipient, i.EmailAttempts,
	).Scan(&i.ID, &i.CreatedAt, &i.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create order invoice: %w", err)
	}
	return i, nil
}

func (r *Repository) CreateScheduledOrder(ctx context.Context, so *order_domain.ScheduledOrder) (*order_domain.ScheduledOrder, error) {
	query := `
		INSERT INTO scheduled_orders (
			customer_id, restaurant_id, items, fulfillment_type, scheduled_at,
			delivery_address_id, special_instructions, status, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	itemsJSON, _ := json.Marshal(so.Items)
	err := r.db.QueryRow(ctx, query,
		so.CustomerID, so.RestaurantID, itemsJSON, so.FulfillmentType, so.ScheduledAt,
		so.DeliveryAddressID, so.SpecialInstructions, so.Status,
	).Scan(&so.ID, &so.CreatedAt, &so.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create scheduled order: %w", err)
	}
	return so, nil
}

func (r *Repository) GetScheduledOrder(ctx context.Context, id uuid.UUID) (*order_domain.ScheduledOrder, error) {
	query := `SELECT * FROM scheduled_orders WHERE id = $1`
	var so order_domain.ScheduledOrder
	var itemsJSON []byte
	err := r.db.QueryRow(ctx, query, id).Scan(
		&so.ID, &so.CustomerID, &so.RestaurantID, &itemsJSON, &so.FulfillmentType,
		&so.ScheduledAt, &so.DeliveryAddressID, &so.SpecialInstructions, &so.Status,
		&so.CreatedAt, &so.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	json.Unmarshal(itemsJSON, &so.Items)
	return &so, nil
}

func (r *Repository) UpdateScheduledOrder(ctx context.Context, so *order_domain.ScheduledOrder) error {
	query := `
		UPDATE scheduled_orders SET
			items = $2, fulfillment_type = $3, scheduled_at = $4,
			delivery_address_id = $5, special_instructions = $6, status = $7, updated_at = NOW()
		WHERE id = $1
	`
	itemsJSON, _ := json.Marshal(so.Items)
	_, err := r.db.Exec(ctx, query, so.ID, itemsJSON, so.FulfillmentType, so.ScheduledAt,
		so.DeliveryAddressID, so.SpecialInstructions, so.Status)
	return err
}

func (r *Repository) ListScheduledOrders(ctx context.Context, customerID int64) ([]*order_domain.ScheduledOrder, error) {
	query := `SELECT * FROM scheduled_orders WHERE customer_id = $1 ORDER BY scheduled_at ASC`
	rows, err := r.db.Query(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*order_domain.ScheduledOrder
	for rows.Next() {
		var so order_domain.ScheduledOrder
		var itemsJSON []byte
		err := rows.Scan(
			&so.ID, &so.CustomerID, &so.RestaurantID, &itemsJSON, &so.FulfillmentType,
			&so.ScheduledAt, &so.DeliveryAddressID, &so.SpecialInstructions, &so.Status,
			&so.CreatedAt, &so.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		json.Unmarshal(itemsJSON, &so.Items)
		orders = append(orders, &so)
	}
	return orders, rows.Err()
}

func (r *Repository) GetDueScheduledOrders(ctx context.Context) ([]*order_domain.ScheduledOrder, error) {
	query := `SELECT * FROM scheduled_orders WHERE status = 'PENDING' AND scheduled_at <= NOW() ORDER BY scheduled_at ASC`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*order_domain.ScheduledOrder
	for rows.Next() {
		var so order_domain.ScheduledOrder
		var itemsJSON []byte
		err := rows.Scan(
			&so.ID, &so.CustomerID, &so.RestaurantID, &itemsJSON, &so.FulfillmentType,
			&so.ScheduledAt, &so.DeliveryAddressID, &so.SpecialInstructions, &so.Status,
			&so.CreatedAt, &so.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		json.Unmarshal(itemsJSON, &so.Items)
		orders = append(orders, &so)
	}
	return orders, rows.Err()
}

func (r *Repository) CreateCoupon(ctx context.Context, c *order_domain.Coupon) (*order_domain.Coupon, error) {
	query := `
		INSERT INTO coupons (
			code, description, discount_type, discount_value,
			minimum_order_amount, maximum_discount_amount,
			usage_limit, per_user_limit, valid_from, valid_until,
			active, restaurant_id, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW())
		RETURNING id, created_at
	`
	err := r.db.QueryRow(ctx, query,
		c.Code, c.Description, c.DiscountType, c.DiscountValue,
		c.MinimumOrderAmount, c.MaximumDiscountAmount,
		c.UsageLimit, c.PerUserLimit, c.ValidFrom, c.ValidUntil,
		c.Active,
	).Scan(&c.ID, &c.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("create coupon: %w", err)
	}

	return c, nil
}

func (r *Repository) GetCouponByCode(ctx context.Context, code string) (*order_domain.Coupon, error) {
	query := `SELECT * FROM coupons WHERE code = $1`
	var c order_domain.Coupon
	err := r.db.QueryRow(ctx, query, code).Scan(
		&c.ID, &c.Code, &c.Description, &c.DiscountType, &c.DiscountValue,
		&c.MinimumOrderAmount, &c.MaximumDiscountAmount,
		&c.UsageLimit, &c.UsedCount, &c.PerUserLimit,
		&c.ValidFrom, &c.ValidUntil, &c.Active,
		&c.RestaurantID, &c.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &c, nil
}

func (r *Repository) UseCoupon(ctx context.Context, couponID, customerID int64, orderID *int64) error {
	query := `
		INSERT INTO coupon_usages (coupon_id, customer_id, order_id, used_at)
		VALUES ($1, $2, $3, NOW())
	`
	_, err := r.db.Exec(ctx, query, couponID, customerID, orderID)
	return err
}

func (r *Repository) UpdateCoupon(ctx context.Context, c *order_domain.Coupon) error {
	query := `
		UPDATE coupons SET
			description = $2, discount_type = $3, discount_value = $4,
			minimum_order_amount = $5, maximum_discount_amount = $6,
			usage_limit = $7, used_count = $7, per_user_limit = $8,
			valid_from = $9, valid_until = $10, active = $11, updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query,
		c.ID, c.Description, c.DiscountType, c.DiscountValue,
		c.MinimumOrderAmount, c.MaximumDiscountAmount,
		c.UsageLimit, c.UsedCount, c.PerUserLimit,
		c.ValidFrom, c.ValidUntil, c.Active,
	)
	return err
}

func (r *Repository) DeleteCoupon(ctx context.Context, id int64) error {
	query := `DELETE FROM coupons WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *Repository) ListCoupons(ctx context.Context, filter order_domain.CouponFilter) ([]*order_domain.Coupon, int64, error) {
	query := `SELECT * FROM coupons WHERE 1=1`
	args := []interface{}{}

	if filter.RestaurantID != nil {
		args = append(args, *filter.RestaurantID)
	}
	if filter.Active != nil {
		args = append(args, *filter.Active)
	}
	if filter.Code != nil {
		args = append(args, *filter.Code)
	}

	if len(args) > 0 {
		for i := range args {
			if i > 0 {
				query += " AND "
			}
			query += fmt.Sprintf("column%d = $%d", i+1, len(args))
		}
	}

	query += " ORDER BY created_at DESC LIMIT $1 OFFSET $2"
	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var coupons []*order_domain.Coupon
	for rows.Next() {
		var c order_domain.Coupon
		err := rows.Scan(
			&c.ID, &c.Code, &c.Description, &c.DiscountType, &c.DiscountValue,
			&c.MinimumOrderAmount, &c.MaximumDiscountAmount,
			&c.UsageLimit, &c.UsedCount, &c.PerUserLimit,
			&c.ValidFrom, &c.ValidUntil, &c.Active,
			&c.RestaurantID, &c.CreatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		coupons = append(coupons, &c)
	}

	var total int64
	r.db.QueryRow(ctx, "SELECT COUNT(*) FROM coupons WHERE 1=1", args...).Scan(&total)

	return coupons, total, rows.Err()
}

func (r *Repository) GetOrderETA(ctx context.Context, orderID int64) (*order_domain.OrderETA, error) {
	query := `SELECT * FROM order_etas WHERE order_id = $1 ORDER BY created_at DESC LIMIT 1`
	var e order_domain.OrderETA
	err := r.db.QueryRow(ctx, query, orderID).Scan(
		&e.ID, &e.OrderID, &e.ETAMinutes, &e.ConfidenceLow, &e.ConfidenceHigh,
		&e.CalculatedAt, &e.Factors, &e.CreatedAt, &e.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *Repository) CreateOrderETA(ctx context.Context, e *order_domain.OrderETA) (*order_domain.OrderETA, error) {
	query := `
		INSERT INTO order_etas (id, order_id, eta_minutes, confidence_low, confidence_high, calculated_at, factors, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW())
		RETURNING id
	`
	err := r.db.QueryRow(ctx, query,
		e.ID, e.OrderID, e.ETAMinutes, e.ConfidenceLow, e.ConfidenceHigh,
		e.CalculatedAt, e.Factors,
	).Scan(&e.ID)
	if err != nil {
		return nil, fmt.Errorf("create order eta: %w", err)
	}
	return e, nil
}

func (r *Repository) CreateOrderETASnapshot(ctx context.Context, e *order_domain.OrderETASnapshot) (*order_domain.OrderETASnapshot, error) {
	query := `
		INSERT INTO order_eta_snapshots (
			order_id, eta_minutes, actual_minutes, eta_at, confidence_low_minutes,
			confidence_high_minutes, traffic_factor, surge_multiplier, factors_summary, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW())
		RETURNING id, created_at
	`
	err := r.db.QueryRow(ctx, query,
		e.OrderID, e.ETAMinutes, e.ActualMinutes, e.ETAAt,
		e.ConfidenceLowMinutes, e.ConfidenceHighMinutes, e.TrafficFactor,
		e.SurgeMultiplier, e.FactorsSummary,
	).Scan(&e.ID, &e.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create order eta snapshot: %w", err)
	}
	return e, nil
}

func (r *Repository) GetOrderETASnapshots(ctx context.Context, orderID int64) ([]*order_domain.OrderETASnapshot, error) {
	query := `SELECT * FROM order_eta_snapshots WHERE order_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var snapshots []*order_domain.OrderETASnapshot
	for rows.Next() {
		var e order_domain.OrderETASnapshot
		err := rows.Scan(
			&e.ID, &e.OrderID, &e.ETAMinutes, &e.ActualMinutes, &e.CreatedAt,
			&e.ETAAt, &e.ConfidenceLowMinutes, &e.ConfidenceHighMinutes,
			&e.TrafficFactor, &e.SurgeMultiplier, &e.FactorsSummary,
		)
		if err != nil {
			return nil, err
		}
		snapshots = append(snapshots, &e)
	}
	return snapshots, rows.Err()
}

func (r *Repository) CreateCart(ctx context.Context, c *order_domain.Cart) (*order_domain.Cart, error) {
	query := `
		INSERT INTO carts (customer_id, status, created_at, updated_at)
		VALUES ($1, $2, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query, c.CustomerID, c.Status).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create cart: %w", err)
	}
	return c, nil
}

func (r *Repository) GetCart(ctx context.Context, customerID int64) (*order_domain.Cart, error) {
	query := `SELECT * FROM carts WHERE customer_id = $1 AND status = 'ACTIVE'`
	var c order_domain.Cart
	err := r.db.QueryRow(ctx, query, customerID).Scan(
		&c.ID, &c.CustomerID, &c.Status, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *Repository) UpdateCart(ctx context.Context, c *order_domain.Cart) error {
	query := `UPDATE carts SET status = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, c.ID, c.Status)
	return err
}

func (r *Repository) CreateCartItem(ctx context.Context, item *order_domain.CartItem) (*order_domain.CartItem, error) {
	query := `
		INSERT INTO cart_items (cart_id, menu_item_id, item_name, unit_price, quantity, special_instructions, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW())
		RETURNING id, created_at
	`
	err := r.db.QueryRow(ctx, query,
		item.CartID, item.MenuItemID, item.ItemName, item.UnitPrice, item.Quantity, item.SpecialInstructions,
	).Scan(&item.ID, &item.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create cart item: %w", err)
	}
	return item, nil
}

func (r *Repository) GetCartItems(ctx context.Context, cartID int64) ([]*order_domain.CartItem, error) {
	query := `SELECT * FROM cart_items WHERE cart_id = $1`
	rows, err := r.db.Query(ctx, query, cartID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*order_domain.CartItem
	for rows.Next() {
		var item order_domain.CartItem
		err := rows.Scan(
			&item.ID, &item.CartID, &item.MenuItemID, &item.ItemName,
			&item.UnitPrice, &item.Quantity, &item.SpecialInstructions,
			&item.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		items = append(items, &item)
	}
	return items, rows.Err()
}

func (r *Repository) UpdateCartItem(ctx context.Context, item *order_domain.CartItem) error {
	query := `
		UPDATE cart_items SET
			quantity = $2,
			special_instructions = $3
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, item.ID, item.Quantity, item.SpecialInstructions)
	return err
}

func (r *Repository) DeleteCartItem(ctx context.Context, itemID int64) error {
	query := `DELETE FROM cart_items WHERE id = $1`
	_, err := r.db.Exec(ctx, query, itemID)
	return err
}

func (r *Repository) ClearCart(ctx context.Context, cartID int64) error {
	query := `DELETE FROM cart_items WHERE cart_id = $1`
	_, err := r.db.Exec(ctx, query, cartID)
	return err
}

func (r *Repository) CreateRestaurantSettlement(ctx context.Context, s *order_domain.RestaurantSettlement) (*order_domain.RestaurantSettlement, error) {
	query := `
		INSERT INTO restaurant_settlements (
			restaurant_id, period_start, period_end, total_orders, total_revenue,
			commission_rate, commission_amount, net_amount, status, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		s.RestaurantID, s.PeriodStart, s.PeriodEnd, s.TotalOrders, s.TotalRevenue,
		s.CommissionRate, s.CommissionAmt, s.NetAmount, s.Status,
	).Scan(&s.ID, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create restaurant settlement: %w", err)
	}
	return s, nil
}

func (r *Repository) GetRestaurantSettlements(ctx context.Context, filter order_domain.RestaurantSettlementFilter) ([]*order_domain.RestaurantSettlement, int64, error) {
	query := `SELECT * FROM restaurant_settlements WHERE 1=1`
	args := []interface{}{}

	if filter.RestaurantID != nil {
		args = append(args, *filter.RestaurantID)
	}
	if filter.Status != nil {
		args = append(args, *filter.Status)
	}
	if filter.PeriodStart != nil {
		args = append(args, *filter.PeriodStart)
	}
	if filter.PeriodEnd != nil {
		args = append(args, *filter.PeriodEnd)
	}

	if len(args) > 0 {
		for i := range args {
			if i > 0 {
				query += " AND "
			}
			query += fmt.Sprintf("column%d = $%d", i+1, len(args))
		}
	}

	query += " ORDER BY created_at DESC LIMIT $1 OFFSET $2"
	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var settlements []*order_domain.RestaurantSettlement
	for rows.Next() {
		var s order_domain.RestaurantSettlement
		err := rows.Scan(
			&s.ID, &s.RestaurantID, &s.PeriodStart, &s.PeriodEnd, &s.TotalOrders,
			&s.TotalRevenue, &s.CommissionRate, &s.CommissionAmt, &s.NetAmount,
			&s.Status, &s.CreatedAt, &s.UpdatedAt, &s.PaidAt,
		)
		if err != nil {
			return nil, 0, err
		}
		settlements = append(settlements, &s)
	}

	var total int64
	r.db.QueryRow(ctx, "SELECT COUNT(*) FROM restaurant_settlements WHERE 1=1", args...).Scan(&total)

	return settlements, total, rows.Err()
}

func (r *Repository) ProcessRestaurantSettlement(ctx context.Context, settlementID int64) error {
	query := `
		UPDATE restaurant_settlements SET
			status = 'PAID',
			paid_at = NOW(),
			updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, settlementID)
	return err
}

func (r *Repository) CreateRestaurantCommission(ctx context.Context, c *order_domain.RestaurantCommission) (*order_domain.RestaurantCommission, error) {
	query := `
		INSERT INTO restaurant_commissions (
			restaurant_id, order_id, commission_rate, commission_amount, status, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		c.RestaurantID, c.OrderID, c.CommissionRate, c.CommissionAmt, c.Status,
	).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create restaurant commission: %w", err)
	}
	return c, nil
}

func (r *Repository) ListRestaurantCommissions(ctx context.Context, filter order_domain.RestaurantCommissionFilter) ([]*order_domain.RestaurantCommission, int64, error) {
	query := `SELECT * FROM restaurant_commissions WHERE 1=1`
	args := []interface{}{}

	if filter.RestaurantID != nil {
		args = append(args, *filter.RestaurantID)
	}
	if filter.Status != nil {
		args = append(args, *filter.Status)
	}
	if filter.DateFrom != nil {
		args = append(args, *filter.DateFrom)
	}
	if filter.DateTo != nil {
		args = append(args, *filter.DateTo)
	}

	if len(args) > 0 {
		for i := range args {
			if i > 0 {
				query += " AND "
			}
			query += fmt.Sprintf("column%d = $%d", i+1, len(args))
		}
	}

	query += " ORDER BY created_at DESC LIMIT $1 OFFSET $2"
	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var commissions []*order_domain.RestaurantCommission
	for rows.Next() {
		var c order_domain.RestaurantCommission
		err := rows.Scan(
			&c.ID, &c.RestaurantID, &c.OrderID, &c.CommissionRate, &c.CommissionAmt,
			&c.Status, &c.CreatedAt, &c.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		commissions = append(commissions, &c)
	}

	var total int64
	r.db.QueryRow(ctx, "SELECT COUNT(*) FROM restaurant_commissions WHERE 1=1", args...).Scan(&total)

	return commissions, total, rows.Err()
}

func (r *Repository) GetRestaurantCommission(ctx context.Context, id int64) (*order_domain.RestaurantCommission, error) {
	query := `SELECT * FROM restaurant_commissions WHERE id = $1`
	var c order_domain.RestaurantCommission
	err := r.db.QueryRow(ctx, query, id).Scan(
		&c.ID, &c.RestaurantID, &c.OrderID, &c.CommissionRate, &c.CommissionAmt,
		&c.Status, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *Repository) UpdateRestaurantCommission(ctx context.Context, c *order_domain.RestaurantCommission) error {
	query := `
		UPDATE restaurant_commissions SET
			commission_rate = $2,
			commission_amount = $3,
			status = $4,
			updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, c.ID, c.CommissionRate, c.CommissionAmt, c.Status)
	return err
}

func (r *Repository) DeleteRestaurantCommission(ctx context.Context, id int64) error {
	query := `DELETE FROM restaurant_commissions WHERE id = $1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}

func (r *Repository) GetCouponUsages(ctx context.Context, couponID int64) ([]*order_domain.CouponUsage, error) {
	query := `SELECT * FROM coupon_usages WHERE coupon_id = $1 ORDER BY used_at DESC`
	rows, err := r.db.Query(ctx, query, couponID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var usages []*order_domain.CouponUsage
	for rows.Next() {
		var u order_domain.CouponUsage
		err := rows.Scan(
			&u.ID, &u.CouponID, &u.CustomerID, &u.OrderID, &u.UsedAt,
		)
		if err != nil {
			return nil, err
		}
		usages = append(usages, &u)
	}
	return usages, rows.Err()
}

func (r *Repository) GetCouponUsageCount(ctx context.Context, couponID int64) (int64, error) {
	query := `SELECT COUNT(*) FROM coupon_usages WHERE coupon_id = $1`
	var count int64
	err := r.db.QueryRow(ctx, query, couponID).Scan(&count)
	return count, err
}

func (r *Repository) GetCouponUsage(ctx context.Context, couponID, customerID int64) (*order_domain.CouponUsage, error) {
	query := `SELECT * FROM coupon_usages WHERE coupon_id = $1 AND customer_id = $2 ORDER BY used_at DESC LIMIT 1`
	var u order_domain.CouponUsage
	err := r.db.QueryRow(ctx, query, couponID, customerID).Scan(
		&u.ID, &u.CouponID, &u.CustomerID, &u.OrderID, &u.UsedAt,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repository) GetNextDelivery(ctx context.Context, planID int64) (*order_domain.SubscriptionDelivery, error) {
	query := `SELECT * FROM subscription_deliveries WHERE subscription_plan_id = $1 AND status = 'PENDING' ORDER BY scheduled_date ASC LIMIT 1`
	var d order_domain.SubscriptionDelivery
	err := r.db.QueryRow(ctx, query, planID).Scan(
		&d.ID, &d.SubscriptionPlanID, &d.OrderID, &d.ScheduledDate, &d.Status,
	)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *Repository) GetDueDeliveries(ctx context.Context) ([]*order_domain.SubscriptionDelivery, error) {
	query := `SELECT * FROM subscription_deliveries WHERE status = 'PENDING' AND scheduled_date <= NOW() ORDER BY scheduled_date ASC`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var deliveries []*order_domain.SubscriptionDelivery
	for rows.Next() {
		var d order_domain.SubscriptionDelivery
		err := rows.Scan(
			&d.ID, &d.SubscriptionPlanID, &d.OrderID, &d.ScheduledDate, &d.Status,
		)
		if err != nil {
			return nil, err
		}
		deliveries = append(deliveries, &d)
	}
	return deliveries, rows.Err()
}

func (r *Repository) GetCartItemCustomizations(ctx context.Context, cartItemID int64) ([]*order_domain.CartItemCustomization, error) {
	query := `SELECT * FROM cart_item_customizations WHERE cart_item_id = $1`
	rows, err := r.db.Query(ctx, query, cartItemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var customizations []*order_domain.CartItemCustomization
	for rows.Next() {
		var c order_domain.CartItemCustomization
		err := rows.Scan(
			&c.ID, &c.CartItemID, &c.CustomizationChoiceID, &c.AdditionalPrice,
		)
		if err != nil {
			return nil, err
		}
		customizations = append(customizations, &c)
	}
	return customizations, rows.Err()
}


func (r *Repository) GetGiftCardByCode(ctx context.Context, code string) (*order_domain.GiftCard, error) {
	query := `SELECT * FROM gift_cards WHERE code = $1`
	var g order_domain.GiftCard
	err := r.db.QueryRow(ctx, query, code).Scan(
		&g.ID, &g.Code, &g.Balance, &g.Status, &g.CreatedAt, &g.UpdatedAt, &g.ExpiresAt,
		&g.Amount, &g.PurchasedBy, &g.RecipientEmail, &g.RecipientName, &g.Message, &g.RedeemedBy, &g.RedeemedAt,
	)
	if err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *Repository) CreateGiftCard(ctx context.Context, g *order_domain.GiftCard) (*order_domain.GiftCard, error) {
	query := `
		INSERT INTO gift_cards (code, balance, status, created_at, updated_at, expires_at, amount, purchased_by, recipient_email, recipient_name, message)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		g.Code, g.Balance, g.Status, g.CreatedAt, g.UpdatedAt, g.ExpiresAt,
		g.Amount, g.PurchasedBy, g.RecipientEmail, g.RecipientName, g.Message,
	).Scan(&g.ID, &g.CreatedAt, &g.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return g, nil
}

func (r *Repository) RedeemGiftCard(ctx context.Context, code string, customerID int64) (*order_domain.GiftCard, error) {
	query := `
		UPDATE gift_cards SET
			status = 'REDEEMED',
			redeemed_by = $2,
			redeemed_at = NOW()
		WHERE code = $1 AND status = 'ACTIVE'
		RETURNING id, code, balance, status, created_at, expires_at, amount, purchased_by, recipient_email, recipient_name, message, redeemed_by, redeemed_at
	`
	var g order_domain.GiftCard
	err := r.db.QueryRow(ctx, query, code, customerID).Scan(
		&g.ID, &g.Code, &g.Balance, &g.Status, &g.CreatedAt, &g.ExpiresAt,
		&g.Amount, &g.PurchasedBy, &g.RecipientEmail, &g.RecipientName, &g.Message, &g.RedeemedBy, &g.RedeemedAt,
	)
	if err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *Repository) CreateGiftOrder(ctx context.Context, g *order_domain.GiftOrder) (*order_domain.GiftOrder, error) {
	query := `
		INSERT INTO gift_orders (order_id, sender_user_id, recipient_name, recipient_phone, recipient_address_id, message, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		g.OrderID, g.SenderUserID, g.RecipientName, g.RecipientPhone, g.RecipientAddressID, g.Message,
	).Scan(&g.ID, &g.CreatedAt, &g.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create gift order: %w", err)
	}
	return g, nil
}

func (r *Repository) GetGiftOrder(ctx context.Context, id int64) (*order_domain.GiftOrder, error) {
	query := `SELECT * FROM gift_orders WHERE id = $1`
	var g order_domain.GiftOrder
	err := r.db.QueryRow(ctx, query, id).Scan(
		&g.ID, &g.OrderID, &g.SenderUserID, &g.RecipientName, &g.RecipientPhone,
		&g.RecipientAddressID, &g.Message, &g.CreatedAt, &g.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *Repository) UpdateGiftOrder(ctx context.Context, g *order_domain.GiftOrder) error {
	query := `
		UPDATE gift_orders SET
			recipient_name = $2, recipient_phone = $3, recipient_address_id = $4,
			message = $5, updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, g.ID, g.RecipientName, g.RecipientPhone,
		g.RecipientAddressID, g.Message)
	return err
}

func (r *Repository) ListGiftOrders(ctx context.Context, customerID int64) ([]*order_domain.GiftOrder, error) {
	query := `SELECT * FROM gift_orders WHERE sender_user_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []*order_domain.GiftOrder
	for rows.Next() {
		var g order_domain.GiftOrder
		err := rows.Scan(
			&g.ID, &g.OrderID, &g.SenderUserID, &g.RecipientName, &g.RecipientPhone,
			&g.RecipientAddressID, &g.Message, &g.CreatedAt, &g.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		orders = append(orders, &g)
	}
	return orders, rows.Err()
}

func (r *Repository) CreateGroupOrder(ctx context.Context, g *order_domain.GroupOrder) (*order_domain.GroupOrder, error) {
	query := `
		INSERT INTO group_orders (restaurant_id, host_user_id, status, title, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(ctx, query,
		g.RestaurantID, g.HostUserID, g.Status, g.Title,
	).Scan(&g.ID, &g.CreatedAt, &g.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create group order: %w", err)
	}
	return g, nil
}

func (r *Repository) GetGroupOrder(ctx context.Context, id int64) (*order_domain.GroupOrder, error) {
	query := `SELECT * FROM group_orders WHERE id = $1`
	var g order_domain.GroupOrder
	err := r.db.QueryRow(ctx, query, id).Scan(
		&g.ID, &g.RestaurantID, &g.HostUserID, &g.Status, &g.CreatedAt, &g.UpdatedAt, &g.Title, &g.PlacedAt,
	)
	if err != nil {
		return nil, err
	}
	return &g, nil
}

func (r *Repository) UpdateGroupOrder(ctx context.Context, g *order_domain.GroupOrder) error {
	query := `
		UPDATE group_orders SET
			status = $2,
			updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, g.ID, g.Status)
	return err
}

func (r *Repository) CreateGroupOrderMember(ctx context.Context, m *order_domain.GroupOrderMember) (*order_domain.GroupOrderMember, error) {
	query := `
		INSERT INTO group_order_members (group_order_id, customer_id, status, invite_phone, amount_contribution, paid, joined_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
		RETURNING id, created_at
	`
	err := r.db.QueryRow(ctx, query,
		m.GroupOrderID, m.CustomerID, m.Status, m.InvitePhone, m.AmountContribution, m.Paid, m.JoinedAt,
	).Scan(&m.ID, &m.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create group order member: %w", err)
	}
	return m, nil
}

func (r *Repository) GetGroupOrderMembers(ctx context.Context, groupOrderID int64) ([]*order_domain.GroupOrderMember, error) {
	query := `SELECT * FROM group_order_members WHERE group_order_id = $1`
	rows, err := r.db.Query(ctx, query, groupOrderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []*order_domain.GroupOrderMember
	for rows.Next() {
		var m order_domain.GroupOrderMember
		err := rows.Scan(
			&m.ID, &m.GroupOrderID, &m.CustomerID, &m.Status, &m.CreatedAt, &m.InvitePhone,
			&m.AmountContribution, &m.Paid, &m.JoinedAt,
		)
		if err != nil {
			return nil, err
		}
		members = append(members, &m)
	}
	return members, rows.Err()
}

func (r *Repository) UpdateGroupOrderMember(ctx context.Context, m *order_domain.GroupOrderMember) error {
	query := `
		UPDATE group_order_members SET
			status = $2,
			amount_contribution = $3,
			paid = $4,
			joined_at = $5
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, m.ID, m.Status, m.AmountContribution, m.Paid, m.JoinedAt)
	return err
}

func (r *Repository) GetGroupOrderMember(ctx context.Context, id int64) (*order_domain.GroupOrderMember, error) {
	query := `SELECT * FROM group_order_members WHERE id = $1`
	var m order_domain.GroupOrderMember
	err := r.db.QueryRow(ctx, query, id).Scan(
		&m.ID, &m.GroupOrderID, &m.CustomerID, &m.Status, &m.CreatedAt, &m.InvitePhone,
		&m.AmountContribution, &m.Paid, &m.JoinedAt,
	)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *Repository) PlaceGroupOrder(ctx context.Context, groupOrderID int64) error {
	query := `UPDATE group_orders SET status = 'PLACED', updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, groupOrderID)
	return err
}

func (r *Repository) CreateSubscriptionPlan(ctx context.Context, p *order_domain.SubscriptionPlan) (*order_domain.SubscriptionPlan, error) {
	query := `
		INSERT INTO subscription_plans (
			user_id, restaurant_id, title, items_json, weekday, delivery_time,
			delivery_address_id, payment_method, status, start_date, next_delivery_date, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW())
		RETURNING id, created_at
	`
	err := r.db.QueryRow(ctx, query,
		p.UserID, p.RestaurantID, p.Title, p.ItemsJSON, p.Weekday, p.DeliveryTime,
		p.DeliveryAddressID, p.PaymentMethod, p.Status, p.StartDate, p.NextDeliveryDate,
	).Scan(&p.ID, &p.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create subscription plan: %w", err)
	}
	return p, nil
}

func (r *Repository) ListSubscriptionPlans(ctx context.Context, userID int64) ([]*order_domain.SubscriptionPlan, error) {
	query := `SELECT * FROM subscription_plans WHERE user_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var plans []*order_domain.SubscriptionPlan
	for rows.Next() {
		var p order_domain.SubscriptionPlan
		err := rows.Scan(
			&p.ID, &p.UserID, &p.RestaurantID, &p.Title, &p.ItemsJSON, &p.Weekday,
			&p.DeliveryTime, &p.DeliveryAddressID, &p.PaymentMethod, &p.Status,
			&p.StartDate, &p.NextDeliveryDate, &p.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		plans = append(plans, &p)
	}
	return plans, rows.Err()
}

func (r *Repository) GetSubscriptionPlan(ctx context.Context, id int64) (*order_domain.SubscriptionPlan, error) {
	query := `SELECT * FROM subscription_plans WHERE id = $1`
	var p order_domain.SubscriptionPlan
	err := r.db.QueryRow(ctx, query, id).Scan(
		&p.ID, &p.UserID, &p.RestaurantID, &p.Title, &p.ItemsJSON, &p.Weekday,
		&p.DeliveryTime, &p.DeliveryAddressID, &p.PaymentMethod, &p.Status,
		&p.StartDate, &p.NextDeliveryDate, &p.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repository) UpdateSubscriptionPlan(ctx context.Context, p *order_domain.SubscriptionPlan) error {
	query := `
		UPDATE subscription_plans SET
			title = $2, items_json = $3, weekday = $4, delivery_time = $5,
			delivery_address_id = $6, payment_method = $7, status = $8,
			next_delivery_date = $9
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query,
		p.ID, p.Title, p.ItemsJSON, p.Weekday, p.DeliveryTime,
		p.DeliveryAddressID, p.PaymentMethod, p.Status, p.NextDeliveryDate,
	)
	return err
}

func (r *Repository) CreateSubscriptionDelivery(ctx context.Context, d *order_domain.SubscriptionDelivery) (*order_domain.SubscriptionDelivery, error) {
	query := `
		INSERT INTO subscription_deliveries (
			subscription_plan_id, order_id, scheduled_date, status, created_at
		) VALUES ($1, $2, $3, $4, NOW())
		RETURNING id
	`
	err := r.db.QueryRow(ctx, query,
		d.SubscriptionPlanID, d.OrderID, d.ScheduledDate, d.Status,
	).Scan(&d.ID)
	if err != nil {
		return nil, fmt.Errorf("create subscription delivery: %w", err)
	}
	return d, nil
}

func (r *Repository) GetSubscriptionDeliveries(ctx context.Context, planID int64) ([]*order_domain.SubscriptionDelivery, error) {
	query := `SELECT * FROM subscription_deliveries WHERE subscription_plan_id = $1 ORDER BY scheduled_date ASC`
	rows, err := r.db.Query(ctx, query, planID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var deliveries []*order_domain.SubscriptionDelivery
	for rows.Next() {
		var d order_domain.SubscriptionDelivery
		err := rows.Scan(
			&d.ID, &d.SubscriptionPlanID, &d.OrderID, &d.ScheduledDate, &d.Status,
		)
		if err != nil {
			return nil, err
		}
		deliveries = append(deliveries, &d)
	}
	return deliveries, rows.Err()
}

func (r *Repository) UpdateSubscriptionDelivery(ctx context.Context, d *order_domain.SubscriptionDelivery) error {
	query := `
		UPDATE subscription_deliveries SET
			order_id = $2, scheduled_date = $3, status = $4
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query, d.ID, d.OrderID, d.ScheduledDate, d.Status)
	return err
}

func (r *Repository) GetDeliveryProofByOrderID(ctx context.Context, orderID int64) (*order_domain.OrderDeliveryProof, error) {
	query := `SELECT * FROM order_delivery_proofs WHERE order_id = $1 ORDER BY created_at DESC LIMIT 1`
	var dp order_domain.OrderDeliveryProof
	err := r.db.QueryRow(ctx, query, orderID).Scan(
		&dp.ID, &dp.OrderID, &dp.AgentID, &dp.ProofType, &dp.Status,
		&dp.OTPCodeHash, &dp.OTPIssuedAt, &dp.OTPExpiresAt, &dp.OTPAttempts,
		&dp.VerifiedAt, &dp.PhotoStorageKey, &dp.PhotoUploadedAt, &dp.RecipientName,
		&dp.CaptureLatitude, &dp.CaptureLongitude, &dp.Notes, &dp.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &dp, nil
}

func (r *Repository) GetOrderDeliveryProofs(ctx context.Context, orderID int64) ([]*order_domain.OrderDeliveryProof, error) {
	query := `SELECT * FROM order_delivery_proofs WHERE order_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var proofs []*order_domain.OrderDeliveryProof
	for rows.Next() {
		var dp order_domain.OrderDeliveryProof
		err := rows.Scan(
			&dp.ID, &dp.OrderID, &dp.AgentID, &dp.ProofType, &dp.Status,
			&dp.OTPCodeHash, &dp.OTPIssuedAt, &dp.OTPExpiresAt, &dp.OTPAttempts,
			&dp.VerifiedAt, &dp.PhotoStorageKey, &dp.PhotoUploadedAt, &dp.RecipientName,
			&dp.CaptureLatitude, &dp.CaptureLongitude, &dp.Notes, &dp.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		proofs = append(proofs, &dp)
	}
	return proofs, rows.Err()
}

func (r *Repository) GetOrderInvoice(ctx context.Context, orderID int64) (*order_domain.OrderInvoice, error) {
	query := `SELECT * FROM order_invoices WHERE order_id = $1 ORDER BY created_at DESC LIMIT 1`
	var i order_domain.OrderInvoice
	err := r.db.QueryRow(ctx, query, orderID).Scan(
		&i.ID, &i.OrderID, &i.InvoiceNumber, &i.GSTAmount, &i.Total,
		&i.Subtotal, &i.DeliveryFee, &i.TaxAmount, &i.CGSTAmount, &i.SGSTAmount,
		&i.DiscountAmount, &i.TotalAmount, &i.RestaurantGSTIN, &i.IssuedAt,
		&i.PDFStorageKey, &i.PDFGeneratedAt, &i.EmailedAt, &i.EmailRecipient,
		&i.EmailAttempts, &i.CreatedAt, &i.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &i, nil
}

func (r *Repository) ListGiftCards(ctx context.Context, customerID int64) ([]*order_domain.GiftCard, error) {
	query := `SELECT * FROM gift_cards WHERE purchased_by = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []*order_domain.GiftCard
	for rows.Next() {
		var g order_domain.GiftCard
		err := rows.Scan(
			&g.ID, &g.Code, &g.Balance, &g.Status, &g.CreatedAt, &g.ExpiresAt,
			&g.Amount, &g.PurchasedBy, &g.RecipientEmail, &g.RecipientName, &g.Message,
			&g.RedeemedBy, &g.RedeemedAt,
		)
		if err != nil {
			return nil, err
		}
		cards = append(cards, &g)
	}
	return cards, rows.Err()
}

func (r *Repository) UpdateOrderDeliveryProof(ctx context.Context, proof *order_domain.OrderDeliveryProof) error {
	query := `
		UPDATE order_delivery_proofs SET
			agent_id = $2, proof_type = $3, status = $4, otp_code_hash = $5,
			otp_issued_at = $6, otp_expires_at = $7, otp_attempts = $8,
			verified_at = $9, photo_storage_key = $10, photo_uploaded_at = $11,
			recipient_name = $12, capture_latitude = $13, capture_longitude = $14,
			notes = $15, updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, query,
		proof.ID, proof.AgentID, proof.ProofType, proof.Status, proof.OTPCodeHash,
		proof.OTPIssuedAt, proof.OTPExpiresAt, proof.OTPAttempts,
		proof.VerifiedAt, proof.PhotoStorageKey, proof.PhotoUploadedAt,
		proof.RecipientName, proof.CaptureLatitude, proof.CaptureLongitude,
		proof.Notes,
	)
	return err
}

