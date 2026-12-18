package service

import (
	"context"
	"time"

	"github.com/bhukkad/engagement/internal/repository"
	"github.com/bhukkad/engagement/internal/service/notification"
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5"
)

// ChatbotSSEHandlerInterface defines the contract for the chatbot SSE handler.
type ChatbotSSEHandlerInterface interface {
	HandleSSE(c *fiber.Ctx) error
}

// EngagementServiceInterface defines the contract for the engagement service.
type EngagementServiceInterface interface {
	// Loyalty
	GetLoyaltyPoints(ctx context.Context, userID string) (int, error)
	CreditLoyaltyPoints(ctx context.Context, userID string, points int) (int, error)
	RedeemLoyaltyPoints(ctx context.Context, userID string, points int) (int, error)
	CalculateLoyaltyPoints(ctx context.Context, userID string) (int, error)
	GetReferralCode(ctx context.Context, userID string) (*repository.ReferralCode, error)
	GetReferralCodeByCode(ctx context.Context, code string) (*repository.ReferralCode, error)
	CreateReferralCode(ctx context.Context, userID string) (*repository.ReferralCode, error)
	GetReferralStats(ctx context.Context, userID string) (map[string]interface{}, error)
	ApplyReferral(ctx context.Context, userID, code string) error
	GenerateReferralCode(ctx context.Context, userID string) (string, error)
	GenerateReferral(ctx context.Context, userID string) (*repository.ReferralCode, error)

	// Campaign
	GetActiveCampaigns(ctx context.Context) ([]*repository.Campaign, error)
	GetCampaign(ctx context.Context, campaignID string) (*repository.Campaign, error)
	GetBestDiscount(ctx context.Context) (float64, error)
	CreateCampaign(ctx context.Context, c *repository.Campaign) error
	UpdateCampaign(ctx context.Context, c *repository.Campaign) error
	DeleteCampaign(ctx context.Context, id string) error
	ListCampaigns(ctx context.Context, limit, offset int) ([]*repository.Campaign, error)

	// Fraud
	GetFraudCases(ctx context.Context, userID string) ([]*repository.FraudCase, error)
	GetFraudCase(ctx context.Context, caseID string) (*repository.FraudCase, error)
	ReviewFraudCase(ctx context.Context, caseID, status string) error
	GetFraudConfig(ctx context.Context) (map[string]interface{}, error)
	GetFraudHealth(ctx context.Context) (map[string]interface{}, error)
	GetFraudStats(ctx context.Context) (map[string]interface{}, error)
	GetFraudAlerts(ctx context.Context) ([]*repository.FraudCase, error)
	GetFraudAlertStats(ctx context.Context) (map[string]interface{}, error)
	ReviewFraudAlert(ctx context.Context, alertID, status string) error
	GetSupportFraudStats(ctx context.Context) (map[string]interface{}, error)

	// Chat
	CreateChatSession(ctx context.Context, userID, restaurantID, agentID string) (*repository.ChatSession, error)
	GetChatSession(ctx context.Context, sessionID string) (*repository.ChatSession, error)
	CloseChatSession(ctx context.Context, sessionID string) error
	SendChatMessage(ctx context.Context, sessionID, senderID, senderType, content string, metadata map[string]interface{}) (*repository.ChatMessage, error)
	GetChatMessages(ctx context.Context, sessionID string) ([]*repository.ChatMessage, error)
	AddMessageAttachments(ctx context.Context, messageID string, attachments []string) error

	// Social
	CreatePost(ctx context.Context, userID, content, restaurantID string, mediaURLs []string) (*repository.SocialPost, error)
	GetPost(ctx context.Context, postID string) (*repository.SocialPost, error)
	DeletePost(ctx context.Context, postID, userID string) error
	AddComment(ctx context.Context, postID, userID, content string) (*repository.SocialComment, error)
	GetComments(ctx context.Context, postID string) ([]*repository.SocialComment, error)
	LikePost(ctx context.Context, postID, userID string) error
	UnlikePost(ctx context.Context, postID, userID string) error
	GetTrending(ctx context.Context) ([]*repository.SocialPost, error)
	OrderFromPost(ctx context.Context, postID, userID string) (string, error)
	GetPostsByRestaurant(ctx context.Context, restaurantID string) ([]*repository.SocialPost, error)
	GetPostsByUser(ctx context.Context, userID string) ([]*repository.SocialPost, error)
	GetNearbyFeed(ctx context.Context, lat, lng, radius float64) ([]*repository.SocialPost, error)

	// Survey
	GetSurveyRatings(ctx context.Context, restaurantID string) (map[string]interface{}, error)
	SubmitSurvey(ctx context.Context, userID, surveyID string, answers map[string]interface{}) (*repository.SurveyResponse, error)

	// Notification
	TestNotification(ctx context.Context, userID, channel, template string) error
	ListUserNotifications(ctx context.Context, userID, channel string) ([]*repository.Notification, error)
	GetUnreadNotificationCount(ctx context.Context, userID string) (int64, error)
	SendNotification(ctx context.Context, userID, channel, subject, body, template string, data map[string]interface{}) (*repository.Notification, error)
	BroadcastNotifications(ctx context.Context, userIDs []string, channel, subject, body string, data map[string]interface{}) (int, error)

	// Support Chat
	CreateSupportRoom(ctx context.Context, userID string) (*repository.SupportRoom, error)
	ListSupportRooms(ctx context.Context, userID string) ([]*repository.SupportRoom, error)
	GetSupportRoom(ctx context.Context, roomID string) (*repository.SupportRoom, error)
	SendSupportMessage(ctx context.Context, roomID, senderID, content string) error
	GetSupportMessages(ctx context.Context, roomID string) ([]*repository.SupportMessage, error)

	// Live Broadcast
	KitchenBroadcast(ctx context.Context, restaurantID, message string) error
	OrderBroadcast(ctx context.Context, orderID, message string) error
	RiderBroadcast(ctx context.Context, agentID, message string) error
	SendBotMessage(ctx context.Context, sessionID, message string) error
	GetLiveConnectionStats(ctx context.Context) (map[string]interface{}, error)

	// Referral
	ListAffiliates(ctx context.Context) ([]*repository.ReferralCode, error)
	CreateAffiliate(ctx context.Context, userID string) (*repository.ReferralCode, error)
	UpdateAffiliate(ctx context.Context, affiliateID string, updates map[string]interface{}) error
	DeleteAffiliate(ctx context.Context, affiliateID string) error
	GetAffiliateStats(ctx context.Context, affiliateID string) (map[string]interface{}, error)
	InternalAffiliateSignup(ctx context.Context, userID string) (*repository.ReferralCode, error)
	InternalApplyReferral(ctx context.Context, userID, code string) error
	InternalGenerateCode(ctx context.Context, userID string) (string, error)
	GetRewards(ctx context.Context) ([]map[string]interface{}, error)
	ValidateReferral(ctx context.Context, code string) (bool, error)
	ValidateReferralCode(ctx context.Context, code string) (bool, error)

	// Support Ticket
	ListSupportTickets(ctx context.Context) ([]SupportTicket, error)
	CreateSupportTicket(ctx context.Context, userID int64, subject string) (SupportTicket, error)
	GetSupportTicket(ctx context.Context, id int64) (SupportTicket, error)
	UpdateSupportTicket(ctx context.Context, id int64, subject, priority, status string) (SupportTicket, error)
	AssignSupportTicket(ctx context.Context, id int64, assignedTo string) (SupportTicket, error)
	ResolveSupportTicket(ctx context.Context, id int64) (SupportTicket, error)

	// Order From Post
	ConvertPostToOrder(ctx context.Context, input ConversionInput) (ConversionResult, error)
	GetConversionsForPost(ctx context.Context, postID string) ([]*repository.OrderFromPost, error)
	GetConversionByIdempotencyKey(ctx context.Context, key string) (*repository.OrderFromPost, error)
	GetConversionByID(ctx context.Context, id string) (*repository.OrderFromPost, error)
	UpdateConversionStatus(ctx context.Context, id, status string) error

	// Loyalty Reconciliation
	GetLoyaltyHistory(ctx context.Context, userID string) ([]map[string]interface{}, error)
	ReconcileLoyalty(ctx context.Context, userID string) (map[string]interface{}, error)

	// Referral History
	GetReferralHistory(ctx context.Context, userID string) ([]map[string]interface{}, error)
	GetReferralLeaderboard(ctx context.Context) ([]map[string]interface{}, error)

	// Growth Metrics
	GetGrowthOverview(ctx context.Context) (map[string]interface{}, error)
	GetRetentionMetrics(ctx context.Context) (map[string]interface{}, error)
	GetAcquisitionMetrics(ctx context.Context) (map[string]interface{}, error)

	// Rewards
	GetAvailableRewards(ctx context.Context) ([]map[string]interface{}, error)
	RedeemReward(ctx context.Context, userID, rewardID string, points int) (map[string]interface{}, error)

	// Chatbot SSE Handler
	GetChatbotSSEHandler() ChatbotSSEHandlerInterface

	SetNotificationDispatcher(d *notification.NotificationDispatcher)
}

