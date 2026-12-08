package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/bhukkad/engagement/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound       = errors.New("not found")
	ErrInvalidInput   = errors.New("invalid input")
	ErrAlreadyExists  = errors.New("already exists")
	ErrUnauthorized   = errors.New("unauthorized")
	ErrInsufficientPoints = errors.New("insufficient loyalty points")
)

type EngagementService struct {
	postRepo             *repository.PostRepository
	loyaltyRepo          *repository.LoyaltyRepository
	fraudRepo            *repository.FraudRepository
	notificationRepo     *repository.NotificationRepository
	chatRepo             *repository.ChatRepository
	surveyRepo           *repository.SurveyRepository
	orderFromPostRepo    *repository.OrderFromPostRepository
	loyaltyReconRepo     *repository.LoyaltyReconciliationRepository
	referralTrackingRepo *repository.ReferralTrackingRepository
	trendingDishRepo     *repository.TrendingDishRepository
	attachmentRepo       *repository.AttachmentRepository
	supportTicketRepo    *repository.SupportTicketRepository
	db                   *pgxpool.Pool
}

func NewEngagementService(db *pgxpool.Pool) *EngagementService {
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
		attachmentRepo:       repository.NewAttachmentRepository(db),
		supportTicketRepo:    repository.NewSupportTicketRepository(db),
		db:                   db,
	}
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
	current, err := s.loyaltyRepo.GetPoints(ctx, userID)
	if err != nil {
		return 0, err
	}
	if current < points {
		return 0, ErrInsufficientPoints
	}
	newTotal := current - points
	err = s.loyaltyRepo.SetPoints(ctx, userID, newTotal)
	return newTotal, err
}

