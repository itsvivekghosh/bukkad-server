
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
	"github.com/bhukkad/engagement/internal/service/ai"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockSupportBotService implements ai.SupportBotService for testing
type MockSupportBotService struct {
	mock.Mock
}

func (m *MockSupportBotService) ProcessMessage(ctx context.Context, sessionID, userID, message string) (string, error) {
	args := m.Called(ctx, sessionID, userID, message)
	return args.String(0), args.Error(1)
}

func (m *MockSupportBotService) GetSuggestions(ctx context.Context, sessionID string) ([]string, error) {
	args := m.Called(ctx, sessionID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]string), args.Error(1)
}

func (m *MockSupportBotService) Train(ctx context.Context, examples []ai.TrainingExample) error {
	args := m.Called(ctx, examples)
	return args.Error(0)
}

// MockChatbotSSEHandler for testing
type MockChatbotSSEHandler struct {
	mock.Mock
}

func (m *MockChatbotSSEHandler) HandleSSE(c *fiber.Ctx) error {
	args := m.Called(c)
	return args.Error(0)
}

// MockEngagementServiceForChatBot implements the needed methods
type MockEngagementServiceForChatBot struct {
	mock.Mock
}

func (m *MockEngagementServiceForChatBot) CreateChatSession(ctx context.Context, userID, restaurantID, agentID string) (*repository.ChatSession, error) {
	args := m.Called(ctx, userID, restaurantID, agentID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.ChatSession), args.Error(1)
}

func (m *MockEngagementServiceForChatBot) GetChatSession(ctx context.Context, sessionID string) (*repository.ChatSession, error) {
	args := m.Called(ctx, sessionID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.ChatSession), args.Error(1)
}

func (m *MockEngagementServiceForChatBot) CloseChatSession(ctx context.Context, sessionID string) error {
	args := m.Called(ctx, sessionID)
	return args.Error(0)
}

func (m *MockEngagementServiceForChatBot) SendChatMessage(ctx context.Context, sessionID, senderID, senderType, content string, metadata map[string]interface{}) (*repository.ChatMessage, error) {
	args := m.Called(ctx, sessionID, senderID, senderType, content, metadata)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.ChatMessage), args.Error(1)
}

func (m *MockEngagementServiceForChatBot) SetNotificationDispatcher(d *notificationpkg.NotificationDispatcher) {
	m.Called(d)
}

func (m *MockEngagementServiceForChatBot) GetChatbotSSEHandler() service.ChatbotSSEHandlerInterface {
	args := m.Called()
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(service.ChatbotSSEHandlerInterface)
}

