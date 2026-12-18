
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
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockEngagementServiceForGrowth implements the needed methods for growth controller
type MockEngagementServiceForGrowth struct {
	mock.Mock
}

func (m *MockEngagementServiceForGrowth) GetLoyaltyPoints(ctx context.Context, userID string) (int, error) {
	args := m.Called(ctx, userID)
	return args.Int(0), args.Error(1)
}

func (m *MockEngagementServiceForGrowth) CreditLoyaltyPoints(ctx context.Context, userID string, points int) (int, error) {
	args := m.Called(ctx, userID, points)
	return args.Int(0), args.Error(1)
}

func (m *MockEngagementServiceForGrowth) RedeemLoyaltyPoints(ctx context.Context, userID string, points int) (int, error) {
	args := m.Called(ctx, userID, points)
	return args.Int(0), args.Error(1)
}

func (m *MockEngagementServiceForGrowth) CalculateLoyaltyPoints(ctx context.Context, userID string) (int, error) {
	args := m.Called(ctx, userID)
	return args.Int(0), args.Error(1)
}

func (m *MockEngagementServiceForGrowth) GetReferralCode(ctx context.Context, userID string) (*repository.ReferralCode, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.ReferralCode), args.Error(1)
}

func (m *MockEngagementServiceForGrowth) GetReferralStats(ctx context.Context, userID string) (map[string]interface{}, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementServiceForGrowth) GetReferralHistory(ctx context.Context, userID string) ([]map[string]interface{}, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]map[string]interface{}), args.Error(1)
}

func (m *MockEngagementServiceForGrowth) GetReferralLeaderboard(ctx context.Context) ([]map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]map[string]interface{}), args.Error(1)
}

func (m *MockEngagementServiceForGrowth) GetActiveCampaigns(ctx context.Context) ([]*repository.Campaign, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.Campaign), args.Error(1)
}

func (m *MockEngagementServiceForGrowth) GetCampaign(ctx context.Context, campaignID string) (*repository.Campaign, error) {
	args := m.Called(ctx, campaignID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.Campaign), args.Error(1)
}

func (m *MockEngagementServiceForGrowth) GetBestDiscount(ctx context.Context) (float64, error) {
	args := m.Called(ctx)
	return args.Get(0).(float64), args.Error(1)
}

func (m *MockEngagementServiceForGrowth) GetGrowthOverview(ctx context.Context) (map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementServiceForGrowth) GetRetentionMetrics(ctx context.Context) (map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementServiceForGrowth) GetAcquisitionMetrics(ctx context.Context) (map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementServiceForGrowth) GetLoyaltyHistory(ctx context.Context, userID string) ([]map[string]interface{}, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]map[string]interface{}), args.Error(1)
}

func (m *MockEngagementServiceForGrowth) ReconcileLoyalty(ctx context.Context, userID string) (map[string]interface{}, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementServiceForGrowth) SetNotificationDispatcher(d *notificationpkg.NotificationDispatcher) {
	m.Called(d)
}

func (m *MockEngagementServiceForGrowth) GetChatbotSSEHandler() service.ChatbotSSEHandlerInterface {
	args := m.Called()
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(service.ChatbotSSEHandlerInterface)
}

