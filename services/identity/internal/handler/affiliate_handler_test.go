package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bhukkad/identity/internal/model"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockAffiliateServiceForAffiliateHandler struct {
	listAffiliateCodesFunc    func(ctx context.Context) ([]*model.AffiliateCode, error)
	createAffiliateCodeFunc   func(ctx context.Context, req *model.CreateAffiliateCodeRequest) (*model.AffiliateCode, error)
	updateAffiliateCodeFunc   func(ctx context.Context, id string, req *model.UpdateAffiliateCodeRequest) error
	deleteAffiliateCodeFunc   func(ctx context.Context, id string) error
	getAffiliateCodeStatsFunc func(ctx context.Context, id string) (int, float64, error)
	trackAffiliateFunc        func(ctx context.Context, req *model.TrackAffiliateRequest) error
}

func (m *mockAffiliateServiceForAffiliateHandler) ListAffiliateCodes(ctx context.Context) ([]*model.AffiliateCode, error) {
	if m.listAffiliateCodesFunc != nil {
		return m.listAffiliateCodesFunc(ctx)
	}
	return nil, nil
}

func (m *mockAffiliateServiceForAffiliateHandler) CreateAffiliateCode(ctx context.Context, req *model.CreateAffiliateCodeRequest) (*model.AffiliateCode, error) {
	if m.createAffiliateCodeFunc != nil {
		return m.createAffiliateCodeFunc(ctx, req)
	}
	return nil, nil
}

func (m *mockAffiliateServiceForAffiliateHandler) UpdateAffiliateCode(ctx context.Context, id string, req *model.UpdateAffiliateCodeRequest) error {
	if m.updateAffiliateCodeFunc != nil {
		return m.updateAffiliateCodeFunc(ctx, id, req)
	}
	return nil
}

func (m *mockAffiliateServiceForAffiliateHandler) DeleteAffiliateCode(ctx context.Context, id string) error {
	if m.deleteAffiliateCodeFunc != nil {
		return m.deleteAffiliateCodeFunc(ctx, id)
	}
	return nil
}

func (m *mockAffiliateServiceForAffiliateHandler) GetAffiliateCodeStats(ctx context.Context, id string) (int, float64, error) {
	if m.getAffiliateCodeStatsFunc != nil {
		return m.getAffiliateCodeStatsFunc(ctx, id)
	}
	return 0, 0, nil
}

func (m *mockAffiliateServiceForAffiliateHandler) TrackAffiliate(ctx context.Context, req *model.TrackAffiliateRequest) error {
	if m.trackAffiliateFunc != nil {
		return m.trackAffiliateFunc(ctx, req)
	}
	return nil
}

func (m *mockAffiliateServiceForAffiliateHandler) GetAffiliateCodeByCode(ctx context.Context, code string) (*model.AffiliateCode, error) {
	return nil, nil
}

func setupAffiliateHandlerTest(t *testing.T) (*AffiliateHandler, *fiber.App, *mockAffiliateServiceForAffiliateHandler) {
	mockAffiliate := &mockAffiliateServiceForAffiliateHandler{}
	handler := NewAffiliateHandler(mockAffiliate)

	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", "11111111-2222-3333-4444-555555555555")
		c.Locals("roles", []string{"admin"})
		return c.Next()
	})

	affiliate := app.Group("/affiliate")
	affiliate.Get("/codes", handler.ListAffiliateCodes)
	affiliate.Post("/codes", handler.CreateAffiliateCode)
	affiliate.Put("/codes/:id", handler.UpdateAffiliateCode)
	affiliate.Delete("/codes/:id", handler.DeleteAffiliateCode)
	affiliate.Get("/codes/:id/stats", handler.GetAffiliateCodeStats)
	affiliate.Post("/track", handler.TrackAffiliate)

	return handler, app, mockAffiliate
}

