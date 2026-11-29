package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"com.bhukkad/engagement/internal/entity"
	"com.bhukkad/engagement/internal/repository"
)

// SocialService handles social post business logic.
type SocialService struct {
	postRepo   repository.PostRepository
	likeRepo   repository.LikeRepository
	commentRepo repository.CommentRepository
}

// NewSocialService creates a new social service.
func NewSocialService(postRepo repository.PostRepository, likeRepo repository.LikeRepository, commentRepo repository.CommentRepository) *SocialService {
	return &SocialService{postRepo: postRepo, likeRepo: likeRepo, commentRepo: commentRepo}
}

// CreatePostRequest represents a post creation request.
type CreatePostRequest struct {
	UserID   string `json:"user_id"`
	Content  string `json:"content"`
	ImageURL string `json:"image_url,omitempty"`
}

// CreatePost creates a new social post.
func (s *SocialService) CreatePost(ctx context.Context, req CreatePostRequest) (*entity.Post, error) {
	if req.Content == "" {
		return nil, errors.New("post content is required")
	}

	post := &entity.Post{
		UserID:   req.UserID,
		Content:  req.Content,
		ImageURL: req.ImageURL,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.postRepo.Create(ctx, post); err != nil {
		return nil, fmt.Errorf("failed to create post: %w", err)
	}
	return post, nil
}

// GetPost gets a post by ID.
func (s *SocialService) GetPost(ctx context.Context, id int64) (*entity.Post, error) {
	return s.postRepo.FindByID(ctx, id)
}

// ListPostsByUser lists posts by user.
func (s *SocialService) ListPostsByUser(ctx context.Context, userID string, offset, limit int) ([]*entity.Post, error) {
	return s.postRepo.ListByUser(ctx, userID, offset, limit)
}

// LikePost likes a post.
func (s *SocialService) LikePost(ctx context.Context, postID int64, userID string) error {
	existing, err := s.likeRepo.FindByPostAndUser(ctx, postID, userID)
	if err != nil {
		return fmt.Errorf("failed to check like: %w", err)
	}
	if existing != nil {
		return errors.New("already liked")
	}
	like := &entity.PostLike{
		UserID:  userID,
		PostID:  postID,
		CreatedAt: time.Now(),
	}
	return s.likeRepo.Create(ctx, like)
}

// UnlikePost unlikes a post.
func (s *SocialService) UnlikePost(ctx context.Context, postID int64, userID string) error {
	return s.likeRepo.Delete(ctx, postID, userID)
}

// GetFeed gets the social feed.
func (s *SocialService) GetFeed(ctx context.Context, offset, limit int) ([]*entity.Post, error) {
	return s.postRepo.List(ctx, offset, limit)
}

// GetNearbyPosts returns posts near a location.
// Posts have no geo columns yet; returns the feed filtered by recency.
func (s *SocialService) GetNearbyPosts(ctx context.Context, lat, lng float64, radius int, offset, limit int) ([]*entity.Post, error) {
	return s.postRepo.List(ctx, offset, limit)
}

// AddComment adds a comment to a post.
func (s *SocialService) AddComment(ctx context.Context, postID int64, userID, content string) (*entity.PostComment, error) {
	comment := &entity.PostComment{
		PostID:   postID,
		UserID:   userID,
		Content:  content,
		CreatedAt: time.Now(),
	}
	if err := s.commentRepo.Create(ctx, comment); err != nil {
		return nil, fmt.Errorf("failed to add comment: %w", err)
	}
	return comment, nil
}

// NotificationService handles notification business logic.
type NotificationService struct {
	repo repository.NotificationRepository
}

// NewNotificationService creates a new notification service.
func NewNotificationService(repo repository.NotificationRepository) *NotificationService {
	return &NotificationService{repo: repo}
}

// CreateNotificationRequest represents a notification creation request.
type CreateNotificationRequest struct {
	UserID   string `json:"user_id"`
	Type     string `json:"type"`
	Title    string `json:"title"`
	Content  string `json:"content"`
}

// CreateNotification creates a new notification.
func (s *NotificationService) CreateNotification(ctx context.Context, req CreateNotificationRequest) (*entity.Notification, error) {
	n := &entity.Notification{
		UserID:   req.UserID,
		Type:     req.Type,
		Title:    req.Title,
		Content:  req.Content,
		Read:     false,
		CreatedAt: time.Now(),
	}
	if err := s.repo.Create(ctx, n); err != nil {
		return nil, fmt.Errorf("failed to create notification: %w", err)
	}
	return n, nil
}

// ListNotifications lists notifications by user.
func (s *NotificationService) ListNotifications(ctx context.Context, userID string, offset, limit int) ([]*entity.Notification, error) {
	return s.repo.ListByUser(ctx, userID, offset, limit)
}

// MarkRead marks a notification as read.
func (s *NotificationService) MarkRead(ctx context.Context, id int64) error {
	return s.repo.MarkRead(ctx, id)
}

// GrowthService handles growth campaign business logic.
type GrowthService struct {
	repo   repository.GrowthCampaignRepository
	outbox OutboxClient
}

// OutboxClient is the minimal outbox enqueue interface.
type OutboxClient interface {
	Enqueue(ctx context.Context, aggregateID, aggregateType, eventType string, payload map[string]interface{}) error
}

// NewGrowthService creates a new growth service.
func NewGrowthService(repo repository.GrowthCampaignRepository) *GrowthService {
	return &GrowthService{repo: repo}
}

// SetOutbox sets the outbox client.
func (s *GrowthService) SetOutbox(c OutboxClient) { s.outbox = c }

// CreateCampaignRequest represents a campaign creation request.
type CreateCampaignRequest struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Status      string `json:"status"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"end_date,omitempty"`
}

