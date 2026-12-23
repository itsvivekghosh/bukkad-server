package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"strings"
	"time"

	"github.com/bhukkad/engagement/internal/repository"
	"github.com/bhukkad/engagement/internal/service/live"
	notificationpkg "github.com/bhukkad/engagement/internal/service/notification"
	"github.com/bhukkad/platform/outbox"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound           = errors.New("not found")
	ErrInvalidInput       = errors.New("invalid input")
	ErrAlreadyExists      = errors.New("already exists")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrInsufficientPoints = errors.New("insufficient loyalty points")
)

type EngagementService struct {
	postRepo               PostRepositoryInterface
	loyaltyRepo            LoyaltyRepositoryInterface
	fraudRepo              FraudRepositoryInterface
	notificationRepo       NotificationRepositoryInterface
	chatRepo               ChatRepositoryInterface
	surveyRepo             SurveyRepositoryInterface
	orderFromPostRepo      OrderFromPostRepositoryInterface
	loyaltyReconRepo       LoyaltyReconciliationRepositoryInterface
	referralTrackingRepo   ReferralTrackingRepositoryInterface
	trendingDishRepo       TrendingDishRepositoryInterface
	attachmentRepo         AttachmentRepositoryInterface
	attachmentService      *AttachmentService
	supportTicketRepo      SupportTicketRepositoryInterface
	supportRoomRepo        SupportRoomRepositoryInterface
	campaignRepo           CampaignRepositoryInterface
	orderLiveBridge        *live.OrderLiveSseBridge
	kitchenLiveBridge      *live.KitchenLiveSseBridge
	riderLiveBridge        *live.RiderLiveSseBridge
	chatbotSSEHandler      ChatbotSSEHandlerInterface
	db                     *pgxpool.Pool
	outboxClient           *outbox.Client
	notificationDispatcher *notificationpkg.NotificationDispatcher
}

func NewEngagementService(db *pgxpool.Pool, outboxClient *outbox.Client, orderLiveBridge *live.OrderLiveSseBridge, kitchenLiveBridge *live.KitchenLiveSseBridge, riderLiveBridge *live.RiderLiveSseBridge) *EngagementService {
	attachmentRepo := repository.NewAttachmentRepository(db)
	attachmentService := NewAttachmentService(
		attachmentRepo,
		db,
		NewAttachmentValidator(10*1024*1024, nil, nil),
		NewLocalStorageBackend("/tmp/uploads", "http://localhost:8104/uploads"),
	)

	return &EngagementService{
		postRepo:             repository.NewPostRepository(db),
		loyaltyRepo:          repository.NewLoyaltyRepository(db),
		fraudRepo:            repository.NewFraudRepository(db),
		notificationRepo:     repository.NewNotificationRepository(db),
		chatRepo:             repository.NewChatRepository(db),
		surveyRepo:           repository.NewSurveyRepository(db),
		orderFromPostRepo:    repository.NewOrderFromPostRepository(db),
		loyaltyReconRepo:     repository.NewLoyaltyReconciliationRepository(db),
		referralTrackingRepo: repository.NewReferralTrackingRepository(db),
		trendingDishRepo:     repository.NewTrendingDishRepository(db),
		attachmentRepo:       attachmentRepo,
		attachmentService:    attachmentService,
		supportTicketRepo:    repository.NewSupportTicketRepository(db),
		supportRoomRepo:      repository.NewSupportRoomRepository(db),
		campaignRepo:         repository.NewCampaignRepository(db),
		orderLiveBridge:      orderLiveBridge,
		kitchenLiveBridge:    kitchenLiveBridge,
		riderLiveBridge:      riderLiveBridge,
		db:                   db,
		outboxClient:         outboxClient,
	}
}

// SetNotificationDispatcher wires the channel dispatcher used for sends.
func (s *EngagementService) SetNotificationDispatcher(d *notificationpkg.NotificationDispatcher) {
	s.notificationDispatcher = d
}

// SetChatbotSSEHandler sets the chatbot SSE handler.
func (s *EngagementService) SetChatbotSSEHandler(h ChatbotSSEHandlerInterface) {
	s.chatbotSSEHandler = h
}

// GetChatbotSSEHandler returns the chatbot SSE handler.
func (s *EngagementService) GetChatbotSSEHandler() ChatbotSSEHandlerInterface {
	return s.chatbotSSEHandler
}

// ==================== LOYALTY SERVICE ====================

func (s *EngagementService) GetLoyaltyPoints(ctx context.Context, userID string) (int, error) {
	return s.loyaltyRepo.GetPoints(ctx, userID)
}

func (s *EngagementService) CreditLoyaltyPoints(ctx context.Context, userID string, points int) (int, error) {
	if points <= 0 {
		return 0, ErrInvalidInput
	}
	return s.loyaltyRepo.AddPoints(ctx, userID, points)
}

func (s *EngagementService) RedeemLoyaltyPoints(ctx context.Context, userID string, points int) (int, error) {
	if points <= 0 {
		return 0, ErrInvalidInput
	}
	newTotal, err := s.loyaltyRepo.RedeemPoints(ctx, userID, points)
	if errors.Is(err, repository.ErrInsufficientPoints) {
		return 0, ErrInsufficientPoints
	}
	return newTotal, err
}