// Repository interfaces for mocking
type PostRepositoryInterface interface {
	Create(ctx context.Context, p *repository.SocialPost) error
	GetByID(ctx context.Context, id string) (*repository.SocialPost, error)
	Update(ctx context.Context, p *repository.SocialPost) error
	Delete(ctx context.Context, id string) error
	ListByRestaurant(ctx context.Context, restaurantID string, page, size int) ([]*repository.SocialPost, error)
	ListByUser(ctx context.Context, userID string, page, size int) ([]*repository.SocialPost, error)
	ListAll(ctx context.Context, limit int) ([]*repository.SocialPost, error)
	Like(ctx context.Context, postID, userID string) error
	Unlike(ctx context.Context, postID, userID string) error
	IsLiked(ctx context.Context, postID, userID string) (bool, error)
	AddComment(ctx context.Context, c *repository.SocialComment) error
	GetComments(ctx context.Context, postID string) ([]*repository.SocialComment, error)
}

type LoyaltyRepositoryInterface interface {
	GetPoints(ctx context.Context, userID string) (int, error)
	AddPoints(ctx context.Context, userID string, points int) (int, error)
	RedeemPoints(ctx context.Context, userID string, points int) (int, error)
	GetReferralCode(ctx context.Context, userID string) (*repository.ReferralCode, error)
	GetReferralCodeByCode(ctx context.Context, code string) (*repository.ReferralCode, error)
	CreateReferralCode(ctx context.Context, rc *repository.ReferralCode) error
	IncrementReferral(ctx context.Context, code string) error
	ListReferralCodes(ctx context.Context, limit int) ([]*repository.ReferralCode, error)
	UpdateReferralCode(ctx context.Context, userID, code string) error
	DeleteReferralCode(ctx context.Context, userID string) error
	GetHistory(ctx context.Context, userID string, limit int) ([]*repository.LoyaltyTransaction, error)
	GrowthMetrics(ctx context.Context) (total, active, newToday int64, err error)
	AcquisitionMetrics(ctx context.Context) (totalReferrals, totalBonus, newToday int64, err error)
	SetPoints(ctx context.Context, userID string, points int) error
}

