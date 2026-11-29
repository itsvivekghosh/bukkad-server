package repository

import (
	"context"
	"database/sql"
	"errors"

	"com.bhukkad/engagement/internal/entity"
)

var ErrNotFound = errors.New("not found")

// PostRepository provides post data access.
type PostRepository interface {
	Create(ctx context.Context, post *entity.Post) error
	FindByID(ctx context.Context, id int64) (*entity.Post, error)
	ListByUser(ctx context.Context, userID string, offset, limit int) ([]*entity.Post, error)
	List(ctx context.Context, offset, limit int) ([]*entity.Post, error)
}

type postRepository struct {
	db *sql.DB
}

func NewPostRepository(db *sql.DB) PostRepository {
	return &postRepository{db: db}
}

func (r *postRepository) Create(ctx context.Context, post *entity.Post) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO posts (user_id, content, image_url, created_at, updated_at)
		VALUES ($1, $2, $3, now(), now())
		RETURNING id, created_at, updated_at
	`, post.UserID, post.Content, post.ImageURL).Scan(&post.ID, &post.CreatedAt, &post.UpdatedAt)
	return err
}

func (r *postRepository) FindByID(ctx context.Context, id int64) (*entity.Post, error) {
	var post entity.Post
	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, content, image_url, created_at, updated_at
		FROM posts WHERE id = $1
	`, id).Scan(&post.ID, &post.UserID, &post.Content, &post.ImageURL, &post.CreatedAt, &post.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &post, nil
}

func (r *postRepository) ListByUser(ctx context.Context, userID string, offset, limit int) ([]*entity.Post, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, content, image_url, created_at, updated_at
		FROM posts WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*entity.Post
	for rows.Next() {
		var post entity.Post
		if err := rows.Scan(&post.ID, &post.UserID, &post.Content, &post.ImageURL, &post.CreatedAt, &post.UpdatedAt); err != nil {
			return nil, err
		}
		posts = append(posts, &post)
	}
	return posts, nil
}

func (r *postRepository) List(ctx context.Context, offset, limit int) ([]*entity.Post, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, content, image_url, created_at, updated_at
		FROM posts ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*entity.Post
	for rows.Next() {
		var post entity.Post
		if err := rows.Scan(&post.ID, &post.UserID, &post.Content, &post.ImageURL, &post.CreatedAt, &post.UpdatedAt); err != nil {
			return nil, err
		}
		posts = append(posts, &post)
	}
	return posts, nil
}

// LikeRepository provides like data access.
type LikeRepository interface {
	Create(ctx context.Context, like *entity.PostLike) error
	FindByPostAndUser(ctx context.Context, postID int64, userID string) (*entity.PostLike, error)
	CountByPost(ctx context.Context, postID int64) (int, error)
	Delete(ctx context.Context, postID int64, userID string) error
}

type likeRepository struct {
	db *sql.DB
}

func NewLikeRepository(db *sql.DB) LikeRepository {
	return &likeRepository{db: db}
}

func (r *likeRepository) Create(ctx context.Context, like *entity.PostLike) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO post_likes (user_id, post_id, created_at)
		VALUES ($1, $2, now())
		RETURNING id, created_at
	`, like.UserID, like.PostID).Scan(&like.ID, &like.CreatedAt)
	return err
}

func (r *likeRepository) FindByPostAndUser(ctx context.Context, postID int64, userID string) (*entity.PostLike, error) {
	var like entity.PostLike
	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, post_id, created_at
		FROM post_likes WHERE post_id = $1 AND user_id = $2
	`, postID, userID).Scan(&like.ID, &like.UserID, &like.PostID, &like.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &like, nil
}

func (r *likeRepository) CountByPost(ctx context.Context, postID int64) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM post_likes WHERE post_id = $1`, postID).Scan(&count)
	return count, err
}

func (r *likeRepository) Delete(ctx context.Context, postID int64, userID string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM post_likes WHERE post_id = $1 AND user_id = $2`, postID, userID)
	return err
}