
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

// MockEngagementServiceForFraudAlert implements the needed methods for fraud alert controller
type MockEngagementServiceForFraudAlert struct {
	mock.Mock
}

func (m *MockEngagementServiceForFraudAlert) GetFraudAlerts(ctx context.Context) ([]*repository.FraudCase, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.FraudCase), args.Error(1)
}

func (m *MockEngagementServiceForFraudAlert) GetFraudAlertStats(ctx context.Context) (map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementServiceForFraudAlert) GetFraudCase(ctx context.Context, caseID string) (*repository.FraudCase, error) {
	args := m.Called(ctx, caseID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.FraudCase), args.Error(1)
}

func (m *MockEngagementServiceForFraudAlert) ReviewFraudAlert(ctx context.Context, alertID, status string) error {
	args := m.Called(ctx, alertID, status)
	return args.Error(0)
}

func (m *MockEngagementServiceForFraudAlert) GetFraudStats(ctx context.Context) (map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementServiceForFraudAlert) GetSupportFraudStats(ctx context.Context) (map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementServiceForFraudAlert) SetNotificationDispatcher(d *notificationpkg.NotificationDispatcher) {
	m.Called(d)
}

func (m *MockEngagementServiceForFraudAlert) GetChatbotSSEHandler() service.ChatbotSSEHandlerInterface {
	args := m.Called()
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(service.ChatbotSSEHandlerInterface)
}

