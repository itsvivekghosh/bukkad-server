package repository

import (
	"context"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/catalog/internal/infrastructure/database"
	"github.com/google/uuid"
)

// MenuVersionRepository handles versioned menu snapshots.
type MenuVersionRepository interface {
	CreateMenuVersion(ctx context.Context, version *model.MenuVersion) error
	GetMenuVersionByID(ctx context.Context, id uuid.UUID) (*model.MenuVersion, error)
	ListMenuVersionsByRestaurant(ctx context.Context, restaurantID uuid.UUID) ([]*model.MenuVersion, error)
	GetLatestMenuVersion(ctx context.Context, restaurantID uuid.UUID) (*model.MenuVersion, error)
	UpdateMenuVersion(ctx context.Context, version *model.MenuVersion) error
	DeleteMenuVersion(ctx context.Context, id uuid.UUID) error
}

type menuVersionRepository struct {
	db *database.Pool
}

// NewMenuVersionRepository constructs a MenuVersionRepository backed by pgx.
func NewMenuVersionRepository(db *database.Pool) MenuVersionRepository {
	return &menuVersionRepository{db: db}
}

const menuVersionColumns = `id, restaurant_id, version, label, snapshot_json, status, published_at, created_at`

func scanMenuVersion(row interface{ Scan(...interface{}) error }) (*model.MenuVersion, error) {
	var v model.MenuVersion
	err := row.Scan(&v.ID, &v.RestaurantID, &v.Version, &v.Label, &v.SnapshotJSON, &v.Status, &v.PublishedAt, &v.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *menuVersionRepository) CreateMenuVersion(ctx context.Context, version *model.MenuVersion) error {
	query := `INSERT INTO menu_versions (id, restaurant_id, version, label, snapshot_json, status, published_at, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.GetPool().Exec(ctx, query, version.ID, version.RestaurantID, version.Version, version.Label, version.SnapshotJSON, version.Status, version.PublishedAt, version.CreatedAt)
	return err
}

func (r *menuVersionRepository) GetMenuVersionByID(ctx context.Context, id uuid.UUID) (*model.MenuVersion, error) {
	query := `SELECT ` + menuVersionColumns + ` FROM menu_versions WHERE id = $1`
	return scanMenuVersion(r.db.GetPool().QueryRow(ctx, query, id))
}

func (r *menuVersionRepository) ListMenuVersionsByRestaurant(ctx context.Context, restaurantID uuid.UUID) ([]*model.MenuVersion, error) {
	query := `SELECT ` + menuVersionColumns + ` FROM menu_versions WHERE restaurant_id = $1 ORDER BY version DESC`
	rows, err := r.db.GetPool().Query(ctx, query, restaurantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var versions []*model.MenuVersion
	for rows.Next() {
		v, err := scanMenuVersion(rows)
		if err != nil {
			return nil, err
		}
		versions = append(versions, v)
	}
	return versions, rows.Err()
}

func (r *menuVersionRepository) GetLatestMenuVersion(ctx context.Context, restaurantID uuid.UUID) (*model.MenuVersion, error) {
	query := `SELECT ` + menuVersionColumns + ` FROM menu_versions WHERE restaurant_id = $1 ORDER BY version DESC LIMIT 1`
	return scanMenuVersion(r.db.GetPool().QueryRow(ctx, query, restaurantID))
}

func (r *menuVersionRepository) UpdateMenuVersion(ctx context.Context, version *model.MenuVersion) error {
	query := `UPDATE menu_versions SET label = $2, snapshot_json = $3, status = $4, published_at = $5 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, version.ID, version.Label, version.SnapshotJSON, version.Status, version.PublishedAt)
	return err
}

func (r *menuVersionRepository) DeleteMenuVersion(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.GetPool().Exec(ctx, `DELETE FROM menu_versions WHERE id = $1`, id)
	return err
}