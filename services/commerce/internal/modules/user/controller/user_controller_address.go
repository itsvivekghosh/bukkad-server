package controller

import (
	"strconv"

	"github.com/bhukkad/commerce/internal/modules/user/dto"
	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/bhukkad/commerce/pkg/response"
	"github.com/bhukkad/commerce/pkg/validator"
	"github.com/gofiber/fiber/v2"
)

// CreateAddress creates a user address.
func (h *UserController) CreateAddress(c *fiber.Ctx) error {
	userID, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid user ID", nil)
	}

	var req dto.CreateUserAddressRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}
	req.UserID = userID

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.CreateAddress(c.UserContext(), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Created(c, resp)
}

// GetAddresses retrieves all addresses for a user.
func (h *UserController) GetAddresses(c *fiber.Ctx) error {
	userID, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid user ID", nil)
	}

	addresses, err := h.svc.GetAddresses(c.UserContext(), userID)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, addresses)
}

// GetAddress retrieves a user address.
func (h *UserController) GetAddress(c *fiber.Ctx) error {
	addressID, err := strconv.ParseUint(c.Params("addressId"), 10, 64)
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid address ID", nil)
	}

	resp, err := h.svc.GetAddress(c.UserContext(), addressID)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// UpdateAddress updates a user address.
func (h *UserController) UpdateAddress(c *fiber.Ctx) error {
	addressID, err := strconv.ParseUint(c.Params("addressId"), 10, 64)
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid address ID", nil)
	}

	var req dto.UpdateUserAddressRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.UpdateAddress(c.UserContext(), addressID, &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// DeleteAddress deletes a user address.
func (h *UserController) DeleteAddress(c *fiber.Ctx) error {
	addressID, err := strconv.ParseUint(c.Params("addressId"), 10, 64)
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid address ID", nil)
	}

	if err := h.svc.DeleteAddress(c.UserContext(), addressID); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.NoContent(c)
}

// SetDefaultAddress sets an address as default.
func (h *UserController) SetDefaultAddress(c *fiber.Ctx) error {
	userID, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid user ID", nil)
	}

	addressID, err := strconv.ParseUint(c.Params("addressId"), 10, 64)
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid address ID", nil)
	}

	if err := h.svc.SetDefaultAddress(c.UserContext(), userID, addressID); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, fiber.Map{"message": "default address set"})
}