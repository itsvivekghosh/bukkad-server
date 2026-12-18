package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bhukkad/admin/internal/mocks"
	"github.com/bhukkad/admin/internal/model"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestFraudRiskScoringHandler_GetFraudScore_Success(t *testing.T) {
	userID := uuid.New()
	score := &model.FraudScore{
		UserID:       userID,
		Score:        0.75,
		RiskLevel:    "high",
		Factors:      []string{"multiple_failed_payments", "new_device"},
		CalculatedAt: time.Now(),
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetFraudScoreDetail", mock.Anything, userID).Return(score, nil)

	handler := NewFraudRiskScoringHandler(mockSvc)

	app := fiber.New()
	app.Get("/fraud/risk/score", handler.GetFraudScore)

	req := httptest.NewRequest(http.MethodGet, "/fraud/risk/score?user_id="+userID.String(), nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestFraudRiskScoringHandler_GetFraudScore_MissingUserID(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewFraudRiskScoringHandler(mockSvc)

	app := fiber.New()
	app.Get("/fraud/risk/score", handler.GetFraudScore)

	req := httptest.NewRequest(http.MethodGet, "/fraud/risk/score", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestFraudRiskScoringHandler_GetFraudScore_InvalidUserID(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewFraudRiskScoringHandler(mockSvc)

	app := fiber.New()
	app.Get("/fraud/risk/score", handler.GetFraudScore)

	req := httptest.NewRequest(http.MethodGet, "/fraud/risk/score?user_id=invalid", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestFraudRiskScoringHandler_GetFraudScore_ServiceError(t *testing.T) {
	userID := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetFraudScoreDetail", mock.Anything, userID).Return((*model.FraudScore)(nil), assert.AnError)

	handler := NewFraudRiskScoringHandler(mockSvc)

	app := fiber.New()
	app.Get("/fraud/risk/score", handler.GetFraudScore)

	req := httptest.NewRequest(http.MethodGet, "/fraud/risk/score?user_id="+userID.String(), nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestFraudRiskScoringHandler_GetFraudScore_NilService(t *testing.T) {
	userID := uuid.New()

	handler := NewFraudRiskScoringHandler(nil)

	app := fiber.New()
	app.Get("/fraud/risk/score", handler.GetFraudScore)

	req := httptest.NewRequest(http.MethodGet, "/fraud/risk/score?user_id="+userID.String(), nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
}

func TestFraudRiskScoringHandler_RegisterRoutes(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewFraudRiskScoringHandler(mockSvc)

	app := fiber.New()
	handler.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.Greater(t, len(routes), 0)

	expectedRoutes := map[string]string{
		"/fraud/risk/score": "GET",
		"/fraud/score":      "GET",
	}

	found := make(map[string]bool)
	for _, r := range routes {
		key := r.Path + "|" + r.Method
		found[key] = true
	}

	for path, method := range expectedRoutes {
		key := path + "|" + method
		assert.True(t, found[key], "Route %s %s not found", method, path)
	}
}