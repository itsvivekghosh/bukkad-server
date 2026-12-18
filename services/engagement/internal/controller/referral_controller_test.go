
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

// MockEngagementServiceForReferral implements the needed methods for referral controller
type MockEngagementServiceForReferral struct {
	mock.Mock
}

func (m *MockEngagementServiceForReferral) GetReferralCode(ctx context.Context, userID string) (*repository.ReferralCode, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.ReferralCode), args.Error(1)
}

func (m *MockEngagementServiceForReferral) GenerateReferralCode(ctx context.Context, userID string) (string, error) {
	args := m.Called(ctx, userID)
	return args.String(0), args.Error(1)
}

func (m *MockEngagementServiceForReferral) GetReferralStats(ctx context.Context, userID string) (map[string]interface{}, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementServiceForReferral) GetReferralHistory(ctx context.Context, userID string) ([]map[string]interface{}, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]map[string]interface{}), args.Error(1)
}

func (m *MockEngagementServiceForReferral) ApplyReferral(ctx context.Context, userID, code string) error {
	args := m.Called(ctx, userID, code)
	return args.Error(0)
}

func (m *MockEngagementServiceForReferral) ValidateReferral(ctx context.Context, code string) (bool, error) {
	args := m.Called(ctx, code)
	return args.Bool(0), args.Error(1)
}

func (m *MockEngagementServiceForReferral) ValidateReferralCode(ctx context.Context, code string) (bool, error) {
	args := m.Called(ctx, code)
	return args.Bool(0), args.Error(1)
}

func (m *MockEngagementServiceForReferral) ListAffiliates(ctx context.Context) ([]*repository.ReferralCode, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.ReferralCode), args.Error(1)
}

func (m *MockEngagementServiceForReferral) CreateAffiliate(ctx context.Context, userID string) (*repository.ReferralCode, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.ReferralCode), args.Error(1)
}

func (m *MockEngagementServiceForReferral) UpdateAffiliate(ctx context.Context, affiliateID string, updates map[string]interface{}) error {
	args := m.Called(ctx, affiliateID, updates)
	return args.Error(0)
}

func (m *MockEngagementServiceForReferral) DeleteAffiliate(ctx context.Context, affiliateID string) error {
	args := m.Called(ctx, affiliateID)
	return args.Error(0)
}

func (m *MockEngagementServiceForReferral) GetAffiliateStats(ctx context.Context, affiliateID string) (map[string]interface{}, error) {
	args := m.Called(ctx, affiliateID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementServiceForReferral) GetRewards(ctx context.Context) ([]map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]map[string]interface{}), args.Error(1)
}

func (m *MockEngagementServiceForReferral) InternalAffiliateSignup(ctx context.Context, userID string) (*repository.ReferralCode, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.ReferralCode), args.Error(1)
}

func (m *MockEngagementServiceForReferral) InternalApplyReferral(ctx context.Context, userID, code string) error {
	args := m.Called(ctx, userID, code)
	return args.Error(0)
}

func (m *MockEngagementServiceForReferral) InternalGenerateCode(ctx context.Context, userID string) (string, error) {
	args := m.Called(ctx, userID)
	return args.String(0), args.Error(1)
}

func (m *MockEngagementServiceForReferral) SetNotificationDispatcher(d *notificationpkg.NotificationDispatcher) {
	m.Called(d)
}

