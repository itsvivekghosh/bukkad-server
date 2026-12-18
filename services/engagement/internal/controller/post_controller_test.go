package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhukkad/engagement/internal/repository"
	"github.com/bhukkad/engagement/internal/service"
	notificationpkg "github.com/bhukkad/engagement/internal/service/notification"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockEngagementService implements service.EngagementServiceInterface for testing
type MockEngagementService struct {
	mock.Mock
}

func (m *MockEngagementService) CreatePost(ctx context.Context, userID, content, restaurantID string, mediaURLs []string) (*repository.SocialPost, error) {
	args := m.Called(ctx, userID, content, restaurantID, mediaURLs)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.SocialPost), args.Error(1)
}

func (m *MockEngagementService) GetPost(ctx context.Context, postID string) (*repository.SocialPost, error) {
	args := m.Called(ctx, postID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.SocialPost), args.Error(1)
}

func (m *MockEngagementService) DeletePost(ctx context.Context, postID, userID string) error {
	args := m.Called(ctx, postID, userID)
	return args.Error(0)
}

func (m *MockEngagementService) AddComment(ctx context.Context, postID, userID, content string) (*repository.SocialComment, error) {
	args := m.Called(ctx, postID, userID, content)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.SocialComment), args.Error(1)
}

func (m *MockEngagementService) GetComments(ctx context.Context, postID string) ([]*repository.SocialComment, error) {
	args := m.Called(ctx, postID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.SocialComment), args.Error(1)
}

func (m *MockEngagementService) GetPostsByRestaurant(ctx context.Context, restaurantID string) ([]*repository.SocialPost, error) {
	args := m.Called(ctx, restaurantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.SocialPost), args.Error(1)
}

func (m *MockEngagementService) GetPostsByUser(ctx context.Context, userID string) ([]*repository.SocialPost, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.SocialPost), args.Error(1)
}

func (m *MockEngagementService) GetNearbyFeed(ctx context.Context, lat, lng, radius float64) ([]*repository.SocialPost, error) {
	args := m.Called(ctx, lat, lng, radius)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.SocialPost), args.Error(1)
}

func (m *MockEngagementService) SetNotificationDispatcher(d *notificationpkg.NotificationDispatcher) {
	m.Called(d)
}

func (m *MockEngagementService) GetChatbotSSEHandler() service.ChatbotSSEHandlerInterface {
	args := m.Called()
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(service.ChatbotSSEHandlerInterface)
}

func (m *MockEngagementService) AddMessageAttachments(ctx context.Context, messageID string, attachments []string) error {
	args := m.Called(ctx, messageID, attachments)
	return args.Error(0)
}

func (m *MockEngagementService) ApplyReferral(ctx context.Context, userID, code string) error {
	args := m.Called(ctx, userID, code)
	return args.Error(0)
}

func (m *MockEngagementService) AssignSupportTicket(ctx context.Context, id int64, assignedTo string) (service.SupportTicket, error) {
	args := m.Called(ctx, id, assignedTo)
	if args.Get(0) == nil {
		return service.SupportTicket{}, args.Error(1)
	}
	return args.Get(0).(service.SupportTicket), args.Error(1)
}

func (m *MockEngagementService) BroadcastNotifications(ctx context.Context, userIDs []string, channel, subject, body string, data map[string]interface{}) (int, error) {
	args := m.Called(ctx, userIDs, channel, subject, body, data)
	return args.Int(0), args.Error(1)
}

func (m *MockEngagementService) CalculateLoyaltyPoints(ctx context.Context, userID string) (int, error) {
	args := m.Called(ctx, userID)
	return args.Int(0), args.Error(1)
}

func (m *MockEngagementService) CloseChatSession(ctx context.Context, sessionID string) error {
	args := m.Called(ctx, sessionID)
	return args.Error(0)
}

func (m *MockEngagementService) ConvertPostToOrder(ctx context.Context, input service.ConversionInput) (service.ConversionResult, error) {
	args := m.Called(ctx, input)
	if args.Get(0) == nil {
		return service.ConversionResult{}, args.Error(1)
	}
	return args.Get(0).(service.ConversionResult), args.Error(1)
}

func (m *MockEngagementService) CreateAffiliate(ctx context.Context, userID string) (*repository.ReferralCode, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.ReferralCode), args.Error(1)
}