// CreateCampaign creates a new campaign.
func (s *GrowthService) CreateCampaign(ctx context.Context, req CreateCampaignRequest) (*entity.PromotionCampaign, error) {
	campaign := &entity.PromotionCampaign{
		Name:        req.Name,
		Description: req.Description,
		Status:      req.Status,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
		CreatedAt:   time.Now(),
	}
	if err := s.repo.Create(ctx, campaign); err != nil {
		return nil, fmt.Errorf("failed to create campaign: %w", err)
	}
	if s.outbox != nil {
		_ = s.outbox.Enqueue(ctx, fmt.Sprintf("%d", campaign.ID), "growth_campaign", "campaign.created", nil)
	}
	return campaign, nil
}

// ListCampaigns lists campaigns.
func (s *GrowthService) ListCampaigns(ctx context.Context, offset, limit int) ([]*entity.PromotionCampaign, error) {
	return s.repo.List(ctx, offset, limit)
}

// ReferralService handles referral business logic.
type ReferralService struct {
	repo repository.ReferralRepository
}

// NewReferralService creates a new referral service.
func NewReferralService(repo repository.ReferralRepository) *ReferralService {
	return &ReferralService{repo: repo}
}

// CreateReferralRequest represents a referral creation request.
type CreateReferralRequest struct {
	ReferrerID  string  `json:"referrer_id"`
	ReferredID  string  `json:"referred_id"`
	Reward      float64 `json:"reward"`
}

// CreateReferral creates a new referral.
func (s *ReferralService) CreateReferral(ctx context.Context, req CreateReferralRequest) (*entity.Referral, error) {
	ref := &entity.Referral{
		ReferrerID: req.ReferrerID,
		ReferredID: req.ReferredID,
		Reward:     req.Reward,
		CreatedAt:  time.Now(),
	}
	if err := s.repo.Create(ctx, ref); err != nil {
		return nil, fmt.Errorf("failed to create referral: %w", err)
	}
	return ref, nil
}

// ListReferrals lists referrals by referrer.
func (s *ReferralService) ListReferrals(ctx context.Context, referrerID string, offset, limit int) ([]*entity.Referral, error) {
	return s.repo.FindByReferrer(ctx, referrerID, offset, limit)
}

// SurveyService handles survey business logic.
type SurveyService struct {
	repo repository.SurveyRepository
}

// NewSurveyService creates a new survey service.
func NewSurveyService(repo repository.SurveyRepository) *SurveyService {
	return &SurveyService{repo: repo}
}

// CreateSurveyRequest represents a survey creation request.
type CreateSurveyRequest struct {
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Status      string `json:"status"`
}