// No-op implementations for other interface methods
func (m *MockEngagementServiceForReferral) GetReferralCodeByCode(ctx context.Context, code string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) CreateReferralCode(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GenerateReferral(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetActiveCampaigns(ctx context.Context) ([]*repository.Campaign, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetCampaign(ctx context.Context, campaignID string) (*repository.Campaign, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetBestDiscount(ctx context.Context) (float64, error) { return 0, nil }
func (m *MockEngagementServiceForReferral) CreateCampaign(ctx context.Context, c *repository.Campaign) error { return nil }
func (m *MockEngagementServiceForReferral) UpdateCampaign(ctx context.Context, c *repository.Campaign) error { return nil }
func (m *MockEngagementServiceForReferral) DeleteCampaign(ctx context.Context, id string) error { return nil }
func (m *MockEngagementServiceForReferral) ListCampaigns(ctx context.Context, limit, offset int) ([]*repository.Campaign, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetFraudCases(ctx context.Context, userID string) ([]*repository.FraudCase, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetFraudCase(ctx context.Context, caseID string) (*repository.FraudCase, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) ReviewFraudCase(ctx context.Context, caseID, status string) error { return nil }
func (m *MockEngagementServiceForReferral) GetFraudConfig(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetFraudHealth(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetFraudStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetFraudAlerts(ctx context.Context) ([]*repository.FraudCase, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetFraudAlertStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) ReviewFraudAlert(ctx context.Context, alertID, status string) error { return nil }
func (m *MockEngagementServiceForReferral) GetSupportFraudStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) CreateChatSession(ctx context.Context, userID, restaurantID, agentID string) (*repository.ChatSession, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetChatSession(ctx context.Context, sessionID string) (*repository.ChatSession, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) CloseChatSession(ctx context.Context, sessionID string) error { return nil }
func (m *MockEngagementServiceForReferral) SendChatMessage(ctx context.Context, sessionID, senderID, senderType, content string, metadata map[string]interface{}) (*repository.ChatMessage, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetChatMessages(ctx context.Context, sessionID string) ([]*repository.ChatMessage, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) AddMessageAttachments(ctx context.Context, messageID string, attachments []string) error { return nil }
func (m *MockEngagementServiceForReferral) CreatePost(ctx context.Context, userID, content, restaurantID string, mediaURLs []string) (*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetPost(ctx context.Context, postID string) (*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) DeletePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForReferral) AddComment(ctx context.Context, postID, userID, content string) (*repository.SocialComment, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetComments(ctx context.Context, postID string) ([]*repository.SocialComment, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) LikePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForReferral) UnlikePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForReferral) GetTrending(ctx context.Context) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) OrderFromPost(ctx context.Context, postID, userID string) (string, error) { return "", nil }
func (m *MockEngagementServiceForReferral) GetPostsByRestaurant(ctx context.Context, restaurantID string) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetPostsByUser(ctx context.Context, userID string) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetNearbyFeed(ctx context.Context, lat, lng, radius float64) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetSurveyRatings(ctx context.Context, restaurantID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) SubmitSurvey(ctx context.Context, userID, surveyID string, answers map[string]interface{}) (*repository.SurveyResponse, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) TestNotification(ctx context.Context, userID, channel, template string) error { return nil }
func (m *MockEngagementServiceForReferral) ListUserNotifications(ctx context.Context, userID, channel string) ([]*repository.Notification, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetUnreadNotificationCount(ctx context.Context, userID string) (int64, error) { return 0, nil }
func (m *MockEngagementServiceForReferral) SendNotification(ctx context.Context, userID, channel, subject, body, template string, data map[string]interface{}) (*repository.Notification, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) BroadcastNotifications(ctx context.Context, userIDs []string, channel, subject, body string, data map[string]interface{}) (int, error) { return 0, nil }
func (m *MockEngagementServiceForReferral) CreateSupportRoom(ctx context.Context, userID string) (*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) ListSupportRooms(ctx context.Context, userID string) ([]*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetSupportRoom(ctx context.Context, roomID string) (*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) SendSupportMessage(ctx context.Context, roomID, senderID, content string) error { return nil }
func (m *MockEngagementServiceForReferral) GetSupportMessages(ctx context.Context, roomID string) ([]*repository.SupportMessage, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) KitchenBroadcast(ctx context.Context, restaurantID, message string) error { return nil }
func (m *MockEngagementServiceForReferral) OrderBroadcast(ctx context.Context, orderID, message string) error { return nil }
func (m *MockEngagementServiceForReferral) RiderBroadcast(ctx context.Context, agentID, message string) error { return nil }
func (m *MockEngagementServiceForReferral) SendBotMessage(ctx context.Context, sessionID, message string) error { return nil }
func (m *MockEngagementServiceForReferral) GetLoyaltyPoints(ctx context.Context, userID string) (int, error) { return 0, nil }
func (m *MockEngagementServiceForReferral) CreditLoyaltyPoints(ctx context.Context, userID string, points int) (int, error) { return 0, nil }
func (m *MockEngagementServiceForReferral) RedeemLoyaltyPoints(ctx context.Context, userID string, points int) (int, error) { return 0, nil }
func (m *MockEngagementServiceForReferral) CalculateLoyaltyPoints(ctx context.Context, userID string) (int, error) { return 0, nil }
func (m *MockEngagementServiceForReferral) GetLoyaltyHistory(ctx context.Context, userID string) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) ReconcileLoyalty(ctx context.Context, userID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetReferralLeaderboard(ctx context.Context) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetGrowthOverview(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetRetentionMetrics(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetAcquisitionMetrics(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetAvailableRewards(ctx context.Context) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) RedeemReward(ctx context.Context, userID, rewardID string, points int) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetLiveConnectionStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) ListSupportTickets(ctx context.Context) ([]service.SupportTicket, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) CreateSupportTicket(ctx context.Context, userID int64, subject string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForReferral) GetSupportTicket(ctx context.Context, id int64) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForReferral) UpdateSupportTicket(ctx context.Context, id int64, subject, priority, status string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForReferral) AssignSupportTicket(ctx context.Context, id int64, assignedTo string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForReferral) ResolveSupportTicket(ctx context.Context, id int64) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForReferral) ConvertPostToOrder(ctx context.Context, input service.ConversionInput) (service.ConversionResult, error) { return service.ConversionResult{}, nil }
func (m *MockEngagementServiceForReferral) GetConversionsForPost(ctx context.Context, postID string) ([]*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetConversionByIdempotencyKey(ctx context.Context, key string) (*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) GetConversionByID(ctx context.Context, id string) (*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForReferral) UpdateConversionStatus(ctx context.Context, id, status string) error { return nil }

func (m *MockEngagementServiceForReferral) GetChatbotSSEHandler() service.ChatbotSSEHandlerInterface {
	args := m.Called()
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(service.ChatbotSSEHandlerInterface)
}

func TestReferralController_GetReferralCode_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForReferral)
	ctrl := NewReferralController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	customerID := "user-123"
	code := "REF123456"
	referralCode := &repository.ReferralCode{
		UserID:         customerID,
		Code:           code,
		ReferralsCount: 5,
		BonusEarned:    500,
	}

	mockService.On("GetReferralCode", mock.Anything, customerID).Return(referralCode, nil)

	req := httptest.NewRequest(http.MethodGet, "/referrals/customers/"+customerID+"/code", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respCode repository.ReferralCode
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respCode)
	assert.Equal(t, code, respCode.Code)
	assert.Equal(t, customerID, respCode.UserID)

	mockService.AssertExpectations(t)
}

func TestReferralController_GetReferralCode_NotFound(t *testing.T) {
	mockService := new(MockEngagementServiceForReferral)
	ctrl := NewReferralController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	customerID := "user-123"
	mockService.On("GetReferralCode", mock.Anything, customerID).Return((*repository.ReferralCode)(nil), service.ErrNotFound)

	req := httptest.NewRequest(http.MethodGet, "/referrals/customers/"+customerID+"/code", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "referral code not found", respBody["error"])

	mockService.AssertExpectations(t)
}

func TestReferralController_GenerateReferralCode_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForReferral)
	ctrl := NewReferralController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	customerID := "user-123"
	code := "REF789012"

	mockService.On("GenerateReferralCode", mock.Anything, customerID).Return(code, nil)

	req := httptest.NewRequest(http.MethodPost, "/referrals/customers/"+customerID+"/code", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, code, respBody["code"])

	mockService.AssertExpectations(t)
}

func TestReferralController_GetReferralStats_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForReferral)
	ctrl := NewReferralController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	customerID := "user-123"
	stats := map[string]interface{}{
		"code":            "REF123456",
		"referrals_count": 5,
		"bonus_earned":    500,
	}

	mockService.On("GetReferralStats", mock.Anything, customerID).Return(stats, nil)

	req := httptest.NewRequest(http.MethodGet, "/referrals/customers/"+customerID+"/stats", nil)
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

func TestReferralController_GetReferralHistory_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForReferral)
	ctrl := NewReferralController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	customerID := "user-123"
	history := []map[string]interface{}{
		{"id": "1", "referred_user_id": "user-456", "status": "COMPLETED", "bonus_awarded": 100},
	}

	mockService.On("GetReferralHistory", mock.Anything, customerID).Return(history, nil)

	req := httptest.NewRequest(http.MethodGet, "/referrals/customers/"+customerID+"/history", nil)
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

func TestReferralController_ApplyReferral_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForReferral)
	ctrl := NewReferralController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	customerID := "user-123"
	code := "REF123456"

	mockService.On("ApplyReferral", mock.Anything, customerID, code).Return(nil)

	reqBody := map[string]interface{}{
		"customer_id": customerID,
		"code":        code,
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/referrals/apply", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "referral applied successfully", respBody["message"])

	mockService.AssertExpectations(t)
}

func TestReferralController_ValidateReferral_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForReferral)
	ctrl := NewReferralController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	code := "REF123456"

	mockService.On("ValidateReferral", mock.Anything, code).Return(true, nil)

	reqBody := map[string]interface{}{
		"code": code,
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/referrals/validate", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, true, respBody["valid"])

	mockService.AssertExpectations(t)
}

func TestReferralController_ValidateReferralCode_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForReferral)
	ctrl := NewReferralController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	code := "REF123456"

	mockService.On("ValidateReferralCode", mock.Anything, code).Return(true, nil)

	req := httptest.NewRequest(http.MethodGet, "/referrals/validate/"+code, nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, true, respBody["valid"])

	mockService.AssertExpectations(t)
}