// No-op implementations for other interface methods
func (m *MockEngagementServiceForGrowth) GetReferralCodeByCode(ctx context.Context, code string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) CreateReferralCode(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) ApplyReferral(ctx context.Context, userID, code string) error { return nil }
func (m *MockEngagementServiceForGrowth) GenerateReferralCode(ctx context.Context, userID string) (string, error) { return "", nil }
func (m *MockEngagementServiceForGrowth) GenerateReferral(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) CreateCampaign(ctx context.Context, c *repository.Campaign) error { return nil }
func (m *MockEngagementServiceForGrowth) UpdateCampaign(ctx context.Context, c *repository.Campaign) error { return nil }
func (m *MockEngagementServiceForGrowth) DeleteCampaign(ctx context.Context, id string) error { return nil }
func (m *MockEngagementServiceForGrowth) ListCampaigns(ctx context.Context, limit, offset int) ([]*repository.Campaign, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) GetFraudCases(ctx context.Context, userID string) ([]*repository.FraudCase, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) GetFraudCase(ctx context.Context, caseID string) (*repository.FraudCase, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) ReviewFraudCase(ctx context.Context, caseID, status string) error { return nil }
func (m *MockEngagementServiceForGrowth) GetFraudConfig(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) GetFraudHealth(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) GetFraudStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) GetFraudAlerts(ctx context.Context) ([]*repository.FraudCase, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) GetFraudAlertStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) ReviewFraudAlert(ctx context.Context, alertID, status string) error { return nil }
func (m *MockEngagementServiceForGrowth) GetSupportFraudStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) CreateChatSession(ctx context.Context, userID, restaurantID, agentID string) (*repository.ChatSession, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) GetChatSession(ctx context.Context, sessionID string) (*repository.ChatSession, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) CloseChatSession(ctx context.Context, sessionID string) error { return nil }
func (m *MockEngagementServiceForGrowth) SendChatMessage(ctx context.Context, sessionID, senderID, senderType, content string, metadata map[string]interface{}) (*repository.ChatMessage, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) GetChatMessages(ctx context.Context, sessionID string) ([]*repository.ChatMessage, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) AddMessageAttachments(ctx context.Context, messageID string, attachments []string) error { return nil }
func (m *MockEngagementServiceForGrowth) CreatePost(ctx context.Context, userID, content, restaurantID string, mediaURLs []string) (*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) GetPost(ctx context.Context, postID string) (*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) DeletePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForGrowth) AddComment(ctx context.Context, postID, userID, content string) (*repository.SocialComment, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) GetComments(ctx context.Context, postID string) ([]*repository.SocialComment, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) LikePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForGrowth) UnlikePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForGrowth) GetTrending(ctx context.Context) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) OrderFromPost(ctx context.Context, postID, userID string) (string, error) { return "", nil }
func (m *MockEngagementServiceForGrowth) GetPostsByRestaurant(ctx context.Context, restaurantID string) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) GetPostsByUser(ctx context.Context, userID string) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) GetNearbyFeed(ctx context.Context, lat, lng, radius float64) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) GetSurveyRatings(ctx context.Context, restaurantID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) SubmitSurvey(ctx context.Context, userID, surveyID string, answers map[string]interface{}) (*repository.SurveyResponse, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) TestNotification(ctx context.Context, userID, channel, template string) error { return nil }
func (m *MockEngagementServiceForGrowth) ListUserNotifications(ctx context.Context, userID, channel string) ([]*repository.Notification, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) GetUnreadNotificationCount(ctx context.Context, userID string) (int64, error) { return 0, nil }
func (m *MockEngagementServiceForGrowth) SendNotification(ctx context.Context, userID, channel, subject, body, template string, data map[string]interface{}) (*repository.Notification, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) BroadcastNotifications(ctx context.Context, userIDs []string, channel, subject, body string, data map[string]interface{}) (int, error) { return 0, nil }
func (m *MockEngagementServiceForGrowth) CreateSupportRoom(ctx context.Context, userID string) (*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) ListSupportRooms(ctx context.Context, userID string) ([]*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) GetSupportRoom(ctx context.Context, roomID string) (*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) SendSupportMessage(ctx context.Context, roomID, senderID, content string) error { return nil }
func (m *MockEngagementServiceForGrowth) GetSupportMessages(ctx context.Context, roomID string) ([]*repository.SupportMessage, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) KitchenBroadcast(ctx context.Context, restaurantID, message string) error { return nil }
func (m *MockEngagementServiceForGrowth) OrderBroadcast(ctx context.Context, orderID, message string) error { return nil }
func (m *MockEngagementServiceForGrowth) RiderBroadcast(ctx context.Context, agentID, message string) error { return nil }
func (m *MockEngagementServiceForGrowth) SendBotMessage(ctx context.Context, sessionID, message string) error { return nil }
func (m *MockEngagementServiceForGrowth) ListAffiliates(ctx context.Context) ([]*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) CreateAffiliate(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) UpdateAffiliate(ctx context.Context, affiliateID string, updates map[string]interface{}) error { return nil }
func (m *MockEngagementServiceForGrowth) DeleteAffiliate(ctx context.Context, affiliateID string) error { return nil }
func (m *MockEngagementServiceForGrowth) GetAffiliateStats(ctx context.Context, affiliateID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) InternalAffiliateSignup(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) InternalApplyReferral(ctx context.Context, userID, code string) error { return nil }
func (m *MockEngagementServiceForGrowth) InternalGenerateCode(ctx context.Context, userID string) (string, error) { return "", nil }
func (m *MockEngagementServiceForGrowth) GetRewards(ctx context.Context) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) ValidateReferral(ctx context.Context, code string) (bool, error) { return false, nil }
func (m *MockEngagementServiceForGrowth) ValidateReferralCode(ctx context.Context, code string) (bool, error) { return false, nil }
func (m *MockEngagementServiceForGrowth) ListSupportTickets(ctx context.Context) ([]service.SupportTicket, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) CreateSupportTicket(ctx context.Context, userID int64, subject string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForGrowth) GetSupportTicket(ctx context.Context, id int64) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForGrowth) UpdateSupportTicket(ctx context.Context, id int64, subject, priority, status string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForGrowth) AssignSupportTicket(ctx context.Context, id int64, assignedTo string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForGrowth) ResolveSupportTicket(ctx context.Context, id int64) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForGrowth) ConvertPostToOrder(ctx context.Context, input service.ConversionInput) (service.ConversionResult, error) { return service.ConversionResult{}, nil }
func (m *MockEngagementServiceForGrowth) GetConversionsForPost(ctx context.Context, postID string) ([]*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) GetConversionByIdempotencyKey(ctx context.Context, key string) (*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) GetConversionByID(ctx context.Context, id string) (*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) UpdateConversionStatus(ctx context.Context, id, status string) error { return nil }
func (m *MockEngagementServiceForGrowth) GetAvailableRewards(ctx context.Context) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) RedeemReward(ctx context.Context, userID, rewardID string, points int) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForGrowth) GetLiveConnectionStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }

