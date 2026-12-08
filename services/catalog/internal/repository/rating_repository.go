package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/catalog/internal/infrastructure/database"
	"github.com/google/uuid"
)

// RatingRepository handles rating operations
type RatingRepository struct {
	db *database.Pool
}

func NewRatingRepository(db *database.Pool) *RatingRepository {
	return &RatingRepository{db: db}
}

func (r *RatingRepository) CreateRating(ctx context.Context, rating *model.Rating) error {
	query := `
		INSERT INTO ratings (id, user_id, entity_type, entity_id, rating, title, content, photos, is_verified, is_anonymous, helpful_count, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`
	_, err := r.db.GetPool().Exec(ctx, query,
		rating.ID, rating.UserID, rating.EntityType, rating.EntityID,
		rating.Rating, rating.Title, rating.Content, rating.Photos,
		rating.IsVerified, rating.IsAnonymous, rating.HelpfulCount, rating.Status,
		rating.CreatedAt, rating.UpdatedAt,
	)
	return err
}

func (r *RatingRepository) GetRatingByID(ctx context.Context, id uuid.UUID) (*model.Rating, error) {
	query := `SELECT id, user_id, entity_type, entity_id, rating, title, content, photos, is_verified, is_anonymous, helpful_count, status, created_at, updated_at FROM ratings WHERE id = $1`
	
	var rating model.Rating
	err := r.db.GetPool().QueryRow(ctx, query, id).Scan(
		&rating.ID, &rating.UserID, &rating.EntityType, &rating.EntityID,
		&rating.Rating, &rating.Title, &rating.Content, &rating.Photos,
		&rating.IsVerified, &rating.IsAnonymous, &rating.HelpfulCount, &rating.Status,
		&rating.CreatedAt, &rating.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &rating, nil
}

func (r *RatingRepository) GetRatingsByEntity(ctx context.Context, entityType string, entityID uuid.UUID, filter model.SearchFilter) ([]*model.Rating, int64, error) {
	query := `SELECT id, user_id, entity_type, entity_id, rating, title, content, photos, is_verified, is_anonymous, helpful_count, status, created_at, updated_at FROM ratings WHERE entity_type = $1 AND entity_id = $2 AND status = 'approved'`
	
	args := []interface{}{entityType, entityID}
	argCount := 2

	if filter.Rating != nil {
		argCount++
		query += fmt.Sprintf(" AND rating >= $%d", argCount)
		args = append(args, *filter.Rating)
	}

	query += " ORDER BY created_at DESC"
	
	argCount++
	query += fmt.Sprintf(" LIMIT $%d", argCount)
	args = append(args, filter.PageSize)

	argCount++
	query += fmt.Sprintf(" OFFSET $%d", argCount)
	args = append(args, (filter.Page-1)*filter.PageSize)

	rows, err := r.db.GetPool().Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var ratings []*model.Rating
	for rows.Next() {
		var rating model.Rating
		err := rows.Scan(
			&rating.ID, &rating.UserID, &rating.EntityType, &rating.EntityID,
			&rating.Rating, &rating.Title, &rating.Content, &rating.Photos,
			&rating.IsVerified, &rating.IsAnonymous, &rating.HelpfulCount, &rating.Status,
			&rating.CreatedAt, &rating.UpdatedAt,
		)
		if err != nil {
			return nil, 0, err
		}
		ratings = append(ratings, &rating)
	}

	var total int64
	r.db.GetPool().QueryRow(ctx, `SELECT COUNT(*) FROM ratings WHERE entity_type = $1 AND entity_id = $2 AND status = 'approved'`, entityType, entityID).Scan(&total)

	return ratings, total, rows.Err()
}

func (r *RatingRepository) UpdateRating(ctx context.Context, rating *model.Rating) error {
	rating.UpdatedAt = time.Now()
	query := `UPDATE ratings SET rating = $2, title = $3, content = $4, photos = $5, is_verified = $6, is_anonymous = $7, helpful_count = $8, status = $9, updated_at = $10 WHERE id = $1`
	_, err := r.db.GetPool().Exec(ctx, query, rating.ID, rating.Rating, rating.Title, rating.Content, rating.Photos, rating.IsVerified, rating.IsAnonymous, rating.HelpfulCount, rating.Status, rating.UpdatedAt)
	return err
}