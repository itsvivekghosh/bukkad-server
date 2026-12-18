package http

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bhukkad/notification/internal/domain"
	"github.com/bhukkad/notification/internal/mocks"
	"github.com/bhukkad/notification/internal/service"
	"github.com/bhukkad/platform/middleware"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func setupTestHandler(t *testing.T) (*NotificationHandler, *mocks.NotificationRepository, *mocks.TemplateRepository, *fiber.App) {
	notificationRepo := mocks.NewNotificationRepository(t)
	templateRepo := mocks.NewTemplateRepository(t)

	svc := service.NewNotificationService(notificationRepo, templateRepo, nil)
	handler := NewNotificationHandler(svc)

	app := fiber.New()
	app.Use(middleware.ErrorMiddleware())
	handler.RegisterRoutes(app)

	return handler, notificationRepo, templateRepo, app
}

func TestNotificationHandler_SendNotification_Success(t *testing.T) {
	_, notificationRepo, _, app := setupTestHandler(t)

	reqBody := domain.SendNotificationRequest{
		Type:      "welcome",
		Channel:   domain.ChannelEmail,
		Subject:   "Welcome!",
		Body:      "Welcome to our service",
		Recipient: domain.Recipient{ID: "user-123", Name: "John", Email: "john@example.com"},
	}

	// Mock the Create call
	notificationRepo.On("Create", mock.Anything, mock.MatchedBy(func(n *domain.Notification) bool {
		return n.Type == reqBody.Type && n.Recipient.ID == reqBody.Recipient.ID
	})).Return(nil).Once()

	// Mock UpdateStatus for async delivery
	deliveryDone := make(chan struct{})
	notificationRepo.On("UpdateStatus", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil).
		Run(func(args mock.Arguments) {
			close(deliveryDone)
		}).
		Once()

	bodyBytes, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/notifications", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer test-token")

	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusAccepted, resp.StatusCode)

	var respBody map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&respBody)
	assert.Contains(t, respBody, "id")
	assert.Contains(t, respBody, "status")
	assert.Equal(t, "notification queued for delivery", respBody["message"])

	// Wait for async delivery to complete
	select {
	case <-deliveryDone:
	case <-time.After(5 * time.Second):
		t.Fatal("async delivery did not complete in time")
	}
}

