package order

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/bhukkad/commerce/internal/domain/order"
	"github.com/jackc/pgx/v5"
)

// CartRepositoryInterface defines cart repository operations.
type CartRepositoryInterface interface {
	CreateCart(ctx context.Context, c *order.Cart) (*order.Cart, error)
	GetCart(ctx context.Context, customerID int64) (*order.Cart, error)
	UpdateCart(ctx context.Context, c *order.Cart) error
	DeleteCart(ctx context.Context, cartID int64) error
	CreateCartItem(ctx context.Context, item *order.CartItem) (*order.CartItem, error)
	GetCartItems(ctx context.Context, cartID int64) ([]*order.CartItem, error)
	UpdateCartItem(ctx context.Context, item *order.CartItem) error
	DeleteCartItem(ctx context.Context, itemID int64) error
	ClearCart(ctx context.Context, cartID int64) error
	GetCartItemCustomizations(ctx context.Context, cartItemID int64) ([]*order.CartItemCustomization, error)

	// Transactional variants
	GetCartTx(tx pgx.Tx, ctx context.Context, customerID int64) (*order.Cart, error)
	CreateCartTx(tx pgx.Tx, ctx context.Context, c *order.Cart) (*order.Cart, error)
	DeleteCartTx(tx pgx.Tx, ctx context.Context, cartID int64) error
	CreateCartItemTx(tx pgx.Tx, ctx context.Context, item *order.CartItem) (*order.CartItem, error)
	GetCartItemsTx(tx pgx.Tx, ctx context.Context, cartID int64) ([]*order.CartItem, error)
}

func (r *Repository) CreateCart(ctx context.Context, c *order.Cart) (*order.Cart, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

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

func (r *Repository) GetCart(ctx context.Context, customerID int64) (*order.Cart, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, customer_id, status, created_at, updated_at FROM carts WHERE customer_id = $1 AND status = 'ACTIVE'`
	var c order.Cart
	err := r.db.QueryRow(ctx, query, customerID).Scan(
		&c.ID, &c.CustomerID, &c.Status, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

func (r *Repository) UpdateCart(ctx context.Context, c *order.Cart) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `UPDATE carts SET status = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, query, c.ID, c.Status)
	return err
}

func (r *Repository) DeleteCart(ctx context.Context, cartID int64) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `DELETE FROM carts WHERE id = $1`
	_, err := r.db.Exec(ctx, query, cartID)
	return err
}

func (r *Repository) CreateCartItem(ctx context.Context, item *order.CartItem) (*order.CartItem, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `
		INSERT INTO cart_items (cart_id, menu_item_id, menu_item_uuid, item_name, unit_price, quantity, special_instructions, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
		RETURNING id, created_at
	`
	err := r.db.QueryRow(ctx, query,
		item.CartID, item.MenuItemID, item.MenuUUID, item.ItemName, item.UnitPrice, item.Quantity, item.SpecialInstructions,
	).Scan(&item.ID, &item.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create cart item: %w", err)
	}
	return item, nil
}

func (r *Repository) GetCartItems(ctx context.Context, cartID int64) ([]*order.CartItem, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, cart_id, menu_item_id, menu_item_uuid, item_name, unit_price, quantity, special_instructions, created_at FROM cart_items WHERE cart_id = $1`
	rows, err := r.db.Query(ctx, query, cartID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*order.CartItem
	for rows.Next() {
		var item order.CartItem
		err := rows.Scan(
			&item.ID, &item.CartID, &item.MenuItemID, &item.MenuUUID, &item.ItemName,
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

func (r *Repository) UpdateCartItem(ctx context.Context, item *order.CartItem) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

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
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `DELETE FROM cart_items WHERE id = $1`
	_, err := r.db.Exec(ctx, query, itemID)
	return err
}

func (r *Repository) ClearCart(ctx context.Context, cartID int64) error {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `DELETE FROM cart_items WHERE cart_id = $1`
	_, err := r.db.Exec(ctx, query, cartID)
	return err
}

func (r *Repository) GetCartItemCustomizations(ctx context.Context, cartItemID int64) ([]*order.CartItemCustomization, error) {
	ctx, cancel := r.withTimeout(ctx)
	defer cancel()

	query := `SELECT id, cart_item_id, customization_choice_id, additional_price FROM cart_item_customizations WHERE cart_item_id = $1`
	rows, err := r.db.Query(ctx, query, cartItemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var customizations []*order.CartItemCustomization
	for rows.Next() {
		var c order.CartItemCustomization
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

// GetCartTx is GetCart within a transaction.
func (r *Repository) GetCartTx(tx pgx.Tx, ctx context.Context, customerID int64) (*order.Cart, error) {
	query := `SELECT id, customer_id, status, created_at, updated_at FROM carts WHERE customer_id = $1 AND status = 'ACTIVE'`
	var c order.Cart
	err := tx.QueryRow(ctx, query, customerID).Scan(
		&c.ID, &c.CustomerID, &c.Status, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &c, nil
}

// CreateCartTx is CreateCart within a transaction.
func (r *Repository) CreateCartTx(tx pgx.Tx, ctx context.Context, c *order.Cart) (*order.Cart, error) {
	query := `
		INSERT INTO carts (customer_id, status, created_at, updated_at)
		VALUES ($1, $2, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	err := tx.QueryRow(ctx, query, c.CustomerID, c.Status).Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create cart: %w", err)
	}
	return c, nil
}

// GetCartItemsTx is GetCartItems within a transaction.
func (r *Repository) GetCartItemsTx(tx pgx.Tx, ctx context.Context, cartID int64) ([]*order.CartItem, error) {
	query := `SELECT id, cart_id, menu_item_id, item_name, unit_price, quantity, special_instructions, created_at FROM cart_items WHERE cart_id = $1`
	rows, err := tx.Query(ctx, query, cartID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*order.CartItem
	for rows.Next() {
		var item order.CartItem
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

// CreateCartItemTx is CreateCartItem within a transaction.
func (r *Repository) CreateCartItemTx(tx pgx.Tx, ctx context.Context, item *order.CartItem) (*order.CartItem, error) {
	query := `
		INSERT INTO cart_items (cart_id, menu_item_id, menu_item_uuid, item_name, unit_price, quantity, special_instructions, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
		RETURNING id, created_at
	`
	err := tx.QueryRow(ctx, query,
		item.CartID, item.MenuItemID, item.MenuUUID, item.ItemName, item.UnitPrice, item.Quantity, item.SpecialInstructions,
	).Scan(&item.ID, &item.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create cart item: %w", err)
	}
	return item, nil
}

// DeleteCartTx is DeleteCart within a transaction.
func (r *Repository) DeleteCartTx(tx pgx.Tx, ctx context.Context, cartID int64) error {
	query := `DELETE FROM carts WHERE id = $1`
	_, err := tx.Exec(ctx, query, cartID)
	return err
}
