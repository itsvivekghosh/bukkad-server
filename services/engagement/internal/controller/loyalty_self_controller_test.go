
package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhukkad/engagement/internal/repository"
	"github.com/bhukkad/engagement/internal/service"
	notificationpkg "github.com/bhukkad/engagement/internal/service/notification"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockEngagementServiceForLoyaltySelf implements the needed methods for loyalty self controller
type MockEngagementServiceForLoyaltySelf struct {
	mock.Mock
}

func (m *MockEngagementServiceForLoyaltySelf) GetLoyaltyPoints(ctx context.Context, userID string) (int, error) {
	args := m.Called(ctx, userID)
	return args.Int(0), args.Error(1)
}

func (m *MockEngagementServiceForLoyaltySelf) GetLoyaltyHistory(ctx context.Context, userID string) ([]map[string]interface{}, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]map[string]interface{}), args.Error(1)
}

func (m *MockEngagementServiceForLoyaltySelf) GetRewards(ctx context.Context) ([]map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]map[string]interface{}), args.Error(1)
}

func (m *MockEngagementServiceForLoyaltySelf) RedeemReward(ctx context.Context, userID, rewardID string, points int) (map[string]interface{}, error) {
	args := m.Called(ctx, userID, rewardID, points)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementServiceForLoyaltySelf) SetNotificationDispatcher(d *notificationpkg.NotificationDispatcher) {
	m.Called(d)
}

func (m *MockEngagementServiceForLoyaltySelf) GetChatbotSSEHandler() service.ChatbotSSEHandlerInterface {
	args := m.Called()
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(service.ChatbotSSEHandlerInterface)
}