func (m *MockEngagementService) CreateCampaign(ctx context.Context, c *repository.Campaign) error {
	args := m.Called(ctx, c)
	return args.Error(0)
}

func (m *MockEngagementService) CreateChatSession(ctx context.Context, userID, restaurantID, agentID string) (*repository.ChatSession, error) {
	args := m.Called(ctx, userID, restaurantID, agentID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.ChatSession), args.Error(1)
}

func (m *MockEngagementService) CreateReferralCode(ctx context.Context, userID string) (*repository.ReferralCode, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.ReferralCode), args.Error(1)
}

func (m *MockEngagementService) CreateSupportRoom(ctx context.Context, userID string) (*repository.SupportRoom, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.SupportRoom), args.Error(1)
}

func (m *MockEngagementService) CreateSupportTicket(ctx context.Context, userID int64, subject string) (service.SupportTicket, error) {
	args := m.Called(ctx, userID, subject)
	if args.Get(0) == nil {
		return service.SupportTicket{}, args.Error(1)
	}
	return args.Get(0).(service.SupportTicket), args.Error(1)
}

func (m *MockEngagementService) CreditLoyaltyPoints(ctx context.Context, userID string, points int) (int, error) {
	args := m.Called(ctx, userID, points)
	return args.Int(0), args.Error(1)
}

func (m *MockEngagementService) DeleteAffiliate(ctx context.Context, affiliateID string) error {
	args := m.Called(ctx, affiliateID)
	return args.Error(0)
}

func (m *MockEngagementService) DeleteCampaign(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockEngagementService) GenerateReferral(ctx context.Context, userID string) (*repository.ReferralCode, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.ReferralCode), args.Error(1)
}

func (m *MockEngagementService) GenerateReferralCode(ctx context.Context, userID string) (string, error) {
	args := m.Called(ctx, userID)
	return args.String(0), args.Error(1)
}

func (m *MockEngagementService) GetAcquisitionMetrics(ctx context.Context) (map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementService) GetActiveCampaigns(ctx context.Context) ([]*repository.Campaign, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.Campaign), args.Error(1)
}

func (m *MockEngagementService) GetAffiliateStats(ctx context.Context, affiliateID string) (map[string]interface{}, error) {
	args := m.Called(ctx, affiliateID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementService) GetAvailableRewards(ctx context.Context) ([]map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]map[string]interface{}), args.Error(1)
}

func (m *MockEngagementService) GetBestDiscount(ctx context.Context) (float64, error) {
	args := m.Called(ctx)
	return args.Get(0).(float64), args.Error(1)
}

func (m *MockEngagementService) GetCampaign(ctx context.Context, campaignID string) (*repository.Campaign, error) {
	args := m.Called(ctx, campaignID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.Campaign), args.Error(1)
}

func (m *MockEngagementService) GetChatMessages(ctx context.Context, sessionID string) ([]*repository.ChatMessage, error) {
	args := m.Called(ctx, sessionID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.ChatMessage), args.Error(1)
}

func (m *MockEngagementService) GetChatSession(ctx context.Context, sessionID string) (*repository.ChatSession, error) {
	args := m.Called(ctx, sessionID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.ChatSession), args.Error(1)
}

func (m *MockEngagementService) GetConversionByID(ctx context.Context, id string) (*repository.OrderFromPost, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.OrderFromPost), args.Error(1)
}

func (m *MockEngagementService) GetConversionByIdempotencyKey(ctx context.Context, key string) (*repository.OrderFromPost, error) {
	args := m.Called(ctx, key)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.OrderFromPost), args.Error(1)
}

func (m *MockEngagementService) GetConversionsForPost(ctx context.Context, postID string) ([]*repository.OrderFromPost, error) {
	args := m.Called(ctx, postID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.OrderFromPost), args.Error(1)
}

func (m *MockEngagementService) GetFraudAlertStats(ctx context.Context) (map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementService) GetFraudAlerts(ctx context.Context) ([]*repository.FraudCase, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.FraudCase), args.Error(1)
}

func (m *MockEngagementService) GetFraudCase(ctx context.Context, caseID string) (*repository.FraudCase, error) {
	args := m.Called(ctx, caseID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.FraudCase), args.Error(1)
}

func (m *MockEngagementService) GetFraudCases(ctx context.Context, userID string) ([]*repository.FraudCase, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.FraudCase), args.Error(1)
}

