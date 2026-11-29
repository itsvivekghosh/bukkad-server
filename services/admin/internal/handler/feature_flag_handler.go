package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"com.bhukkad/admin/internal/service"
)

// FeatureFlagHandler exposes feature flag admin endpoints.
type FeatureFlagHandler struct {
	service *service.FeatureFlagService
}

// NewFeatureFlagHandler creates a FeatureFlag handler.
func NewFeatureFlagHandler(s *service.FeatureFlagService) *FeatureFlagHandler {
	return &FeatureFlagHandler{service: s}
}

// Set handles POST /api/v1/admin/feature-flags.
func (h *FeatureFlagHandler) Set(c *fiber.Ctx) error {
	var req struct {
		Key     string `json:"key"`
		Enabled bool   `json:"enabled"`
		Rollout int    `json:"rollout"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "INVALID_BODY", "message": err.Error()})
	}
	h.service.Set(req.Key, req.Enabled)
	if req.Rollout > 0 {
		h.service.SetRollout(req.Key, req.Rollout)
	}
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{
		"key":     req.Key,
		"enabled": h.service.IsEnabled(req.Key, 0),
		"rollout": req.Rollout,
	}})
}

// List handles GET /api/v1/admin/feature-flags.
func (h *FeatureFlagHandler) List(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"success": true, "data": h.service.List()})
}

// IsEnabled handles GET /api/v1/admin/feature-flags/:key/enabled.
func (h *FeatureFlagHandler) IsEnabled(c *fiber.Ctx) error {
	bucket, _ := strconv.Atoi(c.Query("bucket", "0"))
	return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"enabled": h.service.IsEnabled(c.Params("key"), bucket)}})
}