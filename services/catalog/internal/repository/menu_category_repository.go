package repository

import (
	"context"
	"fmt"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/catalog/internal/infrastructure/database"
	"github.com/google/uuid"
)

// MenuCategoryRepository handles menu_categories CRUD and listing.
type MenuCategoryRepository interface {
	CreateMenuCategory(ctx context.Context, category *model.MenuCategory) error
	GetMenuCategoryByID(ctx context.Context, id uuid.UUID) (*model.MenuCategory, error)
	ListMenuCategoriesByRestaurant(ctx context.Context, filter model.MenuCategoryFilter) ([]*model.MenuCategory, error)
	UpdateMenuCategory(ctx context.Context, category *model.MenuCategory) error
	DeleteMenuCategory(ctx context.Context, id uuid.UUID) error
}

type menuCategoryRepository struct {
	db *database.Pool
}

// NewMenuCategoryRepository constructs a MenuCategoryRepository backed by pgx.
func NewMenuCategoryRepository(db *database.Pool) MenuCategoryRepository {
	return &menuCategoryRepository{db: db}
}

const menuCategoryColumns = `id, restaurant_id, name, description, display_order, is_active, created_at, updated_at`

func (r *menuCategoryRepository) CreateMenuCategory(ctx context.Context, category *model.MenuCategory) error {
	query := `INSERT INTO menu_categories (id, restaurant_id, name, description, display_order, is_active, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.GetPool().Exec(ctx, query,
		category.ID, category.RestaurantID, category.Name, category.Description,
		category.DisplayOrder, category.IsActive, category.CreatedAt, category.UpdatedAt,
	)
	return err
}

func (r *menuCategoryRepository) GetMenuCategoryByID(ctx context.Context, id uuid.UUID) (*model.MenuCategory, error) {
	query := `SELECT ` + menuCategoryColumns + ` FROM menu_categories WHERE id = $1`
	var category model.MenuCategory
	err := r.db.GetPool().QueryRow(ctx, query, id).Scan(
		&category.ID, &category.RestaurantID, &category.Name, &category.Description,
		&category.DisplayOrder, &category.IsActive, &category.CreatedAt, &category.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *menuCategoryRepository) ListMenuCategoriesByRestaurant(ctx context.Context, filter model.MenuCategoryFilter) ([]*model.MenuCategory, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 100
	}

	query := `SELECT ` + menuCategoryColumns + ` FROM menu_categories WHERE restaurant_id = $1`
	args := []interface{}{filter.RestaurantID}
	argCount := 1

	if filter.IsActive != nil {
		argCount++
		query += fmt.Sprintf(" AND is_active = $%d", argCount)
		args = append(args, *filter.IsActive)
	}

	sortBy := "display_order"
	if filter.SortBy == "name" {
		sortBy = "name"
	}
	sortOrder := "ASC"
	if filter.SortOrder == "desc" {
		sortOrder = "DESC"
	}
	query += fmt.Sprintf(" ORDER BY %s %s, created_at ASC", sortBy, sortOrder)

	argCount++
	query += fmt.Sprintf(" LIMIT $%d", argCount)
	args = append(args, filter.PageSize)
	argCount++
	query += fmt.Sprintf(" OFFSET $%d", argCount)
	args = append(args, (filter.Page-1)*filter.PageSize)

	rows, err := r.db.GetPool().Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []*model.MenuCategory
	for rows.Next() {
		var category model.MenuCategory
		if err := rows.Scan(
			&category.ID, &category.RestaurantID, &category.Name, &category.Description,
			&category.DisplayOrder, &category.IsActive, &category.CreatedAt, &category.UpdatedAt,
		); err != nil {
			return nil, err
		}
		categories = append(categories, &category)
	}
	return categories, rows.Err()
}

func (r *menuCategoryRepository) UpdateMenuCategory(ctx context.Context, category *model.MenuCategory) error {
	query := `UPDATE menu_categories SET name = $2, description = $3, display_order = $4, is_active = $5, updated_at = $6 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query,
		category.ID, category.Name, category.Description,
		category.DisplayOrder, category.IsActive, category.UpdatedAt,
	)
	return err
}

func (r *menuCategoryRepository) DeleteMenuCategory(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.GetPool().Exec(ctx, `DELETE FROM menu_categories WHERE id = $1`, id)
	return err
}