package handler

import (
	"github.com/bhukkad/identity/internal/service"
	pmiddleware "github.com/bhukkad/platform/middleware"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type MembershipHandler struct {
	platformService service.PlatformServiceInterface
}

func NewMembershipHandler(platformService service.PlatformServiceInterface) *MembershipHandler {
	return &MembershipHandler{platformService: platformService}
}

func (h *MembershipHandler) RegisterRoutes(router fiber.Router) {
	membership := router.Group("/membership")
	membership.Get("/plans", h.GetMembershipPlans)
	home := router.Group("/home")
	home.Get("/membership-plans", h.GetMembershipPlans)
}

func (h *MembershipHandler) GetMembershipPlans(c *fiber.Ctx) error {
	plans, err := h.platformService.GetMembershipPlans(c.Context())
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusInternalServerError, err)
	}
	return c.JSON(fiber.Map{"plans": plans})
}

// SubscribeMembership handles POST /customers/membership/subscribe.
func (h *MembershipHandler) SubscribeMembership(c *fiber.Ctx) error {
	userIDStr, ok := c.Locals("user_id").(string)
	if !ok || userIDStr == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthenticated"})
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}
	var req struct {
		PlanID string `json:"plan_id"`
	}
	if err := c.BodyParser(&req); err != nil || req.PlanID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "plan_id required"})
	}
	sub, err := h.platformService.SubscribeMembership(c.Context(), userID, req.PlanID)
	if err != nil {
		return pmiddleware.RespondError(c, fiber.StatusBadRequest, err)
	}
	return c.Status(fiber.StatusCreated).JSON(sub)
}
