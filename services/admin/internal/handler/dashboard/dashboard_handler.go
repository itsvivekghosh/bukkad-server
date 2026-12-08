package dashboard

import (
	"net/http"

	"github.com/bhukkad/admin/internal/service"
	"github.com/gofiber/fiber/v2"
)

type DashboardHandler struct {
	service *service.AdminService
}

func NewDashboardHandler(svc *service.AdminService) *DashboardHandler {
	return &DashboardHandler{
		service: svc,
	}
}

func (h *DashboardHandler) RegisterRoutes(router fiber.Router) {
	dashboard := router.Group("/admin/dashboard")
	dashboard.Get("/", h.GetDashboard)
	dashboard.Get("/fraud", h.GetFraudDashboard)
	dashboard.Get("/operations", h.GetOperationsDashboard)
	dashboard.Get("/health", h.GetSystemHealth)
	dashboard.Get("/health/summary", h.GetSystemHealthSummary)
}

func (h *DashboardHandler) GetDashboard(c *fiber.Ctx) error {
	ctx := c.Context()

	dashboard, err := h.service.GetDashboard(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(dashboard)
}

func (h *DashboardHandler) GetFraudDashboard(c *fiber.Ctx) error {
	ctx := c.Context()

	dashboard, err := h.service.GetFraudDashboard(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(dashboard)
}

func (h *DashboardHandler) GetOperationsDashboard(c *fiber.Ctx) error {
	ctx := c.Context()

	dashboard, err := h.service.GetOperationsDashboard(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(dashboard)
}

func (h *DashboardHandler) GetSystemHealth(c *fiber.Ctx) error {
	ctx := c.Context()

	health, err := h.service.GetSystemHealth(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(health)
}

func (h *DashboardHandler) GetSystemHealthSummary(c *fiber.Ctx) error {
	ctx := c.Context()

	summary, err := h.service.GetSystemHealthSummary(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(summary)
}