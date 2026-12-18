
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

// MockEngagementServiceForFraud implements the needed methods for fraud controller
type MockEngagementServiceForFraud struct {
	mock.Mock
}

func (m *MockEngagementServiceForFraud) GetFraudCases(ctx context.Context, userID string) ([]*repository.FraudCase, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.FraudCase), args.Error(1)
}

func (m *MockEngagementServiceForFraud) GetFraudCase(ctx context.Context, caseID string) (*repository.FraudCase, error) {
	args := m.Called(ctx, caseID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.FraudCase), args.Error(1)
}

func (m *MockEngagementServiceForFraud) ReviewFraudCase(ctx context.Context, caseID, status string) error {
	args := m.Called(ctx, caseID, status)
	return args.Error(0)
}

func (m *MockEngagementServiceForFraud) GetFraudConfig(ctx context.Context) (map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementServiceForFraud) GetFraudHealth(ctx context.Context) (map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementServiceForFraud) GetFraudStats(ctx context.Context) (map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementServiceForFraud) GetFraudAlerts(ctx context.Context) ([]*repository.FraudCase, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.FraudCase), args.Error(1)
}

func (m *MockEngagementServiceForFraud) GetFraudAlertStats(ctx context.Context) (map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementServiceForFraud) ReviewFraudAlert(ctx context.Context, alertID, status string) error {
	args := m.Called(ctx, alertID, status)
	return args.Error(0)
}

func (m *MockEngagementServiceForFraud) GetSupportFraudStats(ctx context.Context) (map[string]interface{}, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementServiceForFraud) SetNotificationDispatcher(d *notificationpkg.NotificationDispatcher) {
	m.Called(d)
}

func (m *MockEngagementServiceForFraud) GetChatbotSSEHandler() service.ChatbotSSEHandlerInterface {
	args := m.Called()
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(service.ChatbotSSEHandlerInterface)
}

