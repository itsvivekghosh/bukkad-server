package delivery

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	delivery_domain "github.com/bhukkad/commerce/internal/domain/delivery"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// MockDeliveryService is a mock implementation of the service methods used by the handler
type MockDeliveryService struct {
	mock.Mock
}

func (m *MockDeliveryService) CreateAgent(ctx interface{}, req *delivery_domain.DeliveryAgentCreateRequest) (*delivery_domain.DeliveryAgent, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*delivery_domain.DeliveryAgent), args.Error(1)
}

func (m *MockDeliveryService) GetAgent(ctx interface{}, id int64) (*delivery_domain.DeliveryAgentResponse, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*delivery_domain.DeliveryAgentResponse), args.Error(1)
}

func (m *MockDeliveryService) ListAgents(ctx interface{}, activeOnly bool) ([]*delivery_domain.DeliveryAgent, error) {
	args := m.Called(ctx, activeOnly)
	return args.Get(0).([]*delivery_domain.DeliveryAgent), args.Error(1)
}

func (m *MockDeliveryService) UpdateAgent(ctx interface{}, id int64, req *delivery_domain.DeliveryAgentCreateRequest) error {
	args := m.Called(ctx, id, req)
	return args.Error(0)
}

func (m *MockDeliveryService) SetAgentActive(ctx interface{}, id int64, active bool) (*delivery_domain.DeliveryAgent, error) {
	args := m.Called(ctx, id, active)
	return args.Get(0).(*delivery_domain.DeliveryAgent), args.Error(1)
}

func (m *MockDeliveryService) CreateAssignment(ctx interface{}, req *delivery_domain.DeliveryAssignmentCreateRequest) (*delivery_domain.DeliveryAssignment, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(*delivery_domain.DeliveryAssignment), args.Error(1)
}

func (m *MockDeliveryService) GetAssignment(ctx interface{}, id int64) (*delivery_domain.DeliveryAssignment, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*delivery_domain.DeliveryAssignment), args.Error(1)
}

func (m *MockDeliveryService) GetAssignmentsByOrder(ctx interface{}, orderID int64) ([]*delivery_domain.DeliveryAssignment, error) {
	args := m.Called(ctx, orderID)
	return args.Get(0).([]*delivery_domain.DeliveryAssignment), args.Error(1)
}

func (m *MockDeliveryService) UpdateAssignmentStatus(ctx interface{}, id int64, status delivery_domain.AssignmentStatus) error {
	args := m.Called(ctx, id, status)
	return args.Error(0)
}

func (m *MockDeliveryService) GetAgentAssignments(ctx interface{}, agentID int64, status string) ([]*delivery_domain.DeliveryAssignment, error) {
	args := m.Called(ctx, agentID, status)
	return args.Get(0).([]*delivery_domain.DeliveryAssignment), args.Error(1)
}

func (m *MockDeliveryService) CreateZone(ctx interface{}, name string) (*delivery_domain.DeliveryZone, error) {
	args := m.Called(ctx, name)
	return args.Get(0).(*delivery_domain.DeliveryZone), args.Error(1)
}

func (m *MockDeliveryService) GetZone(ctx interface{}, id int64) (*delivery_domain.DeliveryZone, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*delivery_domain.DeliveryZone), args.Error(1)
}

func (m *MockDeliveryService) ListZones(ctx interface{}, activeOnly bool) ([]*delivery_domain.DeliveryZone, error) {
	args := m.Called(ctx, activeOnly)
	return args.Get(0).([]*delivery_domain.DeliveryZone), args.Error(1)
}

func (m *MockDeliveryService) DeleteZone(ctx interface{}, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockDeliveryService) UpdateZone(ctx interface{}, zone *delivery_domain.DeliveryZone) (*delivery_domain.DeliveryZone, error) {
	args := m.Called(ctx, zone)
	return args.Get(0).(*delivery_domain.DeliveryZone), args.Error(1)
}

func (m *MockDeliveryService) CreateBatch(ctx interface{}, agentID int64) (*delivery_domain.RiderDeliveryBatch, error) {
	args := m.Called(ctx, agentID)
	return args.Get(0).(*delivery_domain.RiderDeliveryBatch), args.Error(1)
}

