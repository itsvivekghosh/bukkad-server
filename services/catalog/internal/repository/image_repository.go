package repository

import (
	"context"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/catalog/internal/infrastructure/database"
	"github.com/google/uuid"
)

// ImageRepository handles image operations
type ImageRepository struct {
	db *database.Pool
}

func NewImageRepository(db *database.Pool) *ImageRepository {
	return &ImageRepository{db: db}
}

func (r *ImageRepository) CreateImage(ctx context.Context, image *model.Image) error {
	query := `INSERT INTO images (id, entity_type, entity_id, url, alt_text, sort_order, is_primary, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := r.db.GetPool().Exec(ctx, query, image.ID, image.EntityType, image.EntityID, image.URL, image.AltText, image.SortOrder, image.IsPrimary, image.CreatedAt, image.UpdatedAt)
	return err
}

func (r *ImageRepository) GetImagesByEntity(ctx context.Context, entityType string, entityID uuid.UUID) ([]*model.Image, error) {
	query := `SELECT id, entity_type, entity_id, url, alt_text, COALESCE(sort_order, 0) AS sort_order, is_primary, created_at, updated_at FROM images WHERE entity_type = $1 AND entity_id = $2 ORDER BY sort_order`
	
	rows, err := r.db.GetPool().Query(ctx, query, entityType, entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var images []*model.Image
	for rows.Next() {
		var image model.Image
		err := rows.Scan(&image.ID, &image.EntityType, &image.EntityID, &image.URL, &image.AltText, &image.SortOrder, &image.IsPrimary, &image.CreatedAt, &image.UpdatedAt)
		if err != nil {
			return nil, err
		}
		images = append(images, &image)
	}
	return images, rows.Err()
}

func (r *ImageRepository) DeleteImage(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM images WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, id)
	return err
}