// No-op implementations for other interface methods
func (m *MockEngagementServiceForFraud) GetLoyaltyPoints(ctx context.Context, userID string) (int, error) { return 0, nil }
func (m *MockEngagementServiceForFraud) CreditLoyaltyPoints(ctx context.Context, userID string, points int) (int, error) { return 0, nil }
func (m *MockEngagementServiceForFraud) RedeemLoyaltyPoints(ctx context.Context, userID string, points int) (int, error) { return 0, nil }
func (m *MockEngagementServiceForFraud) CalculateLoyaltyPoints(ctx context.Context, userID string) (int, error) { return 0, nil }
func (m *MockEngagementServiceForFraud) GetReferralCode(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) GetReferralCodeByCode(ctx context.Context, code string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) CreateReferralCode(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) GetReferralStats(ctx context.Context, userID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) ApplyReferral(ctx context.Context, userID, code string) error { return nil }
func (m *MockEngagementServiceForFraud) GenerateReferralCode(ctx context.Context, userID string) (string, error) { return "", nil }
func (m *MockEngagementServiceForFraud) GenerateReferral(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) GetActiveCampaigns(ctx context.Context) ([]*repository.Campaign, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) GetCampaign(ctx context.Context, campaignID string) (*repository.Campaign, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) GetBestDiscount(ctx context.Context) (float64, error) { return 0, nil }
func (m *MockEngagementServiceForFraud) CreateCampaign(ctx context.Context, c *repository.Campaign) error { return nil }
func (m *MockEngagementServiceForFraud) UpdateCampaign(ctx context.Context, c *repository.Campaign) error { return nil }
func (m *MockEngagementServiceForFraud) DeleteCampaign(ctx context.Context, id string) error { return nil }
func (m *MockEngagementServiceForFraud) ListCampaigns(ctx context.Context, limit, offset int) ([]*repository.Campaign, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) CreateChatSession(ctx context.Context, userID, restaurantID, agentID string) (*repository.ChatSession, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) GetChatSession(ctx context.Context, sessionID string) (*repository.ChatSession, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) CloseChatSession(ctx context.Context, sessionID string) error { return nil }
func (m *MockEngagementServiceForFraud) SendChatMessage(ctx context.Context, sessionID, senderID, senderType, content string, metadata map[string]interface{}) (*repository.ChatMessage, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) GetChatMessages(ctx context.Context, sessionID string) ([]*repository.ChatMessage, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) AddMessageAttachments(ctx context.Context, messageID string, attachments []string) error { return nil }
func (m *MockEngagementServiceForFraud) CreatePost(ctx context.Context, userID, content, restaurantID string, mediaURLs []string) (*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) GetPost(ctx context.Context, postID string) (*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) DeletePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForFraud) AddComment(ctx context.Context, postID, userID, content string) (*repository.SocialComment, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) GetComments(ctx context.Context, postID string) ([]*repository.SocialComment, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) LikePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForFraud) UnlikePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForFraud) GetTrending(ctx context.Context) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) OrderFromPost(ctx context.Context, postID, userID string) (string, error) { return "", nil }
func (m *MockEngagementServiceForFraud) GetPostsByRestaurant(ctx context.Context, restaurantID string) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) GetPostsByUser(ctx context.Context, userID string) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) GetNearbyFeed(ctx context.Context, lat, lng, radius float64) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) GetSurveyRatings(ctx context.Context, restaurantID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) SubmitSurvey(ctx context.Context, userID, surveyID string, answers map[string]interface{}) (*repository.SurveyResponse, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) TestNotification(ctx context.Context, userID, channel, template string) error { return nil }
func (m *MockEngagementServiceForFraud) ListUserNotifications(ctx context.Context, userID, channel string) ([]*repository.Notification, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) GetUnreadNotificationCount(ctx context.Context, userID string) (int64, error) { return 0, nil }
func (m *MockEngagementServiceForFraud) SendNotification(ctx context.Context, userID, channel, subject, body, template string, data map[string]interface{}) (*repository.Notification, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) BroadcastNotifications(ctx context.Context, userIDs []string, channel, subject, body string, data map[string]interface{}) (int, error) { return 0, nil }
func (m *MockEngagementServiceForFraud) CreateSupportRoom(ctx context.Context, userID string) (*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) ListSupportRooms(ctx context.Context, userID string) ([]*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) GetSupportRoom(ctx context.Context, roomID string) (*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) SendSupportMessage(ctx context.Context, roomID, senderID, content string) error { return nil }
func (m *MockEngagementServiceForFraud) GetSupportMessages(ctx context.Context, roomID string) ([]*repository.SupportMessage, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) KitchenBroadcast(ctx context.Context, restaurantID, message string) error { return nil }
func (m *MockEngagementServiceForFraud) OrderBroadcast(ctx context.Context, orderID, message string) error { return nil }
func (m *MockEngagementServiceForFraud) RiderBroadcast(ctx context.Context, agentID, message string) error { return nil }
func (m *MockEngagementServiceForFraud) SendBotMessage(ctx context.Context, sessionID, message string) error { return nil }
func (m *MockEngagementServiceForFraud) ListAffiliates(ctx context.Context) ([]*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) CreateAffiliate(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) UpdateAffiliate(ctx context.Context, affiliateID string, updates map[string]interface{}) error { return nil }
func (m *MockEngagementServiceForFraud) DeleteAffiliate(ctx context.Context, affiliateID string) error { return nil }
func (m *MockEngagementServiceForFraud) GetAffiliateStats(ctx context.Context, affiliateID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) InternalAffiliateSignup(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) InternalApplyReferral(ctx context.Context, userID, code string) error { return nil }
func (m *MockEngagementServiceForFraud) InternalGenerateCode(ctx context.Context, userID string) (string, error) { return "", nil }
func (m *MockEngagementServiceForFraud) GetRewards(ctx context.Context) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) ValidateReferral(ctx context.Context, code string) (bool, error) { return false, nil }
func (m *MockEngagementServiceForFraud) ValidateReferralCode(ctx context.Context, code string) (bool, error) { return false, nil }
func (m *MockEngagementServiceForFraud) ListSupportTickets(ctx context.Context) ([]service.SupportTicket, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) CreateSupportTicket(ctx context.Context, userID int64, subject string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForFraud) GetSupportTicket(ctx context.Context, id int64) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForFraud) UpdateSupportTicket(ctx context.Context, id int64, subject, priority, status string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForFraud) AssignSupportTicket(ctx context.Context, id int64, assignedTo string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForFraud) ResolveSupportTicket(ctx context.Context, id int64) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForFraud) ConvertPostToOrder(ctx context.Context, input service.ConversionInput) (service.ConversionResult, error) { return service.ConversionResult{}, nil }
func (m *MockEngagementServiceForFraud) GetConversionsForPost(ctx context.Context, postID string) ([]*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) GetConversionByIdempotencyKey(ctx context.Context, key string) (*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) GetConversionByID(ctx context.Context, id string) (*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) UpdateConversionStatus(ctx context.Context, id, status string) error { return nil }
func (m *MockEngagementServiceForFraud) GetLoyaltyHistory(ctx context.Context, userID string) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) ReconcileLoyalty(ctx context.Context, userID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) GetReferralHistory(ctx context.Context, userID string) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) GetReferralLeaderboard(ctx context.Context) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) GetGrowthOverview(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) GetRetentionMetrics(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) GetAcquisitionMetrics(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) GetAvailableRewards(ctx context.Context) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) RedeemReward(ctx context.Context, userID, rewardID string, points int) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForFraud) GetLiveConnectionStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }

