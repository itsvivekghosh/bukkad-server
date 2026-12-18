package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bhukkad/catalog/internal/model"
	"github.com/bhukkad/platform/authz"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockInventoryService mocks InventoryServiceInterface
type MockInventoryService struct {
	mock.Mock
}

func (m *MockInventoryService) GetInventory(ctx context.Context, menuItemID uuid.UUID) (*model.Inventory, error) {
	args := m.Called(ctx, menuItemID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Inventory), args.Error(1)
}

func (m *MockInventoryService) UpdateInventory(ctx context.Context, inventory *model.Inventory) error {
	args := m.Called(ctx, inventory)
	return args.Error(0)
}

func (m *MockInventoryService) ReserveStock(ctx context.Context, menuItemID uuid.UUID, quantity int) error {
	args := m.Called(ctx, menuItemID, quantity)
	return args.Error(0)
}

func (m *MockInventoryService) ReleaseStock(ctx context.Context, menuItemID uuid.UUID, quantity int) error {
	args := m.Called(ctx, menuItemID, quantity)
	return args.Error(0)
}

func (m *MockInventoryService) ReserveStockItems(ctx context.Context, items []model.StockReservationItem, ttl time.Duration) error {
	args := m.Called(ctx, items, ttl)
	return args.Error(0)
}

func (m *MockInventoryService) ReleaseStockItems(ctx context.Context, items []model.StockReservationItem) error {
	args := m.Called(ctx, items)
	return args.Error(0)
}

func (m *MockInventoryService) ExpireReservations(ctx context.Context) (int, error) {
	args := m.Called(ctx)
	return args.Int(0), args.Error(1)
}

func (m *MockInventoryService) GetActiveReservations(ctx context.Context, menuItemID uuid.UUID) ([]*model.InventoryReservation, error) {
	args := m.Called(ctx, menuItemID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.InventoryReservation), args.Error(1)
}

func (m *MockInventoryService) RaiseInventoryAlert(ctx context.Context, alert *model.InventoryAlert) error {
	args := m.Called(ctx, alert)
	return args.Error(0)
}

func (m *MockInventoryService) ListInventoryAlerts(ctx context.Context, menuItemID uuid.UUID) ([]*model.InventoryAlert, error) {
	args := m.Called(ctx, menuItemID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.InventoryAlert), args.Error(1)
}

func (m *MockInventoryService) SyncStockReservation(ctx context.Context, menuItemID uuid.UUID) error {
	args := m.Called(ctx, menuItemID)
	return args.Error(0)
}

// Compile-time check
var _ InventoryServiceInterface = (*MockInventoryService)(nil)

func makeInventoryApp(handler *InventoryHandler) *fiber.App {
	app := fiber.New()
	app.Use(func(c *fiber.Ctx) error {
		if userIDStr := c.Get("X-Test-User-ID"); userIDStr != "" {
			if id, err := uuid.Parse(userIDStr); err == nil {
				c.Locals("user_id", id)
			}
		}
		return c.Next()
	})
	// Static routes first (must be before parameterized routes)
	app.Post("/inventory/reserve-items", handler.ReserveStockItems)
	app.Post("/inventory/release-items", handler.ReleaseStockItems)
	app.Post("/inventory/expire", handler.ExpireReservations)
	app.Post("/inventory/alert", handler.RaiseInventoryAlertHandler)
	app.Get("/inventory/alerts", handler.ListInventoryAlertsHandler)
	// Parameterized routes after static routes
	app.Get("/inventory/:menu_item_id", handler.GetInventory)
	app.Put("/inventory/:menu_item_id", handler.UpdateInventory)
	app.Post("/inventory/:menuItemId/reserve", handler.ReserveStock)
	app.Post("/inventory/:menuItemId/release", handler.ReleaseStock)
	app.Get("/inventory/:menu_item_id/reservations", handler.GetActiveReservations)
	app.Post("/inventory/sync/:menuItemId", handler.SyncStockReservationHandler)
	return app
}

func TestInventoryHandler_Construction(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	assert.NotNil(t, handler)
	assert.Equal(t, mockAuth, handler.authSvc)
	assert.Equal(t, mockSvc, handler.service)
}

func TestInventoryHandler_SetAuthzEngine(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	engine := &authz.PolicyEngine{}
	handler.SetAuthzEngine(engine)

	assert.Equal(t, engine, handler.authzEngine)
}

