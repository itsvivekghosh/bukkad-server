package review

import (
	"context"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"net/http"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type ReviewHandler struct {
	service service.AdminServiceInterface
	tracer  interface {
		StartSpan(context.Context, string) (interface{}, interface{ End() })
	}
}

func NewReviewHandler(svc service.AdminServiceInterface, tracer interface {
	StartSpan(context.Context, string) (interface{}, interface{ End() })
}) *ReviewHandler {
	return &ReviewHandler{
		service: svc,
		tracer:  tracer,
	}
}

func (h *ReviewHandler) startSpan(ctx context.Context, name string) (context.Context, interface{ End() }) {
	return ctx, nil
}

func (h *ReviewHandler) RegisterRoutes(router fiber.Router) {
	review := router.Group("/admin/fraud/review-queue")
	review.Get("", h.GetReviewQueue)
	review.Post("/:eventId/action", h.ReviewFraudEvent)
	router.Get("/admin/reviews/moderation", h.GetReviewQueue)
}

func (h *ReviewHandler) GetReviewQueue(c *fiber.Ctx) error {
	ctx := c.Context()

	queue, _, err := h.service.GetFraudReviewQueue(ctx, model.AdminFraudReviewQueueFilter{
		Page:     c.QueryInt("page", 1),
		PageSize: c.QueryInt("page_size", 20),
	})
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	if queue == nil {
		queue = []*model.FraudReviewQueueItem{}
	}
	return c.Status(http.StatusOK).JSON(queue)
}

func (h *ReviewHandler) ReviewFraudEvent(c *fiber.Ctx) error {
	eventID, err := uuid.Parse(c.Params("eventId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid event ID"})
	}

	var req struct {
		Action string `json:"action" binding:"required"`
		Reason string `json:"reason"`
	}
	if err := c.BodyParser(&req); err != nil {
		return pmiddleware.RespondError(c, http.StatusBadRequest, err)
	}

	ctx := c.UserContext()

	err = h.service.ReviewFraudEvent(ctx, uuid.Nil, eventID, req.Action, req.Reason)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Fraud event reviewed"})
}