func TestFraudController_GetCases_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForFraud)
	ctrl := NewFraudController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	caseID := uuid.New().String()
	cases := []*repository.FraudCase{
		{ID: caseID, UserID: "user-123", Type: "TEST", Score: 0.8, Status: "OPEN"},
		{ID: uuid.New().String(), UserID: "user-456", Type: "TEST", Score: 0.6, Status: "PENDING"},
	}

	mockService.On("GetFraudCases", mock.Anything, "user-123").Return(cases, nil)

	req := httptest.NewRequest(http.MethodGet, "/fraud/cases?user_id=user-123", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	casesResp := respBody["cases"].([]interface{})
	assert.Len(t, casesResp, 2)

	mockService.AssertExpectations(t)
}

func TestFraudController_GetCases_NoUserFilter(t *testing.T) {
	mockService := new(MockEngagementServiceForFraud)
	ctrl := NewFraudController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	cases := []*repository.FraudCase{
		{ID: uuid.New().String(), UserID: "user-123", Type: "TEST", Score: 0.8, Status: "OPEN"},
	}

	mockService.On("GetFraudCases", mock.Anything, "").Return(cases, nil)

	req := httptest.NewRequest(http.MethodGet, "/fraud/cases", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockService.AssertExpectations(t)
}

func TestFraudController_GetCase_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForFraud)
	ctrl := NewFraudController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	caseID := uuid.New().String()
	expectedCase := &repository.FraudCase{
		ID:     caseID,
		UserID: "user-123",
		Type:   "TEST",
		Score:  0.8,
		Status: "OPEN",
	}

	mockService.On("GetFraudCase", mock.Anything, caseID).Return(expectedCase, nil)

	req := httptest.NewRequest(http.MethodGet, "/fraud/cases/"+caseID, nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respCase repository.FraudCase
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respCase)
	assert.Equal(t, caseID, respCase.ID)

	mockService.AssertExpectations(t)
}

func TestFraudController_GetCase_NotFound(t *testing.T) {
	mockService := new(MockEngagementServiceForFraud)
	ctrl := NewFraudController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	caseID := uuid.New().String()
	mockService.On("GetFraudCase", mock.Anything, caseID).Return((*repository.FraudCase)(nil), service.ErrNotFound)

	req := httptest.NewRequest(http.MethodGet, "/fraud/cases/"+caseID, nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "case not found", respBody["error"])

	mockService.AssertExpectations(t)
}

func TestFraudController_ReviewCase_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForFraud)
	ctrl := NewFraudController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	caseID := uuid.New().String()
	mockService.On("ReviewFraudCase", mock.Anything, caseID, "APPROVED").Return(nil)

	reqBody := map[string]interface{}{
		"status": "APPROVED",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/fraud/cases/"+caseID+"/review", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "case reviewed", respBody["message"])

	mockService.AssertExpectations(t)
}

func TestFraudController_ReviewCase_MissingStatus(t *testing.T) {
	mockService := new(MockEngagementServiceForFraud)
	ctrl := NewFraudController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	caseID := uuid.New().String()

	// Controller doesn't validate status before calling service
	// It will call service with empty status string
	mockService.On("ReviewFraudCase", mock.Anything, caseID, "").Return(nil)

	reqBody := map[string]interface{}{}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/fraud/cases/"+caseID+"/review", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockService.AssertExpectations(t)
}