func (m *MockEngagementService) GetFraudConfig(ctx context.Context) (map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementService) GetFraudHealth(ctx context.Context) (map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementService) GetFraudStats(ctx context.Context) (map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementService) GetGrowthOverview(ctx context.Context) (map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementService) GetLiveConnectionStats(ctx context.Context) (map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementService) GetLoyaltyHistory(ctx context.Context, userID string) ([]map[string]interface{}, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]map[string]interface{}), args.Error(1)
}

func (m *MockEngagementService) GetLoyaltyPoints(ctx context.Context, userID string) (int, error) {
	args := m.Called(ctx, userID)
	return args.Int(0), args.Error(1)
}

func (m *MockEngagementService) GetReferralCode(ctx context.Context, userID string) (*repository.ReferralCode, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.ReferralCode), args.Error(1)
}

func (m *MockEngagementService) GetReferralCodeByCode(ctx context.Context, code string) (*repository.ReferralCode, error) {
	args := m.Called(ctx, code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.ReferralCode), args.Error(1)
}

func (m *MockEngagementService) GetReferralHistory(ctx context.Context, userID string) ([]map[string]interface{}, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]map[string]interface{}), args.Error(1)
}

func (m *MockEngagementService) GetReferralLeaderboard(ctx context.Context) ([]map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]map[string]interface{}), args.Error(1)
}

func (m *MockEngagementService) GetReferralStats(ctx context.Context, userID string) (map[string]interface{}, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementService) GetRetentionMetrics(ctx context.Context) (map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementService) GetRewards(ctx context.Context) ([]map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]map[string]interface{}), args.Error(1)
}

func (m *MockEngagementService) GetSupportFraudStats(ctx context.Context) (map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementService) GetSupportMessages(ctx context.Context, roomID string) ([]*repository.SupportMessage, error) {
	args := m.Called(ctx, roomID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.SupportMessage), args.Error(1)
}

func (m *MockEngagementService) GetSupportRoom(ctx context.Context, roomID string) (*repository.SupportRoom, error) {
	args := m.Called(ctx, roomID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.SupportRoom), args.Error(1)
}

func (m *MockEngagementService) GetSupportTicket(ctx context.Context, id int64) (service.SupportTicket, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return service.SupportTicket{}, args.Error(1)
	}
	return args.Get(0).(service.SupportTicket), args.Error(1)
}

func (m *MockEngagementService) GetSurveyRatings(ctx context.Context, restaurantID string) (map[string]interface{}, error) {
	args := m.Called(ctx, restaurantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementService) GetTrending(ctx context.Context) ([]*repository.SocialPost, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.SocialPost), args.Error(1)
}

func (m *MockEngagementService) GetUnreadNotificationCount(ctx context.Context, userID string) (int64, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockEngagementService) InternalAffiliateSignup(ctx context.Context, userID string) (*repository.ReferralCode, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.ReferralCode), args.Error(1)
}

func (m *MockEngagementService) InternalApplyReferral(ctx context.Context, userID, code string) error {
	args := m.Called(ctx, userID, code)
	return args.Error(0)
}

func (m *MockEngagementService) InternalGenerateCode(ctx context.Context, userID string) (string, error) {
	args := m.Called(ctx, userID)
	return args.String(0), args.Error(1)
}

func (m *MockEngagementService) KitchenBroadcast(ctx context.Context, restaurantID, message string) error {
	args := m.Called(ctx, restaurantID, message)
	return args.Error(0)
}

func (m *MockEngagementService) LikePost(ctx context.Context, postID, userID string) error {
	args := m.Called(ctx, postID, userID)
	return args.Error(0)
}

func (m *MockEngagementService) ListAffiliates(ctx context.Context) ([]*repository.ReferralCode, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.ReferralCode), args.Error(1)
}

func (m *MockEngagementService) ListCampaigns(ctx context.Context, limit, offset int) ([]*repository.Campaign, error) {
	args := m.Called(ctx, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.Campaign), args.Error(1)
}

func (m *MockEngagementService) ListSupportRooms(ctx context.Context, userID string) ([]*repository.SupportRoom, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.SupportRoom), args.Error(1)
}

func (m *MockEngagementService) ListSupportTickets(ctx context.Context) ([]service.SupportTicket, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]service.SupportTicket), args.Error(1)
}

