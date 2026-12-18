package repository

import (
	"context"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/catalog/internal/infrastructure/database"
	"github.com/google/uuid"
)

// CuisineRepository handles cuisine operations
type CuisineRepository struct {
	db *database.Pool
}

func NewCuisineRepository(db *database.Pool) *CuisineRepository {
	return &CuisineRepository{db: db}
}

func (r *CuisineRepository) GetAllCuisines(ctx context.Context) ([]*model.Cuisine, error) {
	query := `SELECT id, name, image_url, is_active, created_at, updated_at FROM cuisines WHERE is_active = true ORDER BY name`
	
	rows, err := r.db.GetPool().Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cuisines []*model.Cuisine
	for rows.Next() {
		var cuisine model.Cuisine
		err := rows.Scan(&cuisine.ID, &cuisine.Name, &cuisine.ImageURL, &cuisine.IsActive, &cuisine.CreatedAt, &cuisine.UpdatedAt)
		if err != nil {
			return nil, err
		}
		cuisines = append(cuisines, &cuisine)
	}
	return cuisines, rows.Err()
}

func (r *CuisineRepository) CreateCuisine(ctx context.Context, cuisine *model.Cuisine) error {
	query := `INSERT INTO cuisines (id, name, image_url, is_active, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := r.db.GetPool().Exec(ctx, query, cuisine.ID, cuisine.Name, cuisine.ImageURL, cuisine.IsActive, cuisine.CreatedAt, cuisine.UpdatedAt)
	return err
}

func (r *CuisineRepository) GetCuisineByName(ctx context.Context, name string) (*model.Cuisine, error) {
	query := `SELECT id, name, image_url, is_active, created_at, updated_at FROM cuisines WHERE name = $1`
	
	var cuisine model.Cuisine
	err := r.db.GetPool().QueryRow(ctx, query, name).Scan(&cuisine.ID, &cuisine.Name, &cuisine.ImageURL, &cuisine.IsActive, &cuisine.CreatedAt, &cuisine.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &cuisine, nil
}

func (r *CuisineRepository) GetCuisineByID(ctx context.Context, id uuid.UUID) (*model.Cuisine, error) {
	query := `SELECT id, name, image_url, is_active, created_at, updated_at FROM cuisines WHERE id = $1`
	var cuisine model.Cuisine
	err := r.db.GetPool().QueryRow(ctx, query, id).Scan(&cuisine.ID, &cuisine.Name, &cuisine.ImageURL, &cuisine.IsActive, &cuisine.CreatedAt, &cuisine.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &cuisine, nil
}