type FraudRepositoryInterface interface {
	Create(ctx context.Context, fc *repository.FraudCase) error
	GetByID(ctx context.Context, id string) (*repository.FraudCase, error)
	Update(ctx context.Context, fc *repository.FraudCase) error
	ListByUser(ctx context.Context, userID string) ([]*repository.FraudCase, error)
	ListAll(ctx context.Context, limit int) ([]*repository.FraudCase, error)
	ListByStatus(ctx context.Context, status string) ([]*repository.FraudCase, error)
}

type NotificationRepositoryInterface interface {
	Create(ctx context.Context, n *repository.Notification) error
	GetByUser(ctx context.Context, userID, channel string) ([]*repository.Notification, error)
	CountPendingByUser(ctx context.Context, userID string) (int64, error)
}

type ChatRepositoryInterface interface {
	CreateSession(ctx context.Context, session *repository.ChatSession) error
	GetSession(ctx context.Context, sessionID string) (*repository.ChatSession, error)
	UpdateSession(ctx context.Context, session *repository.ChatSession) error
	AddMessage(ctx context.Context, msg *repository.ChatMessage) error
	GetMessages(ctx context.Context, sessionID string) ([]*repository.ChatMessage, error)
}

type SurveyRepositoryInterface interface {
	Create(ctx context.Context, sr *repository.SurveyResponse) error
}

