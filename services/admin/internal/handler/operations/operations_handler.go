package operations

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	"github.com/gofiber/fiber/v2"
)

type OperationsHandler struct {
	service *service.AdminService
}

func NewOperationsHandler(svc *service.AdminService) *OperationsHandler {
	return &OperationsHandler{
		service: svc,
	}
}

func (h *OperationsHandler) RegisterRoutes(router fiber.Router) {
	router.Get("/admin/operations-dashboard", h.GetDashboard)
	router.Get("/admin/fraud-events", h.GetFraudEvents)
	router.Get("/admin/cities", h.ProxyCities)
	router.Post("/admin/cities", h.ProxyCities)
	router.Delete("/admin/cities/:id", h.ProxyCities)
	router.Get("/internal/admin/orders", h.GetAdminOrders)
	router.Get("/admin/analytics", h.GetDashboard)
	router.Get("/admin/revenue", h.GetRevenue)
	router.Post("/admin/settlements/run", h.RunSettlements)
	router.Get("/admin/orders", h.GetAdminOrders)
	router.Post("/admin/notifications/test", h.TestNotification)
	ops := router.Group("/admin/operations")
	ops.Get("/dashboard", h.GetDashboard)
	ops.Get("/fraud-events", h.GetFraudEvents)
	ops.Get("/revenue", h.GetRevenue)
	ops.Post("/settlements/run", h.RunSettlements)
}

func (h *OperationsHandler) GetDashboard(c *fiber.Ctx) error {
	ctx := c.Context()

	dashboard, err := h.service.GetDashboard(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(dashboard)
}

func (h *OperationsHandler) GetFraudEvents(c *fiber.Ctx) error {
	var filter model.AdminFraudEventFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx := c.Context()

	events, total, err := h.service.ListFraudEvents(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  events,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *OperationsHandler) GetRevenue(c *fiber.Ctx) error {
	var filter model.RevenueFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx := c.Context()

	revenue, err := h.service.GetRevenueData(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(revenue)
}

func (h *OperationsHandler) RunSettlements(c *fiber.Ctx) error {
	ctx := c.Context()

	// Settlement processing is owned by commerce: create today's run there
	// and process it.
	base := os.Getenv("COMMERCE_SERVICE_URL")
	if base == "" {
		base = "http://commerce:8103"
	}
	base = strings.TrimRight(base, "/")
	runDate := time.Now().Format("2006-01-02")
	createBody, _ := json.Marshal(fiber.Map{"run_date": runDate})
	createReq, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/api/v1/settlements/runs", bytes.NewReader(createBody))
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	createReq.Header.Set("Content-Type", "application/json")
	if authz := c.Get("Authorization"); authz != "" {
		createReq.Header.Set("Authorization", authz)
	}
	createResp, err := http.DefaultClient.Do(createReq)
	if err != nil {
		return c.Status(http.StatusBadGateway).JSON(fiber.Map{"error": err.Error()})
	}
	defer createResp.Body.Close()
	createRespBody, _ := io.ReadAll(createResp.Body)
	if createResp.StatusCode >= 300 {
		c.Set("Content-Type", createResp.Header.Get("Content-Type"))
		return c.Status(createResp.StatusCode).Send(createRespBody)
	}
	var run struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(createRespBody, &run); err != nil || run.ID == 0 {
		return c.Status(http.StatusBadGateway).JSON(fiber.Map{"error": "invalid settlement run response"})
	}
	processReq, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/api/v1/settlements/runs/"+strconv.FormatInt(run.ID, 10)+"/process", nil)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if authz := c.Get("Authorization"); authz != "" {
		processReq.Header.Set("Authorization", authz)
	}
	processResp, err := http.DefaultClient.Do(processReq)
	if err != nil {
		return c.Status(http.StatusBadGateway).JSON(fiber.Map{"error": err.Error()})
	}
	defer processResp.Body.Close()
	processBody, _ := io.ReadAll(processResp.Body)
	c.Set("Content-Type", processResp.Header.Get("Content-Type"))
	return c.Status(processResp.StatusCode).Send(processBody)
}

// GetAdminOrders handles GET /admin/orders.
func (h *OperationsHandler) GetAdminOrders(c *fiber.Ctx) error {
	ctx := c.Context()
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("pageSize", 20)
	orders, total, err := h.service.ListAdminOrders(ctx, page, pageSize, c.Query("status"))
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"data": orders, "total": total, "page": page, "size": pageSize})
}

// TestNotification handles POST /admin/notifications/test by delegating to
// the engagement service test-notification endpoint.
func (h *OperationsHandler) TestNotification(c *fiber.Ctx) error {
	base := os.Getenv("ENGAGEMENT_SERVICE_URL")
	if base == "" {
		base = "http://engagement:8104"
	}
	body := c.Body()
	req, err := http.NewRequestWithContext(c.Context(), http.MethodPost, strings.TrimRight(base, "/")+"/api/v1/notifications/test", bytes.NewReader(body))
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	req.Header.Set("Content-Type", "application/json")
	if authz := c.Get("Authorization"); authz != "" {
		req.Header.Set("Authorization", authz)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return c.Status(http.StatusBadGateway).JSON(fiber.Map{"error": err.Error()})
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	c.Set("Content-Type", resp.Header.Get("Content-Type"))
	return c.Status(resp.StatusCode).Send(respBody)
}

// ProxyCities delegates city management to the identity platform cities
// API (Java AdminUserOpsController parity via mesh).
func (h *OperationsHandler) ProxyCities(c *fiber.Ctx) error {
	base := os.Getenv("IDENTITY_SERVICE_URL")
	if base == "" {
		base = "http://identity-service:8080"
	}
	path := "/api/v1/platform/cities"
	if c.Params("id") != "" {
		path += "/" + c.Params("id")
	}
	req, err := http.NewRequestWithContext(c.Context(), c.Method(), strings.TrimRight(base, "/")+path, bytes.NewReader(c.Body()))
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	req.Header.Set("Content-Type", "application/json")
	if authz := c.Get("Authorization"); authz != "" {
		req.Header.Set("Authorization", authz)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return c.Status(http.StatusBadGateway).JSON(fiber.Map{"error": err.Error()})
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	c.Set("Content-Type", resp.Header.Get("Content-Type"))
	return c.Status(resp.StatusCode).Send(body)
}