func TestGrowthController_GetLoyalty_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForGrowth)
	ctrl := NewGrowthController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	customerID := "user-123"
	mockService.On("GetLoyaltyPoints", mock.Anything, customerID).Return(500, nil)

	req := httptest.NewRequest(http.MethodGet, "/growth/customers/"+customerID+"/loyalty", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, customerID, respBody["customer_id"])
	assert.Equal(t, float64(500), respBody["points"])

	mockService.AssertExpectations(t)
}

func TestGrowthController_GetLoyalty_ErrorDefaultsToZero(t *testing.T) {
	mockService := new(MockEngagementServiceForGrowth)
	ctrl := NewGrowthController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	customerID := "user-123"
	mockService.On("GetLoyaltyPoints", mock.Anything, customerID).Return(0, errors.New("not found"))

	req := httptest.NewRequest(http.MethodGet, "/growth/customers/"+customerID+"/loyalty", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, customerID, respBody["customer_id"])
	assert.Equal(t, float64(0), respBody["points"])

	mockService.AssertExpectations(t)
}

func TestGrowthController_CreditLoyalty_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForGrowth)
	ctrl := NewGrowthController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	customerID := "user-123"
	mockService.On("CreditLoyaltyPoints", mock.Anything, customerID, 100).Return(600, nil)

	reqBody := map[string]interface{}{
		"points": 100,
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/growth/customers/"+customerID+"/loyalty/credit", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, customerID, respBody["customer_id"])
	assert.Equal(t, float64(600), respBody["points"])

	mockService.AssertExpectations(t)
}

func TestGrowthController_CreditLoyalty_InvalidInput(t *testing.T) {
	mockService := new(MockEngagementServiceForGrowth)
	ctrl := NewGrowthController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	customerID := "user-123"

	// Controller doesn't validate points before calling service
	// It will call service with negative points
	mockService.On("CreditLoyaltyPoints", mock.Anything, customerID, -10).Return(-10, nil)

	reqBody := map[string]interface{}{
		"points": -10,
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/growth/customers/"+customerID+"/loyalty/credit", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockService.AssertExpectations(t)
}

func TestGrowthController_RedeemLoyalty_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForGrowth)
	ctrl := NewGrowthController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	customerID := "user-123"
	mockService.On("RedeemLoyaltyPoints", mock.Anything, customerID, 100).Return(500, nil)

	reqBody := map[string]interface{}{
		"points": 100,
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/growth/customers/"+customerID+"/loyalty/redeem", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, customerID, respBody["customer_id"])
	assert.Equal(t, float64(500), respBody["points"])

	mockService.AssertExpectations(t)
}

func TestGrowthController_CalculateLoyalty_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForGrowth)
	ctrl := NewGrowthController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	customerID := "user-123"
	mockService.On("CalculateLoyaltyPoints", mock.Anything, customerID).Return(500, nil)

	req := httptest.NewRequest(http.MethodGet, "/growth/customers/"+customerID+"/loyalty/calculate", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, customerID, respBody["customer_id"])
	assert.Equal(t, float64(500), respBody["calculated_points"])

	mockService.AssertExpectations(t)
}