func (m *MockEngagementService) ListUserNotifications(ctx context.Context, userID, channel string) ([]*repository.Notification, error) {
	args := m.Called(ctx, userID, channel)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.Notification), args.Error(1)
}

func (m *MockEngagementService) OrderBroadcast(ctx context.Context, orderID, message string) error {
	args := m.Called(ctx, orderID, message)
	return args.Error(0)
}

func (m *MockEngagementService) OrderFromPost(ctx context.Context, postID, userID string) (string, error) {
	args := m.Called(ctx, postID, userID)
	return args.String(0), args.Error(1)
}

func (m *MockEngagementService) RedeemLoyaltyPoints(ctx context.Context, userID string, points int) (int, error) {
	args := m.Called(ctx, userID, points)
	return args.Int(0), args.Error(1)
}

func (m *MockEngagementService) RedeemReward(ctx context.Context, userID, rewardID string, points int) (map[string]interface{}, error) {
	args := m.Called(ctx, userID, rewardID, points)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementService) ResolveSupportTicket(ctx context.Context, id int64) (service.SupportTicket, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return service.SupportTicket{}, args.Error(1)
	}
	return args.Get(0).(service.SupportTicket), args.Error(1)
}

func (m *MockEngagementService) RiderBroadcast(ctx context.Context, agentID, message string) error {
	args := m.Called(ctx, agentID, message)
	return args.Error(0)
}

func (m *MockEngagementService) SendBotMessage(ctx context.Context, sessionID, message string) error {
	args := m.Called(ctx, sessionID, message)
	return args.Error(0)
}

func (m *MockEngagementService) SendChatMessage(ctx context.Context, sessionID, senderID, senderType, content string, metadata map[string]interface{}) (*repository.ChatMessage, error) {
	args := m.Called(ctx, sessionID, senderID, senderType, content, metadata)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.ChatMessage), args.Error(1)
}

func (m *MockEngagementService) SendNotification(ctx context.Context, userID, channel, subject, body, template string, data map[string]interface{}) (*repository.Notification, error) {
	args := m.Called(ctx, userID, channel, subject, body, template, data)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.Notification), args.Error(1)
}

func (m *MockEngagementService) SendSupportMessage(ctx context.Context, roomID, senderID, content string) error {
	args := m.Called(ctx, roomID, senderID, content)
	return args.Error(0)
}

func (m *MockEngagementService) SetPoints(ctx context.Context, userID string, points int) error {
	args := m.Called(ctx, userID, points)
	return args.Error(0)
}

func (m *MockEngagementService) SubmitSurvey(ctx context.Context, userID, surveyID string, answers map[string]interface{}) (*repository.SurveyResponse, error) {
	args := m.Called(ctx, userID, surveyID, answers)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.SurveyResponse), args.Error(1)
}

func (m *MockEngagementService) TestNotification(ctx context.Context, userID, channel, template string) error {
	args := m.Called(ctx, userID, channel, template)
	return args.Error(0)
}

func (m *MockEngagementService) UnlikePost(ctx context.Context, postID, userID string) error {
	args := m.Called(ctx, postID, userID)
	return args.Error(0)
}

func (m *MockEngagementService) UpdateAffiliate(ctx context.Context, affiliateID string, updates map[string]interface{}) error {
	args := m.Called(ctx, affiliateID, updates)
	return args.Error(0)
}

func (m *MockEngagementService) UpdateCampaign(ctx context.Context, c *repository.Campaign) error {
	args := m.Called(ctx, c)
	return args.Error(0)
}

func (m *MockEngagementService) UpdateConversionStatus(ctx context.Context, id, status string) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

func (m *MockEngagementService) UpdateSupportTicket(ctx context.Context, id int64, subject, priority, status string) (service.SupportTicket, error) {
	args := m.Called(ctx, id, subject, priority, status)
	if args.Get(0) == nil {
		return service.SupportTicket{}, args.Error(1)
	}
	return args.Get(0).(service.SupportTicket), args.Error(1)
}

func (m *MockEngagementService) ValidateReferral(ctx context.Context, code string) (bool, error) {
	args := m.Called(ctx, code)
	return args.Bool(0), args.Error(1)
}

func (m *MockEngagementService) ValidateReferralCode(ctx context.Context, code string) (bool, error) {
	args := m.Called(ctx, code)
	return args.Bool(0), args.Error(1)
}

