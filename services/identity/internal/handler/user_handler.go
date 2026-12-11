package handler

import (
	"github.com/bhukkad/identity/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) RegisterRoutes(router fiber.Router) {
	admin := router.Group("/internal/admin")
	admin.Get("/users", h.ListUsers)
	admin.Get("/users/:userId", h.GetUserByID)
	admin.Put("/users/:userId/verify", h.VerifyUser)
	admin.Put("/users/:userId/activate", h.ActivateUser)
	admin.Put("/users/:userId/deactivate", h.DeactivateUser)
	admin.Post("/users/:userId/erase", h.EraseUser)
}

func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	offset := c.QueryInt("offset", 0)
	limit := c.QueryInt("limit", 20)
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	users, total, err := h.userService.ListUsers(c.Context(), offset, limit)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"data":  users,
		"total": total,
		"page":  offset / limit,
		"size":  limit,
	})
}

func (h *UserHandler) GetUserByID(c *fiber.Ctx) error {
	userID := c.Params("userId")
	user, err := h.userService.GetUserByID(c.Context(), userID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "user not found"})
	}
	return c.JSON(user)
}

func (h *UserHandler) VerifyUser(c *fiber.Ctx) error {
	userID := c.Params("userId")
	if err := h.userService.VerifyUser(c.Context(), userID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "user verified"})
}

func (h *UserHandler) ActivateUser(c *fiber.Ctx) error {
	userID := c.Params("userId")
	if err := h.userService.ActivateUser(c.Context(), userID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "user activated"})
}

func (h *UserHandler) DeactivateUser(c *fiber.Ctx) error {
	userID := c.Params("userId")
	if err := h.userService.DeactivateUser(c.Context(), userID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "user deactivated"})
}

func (h *UserHandler) EraseUser(c *fiber.Ctx) error {
	userID, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid user ID"})
	}
	if err := h.userService.EraseUserData(c.Context(), userID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"message": "user erased"})
}