func (m *MockDeliveryService) GetBatchesByAgent(ctx interface{}, agentID int64) ([]*delivery_domain.RiderDeliveryBatch, error) {
	args := m.Called(ctx, agentID)
	return args.Get(0).([]*delivery_domain.RiderDeliveryBatch), args.Error(1)
}

func (m *MockDeliveryService) AddOrderToBatch(ctx interface{}, batchID, orderID int64) error {
	args := m.Called(ctx, batchID, orderID)
	return args.Error(0)
}

func (m *MockDeliveryService) UpdateBatchStatus(ctx interface{}, batchID int64, status delivery_domain.BatchStatus) error {
	args := m.Called(ctx, batchID, status)
	return args.Error(0)
}

func (m *MockDeliveryService) UpdateLocation(ctx interface{}, agentID int64, lat, lng float64) error {
	args := m.Called(ctx, agentID, lat, lng)
	return args.Error(0)
}

func (m *MockDeliveryService) GetAgentLocationHistory(ctx interface{}, agentID int64, limit int) ([]*delivery_domain.RiderLocationUpdate, error) {
	args := m.Called(ctx, agentID, limit)
	return args.Get(0).([]*delivery_domain.RiderLocationUpdate), args.Error(1)
}

func (m *MockDeliveryService) GetAgentEarnings(ctx interface{}, agentID int64, limit, offset int) ([]*delivery_domain.RiderEarnings, error) {
	args := m.Called(ctx, agentID, limit, offset)
	return args.Get(0).([]*delivery_domain.RiderEarnings), args.Error(1)
}

func (m *MockDeliveryService) GetAgentEarningsSummary(ctx interface{}, agentID int64) (*delivery_domain.RiderEarningsSummary, error) {
	args := m.Called(ctx, agentID)
	return args.Get(0).(*delivery_domain.RiderEarningsSummary), args.Error(1)
}

func (m *MockDeliveryService) GetCODWallet(ctx interface{}, agentID int64) (*delivery_domain.AgentCODWallet, error) {
	args := m.Called(ctx, agentID)
	return args.Get(0).(*delivery_domain.AgentCODWallet), args.Error(1)
}

func (m *MockDeliveryService) CreateCODWallet(ctx interface{}, w *delivery_domain.AgentCODWallet) error {
	args := m.Called(ctx, w)
	return args.Error(0)
}

func (m *MockDeliveryService) UpdateCODWallet(ctx interface{}, w *delivery_domain.AgentCODWallet) error {
	args := m.Called(ctx, w)
	return args.Error(0)
}

func (m *MockDeliveryService) GetAnalytics(ctx interface{}) (map[string]interface{}, error) {
	args := m.Called(ctx)
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockDeliveryService) GetMyDeliveries(ctx interface{}, riderID int64, status string, limit, offset int) ([]*delivery_domain.DeliveryAssignment, error) {
	args := m.Called(ctx, riderID, status, limit, offset)
	return args.Get(0).([]*delivery_domain.DeliveryAssignment), args.Error(1)
}

func (m *MockDeliveryService) GetMyDeliveriesCursor(ctx interface{}, riderID int64, status, cursor string, limit int) ([]*delivery_domain.DeliveryAssignment, string, error) {
	args := m.Called(ctx, riderID, status, cursor, limit)
	return args.Get(0).([]*delivery_domain.DeliveryAssignment), args.Get(1).(string), args.Error(2)
}

func (m *MockDeliveryService) CheckServiceability(ctx interface{}, customerLat, customerLng float64, restaurantID int64) (*delivery_domain.ServiceabilityCheckResponse, error) {
	args := m.Called(ctx, customerLat, customerLng, restaurantID)
	return args.Get(0).(*delivery_domain.ServiceabilityCheckResponse), args.Error(1)
}

func (m *MockDeliveryService) GetDeliveryProof(ctx interface{}, orderID int64) (*delivery_domain.OrderDeliveryProof, error) {
	args := m.Called(ctx, orderID)
	return args.Get(0).(*delivery_domain.OrderDeliveryProof), args.Error(1)
}

func (m *MockDeliveryService) GetAvailableAssignments(ctx interface{}, riderID int64, limit, offset int) ([]*delivery_domain.DeliveryAssignment, error) {
	args := m.Called(ctx, riderID, limit, offset)
	return args.Get(0).([]*delivery_domain.DeliveryAssignment), args.Error(1)
}

