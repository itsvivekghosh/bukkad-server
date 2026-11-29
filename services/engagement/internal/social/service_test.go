package social

import (
	"context"
	"errors"
	"testing"
)

// mockPostRepository implements PostRepository for testing.
type mockPostRepository struct {
	posts  map[int64]*Post
	nextID int64
}

func newMockPostRepository() *mockPostRepository {
	return &mockPostRepository{
		posts:  make(map[int64]*Post),
		nextID: 1,
	}
}

func (m *mockPostRepository) Create(ctx context.Context, p *Post) error {
	p.ID = m.nextID
	m.nextID++
	m.posts[p.ID] = p
	return nil
}

func (m *mockPostRepository) GetByID(ctx context.Context, id int64) (*Post, error) {
	p, ok := m.posts[id]
	if !ok {
		return nil, errors.New("post not found")
	}
	return p, nil
}

func (m *mockPostRepository) ListByUser(ctx context.Context, userID string, offset, limit int) ([]*Post, error) {
	var result []*Post
	for _, p := range m.posts {
		if p.UserID == userID {
			result = append(result, p)
		}
	}
	return result, nil
}

func (m *mockPostRepository) ListFeed(ctx context.Context, offset, limit int) ([]*Post, error) {
	var result []*Post
	for _, p := range m.posts {
		result = append(result, p)
	}
	return result, nil
}

// mockLikeRepository implements LikeRepository for testing.
type mockLikeRepository struct {
	likes  map[int64]*Like
	nextID int64
}

func newMockLikeRepository() *mockLikeRepository {
	return &mockLikeRepository{
		likes:  make(map[int64]*Like),
		nextID: 1,
	}
}

func (m *mockLikeRepository) Create(ctx context.Context, l *Like) error {
	l.ID = m.nextID
	m.nextID++
	m.likes[l.ID] = l
	return nil
}

func (m *mockLikeRepository) Delete(ctx context.Context, userID string, postID int64) error {
	return nil
}

func (m *mockLikeRepository) GetByPostAndUser(ctx context.Context, postID int64, userID string) (*Like, error) {
	for _, l := range m.likes {
		if l.PostID == postID && l.UserID == userID {
			return l, nil
		}
	}
	return nil, errors.New("like not found")
}

func (m *mockLikeRepository) CountByPost(ctx context.Context, postID int64) (int, error) {
	count := 0
	for _, l := range m.likes {
		if l.PostID == postID {
			count++
		}
	}
	return count, nil
}

func TestSocialService_CreatePost(t *testing.T) {
	postRepo := newMockPostRepository()
	likeRepo := newMockLikeRepository()
	svc := NewSocialService(postRepo, likeRepo)

	post, err := svc.CreatePost(context.Background(), "user-1", "Hello world")
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if post.ID == 0 {
		t.Fatal("expected non-zero ID")
	}
	if post.Content != "Hello world" {
		t.Fatalf("expected 'Hello world', got %s", post.Content)
	}
}

func TestSocialService_CreateEmptyContent(t *testing.T) {
	postRepo := newMockPostRepository()
	likeRepo := newMockLikeRepository()
	svc := NewSocialService(postRepo, likeRepo)

	_, err := svc.CreatePost(context.Background(), "user-1", "")
	if err == nil {
		t.Fatal("expected error for empty content")
	}
}

func TestSocialService_GetPost(t *testing.T) {
	postRepo := newMockPostRepository()
	likeRepo := newMockLikeRepository()
	svc := NewSocialService(postRepo, likeRepo)

	post, err := svc.CreatePost(context.Background(), "user-1", "Hello world")
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	fetched, err := svc.GetPost(context.Background(), post.ID)
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}
	if fetched.ID != post.ID {
		t.Fatalf("expected post ID %d, got %d", post.ID, fetched.ID)
	}
}

func TestSocialService_LikePost(t *testing.T) {
	postRepo := newMockPostRepository()
	likeRepo := newMockLikeRepository()
	svc := NewSocialService(postRepo, likeRepo)

	// First create a post (we need a post ID to like)
	post, err := svc.CreatePost(context.Background(), "user-1", "Hello world")
	if err != nil {
		t.Fatalf("create post failed: %v", err)
	}

	err = svc.LikePost(context.Background(), "user-2", post.ID)
	if err != nil {
		t.Fatalf("like failed: %v", err)
	}

	count, err := svc.GetLikeCount(context.Background(), post.ID)
	if err != nil {
		t.Fatalf("get like count failed: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 like, got %d", count)
	}
}

func TestSocialService_LikePostAlreadyLiked(t *testing.T) {
	postRepo := newMockPostRepository()
	likeRepo := newMockLikeRepository()
	svc := NewSocialService(postRepo, likeRepo)

	post, err := svc.CreatePost(context.Background(), "user-1", "Hello world")
	if err != nil {
		t.Fatalf("create post failed: %v", err)
	}

	err = svc.LikePost(context.Background(), "user-2", post.ID)
	if err != nil {
		t.Fatalf("first like failed: %v", err)
	}

	err = svc.LikePost(context.Background(), "user-2", post.ID)
	if err == nil {
		t.Fatal("expected error for duplicate like")
	}
}

func TestSocialService_GetFeed(t *testing.T) {
	postRepo := newMockPostRepository()
	likeRepo := newMockLikeRepository()
	svc := NewSocialService(postRepo, likeRepo)

	for i := 0; i < 3; i++ {
		_, err := svc.CreatePost(context.Background(), "user-1", "Post content")
		if err != nil {
			t.Fatalf("create failed: %v", err)
		}
	}

	feed, err := svc.GetFeed(context.Background(), 0, 10)
	if err != nil {
		t.Fatalf("get feed failed: %v", err)
	}
	if len(feed) != 3 {
		t.Fatalf("expected 3 posts in feed, got %d", len(feed))
	}
}
