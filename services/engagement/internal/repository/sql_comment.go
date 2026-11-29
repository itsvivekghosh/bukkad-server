package repository

import (
	"context"
	"database/sql"
	"time"

	"com.bhukkad/engagement/internal/entity"
)

// SQLCommentRepository is a PostgreSQL-backed CommentRepository.
type SQLCommentRepository struct {
	db *sql.DB
}

// NewSQLCommentRepository creates a new SQL-backed CommentRepository.
func NewSQLCommentRepository(db *sql.DB) *SQLCommentRepository {
	return &SQLCommentRepository{db: db}
}

func (r *SQLCommentRepository) Create(ctx context.Context, c *entity.PostComment) error {
	if c.CreatedAt.IsZero() {
		c.CreatedAt = time.Now().UTC()
	}
	return r.db.QueryRowContext(ctx, `
		INSERT INTO post_comments (id, user_id, post_id, content, created_at)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING id, created_at
	`, c.ID, c.UserID, c.PostID, c.Content, c.CreatedAt).Scan(&c.ID, &c.CreatedAt)
}