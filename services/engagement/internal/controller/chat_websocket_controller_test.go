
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

// MockEngagementServiceForChatWebSocket implements the needed methods for chat websocket controller
type MockEngagementServiceForChatWebSocket struct {
	mock.Mock
}

func (m *MockEngagementServiceForChatWebSocket) CreateChatSession(ctx context.Context, userID, restaurantID, agentID string) (*repository.ChatSession, error) {
	args := m.Called(ctx, userID, restaurantID, agentID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.ChatSession), args.Error(1)
}

func (m *MockEngagementServiceForChatWebSocket) GetChatSession(ctx context.Context, sessionID string) (*repository.ChatSession, error) {
	args := m.Called(ctx, sessionID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.ChatSession), args.Error(1)
}

func (m *MockEngagementServiceForChatWebSocket) CloseChatSession(ctx context.Context, sessionID string) error {
	args := m.Called(ctx, sessionID)
	return args.Error(0)
}

func (m *MockEngagementServiceForChatWebSocket) SendChatMessage(ctx context.Context, sessionID, senderID, senderType, content string, metadata map[string]interface{}) (*repository.ChatMessage, error) {
	args := m.Called(ctx, sessionID, senderID, senderType, content, metadata)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.ChatMessage), args.Error(1)
}

func (m *MockEngagementServiceForChatWebSocket) GetChatMessages(ctx context.Context, sessionID string) ([]*repository.ChatMessage, error) {
	args := m.Called(ctx, sessionID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*repository.ChatMessage), args.Error(1)
}

func (m *MockEngagementServiceForChatWebSocket) SetNotificationDispatcher(d *notificationpkg.NotificationDispatcher) {
	m.Called(d)
}

func (m *MockEngagementServiceForChatWebSocket) GetChatbotSSEHandler() service.ChatbotSSEHandlerInterface {
	args := m.Called()
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(service.ChatbotSSEHandlerInterface)
}

