package controller

import (
	"github.com/bhukkad/commerce/internal/modules/order/dto"
	"github.com/bhukkad/commerce/internal/modules/order/service"
	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/bhukkad/commerce/pkg/response"
	"github.com/bhukkad/commerce/pkg/validator"
	"github.com/gofiber/fiber/v2"
)

// InvoiceController handles invoice HTTP requests.
type InvoiceController struct {
	svc service.InvoiceService
}

// NewInvoiceController creates a new InvoiceController.
func NewInvoiceController(svc service.InvoiceService) *InvoiceController {
	return &InvoiceController{svc: svc}
}

// RegisterRoutes registers invoice routes.
func (h *InvoiceController) RegisterRoutes(router fiber.Router) {
	invoices := router.Group("/invoices")
	invoices.Post("/", h.CreateInvoice)
	invoices.Get("/", h.ListInvoices)
	invoices.Get("/:id", h.GetInvoice)
	invoices.Get("/order/:orderId", h.GetInvoiceByOrderID)
	invoices.Get("/number/:number", h.GetInvoiceByNumber)
	invoices.Patch("/:id", h.UpdateInvoice)
	invoices.Delete("/:id", h.DeleteInvoice)
	invoices.Post("/:id/pdf", h.GenerateInvoicePDF)
	invoices.Post("/:id/email", h.EmailInvoice)
}

// toAppException converts an error to *exception.AppException.
func (h *InvoiceController) toAppException(err error) *exception.AppException {
	if err == nil {
		return nil
	}
	if appErr, ok := err.(*exception.AppException); ok {
		return appErr
	}
	return exception.NormalizeError(err)
}

// CreateInvoice creates a new invoice.
func (h *InvoiceController) CreateInvoice(c *fiber.Ctx) error {
	var req dto.InvoiceCreateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.CreateInvoice(c.UserContext(), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Created(c, resp)
}

// ListInvoices lists invoices with filtering and pagination.
func (h *InvoiceController) ListInvoices(c *fiber.Ctx) error {
	var filter dto.InvoiceFilter
	if err := c.QueryParser(&filter); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid query parameters", nil)
	}

	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Size < 1 || filter.Size > 100 {
		filter.Size = 20
	}

	invoices, pageResp, err := h.svc.ListInvoices(c.UserContext(), filter)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Paginated(c, invoices, filter.Page, filter.Size, pageResp.Total)
}

// GetInvoice retrieves an invoice by ID.
func (h *InvoiceController) GetInvoice(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid invoice ID", nil)
	}

	resp, err := h.svc.GetInvoice(c.UserContext(), int64(id))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// GetInvoiceByOrderID retrieves an invoice by order ID.
func (h *InvoiceController) GetInvoiceByOrderID(c *fiber.Ctx) error {
	orderID, err := ParseUintParam(c, "orderId")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid order ID", nil)
	}

	resp, err := h.svc.GetInvoiceByOrderID(c.UserContext(), int64(orderID))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// GetInvoiceByNumber retrieves an invoice by number.
func (h *InvoiceController) GetInvoiceByNumber(c *fiber.Ctx) error {
	number := c.Params("number")
	if number == "" {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid invoice number", nil)
	}

	resp, err := h.svc.GetInvoiceByNumber(c.UserContext(), number)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// UpdateInvoice updates an invoice.
func (h *InvoiceController) UpdateInvoice(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid invoice ID", nil)
	}

	var req dto.InvoiceUpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.UpdateInvoice(c.UserContext(), int64(id), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// DeleteInvoice deletes an invoice.
func (h *InvoiceController) DeleteInvoice(c *fiber.Ctx) error {
	id, err := ParseUintParam(c, "id")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid invoice ID", nil)
	}

	if err := h.svc.DeleteInvoice(c.UserContext(), int64(id)); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.NoContent(c)
}

