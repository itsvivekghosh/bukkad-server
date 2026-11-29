package service

import (
	"context"
	"errors"
	"testing"

	"com.bhukkad/engagement/internal/entity"
)

// ---- In-memory fakes ----

type fakePostRepo struct {
	items []*entity.Post
	next  int64
}

func (f *fakePostRepo) Create(_ context.Context, p *entity.Post) error {
	f.next++
	p.ID = f.next
	f.items = append(f.items, p)
	return nil
}
func (f *fakePostRepo) FindByID(_ context.Context, id int64) (*entity.Post, error) {
	for _, p := range f.items {
		if p.ID == id {
			return p, nil
		}
	}
	return nil, errors.New("post not found")
}
func (f *fakePostRepo) ListByUser(_ context.Context, _ string, _, _ int) ([]*entity.Post, error) {
	return f.items, nil
}
func (f *fakePostRepo) List(_ context.Context, _, _ int) ([]*entity.Post, error) {
	return f.items, nil
}

type fakeLikeRepo struct {
	likes map[string]bool
}

func newFakeLikeRepo() *fakeLikeRepo { return &fakeLikeRepo{likes: map[string]bool{}} }
func (f *fakeLikeRepo) Create(_ context.Context, l *entity.PostLike) error {
	f.likes[likeKey(l.PostID, l.UserID)] = true
	return nil
}
func (f *fakeLikeRepo) Delete(_ context.Context, postID int64, userID string) error {
	delete(f.likes, likeKey(postID, userID))
	return nil
}
func (f *fakeLikeRepo) FindByPostAndUser(_ context.Context, postID int64, userID string) (*entity.PostLike, error) {
	if f.likes[likeKey(postID, userID)] {
		return &entity.PostLike{PostID: postID, UserID: userID}, nil
	}
	return nil, nil
}
func (f *fakeLikeRepo) CountByPost(_ context.Context, _ int64) (int, error) {
	return len(f.likes), nil
}
func likeKey(postID int64, userID string) string {
	return string(rune(postID)) + "|" + userID
}

type fakeCommentRepo struct{}

func (f *fakeCommentRepo) Create(_ context.Context, _ *entity.PostComment) error { return nil }

type fakeNotificationRepo struct {
	items []*entity.Notification
	next  int64
}

func (f *fakeNotificationRepo) Create(_ context.Context, n *entity.Notification) error {
	f.next++
	n.ID = f.next
	f.items = append(f.items, n)
	return nil
}
func (f *fakeNotificationRepo) ListByUser(_ context.Context, _ string, _, _ int) ([]*entity.Notification, error) {
	return f.items, nil
}
func (f *fakeNotificationRepo) MarkRead(_ context.Context, id int64) error {
	for _, n := range f.items {
		if n.ID == id {
			n.Read = true
			return nil
		}
	}
	return errors.New("not found")
}

type fakeGrowthRepo struct {
	items []*entity.PromotionCampaign
	next  int64
}

func (f *fakeGrowthRepo) Create(_ context.Context, c *entity.PromotionCampaign) error {
	f.next++
	c.ID = f.next
	f.items = append(f.items, c)
	return nil
}
func (f *fakeGrowthRepo) List(_ context.Context, _, _ int) ([]*entity.PromotionCampaign, error) {
	return f.items, nil
}

// ---- Tests ----

func TestSocialService_CreatePostValidation(t *testing.T) {
	svc := NewSocialService(&fakePostRepo{}, newFakeLikeRepo(), &fakeCommentRepo{})
	if _, err := svc.CreatePost(context.Background(), CreatePostRequest{UserID: "u1", Content: ""}); err == nil {
		t.Fatal("expected error for empty content")
	}
}

func TestSocialService_CreateAndGetPost(t *testing.T) {
	svc := NewSocialService(&fakePostRepo{}, newFakeLikeRepo(), &fakeCommentRepo{})
	p, err := svc.CreatePost(context.Background(), CreatePostRequest{UserID: "u1", Content: "hello"})
	if err != nil {
		t.Fatalf("CreatePost: %v", err)
	}
	got, err := svc.GetPost(context.Background(), p.ID)
	if err != nil || got.ID != p.ID {
		t.Fatalf("GetPost: %v id=%d", err, got.ID)
	}
}

func TestSocialService_LikeAndUnlike(t *testing.T) {
	svc := NewSocialService(&fakePostRepo{}, newFakeLikeRepo(), &fakeCommentRepo{})
	p, _ := svc.CreatePost(context.Background(), CreatePostRequest{UserID: "u1", Content: "x"})
	if err := svc.LikePost(context.Background(), p.ID, "u2"); err != nil {
		t.Fatalf("LikePost: %v", err)
	}
	if err := svc.LikePost(context.Background(), p.ID, "u2"); err == nil {
		t.Fatal("expected error on double like")
	}
	if err := svc.UnlikePost(context.Background(), p.ID, "u2"); err != nil {
		t.Fatalf("UnlikePost: %v", err)
	}
}

func TestNotificationService_CreateAndRead(t *testing.T) {
	svc := NewNotificationService(&fakeNotificationRepo{})
	n, err := svc.CreateNotification(context.Background(), CreateNotificationRequest{UserID: "u1", Title: "t", Content: "c"})
	if err != nil {
		t.Fatalf("CreateNotification: %v", err)
	}
	if err := svc.MarkRead(context.Background(), n.ID); err != nil {
		t.Fatalf("MarkRead: %v", err)
	}
}

func TestGrowthService_CreateCampaign(t *testing.T) {
	svc := NewGrowthService(&fakeGrowthRepo{})
	c, err := svc.CreateCampaign(context.Background(), CreateCampaignRequest{Name: "Diwali", Status: "ACTIVE"})
	if err != nil {
		t.Fatalf("CreateCampaign: %v", err)
	}
	if c.Name != "Diwali" || c.ID == 0 {
		t.Fatalf("unexpected campaign: %+v", c)
	}
	list, err := svc.ListCampaigns(context.Background(), 0, 10)
	if err != nil || len(list) != 1 {
		t.Fatalf("ListCampaigns: %v len=%d", err, len(list))
	}
}