func TestAffiliateHandler_ListAffiliateCodes(t *testing.T) {
	_, app, mockAffiliate := setupAffiliateHandlerTest(t)

	codes := []*model.AffiliateCode{
		{ID: uuid.New(), Code: "CODE1", Name: "Code 1"},
		{ID: uuid.New(), Code: "CODE2", Name: "Code 2"},
	}

	mockAffiliate.listAffiliateCodesFunc = func(ctx context.Context) ([]*model.AffiliateCode, error) {
		return codes, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/affiliate/codes", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Len(t, result["data"].([]interface{}), 2)
}

func TestAffiliateHandler_CreateAffiliateCode(t *testing.T) {
	_, app, mockAffiliate := setupAffiliateHandlerTest(t)

	userID := uuid.New()
	code := &model.AffiliateCode{ID: uuid.New(), UserID: userID, Code: "NEWCODE", Name: "New Code"}

	mockAffiliate.createAffiliateCodeFunc = func(ctx context.Context, req *model.CreateAffiliateCodeRequest) (*model.AffiliateCode, error) {
		assert.Equal(t, userID, req.UserID)
		assert.Equal(t, "NEWCODE", req.Code)
		assert.Equal(t, "New Code", req.Name)
		return code, nil
	}

	reqBody := map[string]interface{}{
		"user_id":         userID.String(),
		"code":            "NEWCODE",
		"name":            "New Code",
		"commission_rate": 0.1,
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/affiliate/codes", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, code.ID.String(), result["id"])
	assert.Equal(t, "NEWCODE", result["code"])
}

func TestAffiliateHandler_CreateAffiliateCode_MissingFields(t *testing.T) {
	_, app, _ := setupAffiliateHandlerTest(t)

	reqBody := map[string]interface{}{
		"user_id": uuid.New().String(),
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/affiliate/codes", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, res.StatusCode)
}

func TestAffiliateHandler_UpdateAffiliateCode(t *testing.T) {
	_, app, mockAffiliate := setupAffiliateHandlerTest(t)

	codeID := uuid.New().String()

	mockAffiliate.updateAffiliateCodeFunc = func(ctx context.Context, id string, req *model.UpdateAffiliateCodeRequest) error {
		assert.Equal(t, codeID, id)
		assert.Equal(t, "Updated Code", *req.Name)
		assert.Equal(t, 0.15, *req.CommissionRate)
		return nil
	}

	reqBody := map[string]interface{}{
		"name":            "Updated Code",
		"commission_rate": 0.15,
		"is_active":       false,
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPut, "/affiliate/codes/"+codeID, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "affiliate code updated", result["message"])
}

func TestAffiliateHandler_DeleteAffiliateCode(t *testing.T) {
	_, app, mockAffiliate := setupAffiliateHandlerTest(t)

	codeID := uuid.New().String()

	mockAffiliate.deleteAffiliateCodeFunc = func(ctx context.Context, id string) error {
		assert.Equal(t, codeID, id)
		return nil
	}

	req := httptest.NewRequest(http.MethodDelete, "/affiliate/codes/"+codeID, nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "affiliate code deleted", result["message"])
}

func TestAffiliateHandler_GetAffiliateCodeStats(t *testing.T) {
	mockAffiliate := &mockAffiliateServiceForAffiliateHandler{}
	handler := NewAffiliateHandler(mockAffiliate)

	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("user_id", "11111111-2222-3333-4444-555555555555")
		c.Locals("roles", []string{"customer"})
		return c.Next()
	})

	app.Get("/affiliate/codes/:id/stats", handler.GetAffiliateCodeStats)

	codeID := uuid.New().String()

	mockAffiliate.getAffiliateCodeStatsFunc = func(ctx context.Context, id string) (int, float64, error) {
		assert.Equal(t, codeID, id)
		return 10, 500.0, nil
	}

	req := httptest.NewRequest(http.MethodGet, "/affiliate/codes/"+codeID+"/stats", nil)
	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, float64(10), result["total_referrals"])
	assert.Equal(t, float64(500.0), result["total_earnings"])
}

func TestAffiliateHandler_TrackAffiliate(t *testing.T) {
	_, app, mockAffiliate := setupAffiliateHandlerTest(t)

	code := "TRACK123"
	userID := uuid.New()

	mockAffiliate.trackAffiliateFunc = func(ctx context.Context, req *model.TrackAffiliateRequest) error {
		assert.Equal(t, code, req.Code)
		assert.Equal(t, userID, req.ReferredUserID)
		return nil
	}

	reqBody := map[string]interface{}{
		"code":              code,
		"referred_user_id":  userID.String(),
	}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/affiliate/track", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, res.StatusCode)

	var result map[string]interface{}
	err = json.NewDecoder(res.Body).Decode(&result)
	require.NoError(t, err)
	assert.Equal(t, "referral tracked", result["message"])
}

func TestAffiliateHandler_TrackAffiliate_MissingFields(t *testing.T) {
	_, app, _ := setupAffiliateHandlerTest(t)

	reqBody := map[string]interface{}{"code": "TRACK123"}
	body, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/affiliate/track", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	res, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, res.StatusCode)
}
