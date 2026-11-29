package social

import (
	"context"
	"errors"
)

// SocialService handles social business logic.
type SocialService struct {
	postRepo  PostRepository
	likeRepo  LikeRepository
}

// NewSocialService creates a SocialService.
func NewSocialService(postRepo PostRepository, likeRepo LikeRepository) *SocialService {
	return &SocialService{postRepo: postRepo, likeRepo: likeRepo}
}

// CreatePost creates a new social post.
func (s *SocialService) CreatePost(ctx context.Context, userID, content string) (*Post, error) {
	if content == "" {
		return nil, errors.New("post content is required")
	}
	post := &Post{
		UserID:  userID,
		Content: content,
	}
	if err := s.postRepo.Create(ctx, post); err != nil {
		return nil, err
	}
	return post, nil
}

// GetPost retrieves a post by ID.
func (s *SocialService) GetPost(ctx context.Context, id int64) (*Post, error) {
	return s.postRepo.GetByID(ctx, id)
}

// ListPostsByUser returns posts by a user.
func (s *SocialService) ListPostsByUser(ctx context.Context, userID string, offset, limit int) ([]*Post, error) {
	if limit > 100 {
		limit = 100
	}
	return s.postRepo.ListByUser(ctx, userID, offset, limit)
}

// GetFeed returns the social feed.
func (s *SocialService) GetFeed(ctx context.Context, offset, limit int) ([]*Post, error) {
	if limit > 100 {
		limit = 100
	}
	return s.postRepo.ListFeed(ctx, offset, limit)
}

// LikePost likes a post.
func (s *SocialService) LikePost(ctx context.Context, userID string, postID int64) error {
	existing, err := s.likeRepo.GetByPostAndUser(ctx, postID, userID)
	if err == nil && existing != nil {
		return errors.New("already liked")
	}
	like := &Like{UserID: userID, PostID: postID}
	return s.likeRepo.Create(ctx, like)
}

// UnlikePost removes a like from a post.
func (s *SocialService) UnlikePost(ctx context.Context, userID string, postID int64) error {
	return s.likeRepo.Delete(ctx, userID, postID)
}

// GetLikeCount returns the number of likes for a post.
func (s *SocialService) GetLikeCount(ctx context.Context, postID int64) (int, error) {
	return s.likeRepo.CountByPost(ctx, postID)
}

var errEmptyContent = errors.New("post content is required")
