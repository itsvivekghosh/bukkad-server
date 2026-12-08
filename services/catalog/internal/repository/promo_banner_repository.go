package repository

import (
	"context"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/catalog/internal/infrastructure/database"
	"github.com/google/uuid"
)

// PromoBannerRepository handles promo banner operations
type PromoBannerRepository struct {
	db *database.Pool
}

func NewPromoBannerRepository(db *database.Pool) *PromoBannerRepository {
	return &PromoBannerRepository{db: db}
}

func (r *PromoBannerRepository) CreatePromoBanner(ctx context.Context, banner *model.PromoBanner) error {
	query := `INSERT INTO promo_banners (id, title, image_url, campaign_id, is_active, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := r.db.GetPool().Exec(ctx, query, banner.ID, banner.Title, banner.ImageURL, banner.CampaignID, banner.IsActive, banner.CreatedAt, banner.UpdatedAt)
	return err
}

func (r *PromoBannerRepository) GetPromoBannerByID(ctx context.Context, id uuid.UUID) (*model.PromoBanner, error) {
	query := `SELECT id, title, image_url, campaign_id, is_active, created_at, updated_at FROM promo_banners WHERE id = $1`
	
	var banner model.PromoBanner
	err := r.db.GetPool().QueryRow(ctx, query, id).Scan(&banner.ID, &banner.Title, &banner.ImageURL, &banner.CampaignID, &banner.IsActive, &banner.CreatedAt, &banner.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &banner, nil
}

func (r *PromoBannerRepository) ListActivePromoBanners(ctx context.Context) ([]*model.PromoBanner, error) {
	query := `SELECT id, title, image_url, campaign_id, is_active, created_at, updated_at FROM promo_banners WHERE is_active = true ORDER BY created_at DESC`
	
	rows, err := r.db.GetPool().Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var banners []*model.PromoBanner
	for rows.Next() {
		var banner model.PromoBanner
		err := rows.Scan(&banner.ID, &banner.Title, &banner.ImageURL, &banner.CampaignID, &banner.IsActive, &banner.CreatedAt, &banner.UpdatedAt)
		if err != nil {
			return nil, err
		}
		banners = append(banners, &banner)
	}
	return banners, rows.Err()
}

func (r *PromoBannerRepository) UpdatePromoBanner(ctx context.Context, banner *model.PromoBanner) error {
	banner.UpdatedAt = time.Now()
	query := `UPDATE promo_banners SET title = $2, image_url = $3, campaign_id = $4, is_active = $5, updated_at = $6 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, banner.ID, banner.Title, banner.ImageURL, banner.CampaignID, banner.IsActive, banner.UpdatedAt)
	return err
}

func (r *PromoBannerRepository) DeletePromoBanner(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM promo_banners WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, id)
	return err
}