package controller

import (
	"strconv"

	"github.com/bhukkad/commerce/internal/modules/user/dto"
	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/bhukkad/commerce/pkg/response"
	"github.com/bhukkad/commerce/pkg/validator"
	"github.com/gofiber/fiber/v2"
)

// Login authenticates a user.
func (h *UserController) Login(c *fiber.Ctx) error {
	var req dto.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.Login(c.UserContext(), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// RefreshToken refreshes access token.
func (h *UserController) RefreshToken(c *fiber.Ctx) error {
	var req struct {
		RefreshToken string `json:"refresh_token" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	resp, err := h.svc.RefreshToken(c.UserContext(), req.RefreshToken)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// ChangePassword changes user password.
func (h *UserController) ChangePassword(c *fiber.Ctx) error {
	userID, err := strconv.ParseUint(c.Locals("user_id").(string), 10, 64)
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid user ID", nil)
	}

	var req dto.ChangePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	if err := h.svc.ChangePassword(c.UserContext(), userID, &req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, fiber.Map{"message": "password changed"})
}

// RequestPasswordReset requests password reset.
func (h *UserController) RequestPasswordReset(c *fiber.Ctx) error {
	var req struct {
		Email string `json:"email" validate:"required,email"`
	}
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	if err := h.svc.RequestPasswordReset(c.UserContext(), req.Email); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, fiber.Map{"message": "if email exists, reset link sent"})
}

// ResetPassword resets user password.
func (h *UserController) ResetPassword(c *fiber.Ctx) error {
	var req struct {
		Token       string `json:"token" validate:"required"`
		NewPassword string `json:"new_password" validate:"required,min=8"`
	}
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	if err := h.svc.ResetPassword(c.UserContext(), req.Token, req.NewPassword); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, fiber.Map{"message": "password reset"})
}

// VerifyEmail verifies user email.
func (h *UserController) VerifyEmail(c *fiber.Ctx) error {
	var req struct {
		Token string `json:"token" validate:"required"`
	}
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	// TODO: Validate token and get user ID
	return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "not implemented", nil)
}