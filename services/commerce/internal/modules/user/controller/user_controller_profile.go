package controller

import (
	"strconv"

	"github.com/bhukkad/commerce/internal/modules/user/dto"
	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/bhukkad/commerce/pkg/response"
	"github.com/bhukkad/commerce/pkg/validator"
	"github.com/gofiber/fiber/v2"
)

// CreateProfile creates a user profile.
func (h *UserController) CreateProfile(c *fiber.Ctx) error {
	userID, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid user ID", nil)
	}

	var req dto.CreateUserProfileRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}
	req.UserID = userID

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.CreateProfile(c.UserContext(), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Created(c, resp)
}

// GetProfile retrieves a user profile.
func (h *UserController) GetProfile(c *fiber.Ctx) error {
	userID, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid user ID", nil)
	}

	resp, err := h.svc.GetProfile(c.UserContext(), userID)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// UpdateProfile updates a user profile.
func (h *UserController) UpdateProfile(c *fiber.Ctx) error {
	userID, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid user ID", nil)
	}

	var req dto.UpdateUserProfileRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.UpdateProfile(c.UserContext(), userID, &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// DeleteProfile deletes a user profile.
func (h *UserController) DeleteProfile(c *fiber.Ctx) error {
	userID, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid user ID", nil)
	}

	if err := h.svc.DeleteProfile(c.UserContext(), userID); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.NoContent(c)
}