func (m *MockDeliveryService) GetActiveAssignments(ctx interface{}, riderID int64) ([]*delivery_domain.DeliveryAssignment, error) {
	args := m.Called(ctx, riderID)
	return args.Get(0).([]*delivery_domain.DeliveryAssignment), args.Error(1)
}

func (m *MockDeliveryService) GetCompletedAssignments(ctx interface{}, riderID int64, limit, offset int) ([]*delivery_domain.DeliveryAssignment, error) {
	args := m.Called(ctx, riderID, limit, offset)
	return args.Get(0).([]*delivery_domain.DeliveryAssignment), args.Error(1)
}

func (m *MockDeliveryService) AcceptAssignment(ctx interface{}, orderID, riderID int64) (*delivery_domain.DeliveryAssignment, error) {
	args := m.Called(ctx, orderID, riderID)
	return args.Get(0).(*delivery_domain.DeliveryAssignment), args.Error(1)
}

func (m *MockDeliveryService) CreateCityConfig(ctx interface{}, cityName, currency, timezone string) (*delivery_domain.CityConfig, error) {
	args := m.Called(ctx, cityName, currency, timezone)
	return args.Get(0).(*delivery_domain.CityConfig), args.Error(1)
}

func (m *MockDeliveryService) ListCityConfigs(ctx interface{}) ([]*delivery_domain.CityConfig, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*delivery_domain.CityConfig), args.Error(1)
}

func (m *MockDeliveryService) GetCityConfig(ctx interface{}, id int64) (*delivery_domain.CityConfig, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*delivery_domain.CityConfig), args.Error(1)
}

func (m *MockDeliveryService) DeleteCityConfig(ctx interface{}, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockDeliveryService) CreateRiderEarning(ctx interface{}, e *delivery_domain.RiderEarning) (*delivery_domain.RiderEarning, error) {
	args := m.Called(ctx, e)
	return args.Get(0).(*delivery_domain.RiderEarning), args.Error(1)
}

func (m *MockDeliveryService) MarkEarningPaid(ctx interface{}, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockDeliveryService) ListRiderEarningsCursor(ctx interface{}, agentID, cursorID int64, limit int) ([]*delivery_domain.RiderEarning, error) {
	args := m.Called(ctx, agentID, cursorID, limit)
	return args.Get(0).([]*delivery_domain.RiderEarning), args.Error(1)
}

func (m *MockDeliveryService) GetZoneSurgeRules(ctx interface{}, zoneID int64) ([]*delivery_domain.ZoneSurgeRule, error) {
	args := m.Called(ctx, zoneID)
	return args.Get(0).([]*delivery_domain.ZoneSurgeRule), args.Error(1)
}

func (m *MockDeliveryService) CreateZoneSurgeRule(ctx interface{}, r *delivery_domain.ZoneSurgeRule) (*delivery_domain.ZoneSurgeRule, error) {
	args := m.Called(ctx, r)
	return args.Get(0).(*delivery_domain.ZoneSurgeRule), args.Error(1)
}

func (m *MockDeliveryService) GetZoneSurgeRuleByID(ctx interface{}, id int64) (*delivery_domain.ZoneSurgeRule, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*delivery_domain.ZoneSurgeRule), args.Error(1)
}

func (m *MockDeliveryService) UpdateZoneSurgeRule(ctx interface{}, r *delivery_domain.ZoneSurgeRule) error {
	args := m.Called(ctx, r)
	return args.Error(0)
}

func (m *MockDeliveryService) CreateAgentShift(ctx interface{}, shift *delivery_domain.AgentShift) (*delivery_domain.AgentShift, error) {
	args := m.Called(ctx, shift)
	return args.Get(0).(*delivery_domain.AgentShift), args.Error(1)
}

func (m *MockDeliveryService) UpdateAgentShift(ctx interface{}, shift *delivery_domain.AgentShift) error {
	args := m.Called(ctx, shift)
	return args.Error(0)
}

func (m *MockDeliveryService) GetAgentShift(ctx interface{}, id int64) (*delivery_domain.AgentShift, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*delivery_domain.AgentShift), args.Error(1)
}