func TestGrowthController_GetLoyaltyHistory_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForGrowth)
	ctrl := NewGrowthController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	customerID := "user-123"
	history := []map[string]interface{}{
		{"id": "1", "type": "CREDIT", "points": 100},
		{"id": "2", "type": "REDEEM", "points": -50},
	}

	mockService.On("GetLoyaltyHistory", mock.Anything, customerID).Return(history, nil)

	req := httptest.NewRequest(http.MethodGet, "/growth/customers/"+customerID+"/loyalty/history", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, customerID, respBody["customer_id"])
	historyResp := respBody["history"].([]interface{})
	assert.Len(t, historyResp, 2)

	mockService.AssertExpectations(t)
}

func TestGrowthController_ReconcileLoyalty_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForGrowth)
	ctrl := NewGrowthController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	customerID := "user-123"
	mockService.On("ReconcileLoyalty", mock.Anything, customerID).Return(map[string]interface{}{"status": "ok"}, nil)

	req := httptest.NewRequest(http.MethodPost, "/growth/customers/"+customerID+"/loyalty/reconcile", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, customerID, respBody["customer_id"])
	assert.Equal(t, "loyalty reconciled", respBody["message"])

	mockService.AssertExpectations(t)
}

func TestGrowthController_GetReferralStats_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForGrowth)
	ctrl := NewGrowthController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	customerID := "user-123"
	stats := map[string]interface{}{
		"code":            "REF123456",
		"referrals_count": 5,
		"bonus_earned":    500,
	}

	mockService.On("GetReferralStats", mock.Anything, customerID).Return(stats, nil)

	req := httptest.NewRequest(http.MethodGet, "/growth/customers/"+customerID+"/referral/stats", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "REF123456", respBody["code"])
	assert.Equal(t, float64(5), respBody["referrals_count"])
	assert.Equal(t, float64(500), respBody["bonus_earned"])

	mockService.AssertExpectations(t)
}

func TestGrowthController_GetReferralHistory_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForGrowth)
	ctrl := NewGrowthController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	customerID := "user-123"
	history := []map[string]interface{}{
		{"id": "1", "referred_user_id": "user-456", "status": "COMPLETED"},
	}

	mockService.On("GetReferralHistory", mock.Anything, customerID).Return(history, nil)

	req := httptest.NewRequest(http.MethodGet, "/growth/customers/"+customerID+"/referral/history", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, customerID, respBody["customer_id"])
	historyResp := respBody["history"].([]interface{})
	assert.Len(t, historyResp, 1)

	mockService.AssertExpectations(t)
}

func TestGrowthController_GetReferralLeaderboard_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForGrowth)
	ctrl := NewGrowthController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	leaderboard := []map[string]interface{}{
		{"rank": 1, "referrer_user_id": "user-123", "referrals_count": 10},
		{"rank": 2, "referrer_user_id": "user-456", "referrals_count": 8},
	}

	mockService.On("GetReferralLeaderboard", mock.Anything).Return(leaderboard, nil)

	req := httptest.NewRequest(http.MethodGet, "/growth/referral/leaderboard", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	leaderboardResp := respBody["leaderboard"].([]interface{})
	assert.Len(t, leaderboardResp, 2)

	mockService.AssertExpectations(t)
}

func TestGrowthController_GetActiveCampaigns_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForGrowth)
	ctrl := NewGrowthController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	campaigns := []*repository.Campaign{
		{ID: uuid.New().String(), Name: "Summer Sale", Discount: 0.2, IsActive: true},
		{ID: uuid.New().String(), Name: "Welcome Bonus", Discount: 0.1, IsActive: true},
	}

	mockService.On("GetActiveCampaigns", mock.Anything).Return(campaigns, nil)

	req := httptest.NewRequest(http.MethodGet, "/growth/campaigns/active", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	campaignsResp := respBody["campaigns"].([]interface{})
	assert.Len(t, campaignsResp, 2)

	mockService.AssertExpectations(t)
}

