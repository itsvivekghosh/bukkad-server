package user

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/bhukkad/admin/internal/model"
	"github.com/bhukkad/admin/internal/service"
	"github.com/bhukkad/platform/audit"
	"github.com/bhukkad/platform/cache"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type UserHandler struct {
	svc         *service.AdminService
	cache       *cache.MultiLevelCache
	auditLogger *audit.Logger
	tracer      interface {
		StartSpan(context.Context, string) (interface{}, interface{ End() })
	}
}

func NewUserHandler(svc *service.AdminService, cache *cache.MultiLevelCache, tracer interface {
	StartSpan(context.Context, string) (interface{}, interface{ End() })
}) *UserHandler {
	return &UserHandler{
		svc:         svc,
		cache:       cache,
		auditLogger: audit.NewLogger(),
		tracer:      tracer,
	}
}

func (h *UserHandler) startSpan(ctx context.Context, name string) (context.Context, interface{ End() }) {
	return ctx, nil
}

func (h *UserHandler) RegisterRoutes(router fiber.Router) {
	adminUsers := router.Group("/admin/users")
	adminUsers.Post("", h.CreateAdminUser)
	adminUsers.Get("", h.ListAdminUsers)
	adminUsers.Get("/:id", h.GetAdminUser)
	adminUsers.Put("/:id", h.UpdateAdminUser)
	adminUsers.Delete("/:id", h.DeleteAdminUser)
	adminUsers.Put("/:id/activate", h.ActivateUser)
	adminUsers.Put("/:id/deactivate", h.DeactivateUser)
	adminUsers.Post("/:id/erase", h.EraseUser)
	owners := router.Group("/admin/owners")
	owners.Put("/:userId/verify", h.VerifyOwner)
	agents := router.Group("/admin/agents")
	agents.Put("/:userId/verify", h.VerifyAgent)
}

func (h *UserHandler) CreateAdminUser(c *fiber.Ctx) error {
	var req struct {
		Email       string   `json:"email" binding:"required,email"`
		Username    string   `json:"username" binding:"required"`
		Password    string   `json:"password" binding:"required,min=8"`
		FirstName   string   `json:"first_name" binding:"required"`
		LastName    string   `json:"last_name" binding:"required"`
		Role        string   `json:"role" binding:"required"`
		Permissions []string `json:"permissions"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx := c.Context()

	user, err := h.svc.CreateAdminUser(ctx, req.Email, req.Username, req.Password, req.FirstName, req.LastName, req.Role, req.Permissions)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	h.auditLogger.Log(ctx, "admin_user_created", user.ID.String(), map[string]interface{}{"email": req.Email, "role": req.Role, "ip": c.IP()})
	return c.Status(http.StatusCreated).JSON(user)
}

func (h *UserHandler) ListAdminUsers(c *fiber.Ctx) error {
	var filter model.AdminUserFilter
	if v := c.Query("role"); v != "" {
		filter.Role = &v
	}
	if v := c.Query("is_active"); v != "" {
		active := v == "true"
		filter.IsActive = &active
	}
	filter.Query = c.Query("q")
	filter.Page = queryInt(c, "page", 1)
	filter.PageSize = queryInt(c, "page_size", 20)

	ctx := c.Context()

	users, total, err := h.svc.ListAdminUsers(ctx, filter)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"data":  users,
		"total": total,
		"page":  filter.Page,
		"size":  filter.PageSize,
	})
}

func (h *UserHandler) GetAdminUser(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	ctx := c.Context()

	user, err := h.svc.GetAdminUserByID(ctx, id)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if user == nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "User not found"})
	}

	return c.Status(http.StatusOK).JSON(user)
}

func (h *UserHandler) UpdateAdminUser(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	var req struct {
		Email       string   `json:"email"`
		Username    string   `json:"username"`
		FirstName   string   `json:"first_name"`
		LastName    string   `json:"last_name"`
		Role        string   `json:"role"`
		Permissions []string `json:"permissions"`
		IsActive    *bool    `json:"is_active"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	ctx := c.Context()

	user := &model.AdminUser{
		ID:          id,
		Email:       req.Email,
		Username:    req.Username,
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		Role:        req.Role,
		Permissions: req.Permissions,
	}

	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}

	err = h.svc.UpdateAdminUser(ctx, user)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	h.auditLogger.Log(ctx, "admin_user_updated", id.String(), map[string]interface{}{"role": req.Role, "ip": c.IP()})
	return c.Status(http.StatusOK).JSON(user)
}

func (h *UserHandler) DeleteAdminUser(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	ctx := c.Context()

	if err := h.svc.DeleteAdminUser(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	h.auditLogger.Log(ctx, "admin_user_deleted", id.String(), map[string]interface{}{"ip": c.IP()})
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "User deleted"})
}

func (h *UserHandler) ActivateUser(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	ctx := c.Context()

	if err := h.svc.ActivateUser(ctx, id); err != nil {
		var se *service.StatusError
		if errors.As(err, &se) && (se.Code == 429 || se.Code == 404) {
			return c.Status(se.Code).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "User activated"})
}

func (h *UserHandler) DeactivateUser(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	ctx := c.Context()

	if err := h.svc.DeactivateUser(ctx, id); err != nil {
		var se *service.StatusError
		if errors.As(err, &se) && (se.Code == 429 || se.Code == 404) {
			return c.Status(se.Code).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "User deactivated"})
}

func (h *UserHandler) EraseUser(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}

	ctx := c.Context()

	if err := h.svc.EraseUser(ctx, id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "User erased"})
}

func (h *UserHandler) VerifyOwner(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}
	if err := h.svc.VerifyOwner(c.Context(), id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Restaurant owner verified"})
}

func (h *UserHandler) VerifyAgent(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("userId"))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid user ID"})
	}
	if err := h.svc.VerifyAgent(c.Context(), id); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Delivery agent verified"})
}

func queryInt(c *fiber.Ctx, key string, fallback int) int {
	val := c.Query(key)
	if val == "" {
		return fallback
	}
	valInt, err := strconv.Atoi(val)
	if err != nil {
		return fallback
	}
	return valInt
}