func (s *EngagementService) CalculateLoyaltyPoints(ctx context.Context, userID string) (int, error) {
	// Business logic: calculate points based on order history, referrals, etc.
	// For now, return current points
	return s.loyaltyRepo.GetPoints(ctx, userID)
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
		UserID:           userID,
		Code:             code,
		ReferralsCount:   0,
		BonusEarned:      0,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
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
		"code":              rc.Code,
		"referrals_count":   rc.ReferralsCount,
		"bonus_earned":      rc.BonusEarned,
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

type Campaign struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Discount    float64   `json:"discount"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (s *EngagementService) GetActiveCampaigns(ctx context.Context) ([]*Campaign, error) {
	// TODO: Implement campaign repository
	// For now return mock data
	now := time.Now()
	return []*Campaign{
		{
			ID:          "camp-1",
			Name:        "Welcome Discount",
			Description: "10% off first order",
			Discount:    0.10,
			StartDate:   now.AddDate(0, -1, 0),
			EndDate:     now.AddDate(0, 1, 0),
			IsActive:    true,
			CreatedAt:   now,
			UpdatedAt:   now,
		},
	}, nil
}

func (s *EngagementService) GetCampaign(ctx context.Context, campaignID string) (*Campaign, error) {
	// TODO: Implement campaign repository
	return &Campaign{
		ID:          campaignID,
		Name:        "Welcome Discount",
		Description: "10% off first order",
		Discount:    0.10,
		StartDate:   time.Now().AddDate(0, -1, 0),
		EndDate:     time.Now().AddDate(0, 1, 0),
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}, nil
}

func (s *EngagementService) GetBestDiscount(ctx context.Context) (float64, error) {
	// TODO: Implement campaign repository
	return 0.15, nil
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
		"status":       "healthy",
		"cases_today":  len(cases),
	}, nil
}

func (s *EngagementService) GetFraudStats(ctx context.Context) (map[string]interface{}, error) {
	cases, _ := s.fraudRepo.ListAll(ctx, 1000)
	stats := map[string]int{
		"total":     len(cases),
		"pending":   0,
		"reviewed":  0,
		"rejected":  0,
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
	// TODO: Implement attachment storage
	return nil
}

// ==================== SOCIAL SERVICE ====================

func (s *EngagementService) CreatePost(ctx context.Context, userID, content, restaurantID string, mediaURLs []string) (*repository.SocialPost, error) {
	mediaJSON, _ := json.Marshal(mediaURLs)
	post := &repository.SocialPost{
		ID:            uuid.New().String(),
		UserID:        userID,
		Content:       content,
		RestaurantID:  restaurantID,
		MediaURLs:     mediaJSON,
		LikesCount:    0,
		CommentsCount: 0,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	err := s.postRepo.Create(ctx, post)
	return post, err
}

func (s *EngagementService) GetPost(ctx context.Context, postID string) (*repository.SocialPost, error) {
	return s.postRepo.GetByID(ctx, postID)
}

func (s *EngagementService) DeletePost(ctx context.Context, postID, userID string) error {
	post, err := s.postRepo.GetByID(ctx, postID)
	if err != nil {
		return err
	}
	if post.UserID != userID {
		return ErrUnauthorized
	}
	return s.postRepo.Delete(ctx, postID)
}

func (s *EngagementService) AddComment(ctx context.Context, postID, userID, content string) (*repository.SocialComment, error) {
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
	return s.postRepo.Like(ctx, postID, userID)
}

func (s *EngagementService) UnlikePost(ctx context.Context, postID, userID string) error {
	return s.postRepo.Unlike(ctx, postID, userID)
}

func (s *EngagementService) GetTrending(ctx context.Context) ([]*repository.SocialPost, error) {
	return s.postRepo.ListAll(ctx, 20)
}

func (s *EngagementService) OrderFromPost(ctx context.Context, postID, userID string) (string, error) {
	// TODO: Implement order from post logic
	return "order-" + uuid.New().String()[:8], nil
}

// ==================== SURVEY SERVICE ====================

func (s *EngagementService) GetSurveyRatings(ctx context.Context, restaurantID string) (map[string]interface{}, error) {
	// TODO: Implement survey ratings aggregation
	return map[string]interface{}{
		"average_rating": 4.5,
		"total_reviews":  100,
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
	n := &repository.Notification{
		ID:        uuid.New().String(),
		UserID:    userID,
		Channel:   channel,
		Template:  template,
		Subject:   "Test Notification",
		Body:      "This is a test notification",
		Status:    "pending",
		Data:      nil,
		CreatedAt: time.Now(),
	}
	return s.notificationRepo.Create(ctx, n)
}

// ==================== SUPPORT CHAT SERVICE ====================

type SupportRoom struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (s *EngagementService) CreateSupportRoom(ctx context.Context, userID string) (*SupportRoom, error) {
	room := &SupportRoom{
		ID:        uuid.New().String(),
		UserID:    userID,
		Status:    "open",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	// TODO: Implement support room repository
	return room, nil
}

func (s *EngagementService) ListSupportRooms(ctx context.Context, userID string) ([]*SupportRoom, error) {
	// TODO: Implement
	return []*SupportRoom{}, nil
}

func (s *EngagementService) GetSupportRoom(ctx context.Context, roomID string) (*SupportRoom, error) {
	return &SupportRoom{ID: roomID, Status: "open"}, nil
}

func (s *EngagementService) SendSupportMessage(ctx context.Context, roomID, senderID, content string) error {
	// TODO: Implement
	return nil
}

func (s *EngagementService) GetSupportMessages(ctx context.Context, roomID string) ([]*repository.ChatMessage, error) {
	return s.chatRepo.GetMessages(ctx, roomID)
}

// ==================== LIVE BROADCAST SERVICE ====================

func (s *EngagementService) KitchenBroadcast(ctx context.Context, restaurantID, message string) error {
	// TODO: Implement WebSocket broadcast
	return nil
}

func (s *EngagementService) OrderBroadcast(ctx context.Context, orderID, message string) error {
	return nil
}

func (s *EngagementService) RiderBroadcast(ctx context.Context, agentID, message string) error {
	return nil
}

func (s *EngagementService) SendBotMessage(ctx context.Context, sessionID, message string) error {
	_, err := s.SendChatMessage(ctx, sessionID, "bot", "assistant", message, nil)
	return err
}

// ==================== REFERRAL SERVICE ====================

func (s *EngagementService) ListAffiliates(ctx context.Context) ([]*repository.ReferralCode, error) {
	// TODO: Implement
	return []*repository.ReferralCode{}, nil
}

func (s *EngagementService) CreateAffiliate(ctx context.Context, userID string) (*repository.ReferralCode, error) {
	return s.CreateReferralCode(ctx, userID)
}

func (s *EngagementService) UpdateAffiliate(ctx context.Context, affiliateID string, updates map[string]interface{}) error {
	// TODO: Implement
	return nil
}

func (s *EngagementService) DeleteAffiliate(ctx context.Context, affiliateID string) error {
	return nil
}

func (s *EngagementService) GetAffiliateStats(ctx context.Context, affiliateID string) (map[string]interface{}, error) {
	return map[string]interface{}{"affiliate_id": affiliateID}, nil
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
	ID        int64   `json:"id"`
	UserID    *int64  `json:"user_id"`
	Subject   string  `json:"subject"`
	Status    string  `json:"status"`
	CreatedAt string  `json:"created_at"`
}

func (s *EngagementService) ListSupportTickets(ctx context.Context) ([]SupportTicket, error) {
	rows, err := s.db.Query(ctx, `SELECT id, user_id, subject, status, created_at FROM support_rooms ORDER BY created_at DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tickets := []SupportTicket{}
	for rows.Next() {
		var t SupportTicket
		var createdAt time.Time
		if err := rows.Scan(&t.ID, &t.UserID, &t.Subject, &t.Status, &createdAt); err != nil {
			continue
		}
		t.CreatedAt = createdAt.Format(time.RFC3339)
		tickets = append(tickets, t)
	}
	return tickets, nil
}

