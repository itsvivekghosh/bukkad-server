package growth

import (
	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"github.com/gofiber/fiber/v2"
)

type GrowthHandler struct {
	service service.AdminServiceInterface
}

func NewGrowthHandler(svc service.AdminServiceInterface) *GrowthHandler {
	return &GrowthHandler{service: svc}
}

func (h *GrowthHandler) RegisterRoutes(router fiber.Router) {
	growth := router.Group("/admin/growth")
	growth.Get("/fraud/summary", h.GetGrowthFraudSummary)
	growth.Get("/restaurants", h.GetGrowthRestaurants)
	growth.Get("/restaurants/top", h.GetTopGrowthRestaurants)
}

func (h *GrowthHandler) GetGrowthFraudSummary(c *fiber.Ctx) error {
	summary, err := h.service.GetGrowthFraudSummary(c.Context())
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(summary)
}

func (h *GrowthHandler) GetGrowthRestaurants(c *fiber.Ctx) error {
	filter := model.AdminGrowthFilter{
		Page:     c.QueryInt("page", 1),
		PageSize: c.QueryInt("page_size", 20),
	}
	restaurants, total, err := h.service.GetGrowthRestaurants(c.Context(), filter)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(fiber.Map{"data": restaurants, "total": total, "page": filter.Page, "size": filter.PageSize})
}

func (h *GrowthHandler) GetTopGrowthRestaurants(c *fiber.Ctx) error {
	limit := c.QueryInt("limit", 10)
	restaurants, err := h.service.GetTopGrowthRestaurants(c.Context(), limit)
	if err != nil {
		return pmiddleware.RespondError(c, 500, err)
	}
	return c.JSON(restaurants)
}
