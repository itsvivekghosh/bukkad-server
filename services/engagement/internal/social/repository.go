package social

import (
	"context"
	"database/sql"
	"errors"
	"time"

	apperror "com.bhukkad/platform-lib/error"
)

// Post represents a social post.
type Post struct {
	ID        int64     `json:"id"`
	UserID    string    `json:"user_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Like represents a like on a post.
type Like struct {
	ID        int64     `json:"id"`
	UserID    string    `json:"user_id"`
	PostID    int64     `json:"post_id"`
	CreatedAt time.Time `json:"created_at"`
}

// Comment represents a comment on a post.
type Comment struct {
	ID        int64     `json:"id"`
	UserID    string    `json:"user_id"`
	PostID    int64     `json:"post_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// PostRepository is the interface for post data access.
type PostRepository interface {
	Create(ctx context.Context, post *Post) error
	GetByID(ctx context.Context, id int64) (*Post, error)
	ListByUser(ctx context.Context, userID string, offset, limit int) ([]*Post, error)
	ListFeed(ctx context.Context, offset, limit int) ([]*Post, error)
}

type postRepository struct {
	db *sql.DB
}

func NewPostRepository(db *sql.DB) PostRepository {
	return &postRepository{db: db}
}

func (r *postRepository) Create(ctx context.Context, p *Post) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO posts (user_id, content, created_at, updated_at)
		VALUES ($1, $2, now(), now())
		RETURNING id, created_at, updated_at
	`, p.UserID, p.Content).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
	return err
}

func (r *postRepository) GetByID(ctx context.Context, id int64) (*Post, error) {
	var p Post
	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, content, created_at, updated_at
		FROM posts
		WHERE id = $1
	`, id).Scan(&p.ID, &p.UserID, &p.Content, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, apperror.NewResourceNotFoundException("post")
		}
		return nil, err
	}
	return &p, nil
}

func (r *postRepository) ListByUser(ctx context.Context, userID string, offset, limit int) ([]*Post, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, content, created_at, updated_at
		FROM posts
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*Post
	for rows.Next() {
		var p Post
		if err := rows.Scan(&p.ID, &p.UserID, &p.Content, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		posts = append(posts, &p)
	}
	return posts, nil
}

func (r *postRepository) ListFeed(ctx context.Context, offset, limit int) ([]*Post, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, content, created_at, updated_at
		FROM posts
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*Post
	for rows.Next() {
		var p Post
		if err := rows.Scan(&p.ID, &p.UserID, &p.Content, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		posts = append(posts, &p)
	}
	return posts, nil
}

// LikeRepository is the interface for like data access.
type LikeRepository interface {
	Create(ctx context.Context, like *Like) error
	Delete(ctx context.Context, userID string, postID int64) error
	GetByPostAndUser(ctx context.Context, postID int64, userID string) (*Like, error)
	CountByPost(ctx context.Context, postID int64) (int, error)
}

type likeRepository struct {
	db *sql.DB
}

func NewLikeRepository(db *sql.DB) LikeRepository {
	return &likeRepository{db: db}
}

func (r *likeRepository) Create(ctx context.Context, like *Like) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO likes (user_id, post_id, created_at)
		VALUES ($1, $2, now())
		RETURNING id, created_at
	`, like.UserID, like.PostID).Scan(&like.ID, &like.CreatedAt)
	return err
}

func (r *likeRepository) Delete(ctx context.Context, userID string, postID int64) error {
	_, err := r.db.ExecContext(ctx, `
		DELETE FROM likes
		WHERE user_id = $1 AND post_id = $2
	`, userID, postID)
	return err
}

func (r *likeRepository) GetByPostAndUser(ctx context.Context, postID int64, userID string) (*Like, error) {
	var l Like
	err := r.db.QueryRowContext(ctx, `
		SELECT id, user_id, post_id, created_at
		FROM likes
		WHERE post_id = $1 AND user_id = $2
	`, postID, userID).Scan(&l.ID, &l.UserID, &l.PostID, &l.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, apperror.NewResourceNotFoundException("like")
		}
		return nil, err
	}
	return &l, nil
}

func (r *likeRepository) CountByPost(ctx context.Context, postID int64) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM likes WHERE post_id = $1
	`, postID).Scan(&count)
	return count, err
}

var errPostNotFound = errors.New("post not found")
