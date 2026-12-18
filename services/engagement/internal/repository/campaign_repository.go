package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type CampaignRepository struct {
	db *pgxpool.Pool
}

func NewCampaignRepository(db *pgxpool.Pool) *CampaignRepository {
	return &CampaignRepository{db: db}
}

type Campaign struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Discount    float64   `json:"discount"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (r *CampaignRepository) GetActiveCampaigns(ctx context.Context) ([]*Campaign, error) {
	now := time.Now()
	rows, err := r.db.Query(ctx, `
		SELECT id, name, description, discount, start_date, end_date, is_active, created_at, updated_at
		FROM campaigns
		WHERE is_active = true AND start_date <= $1 AND end_date >= $1
		ORDER BY discount DESC`, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var campaigns []*Campaign
	for rows.Next() {
		var c Campaign
		if err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.Discount, &c.StartDate, &c.EndDate, &c.IsActive, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		campaigns = append(campaigns, &c)
	}
	return campaigns, rows.Err()
}

func (r *CampaignRepository) GetCampaign(ctx context.Context, campaignID string) (*Campaign, error) {
	var c Campaign
	err := r.db.QueryRow(ctx, `
		SELECT id, name, description, discount, start_date, end_date, is_active, created_at, updated_at
		FROM campaigns WHERE id = $1`, campaignID).Scan(
		&c.ID, &c.Name, &c.Description, &c.Discount, &c.StartDate, &c.EndDate, &c.IsActive, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CampaignRepository) GetBestDiscount(ctx context.Context) (float64, error) {
	now := time.Now()
	var discount float64
	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(MAX(discount), 0)
		FROM campaigns
		WHERE is_active = true AND start_date <= $1 AND end_date >= $1`, now).Scan(&discount)
	return discount, err
}

func (r *CampaignRepository) CreateCampaign(ctx context.Context, c *Campaign) error {
	c.CreatedAt = time.Now()
	c.UpdatedAt = time.Now()
	_, err := r.db.Exec(ctx, `
		INSERT INTO campaigns (id, name, description, discount, start_date, end_date, is_active, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		c.ID, c.Name, c.Description, c.Discount, c.StartDate, c.EndDate, c.IsActive, c.CreatedAt, c.UpdatedAt)
	return err
}

func (r *CampaignRepository) UpdateCampaign(ctx context.Context, c *Campaign) error {
	c.UpdatedAt = time.Now()
	_, err := r.db.Exec(ctx, `
		UPDATE campaigns SET name=$2, description=$3, discount=$4, start_date=$5, end_date=$6, is_active=$7, updated_at=$8
		WHERE id=$1`,
		c.ID, c.Name, c.Description, c.Discount, c.StartDate, c.EndDate, c.IsActive, c.UpdatedAt)
	return err
}

func (r *CampaignRepository) DeleteCampaign(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM campaigns WHERE id = $1`, id)
	return err
}

func (r *CampaignRepository) ListCampaigns(ctx context.Context, limit, offset int) ([]*Campaign, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, name, description, discount, start_date, end_date, is_active, created_at, updated_at
		FROM campaigns
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var campaigns []*Campaign
	for rows.Next() {
		var c Campaign
		if err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.Discount, &c.StartDate, &c.EndDate, &c.IsActive, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		campaigns = append(campaigns, &c)
	}
	return campaigns, rows.Err()
}