// CreateSurvey creates a new survey.
func (s *SurveyService) CreateSurvey(ctx context.Context, req CreateSurveyRequest) (*entity.Survey, error) {
	survey := &entity.Survey{
		Title:       req.Title,
		Description: req.Description,
		Status:      req.Status,
		CreatedAt:   time.Now(),
	}
	if err := s.repo.Create(ctx, survey); err != nil {
		return nil, fmt.Errorf("failed to create survey: %w", err)
	}
	return survey, nil
}

// GetSurveyByOrder gets a survey by order ID.
func (s *SurveyService) GetSurveyByOrder(ctx context.Context, orderID int64) (*entity.Survey, error) {
	return s.repo.FindByID(ctx, orderID)
}

// ListSurveys lists surveys.
func (s *SurveyService) ListSurveys(ctx context.Context, offset, limit int) ([]*entity.Survey, error) {
	return s.repo.List(ctx, offset, limit)
}

// FraudService handles fraud scoring business logic.
type FraudService struct {
	repo repository.FraudScoreRepository
}

// NewFraudService creates a new fraud service.
func NewFraudService(repo repository.FraudScoreRepository) *FraudService {
	return &FraudService{repo: repo}
}

// ScoreRequest represents a fraud scoring request.
type ScoreRequest struct {
	EntityID   string  `json:"entity_id"`
	EntityType string  `json:"entity_type"`
	Score      float64 `json:"score"`
	Level      string  `json:"level"`
}

// ScoreEntity scores an entity for fraud.
func (s *FraudService) ScoreEntity(ctx context.Context, req ScoreRequest) (*entity.FraudScore, error) {
	score := &entity.FraudScore{
		EntityID:   req.EntityID,
		EntityType: req.EntityType,
		Score:      req.Score,
		Level:      req.Level,
		CreatedAt:  time.Now(),
	}
	if err := s.repo.Create(ctx, score); err != nil {
		return nil, fmt.Errorf("failed to create fraud score: %w", err)
	}
	return score, nil
}

// GetScoreByOrder gets a fraud score by entity.
func (s *FraudService) GetScoreByEntity(ctx context.Context, entityID, entityType string) (*entity.FraudScore, error) {
	return s.repo.FindByEntity(ctx, entityID, entityType)
}

// ChatService handles chat room business logic.
type ChatService struct {
	repo repository.ChatRoomRepository
}

// NewChatService creates a new chat service.
func NewChatService(repo repository.ChatRoomRepository) *ChatService {
	return &ChatService{repo: repo}
}

// CreateChatRoomRequest represents a chat room creation request.
type CreateChatRoomRequest struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// CreateRoom creates a new chat room.
func (s *ChatService) CreateRoom(ctx context.Context, req CreateChatRoomRequest) (*entity.ChatRoom, error) {
	room := &entity.ChatRoom{
		Name:      req.Name,
		Type:      req.Type,
		CreatedAt: time.Now(),
	}
	if err := s.repo.Create(ctx, room); err != nil {
		return nil, fmt.Errorf("failed to create chat room: %w", err)
	}
	return room, nil
}

// SupportService handles support ticket business logic.
type SupportService struct {
	repo repository.SupportTicketRepository
}

// NewSupportService creates a new support service.
func NewSupportService(repo repository.SupportTicketRepository) *SupportService {
	return &SupportService{repo: repo}
}

// CreateSupportTicketRequest represents a support ticket creation request.
type CreateSupportTicketRequest struct {
	UserID      string `json:"user_id"`
	Subject     string `json:"subject"`
	Description string `json:"description"`
}

// CreateSupportTicket creates a new support ticket.
func (s *SupportService) CreateSupportTicket(ctx context.Context, req CreateSupportTicketRequest) (*entity.SupportTicket, error) {
	ticket := &entity.SupportTicket{
		UserID:      req.UserID,
		Subject:     req.Subject,
		Description: req.Description,
		Status:      "open",
		CreatedAt:   time.Now(),
	}
	if err := s.repo.Create(ctx, ticket); err != nil {
		return nil, fmt.Errorf("failed to create support ticket: %w", err)
	}
	return ticket, nil
}

// ListSupportTickets lists support tickets by user.
func (s *SupportService) ListSupportTickets(ctx context.Context, userID string, offset, limit int) ([]*entity.SupportTicket, error) {
	return s.repo.ListByUser(ctx, userID, offset, limit)
}