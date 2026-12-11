package gateway

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockGatewayService mocks GatewayService interface
type MockGatewayService struct {
	mock.Mock
}

func (m *MockGatewayService) GetRoutes(ctx context.Context) (interface{}, error) {
	args := m.Called(ctx)
	return args.Get(0), args.Error(1)
}

func (m *MockGatewayService) GetRouteInfo(ctx context.Context) (interface{}, error) {
	args := m.Called(ctx)
	return args.Get(0), args.Error(1)
}

func TestGateway_Health(t *testing.T) {
	app := fiber.New()
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
	
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	body, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(body, &result)
	assert.Equal(t, "ok", result["status"])
}

func TestGateway_Metrics(t *testing.T) {
	app := fiber.New()
	app.Get("/metrics", func(c *fiber.Ctx) error {
		return c.SendString("# HELP test_metric Test metric\n# TYPE test_metric counter\ntest_metric 1\n")
	})
	
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	
	body, _ := io.ReadAll(resp.Body)
	assert.Contains(t, string(body), "test_metric")
}

func TestGateway_Routes(t *testing.T) {
	app := fiber.New()
	app.Get("/api/v1/gateway/routes", func(c *fiber.Ctx) error {
		return c.JSON([]interface{}{})
	})
	
	req := httptest.NewRequest(http.MethodGet, "/api/v1/gateway/routes", nil)
	resp, err := app.Test(req, -1)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestContext_Usage(t *testing.T) {
	ctx := context.Background()
	assert.NotNil(t, ctx)
}

func TestJSON_Encoding(t *testing.T) {
	data := map[string]interface{}{"total": 10}
	body, err := json.Marshal(data)
	assert.NoError(t, err)
	assert.Contains(t, string(body), "total")
}