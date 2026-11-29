package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"com.bhukkad/catalog/internal/service"
)

// PromoBannerHandler exposes promo banner endpoints.
type PromoBannerHandler struct {
	promoBannerService *service.PromoBannerService
}

// NewPromoBannerHandler creates a new PromoBannerHandler.
func NewPromoBannerHandler(promoBannerService *service.PromoBannerService) *PromoBannerHandler {
	return &PromoBannerHandler{promoBannerService: promoBannerService}
}

// Create handles POST /api/v1/promo-banners.
func (h *PromoBannerHandler) Create(c *fiber.Ctx) error {
	var req service.CreatePromoBannerRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}
	pb, err := h.promoBannerService.Create(c.Context(), &req)
	if err != nil {
		return writeError(c, 400, "CREATE_FAILED", err.Error())
	}
	return c.Status(201).JSON(fiber.Map{"success": true, "data": pb})
}

// GetByID handles GET /api/v1/promo-banners/:id.
func (h *PromoBannerHandler) GetByID(c *fiber.Ctx) error {
	id, _ := strconv.ParseInt(c.Params("id"), 10, 64)
	pb, err := h.promoBannerService.GetByID(c.Context(), id)
	if err != nil {
		return writeError(c, 404, "NOT_FOUND", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": pb})
}

// ListActive handles GET /api/v1/promo-banners/active.
func (h *PromoBannerHandler) ListActive(c *fiber.Ctx) error {
	offset, _ := strconv.Atoi(c.Query("offset", "0"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	list, err := h.promoBannerService.ListActive(c.Context(), offset, limit)
	if err != nil {
		return writeError(c, 400, "LIST_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": list})
}

// Update handles PUT /api/v1/promo-banners/:id.
func (h *PromoBannerHandler) Update(c *fiber.Ctx) error {
	id, _ := strconv.ParseInt(c.Params("id"), 10, 64)
	var req service.UpdatePromoBannerRequest
	if err := c.BodyParser(&req); err != nil {
		return writeError(c, 400, "INVALID_BODY", err.Error())
	}
	pb, err := h.promoBannerService.Update(c.Context(), id, &req)
	if err != nil {
		return writeError(c, 400, "UPDATE_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "data": pb})
}

// Delete handles DELETE /api/v1/promo-banners/:id.
func (h *PromoBannerHandler) Delete(c *fiber.Ctx) error {
	id, _ := strconv.ParseInt(c.Params("id"), 10, 64)
	if err := h.promoBannerService.Delete(c.Context(), id); err != nil {
		return writeError(c, 400, "DELETE_FAILED", err.Error())
	}
	return c.JSON(fiber.Map{"success": true, "message": "promo banner deleted"})
}