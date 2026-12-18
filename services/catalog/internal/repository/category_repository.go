package repository

import (
	"context"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/catalog/internal/infrastructure/database"
	"github.com/google/uuid"
)

// CategoryRepository handles category operations
type CategoryRepository struct {
	db *database.Pool
}

func NewCategoryRepository(db *database.Pool) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) CreateCategory(ctx context.Context, category *model.Category) error {
	query := `INSERT INTO categories (id, restaurant_id, name, description, image_url, sort_order, is_active, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := r.db.GetPool().Exec(ctx, query, category.ID, category.RestaurantID, category.Name, category.Description, category.ImageURL, category.SortOrder, category.IsActive, category.CreatedAt, category.UpdatedAt)
	return err
}

func (r *CategoryRepository) GetCategoriesByRestaurant(ctx context.Context, restaurantID uuid.UUID) ([]*model.Category, error) {
	query := `SELECT id, restaurant_id, name, description, image_url, COALESCE(sort_order, 0) AS sort_order, is_active, created_at, updated_at FROM categories WHERE restaurant_id = $1 AND is_active = true ORDER BY sort_order`
	
	rows, err := r.db.GetPool().Query(ctx, query, restaurantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []*model.Category
	for rows.Next() {
		var category model.Category
		err := rows.Scan(&category.ID, &category.RestaurantID, &category.Name, &category.Description, &category.ImageURL, &category.SortOrder, &category.IsActive, &category.CreatedAt, &category.UpdatedAt)
		if err != nil {
			return nil, err
		}
		categories = append(categories, &category)
	}
	return categories, rows.Err()
}

func (r *CategoryRepository) UpdateCategory(ctx context.Context, category *model.Category) error {
	query := `UPDATE categories SET name = $2, description = $3, image_url = $4, sort_order = $5, is_active = $6, updated_at = $7 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, category.ID, category.Name, category.Description, category.ImageURL, category.SortOrder, category.IsActive, category.UpdatedAt)
	return err
}

func (r *CategoryRepository) DeleteCategory(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM categories WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, id)
	return err
}