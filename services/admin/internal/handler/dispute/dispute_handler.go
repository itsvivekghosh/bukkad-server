package dispute

import (
	"net/http"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type DisputeHandler struct {
	service *service.AdminService
}

func NewDisputeHandler(svc *service.AdminService) *DisputeHandler {
	return &DisputeHandler{service: svc}
}

func (h *DisputeHandler) RegisterRoutes(router fiber.Router) {
	disputes := router.Group("/admin/disputes")
	
	disputes.Get("", h.ListDisputes)
	disputes.Post("", h.CreateDispute)
	disputes.Get("/:id", h.GetDispute)
	disputes.Put("/:id/resolve", h.ResolveDispute)
}

func (h *DisputeHandler) ListDisputes(c *fiber.Ctx) error {
	var filter model.DisputeFilter
	if err := c.QueryParser(&filter); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx := c.Context()

	disputes, total, err := h.service.GetDisputes(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  disputes,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *DisputeHandler) CreateDispute(c *fiber.Ctx) error {
	var req model.DisputeRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx := c.Context()

	dispute, err := h.service.CreateDispute(ctx, &req)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusCreated).JSON(dispute)
}

func (h *DisputeHandler) GetDispute(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid dispute ID"})
	}

	ctx := c.Context()

	dispute, err := h.service.GetDispute(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if dispute == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Dispute not found"})
	}

	return c.Status(http.StatusOK).JSON(dispute)
}

func (h *DisputeHandler) ResolveDispute(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid dispute ID"})
	}

	var req model.DisputeResolveRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx := c.Context()

	if err := h.service.ResolveDisputeWithID(ctx, id, &req); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	dispute, err := h.service.GetDispute(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(dispute)
}