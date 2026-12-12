package fraud

import (
	"context"
	"net/http"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type FraudHandler struct {
	service *service.AdminService
	tracer  interface {
		StartSpan(context.Context, string) (interface{}, interface{ End() })
	}
}

func NewFraudHandler(svc *service.AdminService, tracer interface {
	StartSpan(context.Context, string) (interface{}, interface{ End() })
}) *FraudHandler {
	return &FraudHandler{
		service: svc,
		tracer:  tracer,
	}
}

func (h *FraudHandler) startSpan(ctx context.Context, name string) (context.Context, interface{ End() }) {
	return ctx, nil
}

func (h *FraudHandler) RegisterRoutes(router fiber.Router) {
	fraud := router.Group("/admin/fraud")
	fraud.Get("/", h.GetFraudData)
	fraud.Post("/", h.CreateFraudAlert)
	fraud.Get("/summary", h.GetGrowthFraudSummary)
	fraud.Get("/events", h.GetFraudEvents)
	fraud.Get("/dashboard", h.GetFraudDashboard)
	fraud.Get("/review-queue", h.GetReviewQueue)
	fraud.Get("/pending", h.GetReviewQueue)
	fraud.Post("/review-queue/:eventId/action", h.ReviewFraudEvent)
	fraud.Get("/stats", h.GetFraudStats)
}

func (h *FraudHandler) GetFraudData(c *fiber.Ctx) error {
	ctx := c.Context()

	fraud, err := h.service.GetFraudSummary(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fraud)
}

func (h *FraudHandler) CreateFraudAlert(c *fiber.Ctx) error {
	var req model.FraudAlertRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx := c.Context()

	alert, err := h.service.CreateFraudAlert(ctx, &req)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusCreated).JSON(alert)
}

func (h *FraudHandler) GetGrowthFraudSummary(c *fiber.Ctx) error {
	ctx := c.Context()

	summary, err := h.service.GetGrowthFraudSummary(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(summary)
}

func (h *FraudHandler) GetFraudEvents(c *fiber.Ctx) error {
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

func (h *FraudHandler) GetFraudDashboard(c *fiber.Ctx) error {
	ctx := c.Context()

	dashboard, err := h.service.GetFraudDashboard(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(dashboard)
}

func (h *FraudHandler) GetFraudStats(c *fiber.Ctx) error {
	ctx := c.UserContext()
	stats, err := h.service.GetFraudStats(ctx)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(stats)
}

func (h *FraudHandler) GetReviewQueue(c *fiber.Ctx) error {
	ctx := c.UserContext()

	queue, _, err := h.service.GetFraudReviewQueue(ctx, model.AdminFraudReviewQueueFilter{
		Page:     c.QueryInt("page", 1),
		PageSize: c.QueryInt("page_size", 20),
	})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(queue)
}

func (h *FraudHandler) ReviewFraudEvent(c *fiber.Ctx) error {
	eventID, err := uuid.Parse(c.Params("eventId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid event ID"})
	}

	var req struct {
		Action string `json:"action" binding:"required"`
		Reason string `json:"reason"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx := c.UserContext()
	adminIDStr, ok := c.Locals("user_id").(string)
	var adminID uuid.UUID
	if ok && adminIDStr != "" {
		adminID, _ = uuid.Parse(adminIDStr)
	}

	err = h.service.ReviewFraudEvent(ctx, adminID, eventID, req.Action, req.Reason)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Fraud event reviewed"})
}
