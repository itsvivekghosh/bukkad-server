package controller

import (
	"github.com/bhukkad/commerce/internal/modules/order/dto"
	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/bhukkad/commerce/pkg/response"
	"github.com/bhukkad/commerce/pkg/validator"
	"github.com/gofiber/fiber/v2"
)

// CreateGroupOrderMember creates a new group order member.
func (h *GroupOrderController) CreateGroupOrderMember(c *fiber.Ctx) error {
	groupOrderID, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid group order ID", nil)
	}

	var req dto.GroupOrderMemberCreateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}
	req.GroupOrderID = int64(groupOrderID)

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.CreateGroupOrderMember(c.UserContext(), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Created(c, resp)
}

// GetGroupOrderMembers retrieves group order members.
func (h *GroupOrderController) GetGroupOrderMembers(c *fiber.Ctx) error {
	groupOrderID, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid group order ID", nil)
	}

	members, err := h.svc.GetGroupOrderMembersByGroupID(c.UserContext(), int64(groupOrderID))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, members)
}

// GetGroupOrderMember retrieves a group order member by ID.
func (h *GroupOrderController) GetGroupOrderMember(c *fiber.Ctx) error {
	memberID, err := ParseUintParam(c, "memberId")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid member ID", nil)
	}

	resp, err := h.svc.GetGroupOrderMember(c.UserContext(), int64(memberID))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// UpdateGroupOrderMember updates a group order member.
func (h *GroupOrderController) UpdateGroupOrderMember(c *fiber.Ctx) error {
	memberID, err := ParseUintParam(c, "memberId")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid member ID", nil)
	}

	var req dto.GroupOrderMemberUpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.UpdateGroupOrderMember(c.UserContext(), int64(memberID), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// DeleteGroupOrderMember deletes a group order member.
func (h *GroupOrderController) DeleteGroupOrderMember(c *fiber.Ctx) error {
	memberID, err := ParseUintParam(c, "memberId")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid member ID", nil)
	}

	if err := h.svc.DeleteGroupOrderMember(c.UserContext(), int64(memberID)); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.NoContent(c)
}