func (s *EngagementService) CalculateLoyaltyPoints(ctx context.Context, userID string) (int, error) {
	points, err := s.loyaltyRepo.GetPoints(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, err
	}
	return points, nil
}

func (s *EngagementService) GetReferralCode(ctx context.Context, userID string) (*repository.ReferralCode, error) {
	return s.loyaltyRepo.GetReferralCode(ctx, userID)
}

func (s *EngagementService) GetReferralCodeByCode(ctx context.Context, code string) (*repository.ReferralCode, error) {
	return s.loyaltyRepo.GetReferralCodeByCode(ctx, code)
}

func (s *EngagementService) CreateReferralCode(ctx context.Context, userID string) (*repository.ReferralCode, error) {
	code := generateReferralCode()
	rc := &repository.ReferralCode{
		UserID:         userID,
		Code:           code,
		ReferralsCount: 0,
		BonusEarned:    0,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	err := s.loyaltyRepo.CreateReferralCode(ctx, rc)
	return rc, err
}

func (s *EngagementService) GetReferralStats(ctx context.Context, userID string) (map[string]interface{}, error) {
	rc, err := s.loyaltyRepo.GetReferralCode(ctx, userID)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"code":            rc.Code,
		"referrals_count": rc.ReferralsCount,
		"bonus_earned":    rc.BonusEarned,
	}, nil
}

func (s *EngagementService) ApplyReferral(ctx context.Context, userID, code string) error {
	rc, err := s.loyaltyRepo.GetReferralCodeByCode(ctx, code)
	if err != nil {
		return err
	}
	if rc.UserID == userID {
		return errors.New("cannot use own referral code")
	}
	err = s.loyaltyRepo.IncrementReferral(ctx, code)
	if err != nil {
		return err
	}
	// Credit bonus to referrer
	_, err = s.loyaltyRepo.AddPoints(ctx, rc.UserID, 100)
	return err
}