func TestReferralController_ListAffiliates_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForReferral)
	ctrl := NewReferralController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	affiliates := []*repository.ReferralCode{
		{UserID: "user-123", Code: "REF123", ReferralsCount: 5},
		{UserID: "user-456", Code: "REF456", ReferralsCount: 3},
	}

	mockService.On("ListAffiliates", mock.Anything).Return(affiliates, nil)

	req := httptest.NewRequest(http.MethodGet, "/referrals/affiliates", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	affiliatesResp := respBody["affiliates"].([]interface{})
	assert.Len(t, affiliatesResp, 2)

	mockService.AssertExpectations(t)
}

func TestReferralController_CreateAffiliate_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForReferral)
	ctrl := NewReferralController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	userID := "user-123"
	referralCode := &repository.ReferralCode{
		UserID: userID,
		Code:   "REF789",
	}

	mockService.On("CreateAffiliate", mock.Anything, userID).Return(referralCode, nil)

	reqBody := map[string]interface{}{
		"user_id": userID,
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/referrals/affiliates", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var respCode repository.ReferralCode
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respCode)
	assert.Equal(t, userID, respCode.UserID)
	assert.Equal(t, "REF789", respCode.Code)

	mockService.AssertExpectations(t)
}

func TestReferralController_CreateAffiliate_MissingUserID(t *testing.T) {
	mockService := new(MockEngagementServiceForReferral)
	ctrl := NewReferralController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	reqBody := map[string]interface{}{}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/referrals/affiliates", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Contains(t, respBody["error"], "user_id is required")
}