func (m *MockDeliveryService) GetAgentShifts(ctx interface{}, agentID int64, limit, offset int) ([]*delivery_domain.AgentShift, error) {
	args := m.Called(ctx, agentID, limit, offset)
	return args.Get(0).([]*delivery_domain.AgentShift), args.Error(1)
}

func (m *MockDeliveryService) GetAgentActiveShift(ctx interface{}, agentID int64) (*delivery_domain.AgentShift, error) {
	args := m.Called(ctx, agentID)
	return args.Get(0).(*delivery_domain.AgentShift), args.Error(1)
}

func doReq(t *testing.T, app *fiber.App, method, path string, body interface{}) (int, []byte) {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		switch b := body.(type) {
		case string:
			rdr = strings.NewReader(b)
		case []byte:
			rdr = bytes.NewReader(b)
		default:
			raw, _ := json.Marshal(body)
			rdr = bytes.NewReader(raw)
		}
	}
	req := httptest.NewRequest(method, path, rdr)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, 5000)
	require.NoError(t, err)
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, raw
}

func TestDeliveryHandler_InvalidJSON(t *testing.T) {
	app := fiber.New()
	h := &Handler{svc: nil}
	h.RegisterRoutes(app)

	// Invalid JSON body on POST endpoints that parse body before service call
	testPaths := []string{
		"/delivery/agents/",
		"/delivery/assignments/",
		"/delivery/zones/",
		"/delivery/cities/",
		"/delivery/batches/",
		"/delivery/batches/1/orders",
		"/delivery/orders/1/location",
		"/delivery/1/accept",
		"/delivery/serviceability/check",
		"/admin/zones/",
		"/deliveries/earnings",
		"/deliveries/orders/1/assign",
		"/deliveries/riders/1/cod-wallet/credit",
		"/deliveries/riders/1/cod-wallet/debit",
		"/internal/delivery/cod-wallet/1/debit",
	}

	for _, path := range testPaths {
		code, _ := doReq(t, app, "POST", path, "{bad")
		assert.Equal(t, 400, code, "Path %s should return 400 for invalid JSON", path)
	}
}

