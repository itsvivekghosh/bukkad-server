package controller

import (

	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/bhukkad/commerce/pkg/response"
	"github.com/bhukkad/commerce/pkg/validator"
	"github.com/gofiber/fiber/v2"
)

// GenerateInvoicePDF generates a PDF for an invoice.
func (h *InvoiceController) GenerateInvoicePDF(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid invoice ID", nil)
	}

	storageKey, err := h.svc.GenerateInvoicePDF(c.UserContext(), int64(id))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, fiber.Map{"storage_key": storageKey})
}

// EmailInvoice emails an invoice to a recipient.
func (h *InvoiceController) EmailInvoice(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid invoice ID", nil)
	}

	var req struct {
		Email string `json:"email" validate:"required,email"`
	}
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	if err := h.svc.EmailInvoice(c.UserContext(), int64(id), req.Email); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, fiber.Map{"message": "invoice emailed successfully"})
}