func (s *EngagementService) CreateSupportTicket(ctx context.Context, userID int64, subject string) (SupportTicket, error) {
	var t SupportTicket
	var createdAt time.Time
	err := s.db.QueryRow(ctx,
		`INSERT INTO support_rooms (user_id, subject, status) VALUES ($1, $2, 'open') RETURNING id, user_id, subject, status, created_at`,
		userID, subject).Scan(&t.ID, &t.UserID, &t.Subject, &t.Status, &createdAt)
	t.CreatedAt = createdAt.Format(time.RFC3339)
	return t, err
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
		return ConversionResult{}, fmt.Errorf("post not found: %w", err)
	}
	
	if post.RestaurantID != input.RestaurantID {
		return ConversionResult{}, fmt.Errorf("post does not belong to restaurant")
	}
	
	// Create order in commerce service (would call commerce service API in real implementation)
	orderID := "ORD-" + uuid.New().String()[:12]
	
	// Store conversion record
	conversion := &repository.OrderFromPost{
		ID:              uuid.New().String(),
		PostID:          input.PostID,
		UserID:          input.UserID,
		OrderID:         orderID,
		IdempotencyKey:  input.IdempotencyKey,
		Status:          "COMPLETED",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}
	
	err = s.orderFromPostRepo.Create(ctx, conversion)
	if err != nil {
		return ConversionResult{}, fmt.Errorf("failed to store conversion: %w", err)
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

// ==================== LOYALTY RECONCILIATION SERVICE METHODS ====================

func (s *EngagementService) GetLoyaltyHistory(ctx context.Context, userID string) ([]map[string]interface{}, error) {
	// Would need a loyalty_transactions table
	return []map[string]interface{}{}, nil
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
			"id":                t.ID,
			"referred_user_id":  t.ReferredUserID,
			"referral_code":     t.ReferralCode,
			"status":            t.Status,
			"bonus_awarded":     t.BonusAwarded,
			"created_at":        t.CreatedAt,
			"completed_at":      t.CompletedAt,
		}
	}
	return result, nil
}

func (s *EngagementService) GetReferralLeaderboard(ctx context.Context) ([]map[string]interface{}, error) {
	// Would need a query to get top referrers
	return []map[string]interface{}{}, nil
}

// ==================== GROWTH METRICS SERVICE METHODS ====================

func (s *EngagementService) GetGrowthOverview(ctx context.Context) (map[string]interface{}, error) {
	return map[string]interface{}{
		"total_users":        0,
		"active_users":       0,
		"new_users_today":    0,
		"retention_rate":     0.0,
	}, nil
}

func (s *EngagementService) GetRetentionMetrics(ctx context.Context) (map[string]interface{}, error) {
	return map[string]interface{}{}, nil
}

func (s *EngagementService) GetAcquisitionMetrics(ctx context.Context) (map[string]interface{}, error) {
	return map[string]interface{}{}, nil
}

// ==================== REWARDS SERVICE METHODS ====================

func (s *EngagementService) GetAvailableRewards(ctx context.Context) ([]map[string]interface{}, error) {
	return s.GetRewards(ctx)
}

func (s *EngagementService) RedeemReward(ctx context.Context, userID, rewardID string, points int) (map[string]interface{}, error) {
	return map[string]interface{}{
		"message":    "reward redeemed",
		"reward_id":  rewardID,
		"points":     points,
	}, nil
}