// No-op implementations for other interface methods
func (m *MockEngagementServiceForFraudAlert) GetLoyaltyPoints(ctx context.Context, userID string) (int, error) { return 0, nil }
func (m *MockEngagementServiceForFraudAlert) CreditLoyaltyPoints(ctx context.Context, userID string, points int) (int, error) { return 0, nil }
func (m *MockEngagementServiceForFraudAlert) RedeemLoyaltyPoints(ctx context.Context, userID string, points int) (int, error) { return 0, nil }
func (m *MockEngagementServiceForFraudAlert) CalculateLoyaltyPoints(ctx context.Context, userID string) (int, error) { return 0, nil }
func (m *MockEngagementServiceForFraudAlert) GetReferralCode(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) GetReferralCodeByCode(ctx context.Context, code string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) CreateReferralCode(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) GetReferralStats(ctx context.Context, userID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) ApplyReferral(ctx context.Context, userID, code string) error { return nil }
func (m *MockEngagementServiceForFraudAlert) GenerateReferralCode(ctx context.Context, userID string) (string, error) { return "", nil }
func (m *MockEngagementServiceForFraudAlert) GenerateReferral(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) GetActiveCampaigns(ctx context.Context) ([]*repository.Campaign, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) GetCampaign(ctx context.Context, campaignID string) (*repository.Campaign, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) GetBestDiscount(ctx context.Context) (float64, error) { return 0, nil }
func (m *MockEngagementServiceForFraudAlert) CreateCampaign(ctx context.Context, c *repository.Campaign) error { return nil }
func (m *MockEngagementServiceForFraudAlert) UpdateCampaign(ctx context.Context, c *repository.Campaign) error { return nil }
func (m *MockEngagementServiceForFraudAlert) DeleteCampaign(ctx context.Context, id string) error { return nil }
func (m *MockEngagementServiceForFraudAlert) ListCampaigns(ctx context.Context, limit, offset int) ([]*repository.Campaign, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) GetFraudCases(ctx context.Context, userID string) ([]*repository.FraudCase, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) ReviewFraudCase(ctx context.Context, caseID, status string) error { return nil }
func (m *MockEngagementServiceForFraudAlert) GetFraudConfig(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) GetFraudHealth(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) CreateChatSession(ctx context.Context, userID, restaurantID, agentID string) (*repository.ChatSession, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) GetChatSession(ctx context.Context, sessionID string) (*repository.ChatSession, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) CloseChatSession(ctx context.Context, sessionID string) error { return nil }
func (m *MockEngagementServiceForFraudAlert) SendChatMessage(ctx context.Context, sessionID, senderID, senderType, content string, metadata map[string]interface{}) (*repository.ChatMessage, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) GetChatMessages(ctx context.Context, sessionID string) ([]*repository.ChatMessage, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) AddMessageAttachments(ctx context.Context, messageID string, attachments []string) error { return nil }
func (m *MockEngagementServiceForFraudAlert) CreatePost(ctx context.Context, userID, content, restaurantID string, mediaURLs []string) (*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) GetPost(ctx context.Context, postID string) (*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) DeletePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForFraudAlert) AddComment(ctx context.Context, postID, userID, content string) (*repository.SocialComment, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) GetComments(ctx context.Context, postID string) ([]*repository.SocialComment, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) LikePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForFraudAlert) UnlikePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForFraudAlert) GetTrending(ctx context.Context) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) OrderFromPost(ctx context.Context, postID, userID string) (string, error) { return "", nil }
func (m *MockEngagementServiceForFraudAlert) GetPostsByRestaurant(ctx context.Context, restaurantID string) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) GetPostsByUser(ctx context.Context, userID string) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) GetNearbyFeed(ctx context.Context, lat, lng, radius float64) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) GetSurveyRatings(ctx context.Context, restaurantID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) SubmitSurvey(ctx context.Context, userID, surveyID string, answers map[string]interface{}) (*repository.SurveyResponse, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) TestNotification(ctx context.Context, userID, channel, template string) error { return nil }
func (m *MockEngagementServiceForFraudAlert) ListUserNotifications(ctx context.Context, userID, channel string) ([]*repository.Notification, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) GetUnreadNotificationCount(ctx context.Context, userID string) (int64, error) { return 0, nil }
func (m *MockEngagementServiceForFraudAlert) SendNotification(ctx context.Context, userID, channel, subject, body, template string, data map[string]interface{}) (*repository.Notification, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) BroadcastNotifications(ctx context.Context, userIDs []string, channel, subject, body string, data map[string]interface{}) (int, error) { return 0, nil }
func (m *MockEngagementServiceForFraudAlert) CreateSupportRoom(ctx context.Context, userID string) (*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) ListSupportRooms(ctx context.Context, userID string) ([]*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) GetSupportRoom(ctx context.Context, roomID string) (*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) SendSupportMessage(ctx context.Context, roomID, senderID, content string) error { return nil }
func (m *MockEngagementServiceForFraudAlert) GetSupportMessages(ctx context.Context, roomID string) ([]*repository.SupportMessage, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) KitchenBroadcast(ctx context.Context, restaurantID, message string) error { return nil }
func (m *MockEngagementServiceForFraudAlert) OrderBroadcast(ctx context.Context, orderID, message string) error { return nil }
func (m *MockEngagementServiceForFraudAlert) RiderBroadcast(ctx context.Context, agentID, message string) error { return nil }
func (m *MockEngagementServiceForFraudAlert) SendBotMessage(ctx context.Context, sessionID, message string) error { return nil }
func (m *MockEngagementServiceForFraudAlert) ListAffiliates(ctx context.Context) ([]*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) CreateAffiliate(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) UpdateAffiliate(ctx context.Context, affiliateID string, updates map[string]interface{}) error { return nil }
func (m *MockEngagementServiceForFraudAlert) DeleteAffiliate(ctx context.Context, affiliateID string) error { return nil }
func (m *MockEngagementServiceForFraudAlert) GetAffiliateStats(ctx context.Context, affiliateID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) InternalAffiliateSignup(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) InternalApplyReferral(ctx context.Context, userID, code string) error { return nil }
func (m *MockEngagementServiceForFraudAlert) InternalGenerateCode(ctx context.Context, userID string) (string, error) { return "", nil }
func (m *MockEngagementServiceForFraudAlert) GetRewards(ctx context.Context) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) ValidateReferral(ctx context.Context, code string) (bool, error) { return false, nil }
func (m *MockEngagementServiceForFraudAlert) ValidateReferralCode(ctx context.Context, code string) (bool, error) { return false, nil }
func (m *MockEngagementServiceForFraudAlert) ListSupportTickets(ctx context.Context) ([]service.SupportTicket, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) CreateSupportTicket(ctx context.Context, userID int64, subject string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForFraudAlert) GetSupportTicket(ctx context.Context, id int64) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForFraudAlert) UpdateSupportTicket(ctx context.Context, id int64, subject, priority, status string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForFraudAlert) AssignSupportTicket(ctx context.Context, id int64, assignedTo string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForFraudAlert) ResolveSupportTicket(ctx context.Context, id int64) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForFraudAlert) ConvertPostToOrder(ctx context.Context, input service.ConversionInput) (service.ConversionResult, error) { return service.ConversionResult{}, nil }
func (m *MockEngagementServiceForFraudAlert) GetConversionsForPost(ctx context.Context, postID string) ([]*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) GetConversionByIdempotencyKey(ctx context.Context, key string) (*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) GetConversionByID(ctx context.Context, id string) (*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) UpdateConversionStatus(ctx context.Context, id, status string) error { return nil }
func (m *MockEngagementServiceForFraudAlert) GetLoyaltyHistory(ctx context.Context, userID string) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) ReconcileLoyalty(ctx context.Context, userID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) GetReferralHistory(ctx context.Context, userID string) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) GetReferralLeaderboard(ctx context.Context) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) GetGrowthOverview(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) GetRetentionMetrics(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) GetAcquisitionMetrics(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) GetAvailableRewards(ctx context.Context) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) RedeemReward(ctx context.Context, userID, rewardID string, points int) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraudAlert) GetLiveConnectionStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }

