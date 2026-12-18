package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bhukkad/admin/internal/mocks"
	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/platform/auth/jwt"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.opentelemetry.io/otel/trace"
)

func TestSupportHandler_ListTickets_Success(t *testing.T) {
	tickets := []*model.SupportTicket{
		{ID: uuid.New(), TicketNumber: "TKT-001", CustomerID: uuid.New(), Category: "billing", Subject: "Billing issue", Status: "OPEN", Priority: "HIGH"},
		{ID: uuid.New(), TicketNumber: "TKT-002", CustomerID: uuid.New(), Category: "technical", Subject: "App crash", Status: "IN_PROGRESS", Priority: "MEDIUM"},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetSupportTickets", mock.Anything, mock.AnythingOfType("model.SupportTicketFilter")).Return(tickets, int64(2), nil)

	handler := NewSupportHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/support/admin/tickets", handler.ListTickets)

	req := httptest.NewRequest(http.MethodGet, "/support/admin/tickets?page=1&pageSize=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestSupportHandler_ListTickets_WithFilters(t *testing.T) {
	tickets := []*model.SupportTicket{
		{ID: uuid.New(), TicketNumber: "TKT-001", CustomerID: uuid.New(), Category: "billing", Subject: "Billing issue", Status: "OPEN", Priority: "HIGH"},
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetSupportTickets", mock.Anything, mock.MatchedBy(func(f model.SupportTicketFilter) bool {
		return f.Status != nil && *f.Status == "OPEN"
	})).Return(tickets, int64(1), nil)

	handler := NewSupportHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/support/admin/tickets", handler.ListTickets)

	req := httptest.NewRequest(http.MethodGet, "/support/admin/tickets?status=OPEN&page=1&pageSize=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestSupportHandler_ListTickets_Error(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("GetSupportTickets", mock.Anything, mock.AnythingOfType("model.SupportTicketFilter")).Return(([]*model.SupportTicket)(nil), int64(0), assert.AnError)

	handler := NewSupportHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Get("/support/admin/tickets", handler.ListTickets)

	req := httptest.NewRequest(http.MethodGet, "/support/admin/tickets?page=1&pageSize=20", nil)
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestSupportHandler_UpdateTicketStatus_Success(t *testing.T) {
	ticketID := uuid.New()
	adminID := uuid.New()

	ticket := &model.SupportTicket{
		ID:              ticketID,
		TicketNumber:    "TKT-001",
		CustomerID:      uuid.New(),
		Category:        "billing",
		Subject:         "Billing issue",
		Status:          "RESOLVED",
		Priority:        "HIGH",
		ResolutionNotes: "Refund processed",
	}

	mockSvc := new(mocks.AdminServiceInterface)
	mockSvc.On("UpdateSupportTicketStatus", mock.Anything, adminID, ticketID, "RESOLVED", "Refund processed").Return(ticket, nil)

	handler := NewSupportHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	// Add middleware before route registration - set claims as expected by auth_helpers
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("claims", &jwt.Claims{UserID: adminID.String()})
		return c.Next()
	})
	app.Put("/support/admin/tickets/:ticketId/status", handler.UpdateTicketStatus)

	body := `{"status":"RESOLVED","resolution_notes":"Refund processed"}`
	req := httptest.NewRequest(http.MethodPut, "/support/admin/tickets/"+ticketID.String()+"/status", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	mockSvc.AssertExpectations(t)
}

func TestSupportHandler_UpdateTicketStatus_InvalidID(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewSupportHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Put("/support/admin/tickets/:ticketId/status", handler.UpdateTicketStatus)

	req := httptest.NewRequest(http.MethodPut, "/support/admin/tickets/not-a-uuid/status", strings.NewReader(`{"status":"RESOLVED"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestSupportHandler_UpdateTicketStatus_InvalidBody(t *testing.T) {
	ticketID := uuid.New()

	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewSupportHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	app.Put("/support/admin/tickets/:ticketId/status", handler.UpdateTicketStatus)

	req := httptest.NewRequest(http.MethodPut, "/support/admin/tickets/"+ticketID.String()+"/status", strings.NewReader(`{invalid json`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)

	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestSupportHandler_RegisterRoutes(t *testing.T) {
	mockSvc := new(mocks.AdminServiceInterface)
	handler := NewSupportHandler(mockSvc, trace.NewNoopTracerProvider().Tracer("test"))

	app := fiber.New()
	handler.RegisterRoutes(app)

	routes := app.GetRoutes()
	assert.Greater(t, len(routes), 0)

	expectedRoutes := map[string]string{
		"/support/admin/tickets":                "GET",
		"/support/admin/tickets/:ticketId/status": "PUT",
		"/admin/support/tickets":                "GET",
		"/admin/support/tickets/:ticketId/status": "PUT",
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