type OrderFromPostRepositoryInterface interface {
	Create(ctx context.Context, ofp *repository.OrderFromPost) error
	GetByID(ctx context.Context, id string) (*repository.OrderFromPost, error)
	GetByPostID(ctx context.Context, postID string) ([]*repository.OrderFromPost, error)
	GetByIdempotencyKey(ctx context.Context, key string) (*repository.OrderFromPost, error)
	UpdateStatus(ctx context.Context, id, status string) error
}

type LoyaltyReconciliationRepositoryInterface interface {
	Create(ctx context.Context, lr *repository.LoyaltyReconciliation) error
	GetByID(ctx context.Context, id string) (*repository.LoyaltyReconciliation, error)
	GetByUserID(ctx context.Context, userID string) ([]*repository.LoyaltyReconciliation, error)
	GetByStatus(ctx context.Context, status string, limit int) ([]*repository.LoyaltyReconciliation, error)
	UpdateStatus(ctx context.Context, id, status string, resolvedAt *time.Time) error
}

// DBPoolInterface defines the database operations needed by services
type DBPoolInterface interface {
	QueryRow(ctx context.Context, query string, args ...interface{}) pgx.Row
	Query(ctx context.Context, query string, args ...interface{}) (pgx.Rows, error)
	Exec(ctx context.Context, query string, args ...interface{}) (pgconn.CommandTag, error)
}

type ReferralTrackingRepositoryInterface interface {
	Create(ctx context.Context, rt *repository.ReferralTracking) error
	GetByReferredID(ctx context.Context, referredID string) (*repository.ReferralTracking, error)
	GetByReferrerID(ctx context.Context, referrerID string) ([]*repository.ReferralTracking, error)
	UpdateStatus(ctx context.Context, id, status string, completedAt *time.Time, bonus int) error
	GetLeaderboard(ctx context.Context, limit int) ([]*repository.ReferralLeaderboardEntry, error)
}

type TrendingDishRepositoryInterface interface {
	Create(ctx context.Context, td *repository.TrendingDish) error
	GetByRestaurantID(ctx context.Context, restaurantID string, limit int) ([]*repository.TrendingDish, error)
	GetTopTrending(ctx context.Context, limit int) ([]*repository.TrendingDish, error)
}

type AttachmentRepositoryInterface interface {
	Create(ctx context.Context, a *repository.Attachment) error
	GetByEntity(ctx context.Context, entityType, entityID string) ([]*repository.Attachment, error)
	Delete(ctx context.Context, id string) error
}

type SupportTicketRepositoryInterface interface {
	Create(ctx context.Context, st *repository.SupportTicket) (int64, error)
	GetByID(ctx context.Context, id int64) (*repository.SupportTicket, error)
	List(ctx context.Context, limit, offset int) ([]*repository.SupportTicket, error)
	Update(ctx context.Context, id int64, subject, priority, status string) error
	Assign(ctx context.Context, id int64, assignedTo string) error
	UpdateStatus(ctx context.Context, id int64, status string, closedAt *time.Time) error
}

type SupportRoomRepositoryInterface interface {
	Create(ctx context.Context, sr *repository.SupportRoom) error
	GetByID(ctx context.Context, id string) (*repository.SupportRoom, error)
	ListByUser(ctx context.Context, userID string, limit, offset int) ([]*repository.SupportRoom, error)
	AddMessage(ctx context.Context, msg *repository.SupportMessage) error
	GetMessages(ctx context.Context, roomID string, limit, offset int) ([]*repository.SupportMessage, error)
}

type CampaignRepositoryInterface interface {
	CreateCampaign(ctx context.Context, c *repository.Campaign) error
	GetCampaign(ctx context.Context, id string) (*repository.Campaign, error)
	UpdateCampaign(ctx context.Context, c *repository.Campaign) error
	DeleteCampaign(ctx context.Context, id string) error
	GetActiveCampaigns(ctx context.Context) ([]*repository.Campaign, error)
	ListCampaigns(ctx context.Context, limit, offset int) ([]*repository.Campaign, error)
	GetBestDiscount(ctx context.Context) (float64, error)
}