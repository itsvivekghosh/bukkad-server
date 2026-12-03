package controller

import (
	"github.com/bhukkad/commerce/internal/modules/order/dto"
	"github.com/bhukkad/commerce/internal/modules/order/service"
	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/bhukkad/commerce/pkg/response"
	"github.com/bhukkad/commerce/pkg/validator"
	"github.com/gofiber/fiber/v2"
)

// CartController handles cart HTTP requests.
type CartController struct {
	svc service.OrderService
}

// NewCartController creates a new CartController.
func NewCartController(svc service.OrderService) *CartController {
	return &CartController{svc: svc}
}

// RegisterRoutes registers cart routes.
func (h *CartController) RegisterRoutes(router fiber.Router) {
	cart := router.Group("/cart")
	cart.Post("/", h.CreateCart)
	cart.Get("/", h.GetCart)
	cart.Patch("/", h.UpdateCart)
	cart.Delete("/", h.DeleteCart)
	cart.Post("/items", h.AddCartItem)
	cart.Get("/items", h.GetCartItems)
	cart.Patch("/items/:itemId", h.UpdateCartItem)
	cart.Delete("/items/:itemId", h.DeleteCartItem)
}

// toAppException converts an error to *exception.AppException.
func (h *CartController) toAppException(err error) *exception.AppException {
	if err == nil {
		return nil
	}
	if appErr, ok := err.(*exception.AppException); ok {
		return appErr
	}
	return exception.NormalizeError(err)
}

// CreateCart creates a new cart.
func (h *CartController) CreateCart(c *fiber.Ctx) error {
	var req dto.CartCreateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.CreateCart(c.UserContext(), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Created(c, resp)
}

// GetCart retrieves a cart.
func (h *CartController) GetCart(c *fiber.Ctx) error {
	resp, err := h.svc.GetCartByCustomerID(c.UserContext(), getUserID(c))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// UpdateCart updates a cart.
func (h *CartController) UpdateCart(c *fiber.Ctx) error {
	var req dto.CartUpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.UpdateCart(c.UserContext(), getUserID(c), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// DeleteCart deletes a cart.
func (h *CartController) DeleteCart(c *fiber.Ctx) error {
	if err := h.svc.DeleteCart(c.UserContext(), getUserID(c)); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.NoContent(c)
}

// AddCartItem adds an item to cart.
func (h *CartController) AddCartItem(c *fiber.Ctx) error {
	var req dto.CartItemRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.AddCartItem(c.UserContext(), getUserID(c), &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.Created(c, resp)
}

// GetCartItems retrieves cart items.
func (h *CartController) GetCartItems(c *fiber.Ctx) error {
	items, err := h.svc.GetCartItems(c.UserContext(), getUserID(c))
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, items)
}

// UpdateCartItem updates a cart item.
func (h *CartController) UpdateCartItem(c *fiber.Ctx) error {
	itemID, err := ParseIntParam(c, "itemId")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid item ID", nil)
	}

	var req dto.CartItemRequest
	if err := c.BodyParser(&req); err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid request body", nil)
	}

	if err := validator.ValidateStruct(&req); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	resp, err := h.svc.UpdateCartItem(c.UserContext(), itemID, &req)
	if err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.OK(c, resp)
}

// DeleteCartItem deletes a cart item.
func (h *CartController) DeleteCartItem(c *fiber.Ctx) error {
	itemID, err := ParseIntParam(c, "itemId")
	if err != nil {
		return response.ErrorWithMessage(c, exception.ErrCodeBadRequest, "invalid item ID", nil)
	}

	if err := h.svc.DeleteCartItem(c.UserContext(), itemID); err != nil {
		return response.Error(c, h.toAppException(err))
	}

	return response.NoContent(c)
}

// getUserID retrieves user ID from context.
func getUserID(c *fiber.Ctx) int64 {
	if v := c.Locals("user_id"); v != nil {
		if id, ok := v.(int64); ok {
			return id
		}
	}
	return 0
}