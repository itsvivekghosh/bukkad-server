package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostRepository struct {
	db *pgxpool.Pool
}

func NewPostRepository(db *pgxpool.Pool) *PostRepository {
	return &PostRepository{db: db}
}

func (r *PostRepository) Create(ctx context.Context, p *SocialPost) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO social_posts (id, user_id, content, restaurant_id, media_urls, likes_count, comments_count, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		ON CONFLICT (id) DO NOTHING`,
		p.ID, p.UserID, p.Content, p.RestaurantID, p.MediaURLs, p.LikesCount, p.CommentsCount, p.CreatedAt, p.UpdatedAt)
	return err
}

func (r *PostRepository) GetByID(ctx context.Context, id string) (*SocialPost, error) {
	var p SocialPost
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, content, restaurant_id, media_urls, likes_count, comments_count, created_at, updated_at
		FROM social_posts WHERE id = $1`, id).Scan(
		&p.ID, &p.UserID, &p.Content, &p.RestaurantID, &p.MediaURLs, &p.LikesCount, &p.CommentsCount, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PostRepository) Update(ctx context.Context, p *SocialPost) error {
	_, err := r.db.Exec(ctx, `
		UPDATE social_posts SET content = $2, restaurant_id = $3, media_urls = $4, likes_count = $5, comments_count = $6, updated_at = $7
		WHERE id = $1`,
		p.ID, p.Content, p.RestaurantID, p.MediaURLs, p.LikesCount, p.CommentsCount, p.UpdatedAt)
	return err
}

func (r *PostRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM social_posts WHERE id = $1`, id)
	return err
}

func (r *PostRepository) ListByRestaurant(ctx context.Context, restaurantID string, page, size int) ([]*SocialPost, error) {
	offset := page * size
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, content, restaurant_id, media_urls, likes_count, comments_count, created_at, updated_at
		FROM social_posts WHERE restaurant_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		restaurantID, size, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var posts []*SocialPost
	for rows.Next() {
		var p SocialPost
		if err := rows.Scan(&p.ID, &p.UserID, &p.Content, &p.RestaurantID, &p.MediaURLs, &p.LikesCount, &p.CommentsCount, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		posts = append(posts, &p)
	}
	return posts, nil
}

func (r *PostRepository) ListByUser(ctx context.Context, userID string, page, size int) ([]*SocialPost, error) {
	offset := page * size
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, content, restaurant_id, media_urls, likes_count, comments_count, created_at, updated_at
		FROM social_posts WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		userID, size, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var posts []*SocialPost
	for rows.Next() {
		var p SocialPost
		if err := rows.Scan(&p.ID, &p.UserID, &p.Content, &p.RestaurantID, &p.MediaURLs, &p.LikesCount, &p.CommentsCount, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		posts = append(posts, &p)
	}
	return posts, nil
}

func (r *PostRepository) ListAll(ctx context.Context, limit int) ([]*SocialPost, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, content, restaurant_id, media_urls, likes_count, comments_count, created_at, updated_at
		FROM social_posts ORDER BY created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var posts []*SocialPost
	for rows.Next() {
		var p SocialPost
		if err := rows.Scan(&p.ID, &p.UserID, &p.Content, &p.RestaurantID, &p.MediaURLs, &p.LikesCount, &p.CommentsCount, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		posts = append(posts, &p)
	}
	return posts, nil
}

func (r *PostRepository) Like(ctx context.Context, postID, userID string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		INSERT INTO social_likes (post_id, user_id) VALUES ($1, $2)
		ON CONFLICT (post_id, user_id) DO NOTHING`, postID, userID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		UPDATE social_posts SET likes_count = likes_count + 1, updated_at = NOW() WHERE id = $1`, postID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *PostRepository) Unlike(ctx context.Context, postID, userID string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	result, err := tx.Exec(ctx, `DELETE FROM social_likes WHERE post_id = $1 AND user_id = $2`, postID, userID)
	if err != nil {
		return err
	}
	if result.RowsAffected() > 0 {
		_, err = tx.Exec(ctx, `
			UPDATE social_posts SET likes_count = likes_count - 1, updated_at = NOW() WHERE id = $1`, postID)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *PostRepository) IsLiked(ctx context.Context, postID, userID string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM social_likes WHERE post_id = $1 AND user_id = $2)`, postID, userID).Scan(&exists)
	return exists, err
}

func (r *PostRepository) AddComment(ctx context.Context, c *SocialComment) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		INSERT INTO social_comments (id, post_id, user_id, content, created_at)
		VALUES ($1,$2,$3,$4,$5)`, c.ID, c.PostID, c.UserID, c.Content, c.CreatedAt)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		UPDATE social_posts SET comments_count = comments_count + 1, updated_at = NOW() WHERE id = $1`, c.PostID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *PostRepository) GetComments(ctx context.Context, postID string) ([]*SocialComment, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, post_id, user_id, content, created_at
		FROM social_comments WHERE post_id = $1 ORDER BY created_at ASC`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var comments []*SocialComment
	for rows.Next() {
		var c SocialComment
		if err := rows.Scan(&c.ID, &c.PostID, &c.UserID, &c.Content, &c.CreatedAt); err != nil {
			return nil, err
		}
		comments = append(comments, &c)
	}
	return comments, nil
}
