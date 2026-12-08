package controller

import (
	"strconv"

	"github.com/bhukkad/commerce/internal/modules/user/dto"
	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/bhukkad/commerce/pkg/response"
	"github.com/bhukkad/commerce/pkg/validator"
	"github.com/gofiber/fiber/v2"
)

// CreateUser creates a new user.
func (h *UserController) CreateUser(c *fiber.Ctx) error {
	var req dto.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.CreateUser(c.UserContext(), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Created(c, resp)
}

// GetUser retrieves a user by ID.
func (h *UserController) GetUser(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid user ID", nil)
	}

	resp, err := h.svc.GetUser(c.UserContext(), id)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// ListUsers lists users with filtering and pagination.
func (h *UserController) ListUsers(c *fiber.Ctx) error {
	var filter dto.UserFilter
	if err := c.QueryParser(&filter); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid query parameters", nil)
	}

	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Size < 1 || filter.Size > 100 {
		filter.Size = 20
	}

	users, pageResp, err := h.svc.ListUsers(c.UserContext(), filter)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Paginated(c, users, filter.Page, filter.Size, pageResp.Total)
}

// UpdateUser updates a user.
func (h *UserController) UpdateUser(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid user ID", nil)
	}

	var req dto.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.UpdateUser(c.UserContext(), id, &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// DeleteUser deletes a user.
func (h *UserController) DeleteUser(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid user ID", nil)
	}

	if err := h.svc.DeleteUser(c.UserContext(), id); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.NoContent(c)
}