func TestFraudController_ReviewCase_NotFound(t *testing.T) {
	mockService := new(MockEngagementServiceForFraud)
	ctrl := NewFraudController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	caseID := uuid.New().String()
	mockService.On("ReviewFraudCase", mock.Anything, caseID, "APPROVED").Return(errors.New("no rows in result set"))

	reqBody := map[string]interface{}{
		"status": "APPROVED",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/fraud/cases/"+caseID+"/review", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "case not found", respBody["error"])

	mockService.AssertExpectations(t)
}

func TestFraudController_GetStats_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForFraud)
	ctrl := NewFraudController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	stats := map[string]interface{}{
		"stats": map[string]int{
			"total":    10,
			"pending":  3,
			"reviewed": 5,
			"rejected": 2,
		},
	}

	mockService.On("GetFraudStats", mock.Anything).Return(stats, nil)

	req := httptest.NewRequest(http.MethodGet, "/fraud/stats", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, float64(10), respBody["stats"].(map[string]interface{})["total"])

	mockService.AssertExpectations(t)
}

func TestFraudController_GetConfig_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForFraud)
	ctrl := NewFraudController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	config := map[string]interface{}{
		"threshold": 0.8,
		"enabled":   true,
	}

	mockService.On("GetFraudConfig", mock.Anything).Return(config, nil)

	req := httptest.NewRequest(http.MethodGet, "/fraud/config", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, float64(0.8), respBody["threshold"])
	assert.Equal(t, true, respBody["enabled"])

	mockService.AssertExpectations(t)
}

func TestFraudController_GetHealth_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForFraud)
	ctrl := NewFraudController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	health := map[string]interface{}{
		"status":      "healthy",
		"cases_today": 5,
	}

	mockService.On("GetFraudHealth", mock.Anything).Return(health, nil)

	req := httptest.NewRequest(http.MethodGet, "/fraud/health", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "healthy", respBody["status"])
	assert.Equal(t, float64(5), respBody["cases_today"])

	mockService.AssertExpectations(t)
}

func TestFraudController_GetAlerts_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForFraud)
	ctrl := NewFraudController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	alerts := []*repository.FraudCase{
		{ID: uuid.New().String(), UserID: "user-123", Type: "ALERT", Score: 0.9, Status: "PENDING"},
	}

	mockService.On("GetFraudAlerts", mock.Anything).Return(alerts, nil)

	req := httptest.NewRequest(http.MethodGet, "/fraud/alerts", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	alertsResp := respBody["alerts"].([]interface{})
	assert.Len(t, alertsResp, 1)

	mockService.AssertExpectations(t)
}

func TestFraudController_GetAlertStats_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForFraud)
	ctrl := NewFraudController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	stats := map[string]interface{}{
		"pending_alerts": 3,
	}

	mockService.On("GetFraudAlertStats", mock.Anything).Return(stats, nil)

	req := httptest.NewRequest(http.MethodGet, "/fraud/alerts/stats", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, float64(3), respBody["pending_alerts"])

	mockService.AssertExpectations(t)
}

func TestFraudController_ReviewAlert_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForFraud)
	ctrl := NewFraudController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	alertID := uuid.New().String()
	mockService.On("ReviewFraudAlert", mock.Anything, alertID, "REVIEWED").Return(nil)

	reqBody := map[string]interface{}{
		"status": "REVIEWED",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/fraud/alerts/"+alertID+"/review", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "alert reviewed", respBody["message"])

	mockService.AssertExpectations(t)
}

func TestFraudController_GetSupportStats_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForFraud)
	ctrl := NewFraudController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	stats := map[string]interface{}{
		"stats": map[string]int{
			"total":    10,
			"pending":  3,
		},
	}

	mockService.On("GetSupportFraudStats", mock.Anything).Return(stats, nil)

	req := httptest.NewRequest(http.MethodGet, "/fraud/support/stats", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, float64(10), respBody["stats"].(map[string]interface{})["total"])

	mockService.AssertExpectations(t)
}

func TestFraudController_RegisterRoutes(t *testing.T) {
	mockService := new(MockEngagementServiceForFraud)
	ctrl := NewFraudController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.GreaterOrEqual(t, len(routes), 10)

	routePaths := make([]string, len(routes))
	for i, r := range routes {
		routePaths[i] = r.Path
	}

	expectedPaths := []string{
		"/fraud/cases",
		"/fraud/cases/:caseId",
		"/fraud/cases/:caseId/review",
		"/fraud/stats",
		"/fraud/config",
		"/fraud/health",
		"/fraud/alerts",
		"/fraud/alerts/stats",
		"/fraud/alerts/:publicId/review",
		"/fraud/support/stats",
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