func TestInventoryHandler_GetInventory(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	app := makeInventoryApp(handler)

	menuItemID := uuid.New()
	inventory := &model.Inventory{
		ID:                uuid.New(),
		MenuItemID:        menuItemID,
		Quantity:          100,
		ReservedQty:       10,
		LowStockThreshold: 5,
		IsTracked:         true,
	}
	mockSvc.On("GetInventory", mock.Anything, menuItemID).Return(inventory, nil)

	req := httptest.NewRequest(http.MethodGet, "/inventory/"+menuItemID.String(), nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestInventoryHandler_GetInventory_InvalidID(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	app := makeInventoryApp(handler)

	req := httptest.NewRequest(http.MethodGet, "/inventory/invalid-id", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestInventoryHandler_GetInventory_NotFound(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	app := makeInventoryApp(handler)

	menuItemID := uuid.New()
	mockSvc.On("GetInventory", mock.Anything, menuItemID).Return((*model.Inventory)(nil), nil)

	req := httptest.NewRequest(http.MethodGet, "/inventory/"+menuItemID.String(), nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestInventoryHandler_GetInventory_ServiceError(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	app := makeInventoryApp(handler)

	menuItemID := uuid.New()
	mockSvc.On("GetInventory", mock.Anything, menuItemID).Return(nil, assert.AnError)

	req := httptest.NewRequest(http.MethodGet, "/inventory/"+menuItemID.String(), nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestInventoryHandler_UpdateInventory(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	app := makeInventoryApp(handler)

	menuItemID := uuid.New()
	body := `{"menu_item_id":"` + menuItemID.String() + `","quantity":200,"reserved_qty":20,"low_stock_threshold":10,"is_tracked":true}`
	mockSvc.On("UpdateInventory", mock.Anything, mock.MatchedBy(func(inv *model.Inventory) bool {
		return inv.MenuItemID == menuItemID && inv.Quantity == 200
	})).Return(nil)

	req := httptest.NewRequest(http.MethodPut, "/inventory/"+menuItemID.String(), strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestInventoryHandler_UpdateInventory_InvalidID(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	app := makeInventoryApp(handler)

	req := httptest.NewRequest(http.MethodPut, "/inventory/invalid-id", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestInventoryHandler_UpdateInventory_ServiceError(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	app := makeInventoryApp(handler)

	menuItemID := uuid.New()
	body := `{"menu_item_id":"` + menuItemID.String() + `","quantity":200,"reserved_qty":20,"low_stock_threshold":10,"is_tracked":true}`
	mockSvc.On("UpdateInventory", mock.Anything, mock.AnythingOfType("*model.Inventory")).Return(assert.AnError)

	req := httptest.NewRequest(http.MethodPut, "/inventory/"+menuItemID.String(), strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestInventoryHandler_ReserveStock(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	app := makeInventoryApp(handler)

	menuItemID := uuid.New()
	body := `{"quantity":5}`
	mockSvc.On("ReserveStock", mock.Anything, menuItemID, 5).Return(nil)

	req := httptest.NewRequest(http.MethodPost, "/inventory/"+menuItemID.String()+"/reserve", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestInventoryHandler_ReserveStock_InvalidID(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	app := makeInventoryApp(handler)

	req := httptest.NewRequest(http.MethodPost, "/inventory/invalid-id/reserve", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestInventoryHandler_ReserveStock_ServiceError(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	app := makeInventoryApp(handler)

	menuItemID := uuid.New()
	body := `{"quantity":5}`
	mockSvc.On("ReserveStock", mock.Anything, menuItemID, 5).Return(assert.AnError)

	req := httptest.NewRequest(http.MethodPost, "/inventory/"+menuItemID.String()+"/reserve", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestInventoryHandler_ReleaseStock(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	app := makeInventoryApp(handler)

	menuItemID := uuid.New()
	body := `{"quantity":3}`
	mockSvc.On("ReleaseStock", mock.Anything, menuItemID, 3).Return(nil)

	req := httptest.NewRequest(http.MethodPost, "/inventory/"+menuItemID.String()+"/release", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestInventoryHandler_ReleaseStock_ServiceError(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	app := makeInventoryApp(handler)

	menuItemID := uuid.New()
	body := `{"quantity":3}`
	mockSvc.On("ReleaseStock", mock.Anything, menuItemID, 3).Return(assert.AnError)

	req := httptest.NewRequest(http.MethodPost, "/inventory/"+menuItemID.String()+"/release", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestInventoryHandler_ReserveStockItems(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	app := makeInventoryApp(handler)

	item1 := uuid.New()
	item2 := uuid.New()
	items := []model.StockReservationItem{
		{MenuItemID: item1, Quantity: 2},
		{MenuItemID: item2, Quantity: 3},
	}
	body := `{"items":[{"menu_item_id":"` + item1.String() + `","quantity":2},{"menu_item_id":"` + item2.String() + `","quantity":3}]}`
	mockSvc.On("ReserveStockItems", mock.Anything, items, mock.AnythingOfType("time.Duration")).Return(nil)

	req := httptest.NewRequest(http.MethodPost, "/inventory/reserve-items", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestInventoryHandler_ReserveStockItems_ServiceError(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	app := makeInventoryApp(handler)

	item1 := uuid.New()
	items := []model.StockReservationItem{
		{MenuItemID: item1, Quantity: 2},
	}
	body := `{"items":[{"menu_item_id":"` + item1.String() + `","quantity":2}]}`
	mockSvc.On("ReserveStockItems", mock.Anything, items, mock.AnythingOfType("time.Duration")).Return(assert.AnError)

	req := httptest.NewRequest(http.MethodPost, "/inventory/reserve-items", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestInventoryHandler_ReleaseStockItems(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	app := makeInventoryApp(handler)

	item1 := uuid.New()
	items := []model.StockReservationItem{
		{MenuItemID: item1, Quantity: 2},
	}
	body := `{"items":[{"menu_item_id":"` + item1.String() + `","quantity":2}]}`
	mockSvc.On("ReleaseStockItems", mock.Anything, items).Return(nil)

	req := httptest.NewRequest(http.MethodPost, "/inventory/release-items", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestInventoryHandler_ExpireReservations(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	app := makeInventoryApp(handler)

	mockSvc.On("ExpireReservations", mock.Anything).Return(5, nil)

	req := httptest.NewRequest(http.MethodPost, "/inventory/expire", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestInventoryHandler_GetActiveReservations(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	app := makeInventoryApp(handler)

	menuItemID := uuid.New()
	reservations := []*model.InventoryReservation{
		{ID: uuid.New(), MenuItemID: menuItemID, Quantity: 5, Status: "active"},
	}
	mockSvc.On("GetActiveReservations", mock.Anything, menuItemID).Return(reservations, nil)

	req := httptest.NewRequest(http.MethodGet, "/inventory/"+menuItemID.String()+"/reservations", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestInventoryHandler_GetActiveReservations_InvalidID(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	app := makeInventoryApp(handler)

	req := httptest.NewRequest(http.MethodGet, "/inventory/invalid-id/reservations", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestInventoryHandler_RaiseInventoryAlert(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	app := makeInventoryApp(handler)

	menuItemID := uuid.New()
	mockSvc.On("RaiseInventoryAlert", mock.Anything, mock.MatchedBy(func(alert *model.InventoryAlert) bool {
		return alert.MenuItemID == menuItemID && alert.CurrentStock == 5 && alert.Threshold == 10
	})).Return(nil)

	req := httptest.NewRequest(http.MethodPost, "/inventory/alert?menuItemId="+menuItemID.String()+"&currentStock=5&threshold=10", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestInventoryHandler_RaiseInventoryAlert_InvalidParams(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	app := makeInventoryApp(handler)

	// Invalid menuItemId
	req := httptest.NewRequest(http.MethodPost, "/inventory/alert?menuItemId=invalid&currentStock=5&threshold=10", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// Invalid currentStock
	req = httptest.NewRequest(http.MethodPost, "/inventory/alert?menuItemId="+uuid.New().String()+"&currentStock=invalid&threshold=10", nil)
	resp, err = app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// Invalid threshold
	req = httptest.NewRequest(http.MethodPost, "/inventory/alert?menuItemId="+uuid.New().String()+"&currentStock=5&threshold=invalid", nil)
	resp, err = app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestInventoryHandler_ListInventoryAlerts(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	app := makeInventoryApp(handler)

	menuItemID := uuid.New()
	alerts := []*model.InventoryAlert{
		{ID: uuid.New(), MenuItemID: menuItemID, CurrentStock: 5, Threshold: 10, Acknowledged: false},
	}
	mockSvc.On("ListInventoryAlerts", mock.Anything, menuItemID).Return(alerts, nil)

	req := httptest.NewRequest(http.MethodGet, "/inventory/alerts?menuItemId="+menuItemID.String(), nil)
	req.Header.Set("X-Test-User-ID", uuid.New().String())
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestInventoryHandler_ListInventoryAlerts_InvalidID(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	app := makeInventoryApp(handler)

	req := httptest.NewRequest(http.MethodGet, "/inventory/alerts?menuItemId=invalid", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestInventoryHandler_SyncStockReservation(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	app := makeInventoryApp(handler)

	menuItemID := uuid.New()
	mockSvc.On("SyncStockReservation", mock.Anything, menuItemID).Return(nil)

	req := httptest.NewRequest(http.MethodPost, "/inventory/sync/"+menuItemID.String(), nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	mockSvc.AssertExpectations(t)
}

func TestInventoryHandler_SyncStockReservation_InvalidID(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	app := makeInventoryApp(handler)

	req := httptest.NewRequest(http.MethodPost, "/inventory/sync/invalid-id", nil)
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestInventoryHandler_StartSpan(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	ctx := context.Background()
	ctx, span := handler.startSpan(ctx, "TestOperation")
	assert.NotNil(t, ctx)
	assert.NotNil(t, span)
	span.End()
}

func TestInventoryHandler_ConcurrentRequests(t *testing.T) {
	mockAuth := new(MockAuthService)
	mockSvc := new(MockInventoryService)
	handler := NewInventoryHandler(mockSvc, mockAuth, nil, nil)

	app := makeInventoryApp(handler)

	menuItemID := uuid.New()
	inventory := &model.Inventory{
		ID:                uuid.New(),
		MenuItemID:        menuItemID,
		Quantity:          100,
		ReservedQty:       10,
		LowStockThreshold: 5,
		IsTracked:         true,
	}
	mockSvc.On("GetInventory", mock.Anything, menuItemID).Return(inventory, nil).Times(10)

	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			req := httptest.NewRequest(http.MethodGet, "/inventory/"+menuItemID.String(), nil)
			resp, err := app.Test(req, -1)
			require.NoError(t, err)
			assert.Equal(t, http.StatusOK, resp.StatusCode)
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}

	mockSvc.AssertExpectations(t)
}
