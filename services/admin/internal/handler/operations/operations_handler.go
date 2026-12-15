package operations

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	platformhttp "github.com/bhukkad/platform/http"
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
	router.Put("/admin/reviews/:id/moderate", h.ModerateReview)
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
	if events == nil {
		events = []*model.FraudEvent{}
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
	if h := platformhttp.ServiceAuthHeader("COMMERCE_SERVICE_TOKEN", c.Get("Authorization")); h != "" {
		createReq.Header.Set("Authorization", h)
		if fp := c.Get("X-Device-Fingerprint"); fp != "" {
			createReq.Header.Set("X-Device-Fingerprint", fp)
		}
	}
	createRespBody, createStatus, createHeader, err := platformhttp.DoBounded(ctx, createReq, 10*time.Second, 1<<20)
	if err != nil {
		return c.Status(http.StatusBadGateway).JSON(fiber.Map{"error": "settlement service unavailable"})
	}
	if createStatus >= 300 {
		c.Set("Content-Type", createHeader.Get("Content-Type"))
		return c.Status(createStatus).Send(createRespBody)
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
	if h := platformhttp.ServiceAuthHeader("COMMERCE_SERVICE_TOKEN", c.Get("Authorization")); h != "" {
		processReq.Header.Set("Authorization", h)
		if fp := c.Get("X-Device-Fingerprint"); fp != "" {
			processReq.Header.Set("X-Device-Fingerprint", fp)
		}
	}
	processBody, processStatus, processHeader, err := platformhttp.DoBounded(ctx, processReq, 30*time.Second, 1<<20)
	if err != nil {
		return c.Status(http.StatusBadGateway).JSON(fiber.Map{"error": "settlement service unavailable"})
	}
	c.Set("Content-Type", processHeader.Get("Content-Type"))
	return c.Status(processStatus).Send(processBody)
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
	if h := platformhttp.ServiceAuthHeader("ENGAGEMENT_SERVICE_TOKEN", c.Get("Authorization")); h != "" {
		req.Header.Set("Authorization", h)
		if fp := c.Get("X-Device-Fingerprint"); fp != "" {
			req.Header.Set("X-Device-Fingerprint", fp)
		}
	}
	respBody, status, header, err := platformhttp.DoBounded(c.Context(), req, 10*time.Second, 1<<20)
	if err != nil {
		return c.Status(http.StatusBadGateway).JSON(fiber.Map{"error": "engagement service unavailable"})
	}
	c.Set("Content-Type", header.Get("Content-Type"))
	return c.Status(status).Send(respBody)
}

// ProxyCities delegates city management to the identity platform cities
// API (Java AdminUserOpsController parity via mesh).
// ModerateReview proxies PUT /admin/reviews/:id/moderate to the catalog
// service, which owns review moderation (PUT /api/v1/admin/reviews/:id/moderate).
// The admin service previously 404'd this route, breaking the moderation
// workflow for any client calling the admin API.
func (h *OperationsHandler) ModerateReview(c *fiber.Ctx) error {
	base := os.Getenv("CATALOG_SERVICE_URL")
	if base == "" {
		base = "http://catalog-service:8080"
	}
	path := "/api/v1/admin/reviews/" + c.Params("id") + "/moderate"
	if q := c.Context().URI().QueryString(); len(q) > 0 {
		path += "?" + string(q)
	}
	req, err := http.NewRequestWithContext(c.Context(), http.MethodPut, strings.TrimRight(base, "/")+path, bytes.NewReader(c.Body()))
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	req.Header.Set("Content-Type", "application/json")
	if h := platformhttp.ServiceAuthHeader("CATALOG_SERVICE_TOKEN", c.Get("Authorization")); h != "" {
		req.Header.Set("Authorization", h)
		if fp := c.Get("X-Device-Fingerprint"); fp != "" {
			req.Header.Set("X-Device-Fingerprint", fp)
		}
	}
	body, status, header, err := platformhttp.DoBounded(c.Context(), req, 10*time.Second, 1<<20)
	if err != nil {
		return c.Status(http.StatusBadGateway).JSON(fiber.Map{"error": "catalog service unavailable"})
	}
	c.Set("Content-Type", header.Get("Content-Type"))
	return c.Status(status).Send(body)
}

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
	if h := platformhttp.ServiceAuthHeader("IDENTITY_SERVICE_TOKEN", c.Get("Authorization")); h != "" {
		req.Header.Set("Authorization", h)
		if fp := c.Get("X-Device-Fingerprint"); fp != "" {
			req.Header.Set("X-Device-Fingerprint", fp)
		}
	}
	body, status, header, err := platformhttp.DoBounded(c.Context(), req, 10*time.Second, 1<<20)
	if err != nil {
		return c.Status(http.StatusBadGateway).JSON(fiber.Map{"error": "identity service unavailable"})
	}
	c.Set("Content-Type", header.Get("Content-Type"))
	return c.Status(status).Send(body)
}