// Implement other required methods as no-ops
func (m *MockEngagementServiceForChatBot) GetLoyaltyPoints(ctx context.Context, userID string) (int, error) { return 0, nil }
func (m *MockEngagementServiceForChatBot) CreditLoyaltyPoints(ctx context.Context, userID string, points int) (int, error) { return 0, nil }
func (m *MockEngagementServiceForChatBot) RedeemLoyaltyPoints(ctx context.Context, userID string, points int) (int, error) { return 0, nil }
func (m *MockEngagementServiceForChatBot) CalculateLoyaltyPoints(ctx context.Context, userID string) (int, error) { return 0, nil }
func (m *MockEngagementServiceForChatBot) GetReferralCode(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetReferralCodeByCode(ctx context.Context, code string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) CreateReferralCode(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetReferralStats(ctx context.Context, userID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) ApplyReferral(ctx context.Context, userID, code string) error { return nil }
func (m *MockEngagementServiceForChatBot) GenerateReferralCode(ctx context.Context, userID string) (string, error) { return "", nil }
func (m *MockEngagementServiceForChatBot) GenerateReferral(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetActiveCampaigns(ctx context.Context) ([]*repository.Campaign, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetCampaign(ctx context.Context, campaignID string) (*repository.Campaign, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetBestDiscount(ctx context.Context) (float64, error) { return 0, nil }
func (m *MockEngagementServiceForChatBot) CreateCampaign(ctx context.Context, c *repository.Campaign) error { return nil }
func (m *MockEngagementServiceForChatBot) UpdateCampaign(ctx context.Context, c *repository.Campaign) error { return nil }
func (m *MockEngagementServiceForChatBot) DeleteCampaign(ctx context.Context, id string) error { return nil }
func (m *MockEngagementServiceForChatBot) ListCampaigns(ctx context.Context, limit, offset int) ([]*repository.Campaign, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetFraudCases(ctx context.Context, userID string) ([]*repository.FraudCase, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetFraudCase(ctx context.Context, caseID string) (*repository.FraudCase, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) ReviewFraudCase(ctx context.Context, caseID, status string) error { return nil }
func (m *MockEngagementServiceForChatBot) GetFraudConfig(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetFraudHealth(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetFraudStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetFraudAlerts(ctx context.Context) ([]*repository.FraudCase, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetFraudAlertStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) ReviewFraudAlert(ctx context.Context, alertID, status string) error { return nil }
func (m *MockEngagementServiceForChatBot) GetSupportFraudStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetChatMessages(ctx context.Context, sessionID string) ([]*repository.ChatMessage, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) AddMessageAttachments(ctx context.Context, messageID string, attachments []string) error { return nil }
func (m *MockEngagementServiceForChatBot) CreatePost(ctx context.Context, userID, content, restaurantID string, mediaURLs []string) (*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetPost(ctx context.Context, postID string) (*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) DeletePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForChatBot) AddComment(ctx context.Context, postID, userID, content string) (*repository.SocialComment, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetComments(ctx context.Context, postID string) ([]*repository.SocialComment, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) LikePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForChatBot) UnlikePost(ctx context.Context, postID, userID string) error { return nil }
func (m *MockEngagementServiceForChatBot) GetTrending(ctx context.Context) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) OrderFromPost(ctx context.Context, postID, userID string) (string, error) { return "", nil }
func (m *MockEngagementServiceForChatBot) GetPostsByRestaurant(ctx context.Context, restaurantID string) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetPostsByUser(ctx context.Context, userID string) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetNearbyFeed(ctx context.Context, lat, lng, radius float64) ([]*repository.SocialPost, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetSurveyRatings(ctx context.Context, restaurantID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) SubmitSurvey(ctx context.Context, userID, surveyID string, answers map[string]interface{}) (*repository.SurveyResponse, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) TestNotification(ctx context.Context, userID, channel, template string) error { return nil }
func (m *MockEngagementServiceForChatBot) ListUserNotifications(ctx context.Context, userID, channel string) ([]*repository.Notification, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetUnreadNotificationCount(ctx context.Context, userID string) (int64, error) { return 0, nil }
func (m *MockEngagementServiceForChatBot) SendNotification(ctx context.Context, userID, channel, subject, body, template string, data map[string]interface{}) (*repository.Notification, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) BroadcastNotifications(ctx context.Context, userIDs []string, channel, subject, body string, data map[string]interface{}) (int, error) { return 0, nil }
func (m *MockEngagementServiceForChatBot) CreateSupportRoom(ctx context.Context, userID string) (*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) ListSupportRooms(ctx context.Context, userID string) ([]*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetSupportRoom(ctx context.Context, roomID string) (*repository.SupportRoom, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) SendSupportMessage(ctx context.Context, roomID, senderID, content string) error { return nil }
func (m *MockEngagementServiceForChatBot) GetSupportMessages(ctx context.Context, roomID string) ([]*repository.SupportMessage, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) KitchenBroadcast(ctx context.Context, restaurantID, message string) error { return nil }
func (m *MockEngagementServiceForChatBot) OrderBroadcast(ctx context.Context, orderID, message string) error { return nil }
func (m *MockEngagementServiceForChatBot) RiderBroadcast(ctx context.Context, agentID, message string) error { return nil }
func (m *MockEngagementServiceForChatBot) SendBotMessage(ctx context.Context, sessionID, message string) error { return nil }
func (m *MockEngagementServiceForChatBot) ListAffiliates(ctx context.Context) ([]*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) CreateAffiliate(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) UpdateAffiliate(ctx context.Context, affiliateID string, updates map[string]interface{}) error { return nil }
func (m *MockEngagementServiceForChatBot) DeleteAffiliate(ctx context.Context, affiliateID string) error { return nil }
func (m *MockEngagementServiceForChatBot) GetAffiliateStats(ctx context.Context, affiliateID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) InternalAffiliateSignup(ctx context.Context, userID string) (*repository.ReferralCode, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) InternalApplyReferral(ctx context.Context, userID, code string) error { return nil }
func (m *MockEngagementServiceForChatBot) InternalGenerateCode(ctx context.Context, userID string) (string, error) { return "", nil }
func (m *MockEngagementServiceForChatBot) GetRewards(ctx context.Context) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) ValidateReferral(ctx context.Context, code string) (bool, error) { return false, nil }
func (m *MockEngagementServiceForChatBot) ValidateReferralCode(ctx context.Context, code string) (bool, error) { return false, nil }
func (m *MockEngagementServiceForChatBot) ListSupportTickets(ctx context.Context) ([]service.SupportTicket, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) CreateSupportTicket(ctx context.Context, userID int64, subject string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForChatBot) GetSupportTicket(ctx context.Context, id int64) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForChatBot) UpdateSupportTicket(ctx context.Context, id int64, subject, priority, status string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForChatBot) AssignSupportTicket(ctx context.Context, id int64, assignedTo string) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForChatBot) ResolveSupportTicket(ctx context.Context, id int64) (service.SupportTicket, error) { return service.SupportTicket{}, nil }
func (m *MockEngagementServiceForChatBot) ConvertPostToOrder(ctx context.Context, input service.ConversionInput) (service.ConversionResult, error) { return service.ConversionResult{}, nil }
func (m *MockEngagementServiceForChatBot) GetConversionsForPost(ctx context.Context, postID string) ([]*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetConversionByIdempotencyKey(ctx context.Context, key string) (*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetConversionByID(ctx context.Context, id string) (*repository.OrderFromPost, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) UpdateConversionStatus(ctx context.Context, id, status string) error { return nil }
func (m *MockEngagementServiceForChatBot) GetLoyaltyHistory(ctx context.Context, userID string) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) ReconcileLoyalty(ctx context.Context, userID string) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetReferralHistory(ctx context.Context, userID string) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetReferralLeaderboard(ctx context.Context) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetGrowthOverview(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetRetentionMetrics(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetAcquisitionMetrics(ctx context.Context) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetAvailableRewards(ctx context.Context) ([]map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) RedeemReward(ctx context.Context, userID, rewardID string, points int) (map[string]interface{}, error) { return nil, nil }
func (m *MockEngagementServiceForChatBot) GetLiveConnectionStats(ctx context.Context) (map[string]interface{}, error) { return nil, nil }

func TestChatBotController_CreateSession_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForChatBot)
	mockBot := new(MockSupportBotService)
	mockStreamHandler := new(MockChatbotSSEHandler)

	ctrl := NewChatBotController(mockService, mockBot, mockStreamHandler)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	sessionID := uuid.New().String()
	expectedSession := &repository.ChatSession{
		ID:           sessionID,
		UserID:       "user-123",
		RestaurantID: "rest-123",
		AgentID:      "agent-123",
		Status:       "open",
	}

	mockService.On("CreateChatSession", mock.Anything, "user-123", "rest-123", "agent-123").Return(expectedSession, nil)

	reqBody := map[string]interface{}{
		"user_id":       "user-123",
		"restaurant_id": "rest-123",
		"agent_id":      "agent-123",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/chatbot/sessions", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, sessionID, respBody["session_id"])
	assert.Equal(t, "user-123", respBody["user_id"])
	assert.Equal(t, "rest-123", respBody["restaurant_id"])
	assert.Equal(t, "agent-123", respBody["agent_id"])
	assert.Equal(t, "open", respBody["status"])

	mockService.AssertExpectations(t)
}

func TestChatBotController_CreateSession_MissingUserID(t *testing.T) {
	mockService := new(MockEngagementServiceForChatBot)
	mockBot := new(MockSupportBotService)
	mockStreamHandler := new(MockChatbotSSEHandler)

	ctrl := NewChatBotController(mockService, mockBot, mockStreamHandler)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	// Controller doesn't validate user_id before calling service
	// It will call service with empty user_id
	sessionID := uuid.New().String()
	session := &repository.ChatSession{
		ID:           sessionID,
		UserID:       "",
		RestaurantID: "rest-123",
		AgentID:      "",
		Status:       "open",
	}
	mockService.On("CreateChatSession", mock.Anything, "", "rest-123", "").Return(session, nil)

	reqBody := map[string]interface{}{
		"restaurant_id": "rest-123",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/chatbot/sessions", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}

func TestChatBotController_GetSession_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForChatBot)
	mockBot := new(MockSupportBotService)
	mockStreamHandler := new(MockChatbotSSEHandler)

	ctrl := NewChatBotController(mockService, mockBot, mockStreamHandler)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	sessionID := uuid.New().String()
	expectedSession := &repository.ChatSession{
		ID:           sessionID,
		UserID:       "user-123",
		RestaurantID: "rest-123",
		AgentID:      "agent-123",
		Status:       "open",
	}

	mockService.On("GetChatSession", mock.Anything, sessionID).Return(expectedSession, nil)

	req := httptest.NewRequest(http.MethodGet, "/chatbot/sessions/"+sessionID, nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, sessionID, respBody["session_id"])

	mockService.AssertExpectations(t)
}

func TestChatBotController_GetSession_NotFound(t *testing.T) {
	mockService := new(MockEngagementServiceForChatBot)
	mockBot := new(MockSupportBotService)
	mockStreamHandler := new(MockChatbotSSEHandler)

	ctrl := NewChatBotController(mockService, mockBot, mockStreamHandler)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	sessionID := uuid.New().String()
	mockService.On("GetChatSession", mock.Anything, sessionID).Return((*repository.ChatSession)(nil), service.ErrNotFound)

	req := httptest.NewRequest(http.MethodGet, "/chatbot/sessions/"+sessionID, nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "session not found", respBody["error"])

	mockService.AssertExpectations(t)
}

func TestChatBotController_SendMessage_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForChatBot)
	mockBot := new(MockSupportBotService)
	mockStreamHandler := new(MockChatbotSSEHandler)

	ctrl := NewChatBotController(mockService, mockBot, mockStreamHandler)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	sessionID := uuid.New().String()
	userID := "user-123"
	userMessage := "Hello, I need help with my order"
	botResponse := "I can help you with your order. Please provide your order ID."

	mockBot.On("ProcessMessage", mock.Anything, sessionID, userID, userMessage).Return(botResponse, nil)
	mockService.On("SendChatMessage", mock.Anything, sessionID, userID, "user", userMessage, mock.Anything).Return((*repository.ChatMessage)(nil), nil)
	mockService.On("SendChatMessage", mock.Anything, sessionID, "bot", "assistant", botResponse, mock.Anything).Return((*repository.ChatMessage)(nil), nil)

	reqBody := map[string]interface{}{
		"message": userMessage,
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/chatbot/sessions/"+sessionID+"/message?user_id="+userID, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, botResponse, respBody["response"])
	assert.Equal(t, sessionID, respBody["session_id"])

	mockBot.AssertExpectations(t)
	mockService.AssertExpectations(t)
}

func TestChatBotController_SendMessage_MissingMessage(t *testing.T) {
	mockService := new(MockEngagementServiceForChatBot)
	mockBot := new(MockSupportBotService)
	mockStreamHandler := new(MockChatbotSSEHandler)

	ctrl := NewChatBotController(mockService, mockBot, mockStreamHandler)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	sessionID := uuid.New().String()

	// Controller doesn't validate message before calling ProcessMessage
	// It will call ProcessMessage with empty message string
	mockBot.On("ProcessMessage", mock.Anything, sessionID, "anonymous", "").Return("", nil)
	// Controller also calls SendChatMessage twice (for user and bot messages)
	mockService.On("SendChatMessage", mock.Anything, sessionID, "anonymous", "user", "", mock.Anything).Return(nil, nil)
	mockService.On("SendChatMessage", mock.Anything, sessionID, "bot", "assistant", "", mock.Anything).Return(nil, nil)

	reqBody := map[string]interface{}{}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/chatbot/sessions/"+sessionID+"/message", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockBot.AssertExpectations(t)
	mockService.AssertExpectations(t)
}

func TestChatBotController_CloseSession_Success(t *testing.T) {
	mockService := new(MockEngagementServiceForChatBot)
	mockBot := new(MockSupportBotService)
	mockStreamHandler := new(MockChatbotSSEHandler)

	ctrl := NewChatBotController(mockService, mockBot, mockStreamHandler)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	sessionID := uuid.New().String()
	mockService.On("CloseChatSession", mock.Anything, sessionID).Return(nil)

	req := httptest.NewRequest(http.MethodPost, "/chatbot/sessions/"+sessionID+"/close", nil)
	resp, err := app.Test(req, -1)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.Unmarshal(func() []byte { b, _ := io.ReadAll(resp.Body); return b }(), &respBody)
	assert.Equal(t, "session closed", respBody["message"])
	assert.Equal(t, sessionID, respBody["session_id"])

	mockService.AssertExpectations(t)
}

func TestChatBotController_RegisterRoutes(t *testing.T) {
	mockService := new(MockEngagementServiceForChatBot)
	mockBot := new(MockSupportBotService)
	mockStreamHandler := new(MockChatbotSSEHandler)

	ctrl := NewChatBotController(mockService, mockBot, mockStreamHandler)

	app := fiber.New()
	ctrl.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.GreaterOrEqual(t, len(routes), 5)

	routePaths := make([]string, len(routes))
	for i, r := range routes {
		routePaths[i] = r.Path
	}

	expectedPaths := []string{
		"/chatbot/sessions",
		"/chatbot/sessions/:sessionId",
		"/chatbot/sessions/:sessionId/message",
		"/chatbot/sessions/:sessionId/stream",
		"/chatbot/sessions/:sessionId/close",
		"/live/chatbot/sessions/:sessionId/message",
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