func (s *EngagementService) GenerateReferralCode(ctx context.Context, userID string) (string, error) {
	// Idempotent: a user has at most one referral code (user_id is the
	// PK). Previously a second generate blindly INSERTed and failed with
	// a raw duplicate-key 500 leaking SQLSTATE text to the client.
	if existing, err := s.loyaltyRepo.GetReferralCode(ctx, userID); err == nil && existing != nil {
		return existing.Code, nil
	}
	code := generateReferralCode()
	rc := &repository.ReferralCode{
		UserID:         userID,
		Code:           code,
		ReferralsCount: 0,
		BonusEarned:    0,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	err := s.loyaltyRepo.CreateReferralCode(ctx, rc)
	return code, err
}

func generateReferralCode() string {
	return fmt.Sprintf("REF%s", uuid.New().String()[:8])
}

func (s *EngagementService) GenerateReferral(ctx context.Context, userID string) (*repository.ReferralCode, error) {
	return s.CreateReferralCode(ctx, userID)
}

// ==================== CAMPAIGN SERVICE ====================

func (s *EngagementService) GetActiveCampaigns(ctx context.Context) ([]*repository.Campaign, error) {
	return s.campaignRepo.GetActiveCampaigns(ctx)
}

func (s *EngagementService) GetCampaign(ctx context.Context, campaignID string) (*repository.Campaign, error) {
	return s.campaignRepo.GetCampaign(ctx, campaignID)
}

func (s *EngagementService) GetBestDiscount(ctx context.Context) (float64, error) {
	return s.campaignRepo.GetBestDiscount(ctx)
}

func (s *EngagementService) CreateCampaign(ctx context.Context, c *repository.Campaign) error {
	return s.campaignRepo.CreateCampaign(ctx, c)
}

func (s *EngagementService) UpdateCampaign(ctx context.Context, c *repository.Campaign) error {
	return s.campaignRepo.UpdateCampaign(ctx, c)
}

func (s *EngagementService) DeleteCampaign(ctx context.Context, id string) error {
	return s.campaignRepo.DeleteCampaign(ctx, id)
}

func (s *EngagementService) ListCampaigns(ctx context.Context, limit, offset int) ([]*repository.Campaign, error) {
	return s.campaignRepo.ListCampaigns(ctx, limit, offset)
}

// ==================== FRAUD SERVICE ====================

func (s *EngagementService) GetFraudCases(ctx context.Context, userID string) ([]*repository.FraudCase, error) {
	if userID != "" {
		return s.fraudRepo.ListByUser(ctx, userID)
	}
	return s.fraudRepo.ListAll(ctx, 100)
}

func (s *EngagementService) GetFraudCase(ctx context.Context, caseID string) (*repository.FraudCase, error) {
	return s.fraudRepo.GetByID(ctx, caseID)
}

func (s *EngagementService) ReviewFraudCase(ctx context.Context, caseID, status string) error {
	f, err := s.fraudRepo.GetByID(ctx, caseID)
	if err != nil {
		return err
	}
	f.Status = status
	f.UpdatedAt = time.Now()
	return s.fraudRepo.Update(ctx, f)
}

func (s *EngagementService) GetFraudConfig(ctx context.Context) (map[string]interface{}, error) {
	return map[string]interface{}{
		"threshold": 0.8,
		"enabled":   true,
	}, nil
}

func (s *EngagementService) GetFraudHealth(ctx context.Context) (map[string]interface{}, error) {
	cases, _ := s.fraudRepo.ListAll(ctx, 1)
	return map[string]interface{}{
		"status":      "healthy",
		"cases_today": len(cases),
	}, nil
}

func (s *EngagementService) GetFraudStats(ctx context.Context) (map[string]interface{}, error) {
	cases, _ := s.fraudRepo.ListAll(ctx, 1000)
	stats := map[string]int{
		"total":    len(cases),
		"pending":  0,
		"reviewed": 0,
		"rejected": 0,
	}
	for _, c := range cases {
		stats[c.Status]++
	}
	return map[string]interface{}{"stats": stats}, nil
}

func (s *EngagementService) GetFraudAlerts(ctx context.Context) ([]*repository.FraudCase, error) {
	return s.fraudRepo.ListByStatus(ctx, "pending")
}

func (s *EngagementService) GetFraudAlertStats(ctx context.Context) (map[string]interface{}, error) {
	alerts, _ := s.fraudRepo.ListByStatus(ctx, "pending")
	return map[string]interface{}{
		"pending_alerts": len(alerts),
	}, nil
}

func (s *EngagementService) ReviewFraudAlert(ctx context.Context, alertID, status string) error {
	return s.ReviewFraudCase(ctx, alertID, status)
}

func (s *EngagementService) GetSupportFraudStats(ctx context.Context) (map[string]interface{}, error) {
	return s.GetFraudStats(ctx)
}

// ==================== CHAT SERVICE ====================

func (s *EngagementService) CreateChatSession(ctx context.Context, userID, restaurantID, agentID string) (*repository.ChatSession, error) {
	session := &repository.ChatSession{
		ID:           uuid.New().String(),
		UserID:       userID,
		RestaurantID: restaurantID,
		AgentID:      agentID,
		Status:       "open",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	err := s.chatRepo.CreateSession(ctx, session)
	return session, err
}

func (s *EngagementService) GetChatSession(ctx context.Context, sessionID string) (*repository.ChatSession, error) {
	return s.chatRepo.GetSession(ctx, sessionID)
}

func (s *EngagementService) CloseChatSession(ctx context.Context, sessionID string) error {
	session, err := s.chatRepo.GetSession(ctx, sessionID)
	if err != nil {
		return err
	}
	session.Status = "closed"
	session.UpdatedAt = time.Now()
	return s.chatRepo.UpdateSession(ctx, session)
}

func (s *EngagementService) SendChatMessage(ctx context.Context, sessionID, senderID, senderType, content string, metadata map[string]interface{}) (*repository.ChatMessage, error) {
	var meta []byte
	if metadata != nil {
		meta, _ = json.Marshal(metadata)
	}
	msg := &repository.ChatMessage{
		ID:         uuid.New().String(),
		SessionID:  sessionID,
		SenderID:   senderID,
		SenderType: senderType,
		Content:    content,
		Metadata:   meta,
		CreatedAt:  time.Now(),
	}
	err := s.chatRepo.AddMessage(ctx, msg)
	return msg, err
}

func (s *EngagementService) GetChatMessages(ctx context.Context, sessionID string) ([]*repository.ChatMessage, error) {
	return s.chatRepo.GetMessages(ctx, sessionID)
}

func (s *EngagementService) AddMessageAttachments(ctx context.Context, messageID string, attachments []string) error {
	// Store attachment URLs as metadata on the message
	// In a real implementation, this would upload files and store the URLs
	// For now, we just validate and record the attachment references
	for _, url := range attachments {
		attachment := &repository.Attachment{
			ID:         uuid.New().String(),
			EntityType: "chat_message",
			EntityID:   messageID,
			URL:        url,
			FileName:   url,
			FileSize:   0,
			MimeType:   "application/octet-stream",
			UploadedBy: "system",
			CreatedAt:  time.Now(),
		}
		if err := s.attachmentRepo.Create(ctx, attachment); err != nil {
			return err
		}
	}
	return nil
}

// ==================== SOCIAL SERVICE ====================

func (s *EngagementService) CreatePost(ctx context.Context, userID, content, restaurantID string, mediaURLs []string) (*repository.SocialPost, error) {
	if mediaURLs == nil {
		mediaURLs = []string{}
	}
	post := &repository.SocialPost{
		ID:            uuid.New().String(),
		UserID:        userID,
		Content:       content,
		RestaurantID:  restaurantID,
		MediaURLs:     mediaURLs,
		LikesCount:    0,
		CommentsCount: 0,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	err := s.postRepo.Create(ctx, post)
	if err != nil {
		return nil, err
	}

	// Publish PostCreated event to outbox
	if s.outboxClient != nil {
		payload := map[string]interface{}{
			"post_id":       post.ID,
			"user_id":       post.UserID,
			"restaurant_id": post.RestaurantID,
			"content":       post.Content,
			"created_at":    post.CreatedAt,
		}
		if err := s.outboxClient.Enqueue(ctx, post.ID, "post", "PostCreated", payload); err != nil {
			// Log but don't fail the request
			fmt.Printf("failed to enqueue PostCreated event: %v\n", err)
		}
	}

	return post, nil
}

func (s *EngagementService) GetPost(ctx context.Context, postID string) (*repository.SocialPost, error) {
	return s.postRepo.GetByID(ctx, postID)
}

func (s *EngagementService) DeletePost(ctx context.Context, postID, userID string) error {
	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		return fmt.Errorf("%w: post not found", ErrNotFound)
	}
	if post.UserID != userID {
		return ErrUnauthorized
	}
	return s.postRepo.Delete(ctx, postID)
}

func (s *EngagementService) AddComment(ctx context.Context, postID, userID, content string) (*repository.SocialComment, error) {
	if _, err := s.postRepo.GetByID(ctx, postID); err != nil {
		return nil, fmt.Errorf("%w: post not found", ErrNotFound)
	}
	comment := &repository.SocialComment{
		ID:        uuid.New().String(),
		PostID:    postID,
		UserID:    userID,
		Content:   content,
		CreatedAt: time.Now(),
	}
	err := s.postRepo.AddComment(ctx, comment)
	return comment, err
}

func (s *EngagementService) GetComments(ctx context.Context, postID string) ([]*repository.SocialComment, error) {
	return s.postRepo.GetComments(ctx, postID)
}

func (s *EngagementService) LikePost(ctx context.Context, postID, userID string) error {
	if _, err := s.postRepo.GetByID(ctx, postID); err != nil {
		return fmt.Errorf("%w: post not found", ErrNotFound)
	}
	return s.postRepo.Like(ctx, postID, userID)
}

func (s *EngagementService) UnlikePost(ctx context.Context, postID, userID string) error {
	if _, err := s.postRepo.GetByID(ctx, postID); err != nil {
		return fmt.Errorf("%w: post not found", ErrNotFound)
	}
	return s.postRepo.Unlike(ctx, postID, userID)
}

func (s *EngagementService) GetTrending(ctx context.Context) ([]*repository.SocialPost, error) {
	return s.postRepo.ListAll(ctx, 20)
}

func (s *EngagementService) OrderFromPost(ctx context.Context, postID, userID string) (string, error) {
	// Delegate to the full conversion logic with idempotency
	result, err := s.ConvertPostToOrder(ctx, ConversionInput{
		PostID:         postID,
		UserID:         userID,
		IdempotencyKey: fmt.Sprintf("order-%s-%s", postID, userID),
	})
	if err != nil {
		return "", err
	}
	return result.OrderID, nil
}

// ==================== SURVEY SERVICE ====================

func (s *EngagementService) GetSurveyRatings(ctx context.Context, restaurantID string) (map[string]interface{}, error) {
	// Query actual survey responses from database
	rows, err := s.db.Query(ctx, `
		SELECT answers FROM survey_responses sr
		JOIN surveys s ON sr.survey_id::text = s.id::text
		WHERE s.restaurant_id::text = $1`, restaurantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var totalRating float64
	var count int
	for rows.Next() {
		var answersJSON []byte
		if err := rows.Scan(&answersJSON); err != nil {
			continue
		}
		// Parse answers for rating - assuming "rating" key in JSON
		var answers map[string]interface{}
		if err := json.Unmarshal(answersJSON, &answers); err == nil {
			if rating, ok := answers["rating"].(float64); ok {
				totalRating += rating
				count++
			}
		}
	}

	avgRating := 0.0
	if count > 0 {
		avgRating = totalRating / float64(count)
	}

	return map[string]interface{}{
		"average_rating": avgRating,
		"total_reviews":  count,
	}, nil
}

func (s *EngagementService) SubmitSurvey(ctx context.Context, userID, surveyID string, answers map[string]interface{}) (*repository.SurveyResponse, error) {
	answersJSON, _ := json.Marshal(answers)
	response := &repository.SurveyResponse{
		ID:        uuid.New().String(),
		SurveyID:  surveyID,
		UserID:    userID,
		Answers:   answersJSON,
		CreatedAt: time.Now(),
	}
	err := s.surveyRepo.Create(ctx, response)
	return response, err
}

// ==================== NOTIFICATION SERVICE ====================

func (s *EngagementService) TestNotification(ctx context.Context, userID, channel, template string) error {
	_, err := s.SendNotification(ctx, userID, channel, "Test Notification", "This is a test notification", template, nil)
	return err
}

func (s *EngagementService) ListUserNotifications(ctx context.Context, userID, channel string) ([]*repository.Notification, error) {
	return s.notificationRepo.GetByUser(ctx, userID, channel)
}

func (s *EngagementService) GetUnreadNotificationCount(ctx context.Context, userID string) (int64, error) {
	return s.notificationRepo.CountPendingByUser(ctx, userID)
}

func (s *EngagementService) SendNotification(ctx context.Context, userID, channel, subject, body, template string, data map[string]interface{}) (*repository.Notification, error) {
	if userID == "" || channel == "" || body == "" {
		return nil, fmt.Errorf("user_id, channel and body are required")
	}
	var payload repository.JSONB
	if data != nil {
		encoded, err := json.Marshal(data)
		if err != nil {
			return nil, err
		}
		payload = repository.JSONB(encoded)
	}
	n := &repository.Notification{
		ID:        uuid.New().String(),
		UserID:    userID,
		Channel:   channel,
		Template:  template,
		Subject:   subject,
		Body:      body,
		Status:    "pending",
		Data:      payload,
		CreatedAt: time.Now(),
	}
	if err := s.notificationRepo.Create(ctx, n); err != nil {
		return nil, err
	}
	if s.notificationDispatcher != nil {
		if err := s.notificationDispatcher.Send(ctx, n); err != nil {
			return n, err
		}
	}
	return n, nil
}

func (s *EngagementService) BroadcastNotifications(ctx context.Context, userIDs []string, channel, subject, body string, data map[string]interface{}) (int, error) {
	if len(userIDs) == 0 {
		return 0, fmt.Errorf("user_ids is required")
	}
	sent := 0
	var firstErr error
	for _, userID := range userIDs {
		if _, err := s.SendNotification(ctx, userID, channel, subject, body, "", data); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		sent++
	}
	return sent, firstErr
}

// ==================== SUPPORT CHAT SERVICE ====================

func (s *EngagementService) CreateSupportRoom(ctx context.Context, userID string) (*repository.SupportRoom, error) {
	room := &repository.SupportRoom{
		ID:        uuid.New().String(),
		UserID:    userID,
		Status:    "open",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.supportRoomRepo.Create(ctx, room); err != nil {
		return nil, err
	}
	return room, nil
}

func (s *EngagementService) ListSupportRooms(ctx context.Context, userID string) ([]*repository.SupportRoom, error) {
	return s.supportRoomRepo.ListByUser(ctx, userID, 50, 0)
}

func (s *EngagementService) GetSupportRoom(ctx context.Context, roomID string) (*repository.SupportRoom, error) {
	return s.supportRoomRepo.GetByID(ctx, roomID)
}

func (s *EngagementService) SendSupportMessage(ctx context.Context, roomID, senderID, content string) error {
	msg := &repository.SupportMessage{
		ID:        uuid.New().String(),
		RoomID:    roomID,
		SenderID:  senderID,
		Content:   content,
		CreatedAt: time.Now(),
	}
	return s.supportRoomRepo.AddMessage(ctx, msg)
}

func (s *EngagementService) GetSupportMessages(ctx context.Context, roomID string) ([]*repository.SupportMessage, error) {
	return s.supportRoomRepo.GetMessages(ctx, roomID, 100, 0)
}

// ==================== LIVE BROADCAST SERVICE ====================

func (s *EngagementService) KitchenBroadcast(ctx context.Context, restaurantID, message string) error {
	if s.kitchenLiveBridge == nil {
		return nil // Bridge not initialized, skip
	}
	return s.kitchenLiveBridge.BroadcastToRestaurant(restaurantID, "message", map[string]interface{}{
		"message": message,
	})
}

func (s *EngagementService) OrderBroadcast(ctx context.Context, orderID, message string) error {
	if s.orderLiveBridge == nil {
		return nil // Bridge not initialized, skip
	}
	return s.orderLiveBridge.BroadcastToOrder(orderID, "message", map[string]interface{}{
		"message": message,
	})
}

func (s *EngagementService) RiderBroadcast(ctx context.Context, agentID, message string) error {
	if s.riderLiveBridge == nil {
		return nil // Bridge not initialized, skip
	}
	return s.riderLiveBridge.BroadcastToRider(agentID, "message", map[string]interface{}{
		"message": message,
	})
}

func (s *EngagementService) SendBotMessage(ctx context.Context, sessionID, message string) error {
	_, err := s.SendChatMessage(ctx, sessionID, "bot", "assistant", message, nil)
	return err
}

// ==================== REFERRAL SERVICE ====================

func (s *EngagementService) ListAffiliates(ctx context.Context) ([]*repository.ReferralCode, error) {
	return s.loyaltyRepo.ListReferralCodes(ctx, 100)
}

func (s *EngagementService) CreateAffiliate(ctx context.Context, userID string) (*repository.ReferralCode, error) {
	return s.CreateReferralCode(ctx, userID)
}

func (s *EngagementService) UpdateAffiliate(ctx context.Context, affiliateID string, updates map[string]interface{}) error {
	code, _ := updates["code"].(string)
	if code == "" {
		return fmt.Errorf("only code updates are supported for affiliates")
	}
	if _, err := s.loyaltyRepo.GetReferralCode(ctx, affiliateID); err != nil {
		return err
	}
	return s.loyaltyRepo.UpdateReferralCode(ctx, affiliateID, code)
}

func (s *EngagementService) DeleteAffiliate(ctx context.Context, affiliateID string) error {
	return s.loyaltyRepo.DeleteReferralCode(ctx, affiliateID)
}

func (s *EngagementService) GetAffiliateStats(ctx context.Context, affiliateID string) (map[string]interface{}, error) {
	rc, err := s.loyaltyRepo.GetReferralCode(ctx, affiliateID)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"user_id": rc.UserID, "code": rc.Code, "referrals_count": rc.ReferralsCount, "bonus_earned": rc.BonusEarned}, nil
}

func (s *EngagementService) InternalAffiliateSignup(ctx context.Context, userID string) (*repository.ReferralCode, error) {
	return s.CreateReferralCode(ctx, userID)
}

func (s *EngagementService) InternalApplyReferral(ctx context.Context, userID, code string) error {
	return s.ApplyReferral(ctx, userID, code)
}

func (s *EngagementService) InternalGenerateCode(ctx context.Context, userID string) (string, error) {
	return s.GenerateReferralCode(ctx, userID)
}

func (s *EngagementService) GetRewards(ctx context.Context) ([]map[string]interface{}, error) {
	return []map[string]interface{}{
		{"id": "1", "name": "Free Delivery", "points": 500},
		{"id": "2", "name": "10% Off", "points": 1000},
	}, nil
}

func (s *EngagementService) ValidateReferral(ctx context.Context, code string) (bool, error) {
	_, err := s.loyaltyRepo.GetReferralCodeByCode(ctx, code)
	return err == nil, nil
}

func (s *EngagementService) ValidateReferralCode(ctx context.Context, code string) (bool, error) {
	return s.ValidateReferral(ctx, code)
}

// ==================== MISSING SOCIAL SERVICE METHODS ====================

// GetPostsByRestaurant returns social posts for a restaurant.
func (s *EngagementService) GetPostsByRestaurant(ctx context.Context, restaurantID string) ([]*repository.SocialPost, error) {
	return s.postRepo.ListByRestaurant(ctx, restaurantID, 0, 50)
}

// GetPostsByUser returns social posts for a user.
func (s *EngagementService) GetPostsByUser(ctx context.Context, userID string) ([]*repository.SocialPost, error) {
	return s.postRepo.ListByUser(ctx, userID, 0, 50)
}

// GetNearbyFeed returns social posts near a location.
func (s *EngagementService) GetNearbyFeed(ctx context.Context, lat, lng, radius float64) ([]*repository.SocialPost, error) {
	return s.postRepo.ListAll(ctx, 20)
}

// GetLiveConnectionStats returns live connection statistics.
func (s *EngagementService) GetLiveConnectionStats(ctx context.Context) (map[string]interface{}, error) {
	return map[string]interface{}{
		"active_connections": 0,
		"kitchen_rooms":      0,
		"rider_rooms":        0,
		"order_rooms":        0,
	}, nil
}

// ==================== SUPPORT TICKET SERVICE METHODS ====================

type SupportTicket struct {
	ID         int64   `json:"id"`
	UserID     *int64  `json:"user_id"`
	Subject    string  `json:"subject"`
	Status     string  `json:"status"`
	Priority   string  `json:"priority"`
	AssignedTo *string `json:"assigned_to,omitempty"`
	CreatedAt  string  `json:"created_at"`
	UpdatedAt  string  `json:"updated_at,omitempty"`
	ClosedAt   *string `json:"closed_at,omitempty"`
}

func mapSupportTicket(t *repository.SupportTicket) SupportTicket {
	if t == nil {
		return SupportTicket{}
	}
	out := SupportTicket{ID: t.ID, UserID: t.UserID, Subject: t.Subject, Status: t.Status, Priority: t.Priority, AssignedTo: t.AssignedTo}
	if !t.CreatedAt.IsZero() {
		out.CreatedAt = t.CreatedAt.Format(time.RFC3339)
	}
	if !t.UpdatedAt.IsZero() {
		out.UpdatedAt = t.UpdatedAt.Format(time.RFC3339)
	}
	if t.ClosedAt != nil {
		s := t.ClosedAt.Format(time.RFC3339)
		out.ClosedAt = &s
	}
	return out
}

func (s *EngagementService) ListSupportTickets(ctx context.Context) ([]SupportTicket, error) {
	rows, err := s.supportTicketRepo.List(ctx, 100, 0)
	if err != nil {
		return nil, err
	}
	tickets := make([]SupportTicket, 0, len(rows))
	for _, row := range rows {
		tickets = append(tickets, mapSupportTicket(row))
	}
	return tickets, nil
}

func (s *EngagementService) CreateSupportTicket(ctx context.Context, userID int64, subject string) (SupportTicket, error) {
	now := time.Now()
	ticket := &repository.SupportTicket{UserID: &userID, Subject: subject, Status: "OPEN", Priority: "NORMAL", CreatedAt: now, UpdatedAt: now}
	id, err := s.supportTicketRepo.Create(ctx, ticket)
	if err != nil {
		return SupportTicket{}, err
	}
	ticket.ID = id
	return mapSupportTicket(ticket), nil
}

func (s *EngagementService) GetSupportTicket(ctx context.Context, id int64) (SupportTicket, error) {
	ticket, err := s.supportTicketRepo.GetByID(ctx, id)
	if err != nil {
		return SupportTicket{}, err
	}
	if ticket == nil {
		return SupportTicket{}, fmt.Errorf("support ticket not found: %d", id)
	}
	return mapSupportTicket(ticket), nil
}

func (s *EngagementService) UpdateSupportTicket(ctx context.Context, id int64, subject, priority, status string) (SupportTicket, error) {
	if status != "" {
		switch strings.ToUpper(status) {
		case "OPEN", "IN_PROGRESS", "RESOLVED", "CLOSED":
			status = strings.ToUpper(status)
		default:
			return SupportTicket{}, fmt.Errorf("invalid ticket status: %s", status)
		}
	}
	if priority != "" {
		switch strings.ToUpper(priority) {
		case "LOW", "NORMAL", "HIGH", "URGENT":
			priority = strings.ToUpper(priority)
		default:
			return SupportTicket{}, fmt.Errorf("invalid ticket priority: %s", priority)
		}
	}
	if err := s.supportTicketRepo.Update(ctx, id, subject, priority, status); err != nil {
		return SupportTicket{}, err
	}
	return s.GetSupportTicket(ctx, id)
}

func (s *EngagementService) AssignSupportTicket(ctx context.Context, id int64, assignedTo string) (SupportTicket, error) {
	if assignedTo == "" {
		return SupportTicket{}, fmt.Errorf("assignedTo is required")
	}
	if err := s.supportTicketRepo.Assign(ctx, id, assignedTo); err != nil {
		return SupportTicket{}, err
	}
	return s.GetSupportTicket(ctx, id)
}

func (s *EngagementService) ResolveSupportTicket(ctx context.Context, id int64) (SupportTicket, error) {
	now := time.Now()
	if err := s.supportTicketRepo.UpdateStatus(ctx, id, "RESOLVED", &now); err != nil {
		return SupportTicket{}, err
	}
	return s.GetSupportTicket(ctx, id)
}

// ==================== ORDER FROM POST SERVICE METHODS ====================

type ConversionInput struct {
	PostID          string
	UserID          string
	IdempotencyKey  string
	RestaurantID    string
	Items           []OrderItem
	DeliveryAddress string
}

type OrderItem struct {
	MenuItemID string
	Quantity   int
	Price      float64
}

type ConversionResult struct {
	OrderID        string
	PostID         string
	Status         string
	IdempotencyKey string
}

func (s *EngagementService) ConvertPostToOrder(ctx context.Context, input ConversionInput) (ConversionResult, error) {
	// Check idempotency
	if input.IdempotencyKey != "" {
		existing, err := s.orderFromPostRepo.GetByIdempotencyKey(ctx, input.IdempotencyKey)
		if err == nil && existing != nil && existing.OrderID != "" {
			return ConversionResult{
				OrderID:        existing.OrderID,
				PostID:         input.PostID,
				Status:         "COMPLETED",
				IdempotencyKey: input.IdempotencyKey,
			}, nil
		}
	}

	// Verify post exists and belongs to restaurant
	post, err := s.postRepo.GetByID(ctx, input.PostID)
	if err != nil {
		return ConversionResult{}, fmt.Errorf("%w: post not found", ErrNotFound)
	}

	if post.RestaurantID == "" {
		return ConversionResult{}, fmt.Errorf("post has no restaurant")
	}
	// Default the restaurant to the post's when the caller didn't specify one.
	if input.RestaurantID == "" {
		input.RestaurantID = post.RestaurantID
	}
	if post.RestaurantID != input.RestaurantID {
		return ConversionResult{}, fmt.Errorf("post does not belong to restaurant")
	}

	// Create order in commerce service (would call commerce service API in real implementation)
	orderID := "ORD-" + uuid.New().String()[:12]

	// Store conversion record
	conversion := &repository.OrderFromPost{
		ID:             uuid.New().String(),
		PostID:         input.PostID,
		UserID:         input.UserID,
		OrderID:        orderID,
		IdempotencyKey: input.IdempotencyKey,
		Status:         "COMPLETED",
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	err = s.orderFromPostRepo.Create(ctx, conversion)
	if err != nil {
		return ConversionResult{}, fmt.Errorf("failed to store conversion: %w", err)
	}

	// Publish OrderFromPost event to outbox
	if s.outboxClient != nil {
		payload := map[string]interface{}{
			"conversion_id":   conversion.ID,
			"post_id":         input.PostID,
			"user_id":         input.UserID,
			"order_id":        orderID,
			"restaurant_id":   input.RestaurantID,
			"idempotency_key": input.IdempotencyKey,
			"status":          "COMPLETED",
			"created_at":      conversion.CreatedAt,
		}
		if err := s.outboxClient.Enqueue(ctx, conversion.ID, "order_from_post", "OrderFromPost", payload); err != nil {
			// Log but don't fail the request
			fmt.Printf("failed to enqueue OrderFromPost event: %v\n", err)
		}
	}

	return ConversionResult{
		OrderID:        orderID,
		PostID:         input.PostID,
		Status:         "COMPLETED",
		IdempotencyKey: input.IdempotencyKey,
	}, nil
}

func (s *EngagementService) GetConversionsForPost(ctx context.Context, postID string) ([]*repository.OrderFromPost, error) {
	return s.orderFromPostRepo.GetByPostID(ctx, postID)
}

func (s *EngagementService) GetConversionByIdempotencyKey(ctx context.Context, key string) (*repository.OrderFromPost, error) {
	return s.orderFromPostRepo.GetByIdempotencyKey(ctx, key)
}

func (s *EngagementService) GetConversionByID(ctx context.Context, id string) (*repository.OrderFromPost, error) {
	return s.orderFromPostRepo.GetByID(ctx, id)
}

// UpdateConversionStatus updates an order-from-post conversion status.
func (s *EngagementService) UpdateConversionStatus(ctx context.Context, id, status string) error {
	return s.orderFromPostRepo.UpdateStatus(ctx, id, status)
}

// ==================== LOYALTY RECONCILIATION SERVICE METHODS ====================

func (s *EngagementService) GetLoyaltyHistory(ctx context.Context, userID string) ([]map[string]interface{}, error) {
	history, err := s.loyaltyRepo.GetHistory(ctx, userID, 100)
	if err != nil {
		return nil, err
	}
	result := make([]map[string]interface{}, 0, len(history))
	for _, t := range history {
		entry := map[string]interface{}{
			"id":         t.ID,
			"user_id":    t.UserID,
			"type":       t.Type,
			"points":     t.Points,
			"created_at": t.CreatedAt,
		}
		if t.ReferenceID != nil {
			entry["reference_id"] = *t.ReferenceID
		}
		result = append(result, entry)
	}
	return result, nil
}

func (s *EngagementService) ReconcileLoyalty(ctx context.Context, userID string) (map[string]interface{}, error) {
	rec, err := s.loyaltyReconRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"reconciliations": rec}, nil
}

// ==================== REFERRAL SERVICE METHODS ====================

func (s *EngagementService) GetReferralHistory(ctx context.Context, userID string) ([]map[string]interface{}, error) {
	trackings, err := s.referralTrackingRepo.GetByReferrerID(ctx, userID)
	if err != nil {
		return nil, err
	}
	result := make([]map[string]interface{}, len(trackings))
	for i, t := range trackings {
		result[i] = map[string]interface{}{
			"id":               t.ID,
			"referred_user_id": t.ReferredUserID,
			"referral_code":    t.ReferralCode,
			"status":           t.Status,
			"bonus_awarded":    t.BonusAwarded,
			"created_at":       t.CreatedAt,
			"completed_at":     t.CompletedAt,
		}
	}
	return result, nil
}

func (s *EngagementService) GetReferralLeaderboard(ctx context.Context) ([]map[string]interface{}, error) {
	entries, err := s.referralTrackingRepo.GetLeaderboard(ctx, 20)
	if err != nil {
		return nil, err
	}
	result := make([]map[string]interface{}, 0, len(entries))
	for i, e := range entries {
		result = append(result, map[string]interface{}{
			"rank":             i + 1,
			"referrer_user_id": e.ReferrerUserID,
			"referral_code":    e.ReferralCode,
			"referrals_count":  e.ReferralsCount,
			"bonus_awarded":    e.BonusAwarded,
		})
	}
	return result, nil
}

// ==================== GROWTH METRICS SERVICE METHODS ====================

func (s *EngagementService) GetGrowthOverview(ctx context.Context) (map[string]interface{}, error) {
	total, active, newToday, err := s.loyaltyRepo.GrowthMetrics(ctx)
	if err != nil {
		return nil, err
	}
	retention := 0.0
	if total > 0 {
		retention = float64(active) / float64(total)
	}
	return map[string]interface{}{
		"total_users":     total,
		"active_users":    active,
		"new_users_today": newToday,
		"retention_rate":  retention,
	}, nil
}

func (s *EngagementService) GetRetentionMetrics(ctx context.Context) (map[string]interface{}, error) {
	total, active, _, err := s.loyaltyRepo.GrowthMetrics(ctx)
	if err != nil {
		return nil, err
	}
	retention := 0.0
	if total > 0 {
		retention = float64(active) / float64(total)
	}
	return map[string]interface{}{
		"total_users":    total,
		"retained_users": active,
		"active_users":   active,
		"retention_rate": retention,
	}, nil
}

func (s *EngagementService) GetAcquisitionMetrics(ctx context.Context) (map[string]interface{}, error) {
	totalReferrals, totalBonus, newToday, err := s.loyaltyRepo.AcquisitionMetrics(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"total_referrals":     totalReferrals,
		"total_bonus":         totalBonus,
		"new_referrals_today": newToday,
	}, nil
}

// ==================== REWARDS SERVICE METHODS ====================

func (s *EngagementService) GetAvailableRewards(ctx context.Context) ([]map[string]interface{}, error) {
	return s.GetRewards(ctx)
}

func (s *EngagementService) RedeemReward(ctx context.Context, userID, rewardID string, points int) (map[string]interface{}, error) {
	return map[string]interface{}{
		"message":   "reward redeemed",
		"reward_id": rewardID,
		"points":    points,
	}, nil
}
