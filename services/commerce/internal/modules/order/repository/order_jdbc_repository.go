package repository

import (
	"context"
	"fmt"
	
	"github.com/bhukkad/commerce/internal/infrastructure/database"
	"github.com/bhukkad/commerce/internal/modules/order/entity"
	"github.com/bhukkad/commerce/pkg/pagination"
	"github.com/jackc/pgx/v5"
)

type OrderJDBCRepository struct {
	client *database.SQLClient
}

func NewOrderJDBCRepository(client *database.SQLClient) *OrderJDBCRepository {
	return &OrderJDBCRepository{client: client}
}

func (r *OrderJDBCRepository) CreateOrder(ctx context.Context, order *entity.Order) (*entity.Order, error) {
	query := `
		INSERT INTO orders (customer_id, restaurant_id, status, total_amount, currency, order_number, subtotal, delivery_fee, tax_amount, discount_amount, loyalty_points_redeemed, tip_amount, delivery_address_id, special_instructions, estimated_delivery_time, scheduled_at, live_eta_minutes, live_eta_at, wallet_amount_used, fulfillment_type, device_id, guest_phone, gift_message, recipient_name, recipient_phone, cancellation_reason, cancelled_by, coupon_id, version)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25, $26, $27, $28, $29)
		RETURNING id, created_at, updated_at
	`
	err := r.client.QueryRow(ctx, query,
		order.CustomerID, order.RestaurantID, order.Status, order.TotalAmount, order.Currency, order.OrderNumber,
		order.Subtotal, order.DeliveryFee, order.TaxAmount, order.DiscountAmount, order.LoyaltyPointsRedeemed,
		order.TipAmount, order.DeliveryAddressID, order.SpecialInstructions, order.EstimatedDeliveryTime,
		order.ScheduledAt, order.LiveETAMinutes, order.LiveETAAt, order.WalletAmountUsed,
	).Scan(&order.ID, &order.CreatedAt, &order.UpdatedAt)
	return order, err
}

func (r *OrderJDBCRepository) GetOrderByID(ctx context.Context, id int64) (*entity.Order, error) {
	query := `SELECT id, customer_id, restaurant_id, status, total_amount, currency, order_number, subtotal, delivery_fee, tax_amount, discount_amount, loyalty_points_redeemed, tip_amount, delivery_address_id, special_instructions, estimated_delivery_time, scheduled_at, live_eta_minutes, live_eta_at, wallet_amount_used, fulfillment_type, device_id, guest_phone, gift_message, recipient_name, recipient_phone, cancellation_reason, cancelled_by, coupon_id, version, created_at, updated_at FROM orders WHERE id = $1 AND deleted_at IS NULL`
	return r.scanOrder(r.client.QueryRow(ctx, query, id))
}

func (r *OrderJDBCRepository) GetOrderByNumber(ctx context.Context, orderNumber string) (*entity.Order, error) {
	query := `SELECT id, customer_id, restaurant_id, status, total_amount, currency, order_number, subtotal, delivery_fee, tax_amount, discount_amount, loyalty_points_redeemed, tip_amount, delivery_address_id, special_instructions, estimated_delivery_time, scheduled_at, live_eta_minutes, live_eta_at, wallet_amount_used, fulfillment_type, device_id, guest_phone, gift_message, recipient_name, recipient_phone, cancellation_reason, cancelled_by, coupon_id, version, created_at, updated_at FROM orders WHERE order_number = $1 AND deleted_at IS NULL`
	return r.scanOrder(r.client.QueryRow(ctx, query, orderNumber))
}