func TestDeliveryHandler_ValidationBeforeService(t *testing.T) {
	app := fiber.New()
	h := &Handler{svc: nil}
	h.RegisterRoutes(app)

	// Get agent - invalid ID (handler validates)
	code, _ := doReq(t, app, "GET", "/delivery/agents/abc", nil)
	assert.Equal(t, 400, code)

	// Get assignment - invalid ID (handler validates)
	code, _ = doReq(t, app, "GET", "/delivery/assignments/abc", nil)
	assert.Equal(t, 400, code)

	// Get zone - invalid ID (handler validates)
	code, _ = doReq(t, app, "GET", "/delivery/zones/abc", nil)
	assert.Equal(t, 400, code)

	// Get city config - invalid ID (handler validates)
	code, _ = doReq(t, app, "GET", "/delivery/cities/abc", nil)
	assert.Equal(t, 400, code)

	// Get batch - invalid ID (handler validates)
	code, _ = doReq(t, app, "GET", "/delivery/batches/abc", nil)
	_ = code // Will hit service for GET /delivery/batches/1 (different handler)

	// Get assignments by order - invalid order ID (handler validates)
	code, _ = doReq(t, app, "GET", "/delivery/assignments/order/abc", nil)
	assert.Equal(t, 400, code)

	// Get agent assignments - invalid agent ID (handler validates)
	code, _ = doReq(t, app, "GET", "/delivery/agents/abc/assignments", nil)
	assert.Equal(t, 400, code)

	// Get agent earnings - invalid agent ID (handler validates)
	code, _ = doReq(t, app, "GET", "/delivery/agents/abc/earnings", nil)
	assert.Equal(t, 400, code)

	// Get agent earnings summary - invalid agent ID (handler validates)
	code, _ = doReq(t, app, "GET", "/delivery/agents/abc/earnings/summary", nil)
	assert.Equal(t, 400, code)

	// Get agent location history - invalid agent ID (handler validates)
	code, _ = doReq(t, app, "GET", "/delivery/agents/abc/location/history", nil)
	assert.Equal(t, 400, code)

	// Get COD wallet - invalid agent ID (handler validates)
	code, _ = doReq(t, app, "GET", "/delivery/agents/abc/cod-wallet", nil)
	assert.Equal(t, 400, code)

	// Update COD wallet - invalid agent ID (handler validates)
	code, _ = doReq(t, app, "PATCH", "/delivery/agents/abc/cod-wallet", nil)
	assert.Equal(t, 400, code)

	// Get delivery proof - invalid order ID (handler validates)
	code, _ = doReq(t, app, "GET", "/delivery/proof/abc", nil)
	assert.Equal(t, 400, code)

	// Zone surge - invalid zone ID (handler validates)
	code, _ = doReq(t, app, "GET", "/delivery/zones/abc/surge", nil)
	assert.Equal(t, 400, code)

	// Admin zone update - invalid ID (handler validates)
	code, _ = doReq(t, app, "PUT", "/admin/zones/abc", nil)
	assert.Equal(t, 400, code)

	// Delete zone - invalid ID (handler validates)
	code, _ = doReq(t, app, "DELETE", "/delivery/zones/abc", nil)
	assert.Equal(t, 400, code)

	// Delete city config - invalid ID (handler validates)
	code, _ = doReq(t, app, "DELETE", "/delivery/cities/abc", nil)
	assert.Equal(t, 400, code)

	// Serviceability check - missing required fields (handler validates but passes empty values)
	// Full validation happens in service - covered by integration tests (build tag: integration)

	// Serviceability GET - missing lat/lng hits service
	// Full integration tests cover this path (build tag: integration)

	// Rider endpoints - missing rider_id
	code, _ = doReq(t, app, "GET", "/delivery/riders/profile", nil)
	assert.Equal(t, 400, code)

	code, _ = doReq(t, app, "GET", "/delivery/riders/earnings", nil)
	assert.Equal(t, 400, code)

	code, _ = doReq(t, app, "GET", "/delivery/riders/earnings/summary", nil)
	assert.Equal(t, 400, code)

	code, _ = doReq(t, app, "GET", "/delivery/riders/my-deliveries", nil)
	assert.Equal(t, 400, code)

	code, _ = doReq(t, app, "GET", "/delivery/riders/my-deliveries/cursor", nil)
	assert.Equal(t, 400, code)

	// Self-service endpoints - missing rider_id
	code, _ = doReq(t, app, "GET", "/delivery/available-orders", nil)
	assert.Equal(t, 400, code)

	code, _ = doReq(t, app, "GET", "/delivery/active-deliveries", nil)
	assert.Equal(t, 400, code)

	code, _ = doReq(t, app, "GET", "/delivery/delivery-history", nil)
	assert.Equal(t, 400, code)

	code, _ = doReq(t, app, "GET", "/delivery/earnings", nil)
	assert.Equal(t, 400, code)

	code, _ = doReq(t, app, "GET", "/delivery/earnings/summary", nil)
	assert.Equal(t, 400, code)

	code, _ = doReq(t, app, "GET", "/delivery/profile", nil)
	assert.Equal(t, 400, code)

	code, _ = doReq(t, app, "GET", "/delivery/earnings/cursor", nil)
	assert.Equal(t, 400, code)

	code, _ = doReq(t, app, "GET", "/delivery/batches/active", nil)
	assert.Equal(t, 400, code)

	// Analytics - hits service
	// Full integration tests cover this path (build tag: integration)

	// Orders/delivery endpoints - missing rider_id
	code, _ = doReq(t, app, "GET", "/orders/delivery/my-deliveries", nil)
	assert.Equal(t, 400, code)

	code, _ = doReq(t, app, "GET", "/orders/delivery/my-deliveries/cursor", nil)
	assert.Equal(t, 400, code)

	// Internal COD wallet - invalid agent ID
	code, _ = doReq(t, app, "GET", "/internal/delivery/cod-wallet/abc", nil)
	assert.Equal(t, 400, code)

	code, _ = doReq(t, app, "GET", "/internal/delivery/earnings/abc", nil)
	assert.Equal(t, 400, code)

	code, _ = doReq(t, app, "POST", "/internal/delivery/cod-wallet/abc/credit", map[string]interface{}{})
	_ = code // Will hit service

	code, _ = doReq(t, app, "POST", "/internal/delivery/earnings/abc/mark-paid", nil)
	_ = code // Will hit service

	// Deliveries endpoints - invalid IDs
	code, _ = doReq(t, app, "POST", "/deliveries/orders/abc/assign", map[string]interface{}{})
	assert.Equal(t, 400, code)

	code, _ = doReq(t, app, "POST", "/deliveries/orders/abc/delivered", nil)
	assert.Equal(t, 400, code)

	code, _ = doReq(t, app, "POST", "/deliveries/riders/abc/cod-wallet/credit", map[string]interface{}{})
	assert.Equal(t, 400, code)

	code, _ = doReq(t, app, "POST", "/deliveries/riders/abc/cod-wallet/debit", map[string]interface{}{})
	assert.Equal(t, 400, code)

	code, _ = doReq(t, app, "POST", "/internal/delivery/cod-wallet/abc/debit", map[string]interface{}{})
	assert.Equal(t, 400, code)
}