func TestGrowthController_GetCampaign_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForGrowth)
	ctrl := NewGrowthController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	campaignID := uuid.New().String()
	campaign := &repository.Campaign{
		ID:       campaignID,
		Name:     "Summer Sale",
		Discount: 0.2,
		IsActive:   true,
	}

	mockService.On("GetCampaign", mock.Anything, campaignID).Return(campaign, nil)

	req := httptest.NewRequest(http.MethodGet, "/growth/campaigns/"+campaignID, nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respCampaign repository.Campaign
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respCampaign)
	assert.Equal(t, campaignID, respCampaign.ID)

	mockService.AssertExpectations(t)
}

func TestGrowthController_GetCampaign_NotFound(t *testing.T) {
	mockService := new(MockEngagementServiceForGrowth)
	ctrl := NewGrowthController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	campaignID := uuid.New().String()
	mockService.On("GetCampaign", mock.Anything, campaignID).Return((*repository.Campaign)(nil), service.ErrNotFound)

	req := httptest.NewRequest(http.MethodGet, "/growth/campaigns/"+campaignID, nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "campaign not found", respBody["error"])

	mockService.AssertExpectations(t)
}

func TestGrowthController_GetBestDiscount_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForGrowth)
	ctrl := NewGrowthController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	mockService.On("GetBestDiscount", mock.Anything).Return(0.25, nil)

	req := httptest.NewRequest(http.MethodGet, "/growth/campaigns/best-discount", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, float64(0.25), respBody["best_discount"])

	mockService.AssertExpectations(t)
}

func TestGrowthController_GetGrowthOverview_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForGrowth)
	ctrl := NewGrowthController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	overview := map[string]interface{}{
		"total_users":     1000,
		"active_users":    800,
		"new_users_today": 50,
		"retention_rate":  0.8,
	}

	mockService.On("GetGrowthOverview", mock.Anything).Return(overview, nil)

	req := httptest.NewRequest(http.MethodGet, "/growth/metrics/overview", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, float64(1000), respBody["total_users"])
	assert.Equal(t, float64(800), respBody["active_users"])
	assert.Equal(t, float64(50), respBody["new_users_today"])
	assert.Equal(t, float64(0.8), respBody["retention_rate"])

	mockService.AssertExpectations(t)
}

func TestGrowthController_GetRetentionMetrics_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForGrowth)
	ctrl := NewGrowthController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	metrics := map[string]interface{}{
		"total_users":    1000,
		"retained_users": 800,
		"active_users":   800,
		"retention_rate": 0.8,
	}

	mockService.On("GetRetentionMetrics", mock.Anything).Return(metrics, nil)

	req := httptest.NewRequest(http.MethodGet, "/growth/metrics/retention", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, float64(1000), respBody["total_users"])
	assert.Equal(t, float64(0.8), respBody["retention_rate"])

	mockService.AssertExpectations(t)
}

func TestGrowthController_GetAcquisitionMetrics_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForGrowth)
	ctrl := NewGrowthController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	metrics := map[string]interface{}{
		"total_referrals":     200,
		"total_bonus":         20000,
		"new_referrals_today": 10,
	}

	mockService.On("GetAcquisitionMetrics", mock.Anything).Return(metrics, nil)

	req := httptest.NewRequest(http.MethodGet, "/growth/metrics/acquisition", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, float64(200), respBody["total_referrals"])
	assert.Equal(t, float64(20000), respBody["total_bonus"])
	assert.Equal(t, float64(10), respBody["new_referrals_today"])

	mockService.AssertExpectations(t)
}

func TestGrowthController_RegisterRoutes(t *testing.T) {
	mockService := new(MockEngagementServiceForGrowth)
	ctrl := NewGrowthController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.GreaterOrEqual(t, len(routes), 15)

	routePaths := make([]string, len(routes))
	for i, r := range routes {
		routePaths[i] = r.Path
	}

	expectedPaths := []string{
		"/growth/customers/:customerId/loyalty",
		"/growth/customers/:customerId/loyalty/credit",
		"/growth/customers/:customerId/loyalty/redeem",
		"/growth/customers/:customerId/loyalty/calculate",
		"/growth/customers/:customerId/loyalty/history",
		"/growth/customers/:customerId/loyalty/reconcile",
		"/growth/customers/:customerId/referral/stats",
		"/growth/customers/:customerId/referral/history",
		"/growth/referral/leaderboard",
		"/growth/campaigns/active",
		"/growth/campaigns/best-discount",
		"/growth/campaigns/:campaignId",
		"/growth/campaigns/:id",
		"/growth/metrics/overview",
		"/growth/metrics/retention",
		"/growth/metrics/acquisition",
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