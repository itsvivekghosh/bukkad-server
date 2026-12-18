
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

// MockEngagementServiceForLive implements the needed methods for live stream controller
type MockEngagementServiceForLive struct {
	mock.Mock
}

func (m *MockEngagementServiceForLive) KitchenBroadcast(ctx context.Context, restaurantID, message string) error {
	args := m.Called(ctx, restaurantID, message)
	return args.Error(0)
}

func (m *MockEngagementServiceForLive) OrderBroadcast(ctx context.Context, orderID, message string) error {
	args := m.Called(ctx, orderID, message)
	return args.Error(0)
}

func (m *MockEngagementServiceForLive) RiderBroadcast(ctx context.Context, agentID, message string) error {
	args := m.Called(ctx, agentID, message)
	return args.Error(0)
}

func (m *MockEngagementServiceForLive) GetLiveConnectionStats(ctx context.Context) (map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementServiceForLive) SetNotificationDispatcher(d *notificationpkg.NotificationDispatcher) {
	m.Called(d)
}

func (m *MockEngagementServiceForLive) GetChatbotSSEHandler() service.ChatbotSSEHandlerInterface {
	args := m.Called()
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(service.ChatbotSSEHandlerInterface)
}

// No-op implementations for other interface methods
func (m *MockEngagementServiceForLive) GetLoyaltyPoints(ctx context.Context, userID string) (int, error) { return 0, nil }
func (m *MockEngagementServiceForLive) CreditLoyaltyPoints(ctx context.Context, userID string, points int) (int, error) { return 0, nil }
func (m *MockEngagementServiceForLive) RedeemLoyaltyPoints(ctx context.Context, userID string, points int) (int, error) { return 0, nil }
func (m *MockEngagementServiceForLive) CalculateLoyaltyPoints(ctx context.Context, userID string) (int, error) { return 0, nil }
func (m *MockEngagementServiceForLive) GetReferralCode(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetReferralCodeByCode(ctx context.Context, code string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForLive) CreateReferralCode(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetReferralStats(ctx context.Context, userID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLive) ApplyReferral(ctx context.Context, userID, code string) error { return nil }
func (m *MockEngagementServiceForLive) GenerateReferralCode(ctx context.Context, userID string) (string, error) { return "", nil }
func (m *MockEngagementServiceForLive) GenerateReferral(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetActiveCampaigns(ctx context.Context) ([]*repository.Campaign, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetCampaign(ctx context.Context, campaignID string) (*repository.Campaign, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetBestDiscount(ctx context.Context) (float64, error) { return 0, nil }
func (m *MockEngagementServiceForLive) CreateCampaign(ctx context.Context, c *repository.Campaign) error { return nil }
func (m *MockEngagementServiceForLive) UpdateCampaign(ctx context.Context, c *repository.Campaign) error { return nil }
func (m *MockEngagementServiceForLive) DeleteCampaign(ctx context.Context, id string) error { return nil }
func (m *MockEngagementServiceForLive) ListCampaigns(ctx context.Context, limit, offset int) ([]*repository.Campaign, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetFraudCases(ctx context.Context, userID string) ([]*repository.FraudCase, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetFraudCase(ctx context.Context, caseID string) (*repository.FraudCase, error) { return nil, nil }
func (m *MockEngagementServiceForLive) ReviewFraudCase(ctx context.Context, caseID, status string) error { return nil }
func (m *MockEngagementServiceForLive) GetFraudConfig(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetFraudHealth(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetFraudStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetFraudAlerts(ctx context.Context) ([]*repository.FraudCase, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetFraudAlertStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLive) ReviewFraudAlert(ctx context.Context, alertID, status string) error { return nil }
func (m *MockEngagementServiceForLive) GetSupportFraudStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLive) CreateChatSession(ctx context.Context, userID, restaurantID, agentID string) (*repository.ChatSession, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetChatSession(ctx context.Context, sessionID string) (*repository.ChatSession, error) { return nil, nil }
func (m *MockEngagementServiceForLive) CloseChatSession(ctx context.Context, sessionID string) error { return nil }
func (m *MockEngagementServiceForLive) SendChatMessage(ctx context.Context, sessionID, senderID, senderType, content string, metadata map[string]interface{}) (*repository.ChatMessage, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetChatMessages(ctx context.Context, sessionID string) ([]*repository.ChatMessage, error) { return nil, nil }
func (m *MockEngagementServiceForLive) AddMessageAttachments(ctx context.Context, messageID string, attachments []string) error { return nil }
func (m *MockEngagementServiceForLive) CreatePost(ctx context.Context, userID, content, restaurantID string, mediaURLs []string) (*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetPost(ctx context.Context, postID string) (*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForLive) DeletePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForLive) AddComment(ctx context.Context, postID, userID, content string) (*repository.SocialComment, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetComments(ctx context.Context, postID string) ([]*repository.SocialComment, error) { return nil, nil }
func (m *MockEngagementServiceForLive) LikePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForLive) UnlikePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForLive) GetTrending(ctx context.Context) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForLive) OrderFromPost(ctx context.Context, postID, userID string) (string, error) { return "", nil }
func (m *MockEngagementServiceForLive) GetPostsByRestaurant(ctx context.Context, restaurantID string) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetPostsByUser(ctx context.Context, userID string) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetNearbyFeed(ctx context.Context, lat, lng, radius float64) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetSurveyRatings(ctx context.Context, restaurantID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLive) SubmitSurvey(ctx context.Context, userID, surveyID string, answers map[string]interface{}) (*repository.SurveyResponse, error) { return nil, nil }
func (m *MockEngagementServiceForLive) TestNotification(ctx context.Context, userID, channel, template string) error { return nil }
func (m *MockEngagementServiceForLive) ListUserNotifications(ctx context.Context, userID, channel string) ([]*repository.Notification, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetUnreadNotificationCount(ctx context.Context, userID string) (int64, error) { return 0, nil }
func (m *MockEngagementServiceForLive) SendNotification(ctx context.Context, userID, channel, subject, body, template string, data map[string]interface{}) (*repository.Notification, error) { return nil, nil }
func (m *MockEngagementServiceForLive) BroadcastNotifications(ctx context.Context, userIDs []string, channel, subject, body string, data map[string]interface{}) (int, error) { return 0, nil }
func (m *MockEngagementServiceForLive) CreateSupportRoom(ctx context.Context, userID string) (*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForLive) ListSupportRooms(ctx context.Context, userID string) ([]*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetSupportRoom(ctx context.Context, roomID string) (*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForLive) SendSupportMessage(ctx context.Context, roomID, senderID, content string) error { return nil }
func (m *MockEngagementServiceForLive) GetSupportMessages(ctx context.Context, roomID string) ([]*repository.SupportMessage, error) { return nil, nil }
func (m *MockEngagementServiceForLive) SendBotMessage(ctx context.Context, sessionID, message string) error { return nil }
func (m *MockEngagementServiceForLive) ListAffiliates(ctx context.Context) ([]*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForLive) CreateAffiliate(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForLive) UpdateAffiliate(ctx context.Context, affiliateID string, updates map[string]interface{}) error { return nil }
func (m *MockEngagementServiceForLive) DeleteAffiliate(ctx context.Context, affiliateID string) error { return nil }
func (m *MockEngagementServiceForLive) GetAffiliateStats(ctx context.Context, affiliateID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLive) InternalAffiliateSignup(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForLive) InternalApplyReferral(ctx context.Context, userID, code string) error { return nil }
func (m *MockEngagementServiceForLive) InternalGenerateCode(ctx context.Context, userID string) (string, error) { return "", nil }
func (m *MockEngagementServiceForLive) GetRewards(ctx context.Context) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLive) ValidateReferral(ctx context.Context, code string) (bool, error) { return false, nil }
func (m *MockEngagementServiceForLive) ValidateReferralCode(ctx context.Context, code string) (bool, error) { return false, nil }
func (m *MockEngagementServiceForLive) ListSupportTickets(ctx context.Context) ([]service.SupportTicket, error) { return nil, nil }
func (m *MockEngagementServiceForLive) CreateSupportTicket(ctx context.Context, userID int64, subject string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForLive) GetSupportTicket(ctx context.Context, id int64) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForLive) UpdateSupportTicket(ctx context.Context, id int64, subject, priority, status string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForLive) AssignSupportTicket(ctx context.Context, id int64, assignedTo string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForLive) ResolveSupportTicket(ctx context.Context, id int64) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForLive) ConvertPostToOrder(ctx context.Context, input service.ConversionInput) (service.ConversionResult, error) { return service.ConversionResult{}, nil }
func (m *MockEngagementServiceForLive) GetConversionsForPost(ctx context.Context, postID string) ([]*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetConversionByIdempotencyKey(ctx context.Context, key string) (*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetConversionByID(ctx context.Context, id string) (*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForLive) UpdateConversionStatus(ctx context.Context, id, status string) error { return nil }
func (m *MockEngagementServiceForLive) GetLoyaltyHistory(ctx context.Context, userID string) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLive) ReconcileLoyalty(ctx context.Context, userID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetReferralHistory(ctx context.Context, userID string) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetReferralLeaderboard(ctx context.Context) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetGrowthOverview(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetRetentionMetrics(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetAcquisitionMetrics(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLive) GetAvailableRewards(ctx context.Context) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLive) RedeemReward(ctx context.Context, userID, rewardID string, points int) (map[string]interface{}, error) { return nil, nil }

// MockOrderLiveSseBridge for testing
type MockOrderLiveSseBridge struct {
	mock.Mock
}

func (m *MockOrderLiveSseBridge) SSEHandler() fiber.Handler {
	args := m.Called()
	return args.Get(0).(fiber.Handler)
}

// MockKitchenLiveSseBridge for testing
type MockKitchenLiveSseBridge struct {
	mock.Mock
}

func (m *MockKitchenLiveSseBridge) SSEHandler() fiber.Handler {
	args := m.Called()
	return args.Get(0).(fiber.Handler)
}

// MockRiderLiveSseBridge for testing
type MockRiderLiveSseBridge struct {
	mock.Mock
}

func (m *MockRiderLiveSseBridge) SSEHandler() fiber.Handler {
	args := m.Called()
	return args.Get(0).(fiber.Handler)
}

func TestLiveStreamController_KitchenBroadcast_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForLive)
	mockOrderBridge := new(MockOrderLiveSseBridge)
	mockKitchenBridge := new(MockKitchenLiveSseBridge)
	mockRiderBridge := new(MockRiderLiveSseBridge)

	ctrl := NewLiveStreamController(mockService, mockOrderBridge, mockKitchenBridge, mockRiderBridge)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	restaurantID := "rest-123"
	message := "New order received!"
	mockService.On("KitchenBroadcast", mock.Anything, restaurantID, message).Return(nil)

	reqBody := map[string]interface{}{
		"message": message,
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/live/kitchen/"+restaurantID+"/broadcast", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "broadcast sent", respBody["message"])

	mockService.AssertExpectations(t)
}

func TestLiveStreamController_KitchenBroadcast_MissingMessage(t *testing.T) {
	mockService := new(MockEngagementServiceForLive)
	mockOrderBridge := new(MockOrderLiveSseBridge)
	mockKitchenBridge := new(MockKitchenLiveSseBridge)
	mockRiderBridge := new(MockRiderLiveSseBridge)

	ctrl := NewLiveStreamController(mockService, mockOrderBridge, mockKitchenBridge, mockRiderBridge)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	restaurantID := "rest-123"

	// Controller doesn't validate message before calling service
	// It will call service with empty message
	mockService.On("KitchenBroadcast", mock.Anything, restaurantID, "").Return(nil)

	reqBody := map[string]interface{}{}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/live/kitchen/"+restaurantID+"/broadcast", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockService.AssertExpectations(t)
}

func TestLiveStreamController_OrderBroadcast_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForLive)
	mockOrderBridge := new(MockOrderLiveSseBridge)
	mockKitchenBridge := new(MockKitchenLiveSseBridge)
	mockRiderBridge := new(MockRiderLiveSseBridge)

	ctrl := NewLiveStreamController(mockService, mockOrderBridge, mockKitchenBridge, mockRiderBridge)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	orderID := uuid.New().String()
	message := "Order status updated"
	mockService.On("OrderBroadcast", mock.Anything, orderID, message).Return(nil)

	reqBody := map[string]interface{}{
		"message": message,
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/live/order/"+orderID+"/broadcast", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "broadcast sent", respBody["message"])

	mockService.AssertExpectations(t)
}

func TestLiveStreamController_RiderBroadcast_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForLive)
	mockOrderBridge := new(MockOrderLiveSseBridge)
	mockKitchenBridge := new(MockKitchenLiveSseBridge)
	mockRiderBridge := new(MockRiderLiveSseBridge)

	ctrl := NewLiveStreamController(mockService, mockOrderBridge, mockKitchenBridge, mockRiderBridge)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	agentID := "rider-123"
	message := "New delivery assignment"
	mockService.On("RiderBroadcast", mock.Anything, agentID, message).Return(nil)

	reqBody := map[string]interface{}{
		"message": message,
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/live/rider/"+agentID+"/broadcast", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "broadcast sent", respBody["message"])

	mockService.AssertExpectations(t)
}

func TestLiveStreamController_GetConnectionStats_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForLive)
	mockOrderBridge := new(MockOrderLiveSseBridge)
	mockKitchenBridge := new(MockKitchenLiveSseBridge)
	mockRiderBridge := new(MockRiderLiveSseBridge)

	ctrl := NewLiveStreamController(mockService, mockOrderBridge, mockKitchenBridge, mockRiderBridge)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	stats := map[string]interface{}{
		"active_connections": 10,
		"kitchen_rooms":      3,
		"rider_rooms":        5,
		"order_rooms":        2,
	}

	mockService.On("GetLiveConnectionStats", mock.Anything).Return(stats, nil)

	req := httptest.NewRequest(http.MethodGet, "/live/stats/connections", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, float64(10), respBody["active_connections"])
	assert.Equal(t, float64(3), respBody["kitchen_rooms"])
	assert.Equal(t, float64(5), respBody["rider_rooms"])
	assert.Equal(t, float64(2), respBody["order_rooms"])

	mockService.AssertExpectations(t)
}

func TestLiveStreamController_RegisterRoutes(t *testing.T) {
	mockService := new(MockEngagementServiceForLive)
	mockOrderBridge := new(MockOrderLiveSseBridge)
	mockKitchenBridge := new(MockKitchenLiveSseBridge)
	mockRiderBridge := new(MockRiderLiveSseBridge)

	ctrl := NewLiveStreamController(mockService, mockOrderBridge, mockKitchenBridge, mockRiderBridge)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.GreaterOrEqual(t, len(routes), 8)

	routePaths := make([]string, len(routes))
	for i, r := range routes {
		routePaths[i] = r.Path
	}

	expectedPaths := []string{
		"/live/chatbot/sessions/:sessionId/stream",
		"/live/stream/:sessionId/messages",
		"/live/kitchen/:restaurantId",
		"/live/kitchen/:restaurantId/broadcast",
		"/live/order/:orderId",
		"/live/order/:orderId/status",
		"/live/order/:orderId/broadcast",
		"/live/rider/:agentId",
		"/live/rider/:agentId/broadcast",
		"/live/stats/connections",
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