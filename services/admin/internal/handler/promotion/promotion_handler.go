package promotion

import (
	"net/http"
	"time"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type PromotionHandler struct {
	service *service.AdminService
}

func NewPromotionHandler(svc *service.AdminService) *PromotionHandler {
	return &PromotionHandler{service: svc}
}

func (h *PromotionHandler) RegisterRoutes(router fiber.Router) {
	promo := router.Group("/admin/promotions")
	promo.Get("", h.ListPromotions)
	promo.Post("", h.CreatePromotion)
	promo.Get("/:id", h.GetPromotion)
	promo.Put("/:id", h.UpdatePromotion)
	promo.Delete("/:id", h.DeletePromotion)
	promo.Put("/:id/status", h.SetPromotionStatus)
	promo.Get("/:id/analytics", h.GetPromotionAnalytics)
}

func (h *PromotionHandler) ListPromotions(c *fiber.Ctx) error {
	status := c.Query("status")
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)

	ctx := c.Context()

	promos, total, err := h.service.ListPromotions(ctx, page, pageSize, status)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  promos,
		"total": total,
		"page":  page,
		"size":  pageSize,
	})
}

func (h *PromotionHandler) CreatePromotion(c *fiber.Ctx) error {
	var req model.PromotionRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx := c.Context()

	promo := &model.Promotion{
		ID:          uuid.New(),
		Name:        req.Name,
		Description: req.Description,
		Type:        req.Type,
		Value:       req.Value,
		MinOrder:    req.MinOrder,
		MaxDiscount: req.MaxDiscount,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
		Status:      "draft",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := h.service.CreatePromotion(ctx, promo); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(promo)
}

func (h *PromotionHandler) GetPromotion(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid promotion ID"})
	}

	ctx := c.Context()

	promo, err := h.service.GetPromotion(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if promo == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Promotion not found"})
	}

	return c.Status(http.StatusOK).JSON(promo)
}

func (h *PromotionHandler) UpdatePromotion(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid promotion ID"})
	}

	var req model.PromotionRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx := c.Context()

	promo := &model.Promotion{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
		Type:        req.Type,
		Value:       req.Value,
		MinOrder:    req.MinOrder,
		MaxDiscount: req.MaxDiscount,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
		Status:      "active",
		UpdatedAt:   time.Now(),
	}

	if err := h.service.UpdatePromotion(ctx, promo); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(promo)
}

func (h *PromotionHandler) DeletePromotion(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid promotion ID"})
	}

	ctx := c.Context()

	if err := h.service.DeletePromotion(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Promotion deleted"})
}

func (h *PromotionHandler) SetPromotionStatus(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid promotion ID"})
	}

	var req struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx := c.Context()

	if err := h.service.SetPromotionStatus(ctx, id, req.Status); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Promotion status updated"})
}

func (h *PromotionHandler) GetPromotionAnalytics(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid promotion ID"})
	}

	ctx := c.Context()

	analytics, err := h.service.GetPromotionAnalytics(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(analytics)
}
