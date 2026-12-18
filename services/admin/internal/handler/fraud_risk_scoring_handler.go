package handler

import (
	pmiddleware "github.com/bhukkad/platform/middleware"
	"net/http"

	"github.com/bhukkad/admin/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type FraudRiskScoringHandler struct {
	service service.AdminServiceInterface
}

func NewFraudRiskScoringHandler(svc service.AdminServiceInterface) *FraudRiskScoringHandler {
	return &FraudRiskScoringHandler{service: svc}
}

func (h *FraudRiskScoringHandler) RegisterRoutes(router fiber.Router) {
	fraud := router.Group("/fraud/risk")
	fraud.Get("/score", h.GetFraudScore)
	fraudAlias := router.Group("/fraud")
	fraudAlias.Get("/score", h.GetFraudScore)
}

func (h *FraudRiskScoringHandler) GetFraudScore(c *fiber.Ctx) error {
	userIDStr := c.Query("user_id")
	if userIDStr == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "user_id query parameter required"})
	}
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "invalid user_id"})
	}
	if h.service == nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "service unavailable"})
	}
	score, err := h.service.GetFraudScoreDetail(c.Context(), userID)
	if err != nil {
		return pmiddleware.RespondError(c, http.StatusInternalServerError, err)
	}
	factors := score.Factors
	if factors == nil {
		factors = []string{}
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"user_id":    userIDStr,
		"score":      score.Score,
		"risk_level": score.RiskLevel,
		"factors":    factors,
	})
}