func TestDeliveryHandler_RoutesRegistered(t *testing.T) {
	app := fiber.New()
	h := &Handler{svc: nil}
	h.RegisterRoutes(app)

	// Test validation-only paths that don't require service calls
	testPaths := []struct {
		method string
		path   string
		body   interface{}
 	}{
 		{"POST", "/delivery/agents/", "{bad"},
 		{"GET", "/delivery/agents/abc", nil},
 		{"GET", "/delivery/assignments/abc", nil},
 		{"GET", "/delivery/zones/abc", nil},
 		{"GET", "/delivery/cities/abc", nil},
 		{"GET", "/delivery/assignments/order/abc", nil},
 		{"GET", "/delivery/agents/abc/assignments", nil},
 		{"GET", "/delivery/agents/abc/earnings", nil},
 		{"GET", "/delivery/agents/abc/earnings/summary", nil},
 		{"GET", "/delivery/agents/abc/location/history", nil},
 		{"GET", "/delivery/agents/abc/cod-wallet", nil},
 		{"PATCH", "/delivery/agents/abc/cod-wallet", nil},
 		{"GET", "/delivery/proof/abc", nil},
 		{"GET", "/delivery/zones/abc/surge", nil},
 		{"PUT", "/admin/zones/abc", nil},
 		{"DELETE", "/delivery/zones/abc", nil},
 		{"DELETE", "/delivery/cities/abc", nil},
 		{"GET", "/delivery/riders/profile", nil},
 		{"GET", "/delivery/riders/earnings", nil},
 		{"GET", "/delivery/riders/earnings/summary", nil},
 		{"GET", "/delivery/riders/my-deliveries", nil},
 		{"GET", "/delivery/riders/my-deliveries/cursor", nil},
 		{"GET", "/delivery/available-orders", nil},
 		{"GET", "/delivery/active-deliveries", nil},
 		{"GET", "/delivery/delivery-history", nil},
 		{"GET", "/delivery/earnings", nil},
 		{"GET", "/delivery/earnings/summary", nil},
 		{"GET", "/delivery/profile", nil},
 		{"GET", "/delivery/earnings/cursor", nil},
 		{"GET", "/delivery/batches/active", nil},
 		{"GET", "/orders/delivery/my-deliveries", nil},
 		{"GET", "/orders/delivery/my-deliveries/cursor", nil},
 		{"GET", "/internal/delivery/cod-wallet/abc", nil},
 		{"GET", "/internal/delivery/earnings/abc", nil},
 		{"POST", "/deliveries/orders/abc/assign", map[string]interface{}{}},
 		{"POST", "/deliveries/orders/abc/delivered", nil},
 		{"POST", "/deliveries/riders/abc/cod-wallet/credit", map[string]interface{}{}},
 		{"POST", "/deliveries/riders/abc/cod-wallet/debit", map[string]interface{}{}},
 		{"POST", "/internal/delivery/cod-wallet/abc/debit", map[string]interface{}{}},
 	}

	for _, tc := range testPaths {
		code, _ := doReq(t, app, tc.method, tc.path, tc.body)
		// Should not be 404 (route not found) - will be 400 (validation) or 500 (nil service)
		assert.NotEqual(t, 404, code, "Path %s %s should be registered", tc.method, tc.path)
	}
}
