package engagement

import (
	"context"
	"errors"
	"testing"

	"com.bhukkad/engagement/internal/entity"
	"com.bhukkad/engagement/internal/repository"
	"com.bhukkad/engagement/internal/service"
)

// Local in-memory stubs for the sql-backed post/like repositories.

type stubPostRepo struct {
	items []*entity.Post
	next  int64
}

func (s *stubPostRepo) Create(_ context.Context, p *entity.Post) error {
	s.next++
	p.ID = s.next
	s.items = append(s.items, p)
	return nil
}
func (s *stubPostRepo) FindByID(_ context.Context, id int64) (*entity.Post, error) {
	for _, p := range s.items {
		if p.ID == id {
			return p, nil
		}
	}
	return nil, errors.New("not found")
}
func (s *stubPostRepo) ListByUser(_ context.Context, _ string, _, _ int) ([]*entity.Post, error) {
	return s.items, nil
}
func (s *stubPostRepo) List(_ context.Context, _, _ int) ([]*entity.Post, error) { return s.items, nil }

type stubLikeRepo struct{ likes map[string]bool }

func (s *stubLikeRepo) Create(_ context.Context, l *entity.PostLike) error {
	s.likes[string(rune(l.PostID))+"|"+l.UserID] = true
	return nil
}
func (s *stubLikeRepo) Delete(_ context.Context, postID int64, userID string) error {
	delete(s.likes, string(rune(postID))+"|"+userID)
	return nil
}
func (s *stubLikeRepo) FindByPostAndUser(_ context.Context, postID int64, userID string) (*entity.PostLike, error) {
	if s.likes[string(rune(postID))+"|"+userID] {
		return &entity.PostLike{PostID: postID, UserID: userID}, nil
	}
	return nil, nil
}
func (s *stubLikeRepo) CountByPost(_ context.Context, _ int64) (int, error) { return len(s.likes), nil }

// TestEngagementIntegration_SocialPosts exercises the social service end-to-end.
func TestEngagementIntegration_SocialPosts(t *testing.T) {
	svc := service.NewSocialService(
		&stubPostRepo{},
		&stubLikeRepo{likes: map[string]bool{}},
		repository.NewCommentRepository(),
	)
	p, err := svc.CreatePost(context.Background(), service.CreatePostRequest{UserID: "u1", Content: "hello world"})
	if err != nil {
		t.Fatalf("create post: %v", err)
	}
	if p.ID == 0 {
		t.Fatal("expected non-zero post ID")
	}
	feed, err := svc.GetFeed(context.Background(), 0, 10)
	if err != nil || len(feed) != 1 {
		t.Fatalf("feed: %v len=%d", err, len(feed))
	}
}

// TestEngagementIntegration_Notifications exercises the notification service.
func TestEngagementIntegration_Notifications(t *testing.T) {
	svc := service.NewNotificationService(repository.NewNotificationRepository())
	n, err := svc.CreateNotification(context.Background(), service.CreateNotificationRequest{UserID: "u1", Title: "t", Content: "c"})
	if err != nil {
		t.Fatalf("create notification: %v", err)
	}
	list, err := svc.ListNotifications(context.Background(), "u1", 0, 10)
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %v len=%d", err, len(list))
	}
	if err := svc.MarkRead(context.Background(), n.ID); err != nil {
		t.Fatalf("mark read: %v", err)
	}
}

// TestEngagementIntegration_GrowthCampaigns exercises the growth service.
func TestEngagementIntegration_GrowthCampaigns(t *testing.T) {
	svc := service.NewGrowthService(repository.NewGrowthCampaignRepository())
	c, err := svc.CreateCampaign(context.Background(), service.CreateCampaignRequest{Name: "Diwali", Status: "ACTIVE"})
	if err != nil {
		t.Fatalf("create campaign: %v", err)
	}
	if c.ID == 0 {
		t.Fatal("expected non-zero campaign ID")
	}
}

// TestEngagementIntegration_Surveys exercises the survey service.
func TestEngagementIntegration_Surveys(t *testing.T) {
	svc := service.NewSurveyService(repository.NewSurveyRepository())
	s, err := svc.CreateSurvey(context.Background(), service.CreateSurveyRequest{Title: "Feedback", Status: "OPEN"})
	if err != nil {
		t.Fatalf("create survey: %v", err)
	}
	if s.ID == 0 {
		t.Fatal("expected non-zero survey ID")
	}
}

// TestEngagementIntegration_FraudScoring exercises the fraud service.
func TestEngagementIntegration_FraudScoring(t *testing.T) {
	svc := service.NewFraudService(repository.NewFraudScoreRepository())
	fs, err := svc.ScoreEntity(context.Background(), service.ScoreRequest{EntityID: "e1", EntityType: "order", Score: 90, Level: "HIGH"})
	if err != nil {
		t.Fatalf("score: %v", err)
	}
	if fs.ID == 0 {
		t.Fatal("expected non-zero fraud score ID")
	}
}

// TestEngagementIntegration_SupportTickets exercises the support service.
func TestEngagementIntegration_SupportTickets(t *testing.T) {
	svc := service.NewSupportService(repository.NewSupportTicketRepository())
	tk, err := svc.CreateSupportTicket(context.Background(), service.CreateSupportTicketRequest{UserID: "u1", Subject: "help", Description: "issue"})
	if err != nil {
		t.Fatalf("create ticket: %v", err)
	}
	if tk.Status != "open" {
		t.Fatalf("expected open status, got %s", tk.Status)
	}
	_ = entity.Post{}
}