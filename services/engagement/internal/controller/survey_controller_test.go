package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bhukkad/engagement/internal/repository"
	"github.com/bhukkad/engagement/internal/service"
	notificationpkg "github.com/bhukkad/engagement/internal/service/notification"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockEngagementServiceForSurvey implements the needed methods for survey controller
type MockEngagementServiceForSurvey struct {
	mock.Mock
}

func (m *MockEngagementServiceForSurvey) GetTrending(ctx context.Context) ([]*repository.SocialPost, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.SocialPost), args.Error(1)
}

func (m *MockEngagementServiceForSurvey) GetSurveyRatings(ctx context.Context, restaurantID string) (map[string]interface{}, error) {
	args := m.Called(ctx, restaurantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockEngagementServiceForSurvey) SubmitSurvey(ctx context.Context, userID, surveyID string, answers map[string]interface{}) (*repository.SurveyResponse, error) {
	args := m.Called(ctx, userID, surveyID, answers)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.SurveyResponse), args.Error(1)
}

func (m *MockEngagementServiceForSurvey) SetNotificationDispatcher(d *notificationpkg.NotificationDispatcher) {
	m.Called(d)
}

// No-op implementations for other interface methods
func (m *MockEngagementServiceForSurvey) GetLoyaltyPoints(ctx context.Context, userID string) (int, error) { return 0, nil }
func (m *MockEngagementServiceForSurvey) CreditLoyaltyPoints(ctx context.Context, userID string, points int) (int, error) { return 0, nil }
func (m *MockEngagementServiceForSurvey) RedeemLoyaltyPoints(ctx context.Context, userID string, points int) (int, error) { return 0, nil }
func (m *MockEngagementServiceForSurvey) CalculateLoyaltyPoints(ctx context.Context, userID string) (int, error) { return 0, nil }
func (m *MockEngagementServiceForSurvey) GetReferralCode(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetReferralCodeByCode(ctx context.Context, code string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) CreateReferralCode(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetReferralStats(ctx context.Context, userID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) ApplyReferral(ctx context.Context, userID, code string) error { return nil }
func (m *MockEngagementServiceForSurvey) GenerateReferralCode(ctx context.Context, userID string) (string, error) { return "", nil }
func (m *MockEngagementServiceForSurvey) GenerateReferral(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetActiveCampaigns(ctx context.Context) ([]*repository.Campaign, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetCampaign(ctx context.Context, campaignID string) (*repository.Campaign, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetBestDiscount(ctx context.Context) (float64, error) { return 0, nil }
func (m *MockEngagementServiceForSurvey) CreateCampaign(ctx context.Context, c *repository.Campaign) error { return nil }
func (m *MockEngagementServiceForSurvey) UpdateCampaign(ctx context.Context, c *repository.Campaign) error { return nil }
func (m *MockEngagementServiceForSurvey) DeleteCampaign(ctx context.Context, id string) error { return nil }
func (m *MockEngagementServiceForSurvey) ListCampaigns(ctx context.Context, limit, offset int) ([]*repository.Campaign, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetFraudCases(ctx context.Context, userID string) ([]*repository.FraudCase, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetFraudCase(ctx context.Context, caseID string) (*repository.FraudCase, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) ReviewFraudCase(ctx context.Context, caseID, status string) error { return nil }
func (m *MockEngagementServiceForSurvey) GetFraudConfig(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetFraudHealth(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetFraudStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetFraudAlerts(ctx context.Context) ([]*repository.FraudCase, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetFraudAlertStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) ReviewFraudAlert(ctx context.Context, alertID, status string) error { return nil }
func (m *MockEngagementServiceForSurvey) GetSupportFraudStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) CreateChatSession(ctx context.Context, userID, restaurantID, agentID string) (*repository.ChatSession, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetChatSession(ctx context.Context, sessionID string) (*repository.ChatSession, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) CloseChatSession(ctx context.Context, sessionID string) error { return nil }
func (m *MockEngagementServiceForSurvey) SendChatMessage(ctx context.Context, sessionID, senderID, senderType, content string, metadata map[string]interface{}) (*repository.ChatMessage, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetChatMessages(ctx context.Context, sessionID string) ([]*repository.ChatMessage, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) AddMessageAttachments(ctx context.Context, messageID string, attachments []string) error { return nil }
func (m *MockEngagementServiceForSurvey) CreatePost(ctx context.Context, userID, content, restaurantID string, mediaURLs []string) (*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetPost(ctx context.Context, postID string) (*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) DeletePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForSurvey) AddComment(ctx context.Context, postID, userID, content string) (*repository.SocialComment, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetComments(ctx context.Context, postID string) ([]*repository.SocialComment, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) LikePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForSurvey) UnlikePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForSurvey) OrderFromPost(ctx context.Context, postID, userID string) (string, error) { return "", nil }
func (m *MockEngagementServiceForSurvey) GetPostsByRestaurant(ctx context.Context, restaurantID string) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetPostsByUser(ctx context.Context, userID string) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetNearbyFeed(ctx context.Context, lat, lng, radius float64) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) TestNotification(ctx context.Context, userID, channel, template string) error { return nil }
func (m *MockEngagementServiceForSurvey) ListUserNotifications(ctx context.Context, userID, channel string) ([]*repository.Notification, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetUnreadNotificationCount(ctx context.Context, userID string) (int64, error) { return 0, nil }
func (m *MockEngagementServiceForSurvey) SendNotification(ctx context.Context, userID, channel, subject, body, template string, data map[string]interface{}) (*repository.Notification, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) BroadcastNotifications(ctx context.Context, userIDs []string, channel, subject, body string, data map[string]interface{}) (int, error) { return 0, nil }
func (m *MockEngagementServiceForSurvey) CreateSupportRoom(ctx context.Context, userID string) (*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) ListSupportRooms(ctx context.Context, userID string) ([]*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetSupportRoom(ctx context.Context, roomID string) (*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) SendSupportMessage(ctx context.Context, roomID, senderID, content string) error { return nil }
func (m *MockEngagementServiceForSurvey) GetSupportMessages(ctx context.Context, roomID string) ([]*repository.SupportMessage, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) KitchenBroadcast(ctx context.Context, restaurantID, message string) error { return nil }
func (m *MockEngagementServiceForSurvey) OrderBroadcast(ctx context.Context, orderID, message string) error { return nil }
func (m *MockEngagementServiceForSurvey) RiderBroadcast(ctx context.Context, agentID, message string) error { return nil }
func (m *MockEngagementServiceForSurvey) SendBotMessage(ctx context.Context, sessionID, message string) error { return nil }
func (m *MockEngagementServiceForSurvey) ListAffiliates(ctx context.Context) ([]*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) CreateAffiliate(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) UpdateAffiliate(ctx context.Context, affiliateID string, updates map[string]interface{}) error { return nil }
func (m *MockEngagementServiceForSurvey) DeleteAffiliate(ctx context.Context, affiliateID string) error { return nil }
func (m *MockEngagementServiceForSurvey) GetAffiliateStats(ctx context.Context, affiliateID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) InternalAffiliateSignup(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) InternalApplyReferral(ctx context.Context, userID, code string) error { return nil }
func (m *MockEngagementServiceForSurvey) InternalGenerateCode(ctx context.Context, userID string) (string, error) { return "", nil }
func (m *MockEngagementServiceForSurvey) GetRewards(ctx context.Context) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) ValidateReferral(ctx context.Context, code string) (bool, error) { return false, nil }
func (m *MockEngagementServiceForSurvey) ValidateReferralCode(ctx context.Context, code string) (bool, error) { return false, nil }
func (m *MockEngagementServiceForSurvey) ListSupportTickets(ctx context.Context) ([]service.SupportTicket, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) CreateSupportTicket(ctx context.Context, userID int64, subject string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForSurvey) GetSupportTicket(ctx context.Context, id int64) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForSurvey) UpdateSupportTicket(ctx context.Context, id int64, subject, priority, status string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForSurvey) AssignSupportTicket(ctx context.Context, id int64, assignedTo string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForSurvey) ResolveSupportTicket(ctx context.Context, id int64) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForSurvey) ConvertPostToOrder(ctx context.Context, input service.ConversionInput) (service.ConversionResult, error) { return service.ConversionResult{}, nil }
func (m *MockEngagementServiceForSurvey) GetConversionsForPost(ctx context.Context, postID string) ([]*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetConversionByIdempotencyKey(ctx context.Context, key string) (*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetConversionByID(ctx context.Context, id string) (*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) UpdateConversionStatus(ctx context.Context, id, status string) error { return nil }
func (m *MockEngagementServiceForSurvey) GetLoyaltyHistory(ctx context.Context, userID string) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) ReconcileLoyalty(ctx context.Context, userID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetReferralHistory(ctx context.Context, userID string) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetReferralLeaderboard(ctx context.Context) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetGrowthOverview(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetRetentionMetrics(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetAcquisitionMetrics(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetAvailableRewards(ctx context.Context) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) RedeemReward(ctx context.Context, userID, rewardID string, points int) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForSurvey) GetLiveConnectionStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }

func (m *MockEngagementServiceForSurvey) GetChatbotSSEHandler() service.ChatbotSSEHandlerInterface {
	args := m.Called()
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(service.ChatbotSSEHandlerInterface)
}

func TestSurveyController_GetTrending_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForSurvey)
	ctrl := NewSurveyController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	posts := []*repository.SocialPost{
		{ID: uuid.New().String(), UserID: "user-1", Content: "Trending Post 1"},
		{ID: uuid.New().String(), UserID: "user-2", Content: "Trending Post 2"},
	}

	mockService.On("GetTrending", mock.Anything).Return(posts, nil)

	req := httptest.NewRequest(http.MethodGet, "/surveys/trending", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	trending := respBody["trending"].([]interface{})
	assert.Len(t, trending, 2)

	mockService.AssertExpectations(t)
}

func TestSurveyController_GetSurveyRatings_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForSurvey)
	ctrl := NewSurveyController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	restaurantID := "rest-123"
	ratings := map[string]interface{}{
		"average_rating": 4.5,
		"total_reviews":  100,
	}

	mockService.On("GetSurveyRatings", mock.Anything, restaurantID).Return(ratings, nil)

	req := httptest.NewRequest(http.MethodGet, "/surveys/restaurants/"+restaurantID+"/ratings", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, float64(4.5), respBody["average_rating"])
	assert.Equal(t, float64(100), respBody["total_reviews"])

	mockService.AssertExpectations(t)
}

func TestSurveyController_SubmitSurvey_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForSurvey)
	ctrl := NewSurveyController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	userID := "user-123"
	surveyID := "survey-456"
	answers := map[string]interface{}{
		"rating":  float64(5),
		"comment": "Great service!",
	}

	response := &repository.SurveyResponse{
		ID:        uuid.New().String(),
		SurveyID:  surveyID,
		UserID:    userID,
		Answers:   nil,
		CreatedAt: time.Now(),
	}

	mockService.On("SubmitSurvey", mock.Anything, userID, surveyID, answers).Return(response, nil)

	reqBody := map[string]interface{}{
		"user_id":   userID,
		"survey_id": surveyID,
		"answers":   answers,
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/surveys/submit", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var respResponse repository.SurveyResponse
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respResponse)
	assert.Equal(t, response.ID, respResponse.ID)
	assert.Equal(t, surveyID, respResponse.SurveyID)
	assert.Equal(t, userID, respResponse.UserID)

	mockService.AssertExpectations(t)
}

func TestSurveyController_SubmitSurvey_MissingFields(t *testing.T) {
	mockService := new(MockEngagementServiceForSurvey)
	ctrl := NewSurveyController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	// Controller doesn't validate fields before calling service
	// It will call service with empty survey_id and empty map for answers
	mockService.On("SubmitSurvey", mock.Anything, "user-123", "", mock.MatchedBy(func(m map[string]interface{}) bool {
		return m == nil || len(m) == 0
	})).Return(nil, nil)

	reqBody := map[string]interface{}{
		"user_id": "user-123",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/surveys/submit", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	mockService.AssertExpectations(t)
}

func TestSurveyController_GetRestaurantSurveys_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForSurvey)
	ctrl := NewSurveyController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	restaurantID := "rest-123"
	ratings := map[string]interface{}{
		"average_rating": 4.5,
		"total_reviews":  100,
	}

	mockService.On("GetSurveyRatings", mock.Anything, restaurantID).Return(ratings, nil)

	req := httptest.NewRequest(http.MethodGet, "/surveys/restaurants/"+restaurantID+"/surveys", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, restaurantID, respBody["restaurant_id"])
	assert.Equal(t, float64(4.5), respBody["reviews"].(map[string]interface{})["average_rating"])

	mockService.AssertExpectations(t)
}

func TestSurveyController_GetUserResponses_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForSurvey)
	ctrl := NewSurveyController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	userID := "user-123"

	req := httptest.NewRequest(http.MethodGet, "/surveys/user/"+userID+"/responses", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, userID, respBody["user_id"])
	responses := respBody["responses"].([]interface{})
	assert.Len(t, responses, 0)

	mockService.AssertExpectations(t)
}

func TestSurveyController_RegisterRoutes(t *testing.T) {
	mockService := new(MockEngagementServiceForSurvey)
	ctrl := NewSurveyController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.GreaterOrEqual(t, len(routes), 5)

	routePaths := make([]string, len(routes))
	for i, r := range routes {
		routePaths[i] = r.Path
	}

	expectedPaths := []string{
		"/surveys/trending",
		"/surveys/restaurants/:restaurantId/ratings",
		"/surveys/submit",
		"/surveys/restaurants/:restaurantId/surveys",
		"/surveys/user/:userId/responses",
		"/restaurants/public/:restaurantId/survey-ratings",
		"/home/trending",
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