func TestReferralController_CreateAffiliate_DuplicateKey(t *testing.T) {
	mockService := new(MockEngagementServiceForReferral)
	ctrl := NewReferralController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	userID := "user-123"
	mockService.On("CreateAffiliate", mock.Anything, userID).Return((*repository.ReferralCode)(nil), errors.New("duplicate key"))

	reqBody := map[string]interface{}{
		"user_id": userID,
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/referrals/affiliates", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusConflict, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Contains(t, respBody["error"], "affiliate already exists for user")

	mockService.AssertExpectations(t)
}

func TestReferralController_GetRewards_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForReferral)
	ctrl := NewReferralController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	rewards := []map[string]interface{}{
		{"id": "1", "name": "Free Delivery", "points": 500},
		{"id": "2", "name": "10% Off", "points": 1000},
	}

	mockService.On("GetRewards", mock.Anything).Return(rewards, nil)

	req := httptest.NewRequest(http.MethodGet, "/referrals/rewards", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	rewardsResp := respBody["rewards"].([]interface{})
	assert.Len(t, rewardsResp, 2)

	mockService.AssertExpectations(t)
}

func TestReferralController_RegisterRoutes(t *testing.T) {
	mockService := new(MockEngagementServiceForReferral)
	ctrl := NewReferralController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.GreaterOrEqual(t, len(routes), 15)

	routePaths := make([]string, len(routes))
	for i, r := range routes {
		routePaths[i] = r.Path
	}

	expectedPaths := []string{
		"/referrals/customers/:customerId/code",
		"/referrals/customers/:customerId/code",
		"/referrals/customers/:customerId/stats",
		"/referrals/customers/:customerId/history",
		"/referrals/customers/:customerId/info",
		"/referrals/apply",
		"/referrals/validate",
		"/referrals/validate/:code",
		"/referrals/affiliates",
		"/referrals/affiliates",
		"/referrals/affiliates/:affiliateId",
		"/referrals/affiliates/:affiliateId",
		"/referrals/affiliates/:affiliateId",
		"/referrals/affiliates/:affiliateId/stats",
		"/referrals/rewards",
		"/referrals/internal/affiliate-signup",
		"/referrals/internal/apply",
		"/referrals/internal/code",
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