func TestNotificationHandler_SendNotification_InvalidBody(t *testing.T) {
	_, _, _, app := setupTestHandler(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/notifications", bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestNotificationHandler_SendBatchNotification_Success(t *testing.T) {
	_, notificationRepo, _, app := setupTestHandler(t)

	reqBody := domain.SendBatchRequest{
		Notifications: []*domain.SendNotificationRequest{
			{
				Type:      "welcome",
				Channel:   domain.ChannelEmail,
				Subject:   "Welcome 1",
				Body:      "Body 1",
				Recipient: domain.Recipient{ID: "user-1", Name: "User 1", Email: "user1@example.com"},
			},
		},
	}

	// Mock the CreateBatch call
	notificationRepo.On("CreateBatch", mock.Anything, mock.AnythingOfType("[]*domain.Notification")).Return(nil).Once()

	// Use a channel to wait for async delivery completion
	deliveryDone := make(chan struct{})
	notificationRepo.On("UpdateStatus", mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(nil).
		Run(func(args mock.Arguments) {
			close(deliveryDone)
		}).
		Once()

	bodyBytes, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/notifications/batch", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusAccepted, resp.StatusCode)

	// Wait for async delivery to complete (with timeout)
	select {
	case <-deliveryDone:
		// Delivery completed
	case <-time.After(5 * time.Second):
		t.Fatal("async delivery did not complete in time")
	}

	var respBody map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&respBody)
	assert.Equal(t, float64(1), respBody["count"])
	assert.Equal(t, "notifications queued for delivery", respBody["message"])
}

func TestNotificationHandler_GetNotification_Success(t *testing.T) {
	_, notificationRepo, _, app := setupTestHandler(t)

	notificationID := uuid.New().String()
	mockNotification := &domain.Notification{
		ID:        uuid.MustParse(notificationID),
		Type:      "welcome",
		Channel:   domain.ChannelEmail,
		Subject:   "Welcome!",
		Body:      "Welcome to our service",
		Recipient: domain.Recipient{ID: "user-123", Name: "John", Email: "john@example.com"},
		Status:    domain.StatusSent,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	notificationRepo.On("GetByID", mock.Anything, notificationID).Return(mockNotification, nil).Once()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/notifications/"+notificationID, nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody domain.Notification
	json.NewDecoder(resp.Body).Decode(&respBody)
	assert.Equal(t, notificationID, respBody.ID.String())
	assert.Equal(t, domain.StatusSent, respBody.Status)

	notificationRepo.AssertExpectations(t)
}

func TestNotificationHandler_GetNotification_NotFound(t *testing.T) {
	_, notificationRepo, _, app := setupTestHandler(t)

	notificationID := uuid.New().String()
	notificationRepo.On("GetByID", mock.Anything, notificationID).Return(nil, errors.New("not found")).Once()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/notifications/"+notificationID, nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	notificationRepo.AssertExpectations(t)
}

func TestNotificationHandler_ListNotifications_Success(t *testing.T) {
	_, notificationRepo, _, app := setupTestHandler(t)

	mockNotifications := []*domain.Notification{
		{ID: uuid.New(), Type: "welcome", Channel: domain.ChannelEmail, Subject: "Welcome 1", Recipient: domain.Recipient{ID: "user-1"}},
		{ID: uuid.New(), Type: "welcome", Channel: domain.ChannelEmail, Subject: "Welcome 2", Recipient: domain.Recipient{ID: "user-2"}},
	}

	notificationRepo.On("List", mock.Anything, mock.AnythingOfType("domain.NotificationFilter")).Return(mockNotifications, nil).Once()
	notificationRepo.On("Count", mock.Anything, mock.AnythingOfType("domain.NotificationFilter")).Return(2, nil).Once()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/notifications?limit=10&offset=0", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&respBody)
	assert.Equal(t, float64(2), respBody["total"])
	assert.Equal(t, float64(10), respBody["limit"])
	assert.Equal(t, float64(0), respBody["offset"])
	data := respBody["data"].([]interface{})
	assert.Len(t, data, 2)

	notificationRepo.AssertExpectations(t)
}

func TestNotificationHandler_CreateTemplate_Success(t *testing.T) {
	_, _, templateRepo, app := setupTestHandler(t)

	reqBody := map[string]interface{}{
		"name":     "test-template",
		"subject":  "Test {{name}}",
		"body":     "Hello {{name}}!",
		"channel":  "email",
		"version":  1,
		"is_active": true,
	}

	// Mock the Create call - use mock.Anything for context
	templateRepo.On("Create", mock.Anything, mock.MatchedBy(func(t *domain.Template) bool {
		return t.Name == "test-template" && t.Channel == domain.ChannelEmail
	})).Return(nil).Once()

	bodyBytes, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/templates", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var respBody domain.Template
	json.NewDecoder(resp.Body).Decode(&respBody)
	assert.Equal(t, "test-template", respBody.Name)
	assert.Equal(t, domain.ChannelEmail, respBody.Channel)
	assert.True(t, respBody.IsActive)

	templateRepo.AssertExpectations(t)
}

func TestNotificationHandler_GetTemplate_Success(t *testing.T) {
	_, _, templateRepo, app := setupTestHandler(t)

	templateID := uuid.New().String()
	mockTemplate := &domain.Template{
		ID:        uuid.MustParse(templateID),
		Name:      "test-template",
		Subject:   "Test",
		Body:      "Hello!",
		Channel:   domain.ChannelEmail,
		Version:   1,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	templateRepo.On("GetByID", mock.Anything, templateID).Return(mockTemplate, nil).Once()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/templates/"+templateID, nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody domain.Template
	json.NewDecoder(resp.Body).Decode(&respBody)
	assert.Equal(t, templateID, respBody.ID.String())

	templateRepo.AssertExpectations(t)
}

func TestNotificationHandler_ListTemplates_Success(t *testing.T) {
	_, _, templateRepo, app := setupTestHandler(t)

	mockTemplates := []*domain.Template{
		{ID: uuid.New(), Name: "template-1", Subject: "Test 1", Channel: domain.ChannelEmail},
		{ID: uuid.New(), Name: "template-2", Subject: "Test 2", Channel: domain.ChannelSMS},
	}

	templateRepo.On("List", mock.Anything, domain.ChannelEmail, 10, 0).Return(mockTemplates, nil).Once()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/templates?channel=email&limit=10&offset=0", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&respBody)
	data := respBody["data"].([]interface{})
	assert.Len(t, data, 2)
	assert.Equal(t, float64(10), respBody["limit"])

	templateRepo.AssertExpectations(t)
}

func TestNotificationHandler_UpdateTemplate_Success(t *testing.T) {
	_, _, templateRepo, app := setupTestHandler(t)

	templateID := uuid.New().String()
	reqBody := map[string]interface{}{
		"name":     "updated-template",
		"subject":  "Updated",
		"body":     "Updated body",
		"channel":  "email",
		"version":  2,
		"is_active": false,
	}

	// Mock the Update call - use mock.Anything for context since Fiber passes its own context
	templateRepo.On("Update", mock.Anything, mock.MatchedBy(func(t *domain.Template) bool {
		return t.Name == "updated-template" && t.Version == 2
	})).Return(nil).Once()

	bodyBytes, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/templates/"+templateID, bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var respBody domain.Template
	json.NewDecoder(resp.Body).Decode(&respBody)
	assert.Equal(t, "updated-template", respBody.Name)
	assert.Equal(t, 2, respBody.Version)
	assert.False(t, respBody.IsActive)

	templateRepo.AssertExpectations(t)
}

func TestNotificationHandler_DeleteTemplate_Success(t *testing.T) {
	_, _, templateRepo, app := setupTestHandler(t)

	templateID := uuid.New().String()
	templateRepo.On("Delete", mock.Anything, templateID).Return(nil).Once()

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/templates/"+templateID, nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, resp.StatusCode)

	templateRepo.AssertExpectations(t)
}