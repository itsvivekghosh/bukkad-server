package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/catalog/internal/infrastructure/database"
	"github.com/bhukkad/catalog/internal/model"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
)

// MenuItemRepository handles menu item operations
type MenuItemRepository struct {
	db *database.Pool
}

func NewMenuItemRepository(db *database.Pool) *MenuItemRepository {
	return &MenuItemRepository{db: db}
}

func (r *MenuItemRepository) CreateMenuItem(ctx context.Context, item *model.MenuItem) error {
	query := `INSERT INTO menu_items (id, restaurant_id, category_id, name, description, image_url, price, original_price, is_veg, is_active, is_available, sort_order, tags, nutrition_info, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)`
	_, err := r.db.GetPool().Exec(ctx, query, item.ID, item.RestaurantID, item.CategoryID, item.Name, item.Description, item.ImageURL, item.Price, item.OriginalPrice, item.IsVeg, item.IsActive, item.IsAvailable, item.SortOrder, item.Tags, item.NutritionInfo, item.CreatedAt, item.UpdatedAt)
	return err
}

func (r *MenuItemRepository) GetMenuItemByID(ctx context.Context, id uuid.UUID) (*model.MenuItem, error) {
	query := `SELECT id, restaurant_id, category_id, name, description, image_url, price, original_price, is_veg, is_active, is_available, COALESCE(sort_order, 0) AS sort_order, tags, nutrition_info, created_at, updated_at FROM menu_items WHERE id = $1`

	var item model.MenuItem
	err := r.db.PoolForContext(ctx).QueryRow(ctx, query, id).Scan(&item.ID, &item.RestaurantID, &item.CategoryID, &item.Name, &item.Description, &item.ImageURL, &item.Price, &item.OriginalPrice, &item.IsVeg, &item.IsActive, &item.IsAvailable, &item.SortOrder, &item.Tags, &item.NutritionInfo, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *MenuItemRepository) GetMenuItemsByRestaurant(ctx context.Context, restaurantID uuid.UUID, filter model.MenuItemSearchFilter) ([]*model.MenuItem, int64, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}
	query := `SELECT id, restaurant_id, category_id, name, description, image_url, price, original_price, is_veg, is_active, is_available, COALESCE(sort_order, 0) AS sort_order, tags, nutrition_info, created_at, updated_at FROM menu_items WHERE is_active = true`

	args := []interface{}{}
	argCount := 0
	if restaurantID != uuid.Nil {
		argCount++
		query += fmt.Sprintf(" AND restaurant_id = $%d", argCount)
		args = append(args, restaurantID)
	}

	if filter.CategoryID != uuid.Nil {
		argCount++
		query += fmt.Sprintf(" AND category_id = $%d", argCount)
		args = append(args, filter.CategoryID)
	}

	if filter.IsVeg != nil {
		argCount++
		query += fmt.Sprintf(" AND is_veg = $%d", argCount)
		args = append(args, *filter.IsVeg)
	}

	if filter.IsAvailable != nil {
		argCount++
		query += fmt.Sprintf(" AND is_available = $%d", argCount)
		args = append(args, *filter.IsAvailable)
	}

	if filter.MinPrice.GreaterThan(decimal.Zero) {
		argCount++
		query += fmt.Sprintf(" AND price >= $%d", argCount)
		args = append(args, filter.MinPrice)
	}

	if filter.MaxPrice.GreaterThan(decimal.Zero) {
		argCount++
		query += fmt.Sprintf(" AND price <= $%d", argCount)
		args = append(args, filter.MaxPrice)
	}

	query += " ORDER BY sort_order, name"

	argCount++
	query += fmt.Sprintf(" LIMIT $%d", argCount)
	args = append(args, filter.PageSize)

	argCount++
	query += fmt.Sprintf(" OFFSET $%d", argCount)
	args = append(args, (filter.Page-1)*filter.PageSize)

	rows, err := r.db.PoolForContext(ctx).Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []*model.MenuItem
	for rows.Next() {
		var item model.MenuItem
		var nutritionInfo model.NutritionInfo
		err := rows.Scan(&item.ID, &item.RestaurantID, &item.CategoryID, &item.Name, &item.Description, &item.ImageURL, &item.Price, &item.OriginalPrice, &item.IsVeg, &item.IsActive, &item.IsAvailable, &item.SortOrder, &item.Tags, &nutritionInfo, &item.CreatedAt, &item.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		item.NutritionInfo = nutritionInfo
		items = append(items, &item)
	}

	var total int64
	r.db.PoolForContext(ctx).QueryRow(ctx, `SELECT COUNT(*) FROM menu_items WHERE restaurant_id = $1 AND is_active = true`, restaurantID).Scan(&total)

	return items, total, rows.Err()
}

func (r *MenuItemRepository) UpdateMenuItem(ctx context.Context, item *model.MenuItem) error {
	query := `UPDATE menu_items SET restaurant_id = $2, category_id = $3, name = $4, description = $5, image_url = $6, price = $7, original_price = $8, is_veg = $9, is_active = $10, is_available = $11, sort_order = $12, tags = $13, nutrition_info = $14, updated_at = $15 WHERE id = $1`
	tag, err := r.db.GetPool().Exec(ctx, query,
		item.ID, item.RestaurantID, item.CategoryID, item.Name, item.Description,
		item.ImageURL, item.Price, item.OriginalPrice, item.IsVeg,
		item.IsActive, item.IsAvailable, item.SortOrder, item.Tags,
		item.NutritionInfo, item.UpdatedAt,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *MenuItemRepository) DeleteMenuItem(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM menu_items WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, id)
	return err
}

func (r *MenuItemRepository) CreateMenuItemVariant(ctx context.Context, variant *model.MenuItemVariant) error {
	query := `INSERT INTO menu_item_variants (id, menu_item_id, name, price, is_default, is_active, sort_order, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := r.db.GetPool().Exec(ctx, query, variant.ID, variant.MenuItemID, variant.Name, variant.Price, variant.IsDefault, variant.IsActive, variant.SortOrder, variant.CreatedAt, variant.UpdatedAt)
	return err
}

func (r *MenuItemRepository) GetMenuItemVariants(ctx context.Context, menuItemID uuid.UUID) ([]*model.MenuItemVariant, error) {
	query := `SELECT id, menu_item_id, name, price, is_default, is_active, COALESCE(sort_order, 0) AS sort_order, created_at, updated_at FROM menu_item_variants WHERE menu_item_id = $1 AND is_active = true ORDER BY sort_order`

	rows, err := r.db.PoolForContext(ctx).Query(ctx, query, menuItemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var variants []*model.MenuItemVariant
	for rows.Next() {
		var variant model.MenuItemVariant
		err := rows.Scan(&variant.ID, &variant.MenuItemID, &variant.Name, &variant.Price, &variant.IsDefault, &variant.IsActive, &variant.SortOrder, &variant.CreatedAt, &variant.UpdatedAt)
		if err != nil {
			return nil, err
		}
		variants = append(variants, &variant)
	}
	return variants, rows.Err()
}

func (r *MenuItemRepository) UpdateMenuItemVariant(ctx context.Context, variant *model.MenuItemVariant) error {
	variant.UpdatedAt = time.Now()
	query := `UPDATE menu_item_variants SET name = $2, price = $3, is_default = $4, is_active = $5, sort_order = $6, updated_at = $7 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, variant.ID, variant.Name, variant.Price, variant.IsDefault, variant.IsActive, variant.SortOrder, variant.UpdatedAt)
	return err
}

func (r *MenuItemRepository) DeleteMenuItemVariant(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM menu_item_variants WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, id)
	return err
}

// ListAllMenuItemNames returns every menu item name, used to warm the autocomplete index.
func (r *MenuItemRepository) ListAllMenuItemNames(ctx context.Context) ([]string, error) {
	rows, err := r.db.PoolForContext(ctx).Query(ctx, `SELECT name FROM menu_items WHERE is_active = true`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}