func TestFraudAlertController_GetAlerts_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForFraudAlert)
	ctrl := NewFraudAlertController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	alerts := []*repository.FraudCase{
		{ID: uuid.New().String(), UserID: "user-123", Type: "FRAUD", Score: 0.9, Status: "PENDING"},
		{ID: uuid.New().String(), UserID: "user-456", Type: "FRAUD", Score: 0.8, Status: "PENDING"},
	}

	mockService.On("GetFraudAlerts", mock.Anything).Return(alerts, nil)

	req := httptest.NewRequest(http.MethodGet, "/support/chat/fraud/alerts", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	alertsResp := respBody["alerts"].([]interface{})
	assert.Len(t, alertsResp, 2)

	mockService.AssertExpectations(t)
}

func TestFraudAlertController_GetAlertStats_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForFraudAlert)
	ctrl := NewFraudAlertController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	stats := map[string]interface{}{
		"pending_alerts": 5,
	}

	mockService.On("GetFraudAlertStats", mock.Anything).Return(stats, nil)

	req := httptest.NewRequest(http.MethodGet, "/support/chat/fraud/alerts/stats", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, float64(5), respBody["pending_alerts"])

	mockService.AssertExpectations(t)
}

func TestFraudAlertController_GetAlert_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForFraudAlert)
	ctrl := NewFraudAlertController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	alertID := uuid.New().String()
	alert := &repository.FraudCase{
		ID:     alertID,
		UserID: "user-123",
		Type:   "FRAUD",
		Score:  0.9,
		Status: "PENDING",
	}

	mockService.On("GetFraudCase", mock.Anything, alertID).Return(alert, nil)

	req := httptest.NewRequest(http.MethodGet, "/support/chat/fraud/alerts/"+alertID, nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	alertResp := respBody["alert"].(map[string]interface{})
	assert.Equal(t, alertID, alertResp["ID"])

	mockService.AssertExpectations(t)
}

func TestFraudAlertController_ReviewAlert_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForFraudAlert)
	ctrl := NewFraudAlertController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	alertID := uuid.New().String()
	mockService.On("ReviewFraudAlert", mock.Anything, alertID, "REVIEWED").Return(nil)

	reqBody := map[string]interface{}{
		"status": "REVIEWED",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/support/chat/fraud/alerts/"+alertID+"/review", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "alert reviewed", respBody["message"])

	mockService.AssertExpectations(t)
}

func TestFraudAlertController_AssignAlert_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForFraudAlert)
	ctrl := NewFraudAlertController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	alertID := uuid.New().String()
	mockService.On("ReviewFraudAlert", mock.Anything, alertID, "agent-123").Return(nil)

	reqBody := map[string]interface{}{
		"assigned_to": "agent-123",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/support/chat/fraud/alerts/"+alertID+"/assign", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "alert assigned", respBody["message"])
	assert.Equal(t, "agent-123", respBody["assigned_to"])

	mockService.AssertExpectations(t)
}

func TestFraudAlertController_GetAlertHistory_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForFraudAlert)
	ctrl := NewFraudAlertController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	alertID := uuid.New().String()

	req := httptest.NewRequest(http.MethodGet, "/support/chat/fraud/alerts/"+alertID+"/history", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, alertID, respBody["alert_id"])
	history := respBody["history"].([]interface{})
	assert.Len(t, history, 0)

	mockService.AssertExpectations(t)
}

func TestFraudAlertController_GetSupportFraudStats_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForFraudAlert)
	ctrl := NewFraudAlertController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	stats := map[string]interface{}{
		"stats": map[string]int{
			"total":    10,
			"pending":  3,
		},
	}

	mockService.On("GetFraudStats", mock.Anything).Return(stats, nil)

	req := httptest.NewRequest(http.MethodGet, "/support/chat/fraud/stats", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, float64(10), respBody["stats"].(map[string]interface{})["total"])

	mockService.AssertExpectations(t)
}

func TestFraudAlertController_RegisterRoutes(t *testing.T) {
	mockService := new(MockEngagementServiceForFraudAlert)
	ctrl := NewFraudAlertController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.GreaterOrEqual(t, len(routes), 6)

	routePaths := make([]string, len(routes))
	for i, r := range routes {
		routePaths[i] = r.Path
	}

	expectedPaths := []string{
		"/support/chat/fraud/alerts",
		"/support/chat/fraud/alerts/stats",
		"/support/chat/fraud/alerts/:publicId",
		"/support/chat/fraud/alerts/:publicId/review",
		"/support/chat/fraud/alerts/:publicId/assign",
		"/support/chat/fraud/alerts/:publicId/history",
		"/support/chat/fraud/stats",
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