// No-op implementations for other interface methods
func (m *MockEngagementServiceForChatWebSocket) GetLoyaltyPoints(ctx context.Context, userID string) (int, error) { return 0, nil }
func (m *MockEngagementServiceForChatWebSocket) CreditLoyaltyPoints(ctx context.Context, userID string, points int) (int, error) { return 0, nil }
func (m *MockEngagementServiceForChatWebSocket) RedeemLoyaltyPoints(ctx context.Context, userID string, points int) (int, error) { return 0, nil }
func (m *MockEngagementServiceForChatWebSocket) CalculateLoyaltyPoints(ctx context.Context, userID string) (int, error) { return 0, nil }
func (m *MockEngagementServiceForChatWebSocket) GetReferralCode(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetReferralCodeByCode(ctx context.Context, code string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) CreateReferralCode(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetReferralStats(ctx context.Context, userID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) ApplyReferral(ctx context.Context, userID, code string) error { return nil }
func (m *MockEngagementServiceForChatWebSocket) GenerateReferralCode(ctx context.Context, userID string) (string, error) { return "", nil }
func (m *MockEngagementServiceForChatWebSocket) GenerateReferral(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetActiveCampaigns(ctx context.Context) ([]*repository.Campaign, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetCampaign(ctx context.Context, campaignID string) (*repository.Campaign, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetBestDiscount(ctx context.Context) (float64, error) { return 0, nil }
func (m *MockEngagementServiceForChatWebSocket) CreateCampaign(ctx context.Context, c *repository.Campaign) error { return nil }
func (m *MockEngagementServiceForChatWebSocket) UpdateCampaign(ctx context.Context, c *repository.Campaign) error { return nil }
func (m *MockEngagementServiceForChatWebSocket) DeleteCampaign(ctx context.Context, id string) error { return nil }
func (m *MockEngagementServiceForChatWebSocket) ListCampaigns(ctx context.Context, limit, offset int) ([]*repository.Campaign, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetFraudCases(ctx context.Context, userID string) ([]*repository.FraudCase, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetFraudCase(ctx context.Context, caseID string) (*repository.FraudCase, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) ReviewFraudCase(ctx context.Context, caseID, status string) error { return nil }
func (m *MockEngagementServiceForChatWebSocket) GetFraudConfig(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetFraudHealth(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetFraudStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetFraudAlerts(ctx context.Context) ([]*repository.FraudCase, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetFraudAlertStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) ReviewFraudAlert(ctx context.Context, alertID, status string) error { return nil }
func (m *MockEngagementServiceForChatWebSocket) GetSupportFraudStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) AddMessageAttachments(ctx context.Context, messageID string, attachments []string) error { return nil }
func (m *MockEngagementServiceForChatWebSocket) CreatePost(ctx context.Context, userID, content, restaurantID string, mediaURLs []string) (*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetPost(ctx context.Context, postID string) (*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) DeletePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForChatWebSocket) AddComment(ctx context.Context, postID, userID, content string) (*repository.SocialComment, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetComments(ctx context.Context, postID string) ([]*repository.SocialComment, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) LikePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForChatWebSocket) UnlikePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForChatWebSocket) GetTrending(ctx context.Context) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) OrderFromPost(ctx context.Context, postID, userID string) (string, error) { return "", nil }
func (m *MockEngagementServiceForChatWebSocket) GetPostsByRestaurant(ctx context.Context, restaurantID string) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetPostsByUser(ctx context.Context, userID string) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetNearbyFeed(ctx context.Context, lat, lng, radius float64) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetSurveyRatings(ctx context.Context, restaurantID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) SubmitSurvey(ctx context.Context, userID, surveyID string, answers map[string]interface{}) (*repository.SurveyResponse, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) TestNotification(ctx context.Context, userID, channel, template string) error { return nil }
func (m *MockEngagementServiceForChatWebSocket) ListUserNotifications(ctx context.Context, userID, channel string) ([]*repository.Notification, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetUnreadNotificationCount(ctx context.Context, userID string) (int64, error) { return 0, nil }
func (m *MockEngagementServiceForChatWebSocket) SendNotification(ctx context.Context, userID, channel, subject, body, template string, data map[string]interface{}) (*repository.Notification, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) BroadcastNotifications(ctx context.Context, userIDs []string, channel, subject, body string, data map[string]interface{}) (int, error) { return 0, nil }
func (m *MockEngagementServiceForChatWebSocket) CreateSupportRoom(ctx context.Context, userID string) (*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) ListSupportRooms(ctx context.Context, userID string) ([]*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetSupportRoom(ctx context.Context, roomID string) (*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) SendSupportMessage(ctx context.Context, roomID, senderID, content string) error { return nil }
func (m *MockEngagementServiceForChatWebSocket) GetSupportMessages(ctx context.Context, roomID string) ([]*repository.SupportMessage, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) KitchenBroadcast(ctx context.Context, restaurantID, message string) error { return nil }
func (m *MockEngagementServiceForChatWebSocket) OrderBroadcast(ctx context.Context, orderID, message string) error { return nil }
func (m *MockEngagementServiceForChatWebSocket) RiderBroadcast(ctx context.Context, agentID, message string) error { return nil }
func (m *MockEngagementServiceForChatWebSocket) SendBotMessage(ctx context.Context, sessionID, message string) error { return nil }
func (m *MockEngagementServiceForChatWebSocket) ListAffiliates(ctx context.Context) ([]*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) CreateAffiliate(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) UpdateAffiliate(ctx context.Context, affiliateID string, updates map[string]interface{}) error { return nil }
func (m *MockEngagementServiceForChatWebSocket) DeleteAffiliate(ctx context.Context, affiliateID string) error { return nil }
func (m *MockEngagementServiceForChatWebSocket) GetAffiliateStats(ctx context.Context, affiliateID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) InternalAffiliateSignup(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) InternalApplyReferral(ctx context.Context, userID, code string) error { return nil }
func (m *MockEngagementServiceForChatWebSocket) InternalGenerateCode(ctx context.Context, userID string) (string, error) { return "", nil }
func (m *MockEngagementServiceForChatWebSocket) GetRewards(ctx context.Context) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) ValidateReferral(ctx context.Context, code string) (bool, error) { return false, nil }
func (m *MockEngagementServiceForChatWebSocket) ValidateReferralCode(ctx context.Context, code string) (bool, error) { return false, nil }
func (m *MockEngagementServiceForChatWebSocket) ListSupportTickets(ctx context.Context) ([]service.SupportTicket, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) CreateSupportTicket(ctx context.Context, userID int64, subject string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForChatWebSocket) GetSupportTicket(ctx context.Context, id int64) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForChatWebSocket) UpdateSupportTicket(ctx context.Context, id int64, subject, priority, status string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForChatWebSocket) AssignSupportTicket(ctx context.Context, id int64, assignedTo string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForChatWebSocket) ResolveSupportTicket(ctx context.Context, id int64) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForChatWebSocket) ConvertPostToOrder(ctx context.Context, input service.ConversionInput) (service.ConversionResult, error) { return service.ConversionResult{}, nil }
func (m *MockEngagementServiceForChatWebSocket) GetConversionsForPost(ctx context.Context, postID string) ([]*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetConversionByIdempotencyKey(ctx context.Context, key string) (*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetConversionByID(ctx context.Context, id string) (*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) UpdateConversionStatus(ctx context.Context, id, status string) error { return nil }
func (m *MockEngagementServiceForChatWebSocket) GetLoyaltyHistory(ctx context.Context, userID string) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) ReconcileLoyalty(ctx context.Context, userID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetReferralHistory(ctx context.Context, userID string) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetReferralLeaderboard(ctx context.Context) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetGrowthOverview(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetRetentionMetrics(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetAcquisitionMetrics(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetAvailableRewards(ctx context.Context) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) RedeemReward(ctx context.Context, userID, rewardID string, points int) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatWebSocket) GetLiveConnectionStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }

func TestChatWebSocketController_CreateSession_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForChatWebSocket)
	ctrl := NewChatWebSocketController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	sessionID := uuid.New().String()
	session := &repository.ChatSession{
		ID:           sessionID,
		UserID:       "user-123",
		RestaurantID: "rest-123",
		AgentID:      "agent-123",
		Status:       "open",
	}

	mockService.On("CreateChatSession", mock.Anything, "user-123", "rest-123", "agent-123").Return(session, nil)

	reqBody := map[string]interface{}{
		"user_id":       "user-123",
		"restaurant_id": "rest-123",
		"agent_id":      "agent-123",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/chat/sessions", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var respSession repository.ChatSession
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respSession)
	assert.Equal(t, sessionID, respSession.ID)
	assert.Equal(t, "user-123", respSession.UserID)
	assert.Equal(t, "rest-123", respSession.RestaurantID)

	mockService.AssertExpectations(t)
}

func TestChatWebSocketController_CreateSession_MissingFields(t *testing.T) {
	mockService := new(MockEngagementServiceForChatWebSocket)
	ctrl := NewChatWebSocketController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	// Controller doesn't validate required fields before calling service
	// It will call service with empty strings for missing fields
	sessionID := uuid.New().String()
	session := &repository.ChatSession{
		ID:           sessionID,
		UserID:       "user-123",
		RestaurantID: "",
		AgentID:      "",
		Status:       "open",
	}
	mockService.On("CreateChatSession", mock.Anything, "user-123", "", "").Return(session, nil)

	reqBody := map[string]interface{}{
		"user_id": "user-123",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/chat/sessions", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}

func TestChatWebSocketController_GetSession_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForChatWebSocket)
	ctrl := NewChatWebSocketController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	sessionID := uuid.New().String()
	session := &repository.ChatSession{
		ID:           sessionID,
		UserID:       "user-123",
		RestaurantID: "rest-123",
		Status:       "open",
	}

	mockService.On("GetChatSession", mock.Anything, sessionID).Return(session, nil)

	req := httptest.NewRequest(http.MethodGet, "/chat/sessions/"+sessionID, nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respSession repository.ChatSession
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respSession)
	assert.Equal(t, sessionID, respSession.ID)

	mockService.AssertExpectations(t)
}

func TestChatWebSocketController_GetSession_NotFound(t *testing.T) {
	mockService := new(MockEngagementServiceForChatWebSocket)
	ctrl := NewChatWebSocketController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	sessionID := uuid.New().String()
	mockService.On("GetChatSession", mock.Anything, sessionID).Return((*repository.ChatSession)(nil), service.ErrNotFound)

	req := httptest.NewRequest(http.MethodGet, "/chat/sessions/"+sessionID, nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "session not found", respBody["error"])

	mockService.AssertExpectations(t)
}

func TestChatWebSocketController_CloseSession_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForChatWebSocket)
	ctrl := NewChatWebSocketController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	sessionID := uuid.New().String()
	mockService.On("CloseChatSession", mock.Anything, sessionID).Return(nil)

	req := httptest.NewRequest(http.MethodPost, "/chat/sessions/"+sessionID+"/close", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "session closed", respBody["message"])

	mockService.AssertExpectations(t)
}

func TestChatWebSocketController_SendMessage_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForChatWebSocket)
	ctrl := NewChatWebSocketController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	sessionID := uuid.New().String()
	message := &repository.ChatMessage{
		ID:        uuid.New().String(),
		SessionID: sessionID,
		SenderID:  "user-123",
		SenderType: "USER",
		Content:   "Hello!",
	}

	mockService.On("SendChatMessage", mock.Anything, sessionID, "user-123", "USER", "Hello!", mock.Anything).Return(message, nil)

	reqBody := map[string]interface{}{
		"sender_id":   "user-123",
		"sender_type": "USER",
		"content":     "Hello!",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/chat/sessions/"+sessionID+"/messages", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var respMessage repository.ChatMessage
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respMessage)
	assert.Equal(t, "Hello!", respMessage.Content)
	assert.Equal(t, "user-123", respMessage.SenderID)

	mockService.AssertExpectations(t)
}

func TestChatWebSocketController_GetMessages_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForChatWebSocket)
	ctrl := NewChatWebSocketController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	sessionID := uuid.New().String()
	messages := []*repository.ChatMessage{
		{ID: uuid.New().String(), SessionID: sessionID, SenderID: "user-123", Content: "Hello!"},
		{ID: uuid.New().String(), SessionID: sessionID, SenderID: "agent-123", Content: "Hi there!"},
	}

	mockService.On("GetChatMessages", mock.Anything, sessionID).Return(messages, nil)

	req := httptest.NewRequest(http.MethodGet, "/chat/sessions/"+sessionID+"/messages", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	messagesResp := respBody["messages"].([]interface{})
	assert.Len(t, messagesResp, 2)

	mockService.AssertExpectations(t)
}

func TestChatWebSocketController_RegisterRoutes(t *testing.T) {
	mockService := new(MockEngagementServiceForChatWebSocket)
	ctrl := NewChatWebSocketController(mockService)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.GreaterOrEqual(t, len(routes), 5)

	routePaths := make([]string, len(routes))
	for i, r := range routes {
		routePaths[i] = r.Path
	}

	expectedPaths := []string{
		"/chat/ws",
		"/chat/sessions",
		"/chat/sessions/:sessionId",
		"/chat/sessions/:sessionId/close",
		"/chat/sessions/:sessionId/messages",
		"/chat/sessions/:sessionId/messages",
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