func (m *MockEngagementServiceForLoyaltySelf) ReconcileLoyalty(ctx context.Context, userID string) (map[string]interface{}, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

// No-op implementations for other interface methods
func (m *MockEngagementServiceForLoyaltySelf) CreditLoyaltyPoints(ctx context.Context, userID string, points int) (int, error) { return 0, nil }
func (m *MockEngagementServiceForLoyaltySelf) RedeemLoyaltyPoints(ctx context.Context, userID string, points int) (int, error) { return 0, nil }
func (m *MockEngagementServiceForLoyaltySelf) CalculateLoyaltyPoints(ctx context.Context, userID string) (int, error) { return 0, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetReferralCode(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetReferralCodeByCode(ctx context.Context, code string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) CreateReferralCode(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetReferralStats(ctx context.Context, userID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) ApplyReferral(ctx context.Context, userID, code string) error { return nil }
func (m *MockEngagementServiceForLoyaltySelf) GenerateReferralCode(ctx context.Context, userID string) (string, error) { return "", nil }
func (m *MockEngagementServiceForLoyaltySelf) GenerateReferral(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetActiveCampaigns(ctx context.Context) ([]*repository.Campaign, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetCampaign(ctx context.Context, campaignID string) (*repository.Campaign, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetBestDiscount(ctx context.Context) (float64, error) { return 0, nil }
func (m *MockEngagementServiceForLoyaltySelf) CreateCampaign(ctx context.Context, c *repository.Campaign) error { return nil }
func (m *MockEngagementServiceForLoyaltySelf) UpdateCampaign(ctx context.Context, c *repository.Campaign) error { return nil }
func (m *MockEngagementServiceForLoyaltySelf) DeleteCampaign(ctx context.Context, id string) error { return nil }
func (m *MockEngagementServiceForLoyaltySelf) ListCampaigns(ctx context.Context, limit, offset int) ([]*repository.Campaign, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetFraudCases(ctx context.Context, userID string) ([]*repository.FraudCase, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetFraudCase(ctx context.Context, caseID string) (*repository.FraudCase, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) ReviewFraudCase(ctx context.Context, caseID, status string) error { return nil }
func (m *MockEngagementServiceForLoyaltySelf) GetFraudConfig(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetFraudHealth(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetFraudStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetFraudAlerts(ctx context.Context) ([]*repository.FraudCase, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetFraudAlertStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) ReviewFraudAlert(ctx context.Context, alertID, status string) error { return nil }
func (m *MockEngagementServiceForLoyaltySelf) GetSupportFraudStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) CreateChatSession(ctx context.Context, userID, restaurantID, agentID string) (*repository.ChatSession, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetChatSession(ctx context.Context, sessionID string) (*repository.ChatSession, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) CloseChatSession(ctx context.Context, sessionID string) error { return nil }
func (m *MockEngagementServiceForLoyaltySelf) SendChatMessage(ctx context.Context, sessionID, senderID, senderType, content string, metadata map[string]interface{}) (*repository.ChatMessage, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetChatMessages(ctx context.Context, sessionID string) ([]*repository.ChatMessage, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) AddMessageAttachments(ctx context.Context, messageID string, attachments []string) error { return nil }
func (m *MockEngagementServiceForLoyaltySelf) CreatePost(ctx context.Context, userID, content, restaurantID string, mediaURLs []string) (*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetPost(ctx context.Context, postID string) (*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) DeletePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForLoyaltySelf) AddComment(ctx context.Context, postID, userID, content string) (*repository.SocialComment, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetComments(ctx context.Context, postID string) ([]*repository.SocialComment, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) LikePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForLoyaltySelf) UnlikePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForLoyaltySelf) GetTrending(ctx context.Context) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) OrderFromPost(ctx context.Context, postID, userID string) (string, error) { return "", nil }
func (m *MockEngagementServiceForLoyaltySelf) GetPostsByRestaurant(ctx context.Context, restaurantID string) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetPostsByUser(ctx context.Context, userID string) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetNearbyFeed(ctx context.Context, lat, lng, radius float64) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetSurveyRatings(ctx context.Context, restaurantID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) SubmitSurvey(ctx context.Context, userID, surveyID string, answers map[string]interface{}) (*repository.SurveyResponse, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) TestNotification(ctx context.Context, userID, channel, template string) error { return nil }
func (m *MockEngagementServiceForLoyaltySelf) ListUserNotifications(ctx context.Context, userID, channel string) ([]*repository.Notification, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetUnreadNotificationCount(ctx context.Context, userID string) (int64, error) { return 0, nil }
func (m *MockEngagementServiceForLoyaltySelf) SendNotification(ctx context.Context, userID, channel, subject, body, template string, data map[string]interface{}) (*repository.Notification, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) BroadcastNotifications(ctx context.Context, userIDs []string, channel, subject, body string, data map[string]interface{}) (int, error) { return 0, nil }
func (m *MockEngagementServiceForLoyaltySelf) CreateSupportRoom(ctx context.Context, userID string) (*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) ListSupportRooms(ctx context.Context, userID string) ([]*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetSupportRoom(ctx context.Context, roomID string) (*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) SendSupportMessage(ctx context.Context, roomID, senderID, content string) error { return nil }
func (m *MockEngagementServiceForLoyaltySelf) GetSupportMessages(ctx context.Context, roomID string) ([]*repository.SupportMessage, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) KitchenBroadcast(ctx context.Context, restaurantID, message string) error { return nil }
func (m *MockEngagementServiceForLoyaltySelf) OrderBroadcast(ctx context.Context, orderID, message string) error { return nil }
func (m *MockEngagementServiceForLoyaltySelf) RiderBroadcast(ctx context.Context, agentID, message string) error { return nil }
func (m *MockEngagementServiceForLoyaltySelf) SendBotMessage(ctx context.Context, sessionID, message string) error { return nil }
func (m *MockEngagementServiceForLoyaltySelf) ListAffiliates(ctx context.Context) ([]*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) CreateAffiliate(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) UpdateAffiliate(ctx context.Context, affiliateID string, updates map[string]interface{}) error { return nil }
func (m *MockEngagementServiceForLoyaltySelf) DeleteAffiliate(ctx context.Context, affiliateID string) error { return nil }
func (m *MockEngagementServiceForLoyaltySelf) GetAffiliateStats(ctx context.Context, affiliateID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) InternalAffiliateSignup(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) InternalApplyReferral(ctx context.Context, userID, code string) error { return nil }
func (m *MockEngagementServiceForLoyaltySelf) InternalGenerateCode(ctx context.Context, userID string) (string, error) { return "", nil }
func (m *MockEngagementServiceForLoyaltySelf) ValidateReferral(ctx context.Context, code string) (bool, error) { return false, nil }
func (m *MockEngagementServiceForLoyaltySelf) ValidateReferralCode(ctx context.Context, code string) (bool, error) { return false, nil }
func (m *MockEngagementServiceForLoyaltySelf) ListSupportTickets(ctx context.Context) ([]service.SupportTicket, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) CreateSupportTicket(ctx context.Context, userID int64, subject string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetSupportTicket(ctx context.Context, id int64) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForLoyaltySelf) UpdateSupportTicket(ctx context.Context, id int64, subject, priority, status string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForLoyaltySelf) AssignSupportTicket(ctx context.Context, id int64, assignedTo string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForLoyaltySelf) ResolveSupportTicket(ctx context.Context, id int64) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForLoyaltySelf) ConvertPostToOrder(ctx context.Context, input service.ConversionInput) (service.ConversionResult, error) { return service.ConversionResult{}, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetConversionsForPost(ctx context.Context, postID string) ([]*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetConversionByIdempotencyKey(ctx context.Context, key string) (*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetConversionByID(ctx context.Context, id string) (*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) UpdateConversionStatus(ctx context.Context, id, status string) error { return nil }
func (m *MockEngagementServiceForLoyaltySelf) GetReferralHistory(ctx context.Context, userID string) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetReferralLeaderboard(ctx context.Context) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetGrowthOverview(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetRetentionMetrics(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetAcquisitionMetrics(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetAvailableRewards(ctx context.Context) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForLoyaltySelf) GetLiveConnectionStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }

func TestLoyaltySelfController_GetLoyaltyPoints_FromQueryParam(t *testing.T) {
	mockService := new(MockEngagementServiceForLoyaltySelf)
	ctrl := NewLoyaltySelfController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	userID := "user-123"
	mockService.On("GetLoyaltyPoints", mock.Anything, userID).Return(500, nil)

	req := httptest.NewRequest(http.MethodGet, "/customers/loyalty-points?user_id="+userID, nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, userID, respBody["user_id"])
	assert.Equal(t, float64(500), respBody["points"])

	mockService.AssertExpectations(t)
}



func TestLoyaltySelfController_GetLoyaltyPoints_MissingUserID(t *testing.T) {
	mockService := new(MockEngagementServiceForLoyaltySelf)
	ctrl := NewLoyaltySelfController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	req := httptest.NewRequest(http.MethodGet, "/customers/loyalty-points", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "user_id required", respBody["error"])
}

func TestLoyaltySelfController_GetLoyaltyPoints_ErrorDefaultsToZero(t *testing.T) {
	mockService := new(MockEngagementServiceForLoyaltySelf)
	ctrl := NewLoyaltySelfController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	userID := "user-123"
	mockService.On("GetLoyaltyPoints", mock.Anything, userID).Return(0, errors.New("not found"))

	req := httptest.NewRequest(http.MethodGet, "/customers/loyalty-points?user_id="+userID, nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, userID, respBody["user_id"])
	assert.Equal(t, float64(0), respBody["points"])

	mockService.AssertExpectations(t)
}

func TestLoyaltySelfController_GetLoyaltyHistory_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForLoyaltySelf)
	ctrl := NewLoyaltySelfController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	userID := "user-123"
	history := []map[string]interface{}{
		{"id": "1", "type": "CREDIT", "points": 100, "created_at": "2024-01-01T00:00:00Z"},
		{"id": "2", "type": "REDEEM", "points": -50, "created_at": "2024-01-02T00:00:00Z"},
	}

	mockService.On("GetLoyaltyHistory", mock.Anything, userID).Return(history, nil)

	req := httptest.NewRequest(http.MethodGet, "/customers/loyalty-points/history?user_id="+userID, nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, userID, respBody["user_id"])
	historyResp := respBody["history"].([]interface{})
	assert.Len(t, historyResp, 2)

	mockService.AssertExpectations(t)
}

func TestLoyaltySelfController_GetLoyaltyHistory_MissingUserID(t *testing.T) {
	mockService := new(MockEngagementServiceForLoyaltySelf)
	ctrl := NewLoyaltySelfController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	req := httptest.NewRequest(http.MethodGet, "/customers/loyalty-points/history", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "user_id required", respBody["error"])
}

func TestLoyaltySelfController_GetAvailableRewards_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForLoyaltySelf)
	ctrl := NewLoyaltySelfController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	rewards := []map[string]interface{}{
		{"id": "1", "name": "Free Delivery", "points": 500},
		{"id": "2", "name": "10% Off", "points": 1000},
	}

	mockService.On("GetRewards", mock.Anything).Return(rewards, nil)

	req := httptest.NewRequest(http.MethodGet, "/customers/loyalty-points/rewards", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	rewardsResp := respBody["rewards"].([]interface{})
	assert.Len(t, rewardsResp, 2)

	mockService.AssertExpectations(t)
}

func TestLoyaltySelfController_RedeemReward_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForLoyaltySelf)
	ctrl := NewLoyaltySelfController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	userID := "user-123"
	rewardID := "reward-1"
	points := 500
	result := map[string]interface{}{
		"message":   "reward redeemed",
		"reward_id": rewardID,
		"points":    points,
	}

	mockService.On("RedeemReward", mock.Anything, userID, rewardID, points).Return(result, nil)

	reqBody := map[string]interface{}{
		"reward_id": rewardID,
		"points":    points,
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/customers/loyalty-points/redeem?user_id="+userID, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "reward redeemed", respBody["message"])
	assert.Equal(t, rewardID, respBody["reward_id"])
	assert.Equal(t, float64(points), respBody["points"])

	mockService.AssertExpectations(t)
}

func TestLoyaltySelfController_RedeemReward_MissingUserID(t *testing.T) {
	mockService := new(MockEngagementServiceForLoyaltySelf)
	ctrl := NewLoyaltySelfController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	reqBody := map[string]interface{}{
		"reward_id": "reward-1",
		"points":    500,
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/customers/loyalty-points/redeem", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "user_id required", respBody["error"])
}

func TestLoyaltySelfController_RedeemReward_InvalidInput(t *testing.T) {
	mockService := new(MockEngagementServiceForLoyaltySelf)
	ctrl := NewLoyaltySelfController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	userID := "user-123"

	// Controller doesn't validate points before calling service
	// It will call service with negative points
	mockService.On("RedeemReward", mock.Anything, userID, "reward-1", -10).Return(nil, nil)

	reqBody := map[string]interface{}{
		"reward_id": "reward-1",
		"points":    -10,
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/customers/loyalty-points/redeem?user_id="+userID, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockService.AssertExpectations(t)
}

func TestLoyaltySelfController_RegisterRoutes(t *testing.T) {
	mockService := new(MockEngagementServiceForLoyaltySelf)
	ctrl := NewLoyaltySelfController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.GreaterOrEqual(t, len(routes), 4)

	routePaths := make([]string, len(routes))
	for i, r := range routes {
		routePaths[i] = r.Path
	}

	expectedPaths := []string{
		"/customers/loyalty-points",
		"/customers/loyalty-points/history",
		"/customers/loyalty-points/rewards",
		"/customers/loyalty-points/redeem",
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