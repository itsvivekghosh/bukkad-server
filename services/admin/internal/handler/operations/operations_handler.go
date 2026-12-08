package operations

import (
	"net/http"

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

	if err := h.service.RunSettlements(ctx); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Settlements started"})
}