func (m *MockEngagementService) ReconcileLoyalty(ctx context.Context, userID string) (map[string]interface{}, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementService) ReviewFraudAlert(ctx context.Context, alertID, status string) error {
	args := m.Called(ctx, alertID, status)
	return args.Error(0)
}

func (m *MockEngagementService) ReviewFraudCase(ctx context.Context, caseID, status string) error {
	args := m.Called(ctx, caseID, status)
	return args.Error(0)
}

func TestPostController_CreatePost_Success(t *testing.T) {
	mockService := new(MockEngagementService)
	ctrl := NewPostController(mockService)

	app := fiber.New()
	app.Post("/social/posts", ctrl.CreatePost)

	postID := uuid.New().String()
	expectedPost := &repository.SocialPost{
		ID:           postID,
		UserID:       "user-123",
		Content:      "Test post",
		RestaurantID: "rest-123",
		MediaURLs:    []string{"https://example.com/image.jpg"},
		LikesCount:   0,
		CommentsCount: 0,
	}

	mockService.On("CreatePost", mock.Anything, "user-123", "Test post", "rest-123", []string{"https://example.com/image.jpg"}).Return(expectedPost, nil)

	reqBody := map[string]interface{}{
		"user_id":       "user-123",
		"content":       "Test post",
		"restaurant_id": "rest-123",
		"media_urls":    []string{"https://example.com/image.jpg"},
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/social/posts", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var responsePost repository.SocialPost
	err = json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &responsePost)
	require.NoError(t, err)
	assert.Equal(t, postID, responsePost.ID)
	assert.Equal(t, "Test post", responsePost.Content)

	mockService.AssertExpectations(t)
}