func (r *OrderJDBCRepository) UpdateOrder(ctx context.Context, order *entity.Order) error {
	query := `
		UPDATE orders SET customer_id = $2, restaurant_id = $3, status = $4, total_amount = $5, currency = $6, order_number = $7, subtotal = $8, delivery_fee = $9, tax_amount = $10, discount_amount = $11, loyalty_points_redeemed = $12, tip_amount = $13, delivery_address_id = $14, special_instructions = $15, estimated_delivery_time = $16, scheduled_at = $17, live_eta_minutes = $18, live_eta_at = $19, wallet_amount_used = $20, fulfillment_type = $21, device_id = $22, guest_phone = $23, gift_message = $24, recipient_name = $25, recipient_phone = $26, cancellation_reason = $28, cancelled_by = $29, coupon_id = $29, version = $30, updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.client.Exec(ctx, query,
		order.ID, order.CustomerID, order.RestaurantID, order.Status, order.TotalAmount, order.Currency,
		order.OrderNumber, order.Subtotal, order.DeliveryFee, order.TaxAmount, order.DiscountAmount,
		order.LoyaltyPointsRedeemed, order.TipAmount, order.DeliveryAddressID, order.SpecialInstructions,
		order.EstimatedDeliveryTime, order.ScheduledAt, order.LiveETAMinutes, order.LiveETAAt,
		order.WalletAmountUsed, order.FulfillmentType, order.DeviceID, order.GuestPhone,
		order.GiftMessage, order.RecipientName, order.RecipientPhone, order.CancellationReason,
		order.CancelledBy, order.CouponID, order.Version,
	)
	return err
}

func (r *OrderJDBCRepository) DeleteOrder(ctx context.Context, id int64) error {
	query := `UPDATE orders SET deleted_at = NOW() WHERE id = $1`
	_, err := r.client.Exec(ctx, query, id)
	return err
}

func (r *OrderJDBCRepository) ListOrders(ctx context.Context, filter OrderFilter) ([]*entity.Order, pagination.PageResponse, error) {
	whereClause := "WHERE deleted_at IS NULL"
	args := []interface{}{}
	argIndex := 1

	if filter.CustomerID != nil {
		whereClause += fmt.Sprintf(" AND customer_id = $%d", argIndex)
		args = append(args, *filter.CustomerID)
		argIndex++
	}
	if filter.RestaurantID != nil {
		whereClause += fmt.Sprintf(" AND restaurant_id = $%d", argIndex)
		args = append(args, *filter.RestaurantID)
		argIndex++
	}
	if filter.Status != nil {
		whereClause += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, *filter.Status)
		argIndex++
	}
	if filter.From != nil {
		whereClause += fmt.Sprintf(" AND created_at >= $%d", argIndex)
		args = append(args, *filter.From)
		argIndex++
	}
	if filter.To != nil {
		whereClause += fmt.Sprintf(" AND created_at <= $%d", argIndex)
		args = append(args, *filter.To)
		argIndex++
	}

	countQuery := "SELECT COUNT(*) FROM orders " + whereClause
	var total int64
	if err := r.client.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, pagination.PageResponse{}, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	size := filter.Size
	if size < 1 || size > 100 {
		size = 20
	}
	offset := (page - 1) * size

	selectQuery := fmt.Sprintf(`
		SELECT id, customer_id, restaurant_id, status, total_amount, currency, order_number, subtotal, delivery_fee, tax_amount, discount_amount, loyalty_points_redeemed, tip_amount, delivery_address_id, special_instructions, estimated_delivery_time, scheduled_at, live_eta_minutes, live_eta_at, wallet_amount_used, fulfillment_type, device_id, guest_phone, gift_message, recipient_name, recipient_phone, cancellation_reason, cancelled_by, coupon_id, version, created_at, updated_at
		FROM orders %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)
	args = append(args, size, offset)

	rows, err := r.client.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, pagination.PageResponse{}, err
	}
	defer rows.Close()

	var orders []*entity.Order
	for rows.Next() {
		order, err := r.scanOrder(rows)
		if err != nil {
			return nil, pagination.PageResponse{}, err
		}
		orders = append(orders, order)
	}

	pageResp := pagination.NewPageResponse(page, size, total)
	return orders, pageResp, nil
}

