package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/catalog/internal/infrastructure/database"
	"github.com/google/uuid"
)

// InventoryRepository handles inventory operations
type InventoryRepository struct {
	db *database.Pool
}

func NewInventoryRepository(db *database.Pool) *InventoryRepository {
	return &InventoryRepository{db: db}
}

func (r *InventoryRepository) CreateInventory(ctx context.Context, inventory *model.Inventory) error {
	query := `INSERT INTO inventory (id, menu_item_id, quantity, reserved_qty, low_stock_threshold, is_tracked, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.GetPool().Exec(ctx, query, inventory.ID, inventory.MenuItemID, inventory.Quantity, inventory.ReservedQty, inventory.LowStockThreshold, inventory.IsTracked, inventory.CreatedAt, inventory.UpdatedAt)
	return err
}

func (r *InventoryRepository) GetInventory(ctx context.Context, menuItemID uuid.UUID) (*model.Inventory, error) {
	query := `SELECT id, menu_item_id, quantity, reserved_qty, low_stock_threshold, is_tracked, created_at, updated_at FROM inventory WHERE menu_item_id = $1`
	
	var inventory model.Inventory
	err := r.db.GetPool().QueryRow(ctx, query, menuItemID).Scan(&inventory.ID, &inventory.MenuItemID, &inventory.Quantity, &inventory.ReservedQty, &inventory.LowStockThreshold, &inventory.IsTracked, &inventory.CreatedAt, &inventory.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &inventory, nil
}

func (r *InventoryRepository) UpdateInventory(ctx context.Context, inventory *model.Inventory) error {
	query := `UPDATE inventory SET quantity = $2, reserved_qty = $3, low_stock_threshold = $4, is_tracked = $5, updated_at = $6 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, inventory.ID, inventory.Quantity, inventory.ReservedQty, inventory.LowStockThreshold, inventory.IsTracked, inventory.UpdatedAt)
	return err
}

func (r *InventoryRepository) ReserveStock(ctx context.Context, menuItemID uuid.UUID, quantity int) error {
	// Optimistic locking with CAS (Compare-And-Swap) using version column
	// Retry up to 3 times on version conflict
	for attempt := 0; attempt < 3; attempt++ {
		var qty, reserved int
		var version int64
		
		err := r.db.GetPool().QueryRow(ctx, `
			SELECT quantity, reserved_qty, version 
			FROM inventory 
			WHERE menu_item_id = $1
		`, menuItemID).Scan(&qty, &reserved, &version)
		
		if err != nil {
			return err
		}
		
		if qty - reserved < quantity {
			return fmt.Errorf("insufficient stock: available=%d, requested=%d", qty-reserved, quantity)
		}
		
		// Try CAS update
		result, err := r.db.GetPool().Exec(ctx, `
			UPDATE inventory 
			SET reserved_qty = reserved_qty + $2, 
			    version = version + 1,
			    updated_at = NOW()
			WHERE menu_item_id = $1 AND version = $3
		`, menuItemID, quantity, version)
		
		if err != nil {
			return err
		}
		
		rowsAffected := result.RowsAffected()
		if rowsAffected == 1 {
			return nil // Success
		}
		
		// Version mismatch - retry with exponential backoff
		time.Sleep(time.Duration(attempt+1) * time.Millisecond)
	}
	
	return fmt.Errorf("optimistic lock failed after 3 attempts for menu_item_id=%s", menuItemID)
}

func (r *InventoryRepository) ReleaseStock(ctx context.Context, menuItemID uuid.UUID, quantity int) error {
	// Optimistic locking with CAS for release
	for attempt := 0; attempt < 3; attempt++ {
		var reserved int
		var version int64
		
		err := r.db.GetPool().QueryRow(ctx, `
			SELECT reserved_qty, version 
			FROM inventory 
			WHERE menu_item_id = $1
		`, menuItemID).Scan(&reserved, &version)
		
		if err != nil {
			return err
		}
		
		if reserved < quantity {
			return fmt.Errorf("cannot release more than reserved: reserved=%d, requested=%d", reserved, quantity)
		}
		
		// Try CAS update
		result, err := r.db.GetPool().Exec(ctx, `
			UPDATE inventory 
			SET reserved_qty = reserved_qty - $2, 
			    version = version + 1,
			    updated_at = NOW()
			WHERE menu_item_id = $1 AND version = $3
		`, menuItemID, quantity, version)
		
		if err != nil {
			return err
		}
		
		rowsAffected := result.RowsAffected()
		if rowsAffected == 1 {
			return nil // Success
		}
		
		// Version mismatch - retry
		time.Sleep(time.Duration(attempt+1) * time.Millisecond)
	}
	
	return fmt.Errorf("optimistic lock failed after 3 attempts for menu_item_id=%s", menuItemID)
}

func (r *InventoryRepository) GetLowStockItems(ctx context.Context, restaurantID uuid.UUID) ([]*model.Inventory, error) {
	query := `
		SELECT i.id, i.menu_item_id, i.quantity, i.reserved_qty, i.low_stock_threshold, i.is_tracked, i.created_at, i.updated_at
		FROM inventory i
		JOIN menu_items mi ON i.menu_item_id = mi.id
		WHERE mi.restaurant_id = $1 AND i.is_tracked = true AND i.quantity - i.reserved_qty <= i.low_stock_threshold
	`
	
	rows, err := r.db.GetPool().Query(ctx, query, restaurantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var inventories []*model.Inventory
	for rows.Next() {
		var inventory model.Inventory
		err := rows.Scan(&inventory.ID, &inventory.MenuItemID, &inventory.Quantity, &inventory.ReservedQty, &inventory.LowStockThreshold, &inventory.IsTracked, &inventory.CreatedAt, &inventory.UpdatedAt)
		if err != nil {
			return nil, err
		}
		inventories = append(inventories, &inventory)
	}
	return inventories, rows.Err()
}