func TestPostController_CreatePost_MissingUserID(t *testing.T) {
	mockService := new(MockEngagementService)
	ctrl := NewPostController(mockService)

	app := fiber.New()
	app.Post("/social/posts", ctrl.CreatePost)

	reqBody := map[string]interface{}{
		"content": "Test post",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/social/posts", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Contains(t, respBody["error"], "user_id and content are required")
}

func TestPostController_CreatePost_InvalidPostType(t *testing.T) {
	mockService := new(MockEngagementService)
	ctrl := NewPostController(mockService)

	app := fiber.New()
	app.Post("/social/posts", ctrl.CreatePost)

	reqBody := map[string]interface{}{
		"user_id":   "user-123",
		"content":   "Test post",
		"post_type": "INVALID_TYPE",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/social/posts", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Contains(t, respBody["error"], "invalid post_type")
}

func TestPostController_CreatePost_InvalidMediaURL(t *testing.T) {
	mockService := new(MockEngagementService)
	ctrl := NewPostController(mockService)

	app := fiber.New()
	app.Post("/social/posts", ctrl.CreatePost)

	reqBody := map[string]interface{}{
		"user_id":     "user-123",
		"content":     "Test post",
		"media_urls":  []string{"https://example.com/../etc/passwd"},
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/social/posts", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Contains(t, respBody["error"], "invalid media_url")
}

func TestPostController_GetPost_Success(t *testing.T) {
	mockService := new(MockEngagementService)
	ctrl := NewPostController(mockService)

	app := fiber.New()
	app.Get("/social/posts/:id", ctrl.GetPost)

	postID := uuid.New().String()
	expectedPost := &repository.SocialPost{
		ID:           postID,
		UserID:       "user-123",
		Content:      "Test post",
		RestaurantID: "rest-123",
	}

	mockService.On("GetPost", mock.Anything, postID).Return(expectedPost, nil)

	req := httptest.NewRequest(http.MethodGet, "/social/posts/"+postID, nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var responsePost repository.SocialPost
	err = json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &responsePost)
	require.NoError(t, err)
	assert.Equal(t, postID, responsePost.ID)

	mockService.AssertExpectations(t)
}

func TestPostController_GetPost_NotFound(t *testing.T) {
	mockService := new(MockEngagementService)
	ctrl := NewPostController(mockService)

	app := fiber.New()
	app.Get("/social/posts/:id", ctrl.GetPost)

	postID := uuid.New().String()
	mockService.On("GetPost", mock.Anything, postID).Return((*repository.SocialPost)(nil), service.ErrNotFound)

	req := httptest.NewRequest(http.MethodGet, "/social/posts/"+postID, nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "post not found", respBody["error"])

	mockService.AssertExpectations(t)
}

func TestPostController_DeletePost_Success(t *testing.T) {
	mockService := new(MockEngagementService)
	ctrl := NewPostController(mockService)

	app := fiber.New()
	app.Delete("/social/posts/:id", ctrl.DeletePost)

	postID := uuid.New().String()
	userID := "user-123"

	mockService.On("DeletePost", mock.Anything, postID, userID).Return(nil)

	req := httptest.NewRequest(http.MethodDelete, "/social/posts/"+postID+"?user_id="+userID, nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "post deleted", respBody["message"])

	mockService.AssertExpectations(t)
}

func TestPostController_DeletePost_Unauthorized(t *testing.T) {
	mockService := new(MockEngagementService)
	ctrl := NewPostController(mockService)

	app := fiber.New()
	app.Delete("/social/posts/:id", ctrl.DeletePost)

	postID := uuid.New().String()
	userID := "user-123"

	mockService.On("DeletePost", mock.Anything, postID, userID).Return(service.ErrUnauthorized)

	req := httptest.NewRequest(http.MethodDelete, "/social/posts/"+postID+"?user_id="+userID, nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "unauthorized", respBody["error"])

	mockService.AssertExpectations(t)
}

func TestPostController_AddComment_Success(t *testing.T) {
	mockService := new(MockEngagementService)
	ctrl := NewPostController(mockService)

	app := fiber.New()
	app.Post("/social/posts/:postId/comments", ctrl.AddComment)

	postID := uuid.New().String()
	commentID := uuid.New().String()
	expectedComment := &repository.SocialComment{
		ID:        commentID,
		PostID:    postID,
		UserID:    "user-123",
		Content:   "Great post!",
	}

	mockService.On("AddComment", mock.Anything, postID, "user-123", "Great post!").Return(expectedComment, nil)

	reqBody := map[string]interface{}{
		"user_id":  "user-123",
		"content":  "Great post!",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/social/posts/"+postID+"/comments", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var responseComment repository.SocialComment
	err = json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &responseComment)
	require.NoError(t, err)
	assert.Equal(t, commentID, responseComment.ID)

	mockService.AssertExpectations(t)
}

func TestPostController_AddComment_MissingFields(t *testing.T) {
	mockService := new(MockEngagementService)
	ctrl := NewPostController(mockService)

	app := fiber.New()
	app.Post("/social/posts/:postId/comments", ctrl.AddComment)

	reqBody := map[string]interface{}{
		"user_id": "user-123",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/social/posts/some-id/comments", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Contains(t, respBody["error"], "user_id and content are required")
}

func TestPostController_GetComments_Success(t *testing.T) {
	mockService := new(MockEngagementService)
	ctrl := NewPostController(mockService)

	app := fiber.New()
	app.Get("/social/posts/:postId/comments", ctrl.GetComments)

	postID := uuid.New().String()
	comments := []*repository.SocialComment{
		{ID: uuid.New().String(), PostID: postID, UserID: "user-1", Content: "Comment 1"},
		{ID: uuid.New().String(), PostID: postID, UserID: "user-2", Content: "Comment 2"},
	}

	mockService.On("GetComments", mock.Anything, postID).Return(comments, nil)

	req := httptest.NewRequest(http.MethodGet, "/social/posts/"+postID+"/comments", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	commentsResp := respBody["comments"].([]interface{})
	assert.Len(t, commentsResp, 2)

	mockService.AssertExpectations(t)
}

func TestPostController_LikePost_Success(t *testing.T) {
	mockService := new(MockEngagementService)
	ctrl := NewPostController(mockService)

	app := fiber.New()
	app.Post("/social/posts/:postId/like", ctrl.LikePost)

	postID := uuid.New().String()
	mockService.On("LikePost", mock.Anything, postID, "user-123").Return(nil)

	reqBody := map[string]interface{}{
		"user_id": "user-123",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/social/posts/"+postID+"/like", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "post liked", respBody["message"])

	mockService.AssertExpectations(t)
}

func TestPostController_UnlikePost_Success(t *testing.T) {
	mockService := new(MockEngagementService)
	ctrl := NewPostController(mockService)

	app := fiber.New()
	app.Delete("/social/posts/:postId/like", ctrl.UnlikePost)

	postID := uuid.New().String()
	mockService.On("UnlikePost", mock.Anything, postID, "user-123").Return(nil)

	reqBody := map[string]interface{}{
		"user_id": "user-123",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodDelete, "/social/posts/"+postID+"/like", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "post unliked", respBody["message"])

	mockService.AssertExpectations(t)
}

func TestPostController_OrderFromPost_Success(t *testing.T) {
	mockService := new(MockEngagementService)
	ctrl := NewPostController(mockService)

	app := fiber.New()
	app.Post("/social/posts/:postId/order", ctrl.OrderFromPost)

	postID := uuid.New().String()
	orderID := "ORD-" + uuid.New().String()[:12]

	mockService.On("OrderFromPost", mock.Anything, postID, "user-123").Return(orderID, nil)

	req := httptest.NewRequest(http.MethodPost, "/social/posts/"+postID+"/order?user_id=user-123", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, orderID, respBody["order_id"])

	mockService.AssertExpectations(t)
}

func TestPostController_GetPostsByRestaurant_Success(t *testing.T) {
	mockService := new(MockEngagementService)
	ctrl := NewPostController(mockService)

	app := fiber.New()
	app.Get("/social/posts/restaurant/:restaurantId", ctrl.GetPostsByRestaurant)

	restaurantID := "rest-123"
	posts := []*repository.SocialPost{
		{ID: uuid.New().String(), UserID: "user-1", Content: "Post 1", RestaurantID: restaurantID},
		{ID: uuid.New().String(), UserID: "user-2", Content: "Post 2", RestaurantID: restaurantID},
	}

	mockService.On("GetPostsByRestaurant", mock.Anything, restaurantID).Return(posts, nil)

	req := httptest.NewRequest(http.MethodGet, "/social/posts/restaurant/"+restaurantID, nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	postsResp := respBody["posts"].([]interface{})
	assert.Len(t, postsResp, 2)

	mockService.AssertExpectations(t)
}

func TestPostController_GetPostsByUser_Success(t *testing.T) {
	mockService := new(MockEngagementService)
	ctrl := NewPostController(mockService)

	app := fiber.New()
	app.Get("/social/posts/user/:userId", ctrl.GetPostsByUser)

	userID := "user-123"
	posts := []*repository.SocialPost{
		{ID: uuid.New().String(), UserID: userID, Content: "Post 1"},
		{ID: uuid.New().String(), UserID: userID, Content: "Post 2"},
	}

	mockService.On("GetPostsByUser", mock.Anything, userID).Return(posts, nil)

	req := httptest.NewRequest(http.MethodGet, "/social/posts/user/"+userID, nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	postsResp := respBody["posts"].([]interface{})
	assert.Len(t, postsResp, 2)

	mockService.AssertExpectations(t)
}

func TestPostController_GetNearbyFeed_Success(t *testing.T) {
	mockService := new(MockEngagementService)
	ctrl := NewPostController(mockService)

	app := fiber.New()
	app.Get("/social/feed/nearby", ctrl.GetNearbyFeed)

	posts := []*repository.SocialPost{
		{ID: uuid.New().String(), UserID: "user-1", Content: "Nearby Post 1"},
		{ID: uuid.New().String(), UserID: "user-2", Content: "Nearby Post 2"},
	}

	mockService.On("GetNearbyFeed", mock.Anything, 40.7128, -74.0060, 5.0).Return(posts, nil)

	req := httptest.NewRequest(http.MethodGet, "/social/feed/nearby?lat=40.7128&lng=-74.0060&radius=5", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	postsResp := respBody["posts"].([]interface{})
	assert.Len(t, postsResp, 2)

	mockService.AssertExpectations(t)
}

func TestPostController_RegisterRoutes(t *testing.T) {
	mockService := new(MockEngagementService)
	ctrl := NewPostController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.GreaterOrEqual(t, len(routes), 10)

	// Verify key routes exist
	routePaths := make([]string, len(routes))
	for i, r := range routes {
		routePaths[i] = r.Path
	}

	expectedPaths := []string{
		"/social/posts",
		"/social/posts/:id",
		"/social/posts/:postId/comments",
		"/social/posts/:postId/like",
		"/social/posts/:postId/order",
		"/social/posts/restaurant/:restaurantId",
		"/social/posts/user/:userId",
		"/social/feed/nearby",
	}

	for _, expected := range expectedPaths {
		found := false
		for _, path := range routePaths {
			if path == expected {
				found = true
				break
			}
		}
		assert.True(t, found, "Expected route %s not found", expected)
	}
}