func (r *OrderJDBCRepository) scanOrder(scanner interface{ Scan(...interface{}) error }) (*entity.Order, error) {
	var order entity.Order
	err := scanner.Scan(
		&order.ID, &order.CustomerID, &order.RestaurantID, &order.Status, &order.TotalAmount,
		&order.Currency, &order.OrderNumber, &order.Subtotal, &order.DeliveryFee, &order.TaxAmount,
		&order.DiscountAmount, &order.LoyaltyPointsRedeemed, &order.TipAmount, &order.DeliveryAddressID,
		&order.SpecialInstructions, order.EstimatedDeliveryTime, order.ScheduledAt, order.LiveETAMinutes,
		order.LiveETAAt, order.WalletAmountUsed, order.FulfillmentType, order.DeviceID,
		order.GuestPhone, order.GiftMessage, order.RecipientName, order.RecipientPhone,
		order.CancellationReason, order.CancelledBy, order.CouponID, order.Version,
		order.CreatedAt, order.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &order, err
}

// CreateOrderItems creates order items in bulk.
func (r *OrderJDBCRepository) CreateOrderItems(ctx context.Context, items []*entity.OrderItem) error {
	query := `INSERT INTO order_items (order_id, menu_item_id, item_name, unit_price, quantity, special_instructions) VALUES ($1, $2, $3, $4, $5, $6)`
	for _, item := range items {
		if _, err := r.client.Exec(ctx, query, item.OrderID, item.MenuItemID, item.ItemName, item.UnitPrice, item.Quantity, item.SpecialInstructions); err != nil {
			return err
		}
	}
	return nil
}

// GetOrderItemsByOrderID retrieves order items by order ID.
func (r *OrderJDBCRepository) GetOrderItemsByOrderID(ctx context.Context, orderID int64) ([]*entity.OrderItem, error) {
	query := `SELECT id, order_id, menu_item_id, item_name, unit_price, quantity, special_instructions, created_at FROM order_items WHERE order_id = $1`
	rows, err := r.client.Query(ctx, query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*entity.OrderItem
	for rows.Next() {
		var item entity.OrderItem
		if err := rows.Scan(&item.ID, &item.OrderID, &item.MenuItemID, &item.ItemName, &item.UnitPrice, &item.Quantity, &item.SpecialInstructions, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, &item)
	}
	return items, nil
}

// CreateOrderItemCustomizations creates order item customizations in bulk.
func (r *OrderJDBCRepository) CreateOrderItemCustomizations(ctx context.Context, customizations []*entity.OrderItemCustomization) error {
	query := `INSERT INTO order_item_customizations (order_item_id, customization_choice_id, additional_price) VALUES ($1, $2, $3)`
	for _, c := range customizations {
		if _, err := r.client.Exec(ctx, query, c.OrderItemID, c.CustomizationChoiceID, c.AdditionalPrice); err != nil {
			return err
		}
	}
	return nil
}

// GetOrderItemCustomizationsByOrderItemID retrieves customizations by order item ID.
func (r *OrderJDBCRepository) GetOrderItemCustomizationsByOrderItemID(ctx context.Context, orderItemID int64) ([]*entity.OrderItemCustomization, error) {
	query := `SELECT id, order_item_id, customization_choice_id, additional_price FROM order_item_customizations WHERE order_item_id = $1`
	rows, err := r.client.Query(ctx, query, orderItemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var customizations []*entity.OrderItemCustomization
	for rows.Next() {
		var c entity.OrderItemCustomization
		if err := rows.Scan(&c.ID, &c.OrderItemID, &c.CustomizationChoiceID, &c.AdditionalPrice); err != nil {
			return nil, err
		}
		customizations = append(customizations, &c)
	}
	return customizations, nil
}

// CreateCoupon creates a new coupon.
func (r *OrderJDBCRepository) CreateCoupon(ctx context.Context, coupon *entity.Coupon) (*entity.Coupon, error) {
	query := `INSERT INTO coupons (code, description, discount_type, discount_value, minimum_order_amount, maximum_discount_amount, valid_from, valid_until, usage_limit, per_user_limit, active, restaurant_id) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) RETURNING id, created_at, updated_at`
	row := r.client.QueryRow(ctx, query,
		coupon.Code, coupon.Description, coupon.DiscountType, coupon.DiscountValue,
		coupon.MinimumOrderAmount, coupon.MaximumDiscountAmount, coupon.ValidFrom, coupon.ValidUntil,
		coupon.UsageLimit, coupon.PerUserLimit, coupon.Active, coupon.RestaurantID,
	)
	err := row.Scan(&coupon.ID, &coupon.CreatedAt, &coupon.UpdatedAt)
	return coupon, err
}

// GetCouponByID retrieves a coupon by ID.
func (r *OrderJDBCRepository) GetCouponByID(ctx context.Context, id int64) (*entity.Coupon, error) {
	query := `SELECT id, code, description, discount_type, discount_value, minimum_order_amount, maximum_discount_amount, valid_from, valid_until, usage_limit, per_user_limit, active, restaurant_id, created_at, updated_at FROM coupons WHERE id = $1 AND deleted_at IS NULL`
	var coupon entity.Coupon
	err := r.client.QueryRow(ctx, query, id).Scan(
		&coupon.ID, &coupon.Code, &coupon.Description, &coupon.DiscountType, &coupon.DiscountValue,
		&coupon.MinimumOrderAmount, &coupon.MaximumDiscountAmount, &coupon.ValidFrom, &coupon.ValidUntil,
		&coupon.UsageLimit, &coupon.PerUserLimit, &coupon.Active, &coupon.RestaurantID, &coupon.CreatedAt, &coupon.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &coupon, err
}

// GetCouponByCode retrieves a coupon by code.
func (r *OrderJDBCRepository) GetCouponByCode(ctx context.Context, code string) (*entity.Coupon, error) {
	query := `SELECT id, code, description, discount_type, discount_value, minimum_order_amount, maximum_discount_amount, valid_from, valid_until, usage_limit, per_user_limit, active, restaurant_id, created_at, updated_at FROM coupons WHERE code = $1 AND deleted_at IS NULL`
	var coupon entity.Coupon
	err := r.client.QueryRow(ctx, query, code).Scan(&coupon.ID, &coupon.Code, &coupon.Description, &coupon.DiscountType, &coupon.DiscountValue, &coupon.MinimumOrderAmount, &coupon.MaximumDiscountAmount, &coupon.ValidFrom, &coupon.ValidUntil, &coupon.UsageLimit, &coupon.PerUserLimit, &coupon.Active, &coupon.RestaurantID, &coupon.CreatedAt, &coupon.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return &coupon, err
}

// UpdateCoupon updates a coupon.
func (r *OrderJDBCRepository) UpdateCoupon(ctx context.Context, coupon *entity.Coupon) error {
	query := `UPDATE coupons SET code = $2, description = $3, discount_type = $4, discount_value = $5, minimum_order_amount = $6, maximum_discount_amount = $7, valid_from = $8, valid_until = $9, usage_limit = $10, per_user_limit = $11, active = $11, restaurant_id = $12, updated_at = NOW() WHERE id = $1`
	_, err := r.client.Exec(ctx, query,
		coupon.ID, coupon.Code, coupon.Description, coupon.DiscountType, coupon.DiscountValue,
		coupon.MinimumOrderAmount, coupon.MaximumDiscountAmount, coupon.ValidFrom, coupon.ValidUntil,
		coupon.UsageLimit, coupon.PerUserLimit, coupon.Active, coupon.RestaurantID,
	)
	return err
}

// DeleteCoupon deletes a coupon.
func (r *OrderJDBCRepository) DeleteCoupon(ctx context.Context, id int64) error {
	query := `UPDATE coupons SET deleted_at = NOW() WHERE id = $1`
	_, err := r.client.Exec(ctx, query, id)
	return err
}

// ListCoupons retrieves coupons with filtering and pagination.
func (r *OrderJDBCRepository) ListCoupons(ctx context.Context, filter CouponFilter) ([]*entity.Coupon, pagination.PageResponse, error) {
	whereClause := "WHERE deleted_at IS NULL"
	args := []interface{}{}
	argIndex := 1

	if filter.Code != nil {
		whereClause += fmt.Sprintf(" AND code = $%d", argIndex)
		args = append(args, *filter.Code)
		argIndex++
	}
	if filter.Active != nil {
		whereClause += " AND active = $" + string(rune(argIndex))
		args = append(args, *filter.Active)
		argIndex++
	}

	countQuery := "SELECT COUNT(*) FROM coupons " + whereClause
	var total int64
	if err := r.client.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, pagination.PageResponse{}, err
	}

	page := filter.Page
	if page < 1 {
		page = 1
	}
	size := filter.Size
	if size < 1 || size > 100 {
		size = 20
	}
	offset := (page - 1) * size

	selectQuery := fmt.Sprintf(`
		SELECT id, code, description, discount_type, discount_value, minimum_order_amount, maximum_discount_amount, valid_from, valid_until, usage_limit, per_user_limit, active, restaurant_id, created_at, updated_at
		FROM coupons %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)
	args = append(args, size, offset)

	rows, err := r.client.Query(ctx, selectQuery, args...)
	if err != nil {
		return nil, pagination.PageResponse{}, err
	}
	defer rows.Close()

	var coupons []*entity.Coupon
	for rows.Next() {
		var coupon entity.Coupon
		if err := rows.Scan(&coupon.ID, &coupon.Code, &coupon.Description, &coupon.DiscountType, &coupon.DiscountValue, &coupon.MinimumOrderAmount, &coupon.MaximumDiscountAmount, &coupon.ValidFrom, &coupon.ValidUntil, &coupon.UsageLimit, &coupon.PerUserLimit, &coupon.Active, &coupon.RestaurantID, &coupon.CreatedAt, &coupon.UpdatedAt); err != nil {
			return nil, pagination.PageResponse{}, err
		}
		coupons = append(coupons, &coupon)
	}

	pageResp := pagination.NewPageResponse(page, size, total)
	return coupons, pageResp, nil
}

// CreateCart creates a new cart.
func (r *OrderJDBCRepository) CreateCart(ctx context.Context, cart *entity.Cart) (*entity.Cart, error) {
	return nil, nil
}

// GetCartByID retrieves a cart by ID.
func (r *OrderJDBCRepository) GetCartByID(ctx context.Context, id int64) (*entity.Cart, error) {
	return nil, nil
}

// GetCartByCustomerID retrieves a cart by customer ID.
func (r *OrderJDBCRepository) GetCartByCustomerID(ctx context.Context, customerID int64) (*entity.Cart, error) {
	return nil, nil
}

// UpdateCart updates a cart.
func (r *OrderJDBCRepository) UpdateCart(ctx context.Context, cart *entity.Cart) error {
	return nil
}

// DeleteCart deletes a cart.
func (r *OrderJDBCRepository) DeleteCart(ctx context.Context, id int64) error {
	return nil
}

// CreateCartItems creates cart items in bulk.
func (r *OrderJDBCRepository) CreateCartItems(ctx context.Context, items []*entity.CartItem) error {
	query := `INSERT INTO cart_items (cart_id, menu_item_id, item_name, unit_price, quantity, special_instructions) VALUES ($1, $2, $3, $4, $5, $6)`
	for _, item := range items {
		if _, err := r.client.Exec(ctx, query, item.CartID, item.MenuItemID, item.ItemName, item.UnitPrice, item.Quantity, item.SpecialInstructions); err != nil {
			return err
		}
	}
	return nil
}

// GetCartItemsByCartID retrieves cart items by cart ID.
func (r *OrderJDBCRepository) GetCartItemsByCartID(ctx context.Context, cartID int64) ([]*entity.CartItem, error) {
	query := `SELECT id, cart_id, menu_item_id, item_name, unit_price, quantity, special_instructions, created_at FROM cart_items WHERE cart_id = $1`
	rows, err := r.client.Query(ctx, query, cartID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*entity.CartItem
	for rows.Next() {
		var item entity.CartItem
		if err := rows.Scan(&item.ID, &item.CartID, &item.MenuItemID, &item.ItemName, &item.UnitPrice, &item.Quantity, &item.SpecialInstructions, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, &item)
	}
	return items, nil
}

// UpdateCartItem updates a cart item.
func (r *OrderJDBCRepository) UpdateCartItem(ctx context.Context, item *entity.CartItem) error {
	query := `UPDATE cart_items SET menu_item_id = $2, item_name = $3, unit_price = $4, quantity = $5, special_instructions = $6 WHERE id = $1`
	_, err := r.client.Exec(ctx, query, item.ID, item.MenuItemID, item.ItemName, item.UnitPrice, item.Quantity, item.SpecialInstructions)
	return err
}

// DeleteCartItem deletes a cart item.
func (r *OrderJDBCRepository) DeleteCartItem(ctx context.Context, id int64) error {
	query := `DELETE FROM cart_items WHERE id = $1`
	_, err := r.client.Exec(ctx, query, id)
	return err
}

// CreateCartItemCustomizations creates cart item customizations in bulk.
func (r *OrderJDBCRepository) CreateCartItemCustomizations(ctx context.Context, customizations []*entity.CartItemCustomization) error {
	query := `INSERT INTO cart_item_customizations (cart_item_id, customization_choice_id, additional_price) VALUES ($1, $2, $3)`
	for _, c := range customizations {
		if _, err := r.client.Exec(ctx, query, c.CartItemID, c.CustomizationChoiceID, c.AdditionalPrice); err != nil {
			return err
		}
	}
	return nil
}

// GetCartItemCustomizationsByCartItemID retrieves customizations by cart item ID.
func (r *OrderJDBCRepository) GetCartItemCustomizationsByCartItemID(ctx context.Context, cartItemID int64) ([]*entity.CartItemCustomization, error) {
	query := `SELECT id, cart_item_id, customization_choice_id, additional_price FROM cart_item_customizations WHERE cart_item_id = $1`
	rows, err := r.client.Query(ctx, query, cartItemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var customizations []*entity.CartItemCustomization
	for rows.Next() {
		var c entity.CartItemCustomization
		if err := rows.Scan(&c.ID, &c.CartItemID, &c.CustomizationChoiceID, &c.AdditionalPrice); err != nil {
			return nil, err
		}
		customizations = append(customizations, &c)
	}
	return customizations, nil
}

// CreateCouponUsage creates a new coupon usage.
func (r *OrderJDBCRepository) CreateCouponUsage(ctx context.Context, usage *entity.CouponUsage) error {
	query := `INSERT INTO coupon_usages (coupon_id, order_id, used_at) VALUES ($1, $2, $3) RETURNING id`
	return r.client.QueryRow(ctx, query,
		usage.CouponID, usage.OrderID, usage.UsedAt,
	).Scan(&usage.ID)
}

// GetCouponUsageByCouponID retrieves coupon usages by coupon ID.
func (r *OrderJDBCRepository) GetCouponUsageByCouponID(ctx context.Context, couponID int64) ([]*entity.CouponUsage, error) {
	query := `SELECT id, coupon_id, order_id, used_at FROM coupon_usages WHERE coupon_id = $1`
	rows, err := r.client.Query(ctx, query, couponID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var usages []*entity.CouponUsage
	for rows.Next() {
		var u entity.CouponUsage
		if err := rows.Scan(&u.ID, &u.CouponID, &u.OrderID, &u.UsedAt); err != nil {
			return nil, err
		}
		usages = append(usages, &u)
	}
	return usages, nil
}

// GetCouponUsageByCustomerID retrieves coupon usages by customer ID.
func (r *OrderJDBCRepository) GetCouponUsageByCustomerID(ctx context.Context, customerID int64) ([]*entity.CouponUsage, error) {
	query := `SELECT id, coupon_id, order_id, used_at FROM coupon_usages WHERE customer_id = $1`
	rows, err := r.client.Query(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var usages []*entity.CouponUsage
	for rows.Next() {
		var u entity.CouponUsage
		if err := rows.Scan(&u.ID, &u.CouponID, &u.OrderID, &u.UsedAt); err != nil {
			return nil, err
		}
		usages = append(usages, &u)
	}
	return usages, nil
}

// UpdateOrderItem updates an order item.
func (r *OrderJDBCRepository) UpdateOrderItem(ctx context.Context, item *entity.OrderItem) error {
	query := `UPDATE order_items SET menu_item_id = $2, item_name = $3, unit_price = $4, quantity = $5, special_instructions = $6 WHERE id = $1`
	_, err := r.client.Exec(ctx, query, item.ID, item.MenuItemID, item.ItemName, item.UnitPrice, item.Quantity, item.SpecialInstructions)
	return err
}
