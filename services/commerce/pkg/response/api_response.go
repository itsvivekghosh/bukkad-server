package response

import (
	"github.com/bhukkad/commerce/pkg/exception"
	"github.com/gofiber/fiber/v2"
)

// APIResponse is the standard response wrapper.
type APIResponse[T any] struct {
	Success   bool                   `json:"success"`
	RequestID string                 `json:"request_id,omitempty"`
	Data      T                      `json:"data"`
	Meta      *ResponseMeta          `json:"meta,omitempty"`
	Error     *exception.AppException `json:"error,omitempty"`
}

// ResponseMeta contains pagination metadata.
type ResponseMeta struct {
	Page       int   `json:"page,omitempty"`
	Size       int   `json:"size,omitempty"`
	Total      int64 `json:"total,omitempty"`
	TotalPages int   `json:"total_pages,omitempty"`
	HasMore    bool  `json:"has_more,omitempty"`
}

func getRequestID(c *fiber.Ctx) string {
	if v := c.Locals("request_id"); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// OK returns 200 with data.
func OK[T any](c *fiber.Ctx, data T, meta ...*ResponseMeta) error {
	return c.Status(fiber.StatusOK).JSON(APIResponse[T]{
		Success: true, RequestID: getRequestID(c), Data: data, Meta: firstOrNil(meta),
	})
}

// Created returns 201 with data.
func Created[T any](c *fiber.Ctx, data T, meta ...*ResponseMeta) error {
	return c.Status(fiber.StatusCreated).JSON(APIResponse[T]{
		Success: true, RequestID: getRequestID(c), Data: data, Meta: firstOrNil(meta),
	})
}

// NoContent returns 204.
func NoContent(c *fiber.Ctx) error {
	return c.Status(fiber.StatusNoContent).JSON(APIResponse[any]{
		Success: true, RequestID: getRequestID(c),
	})
}

// Error returns an error response.
func Error(c *fiber.Ctx, err *exception.AppException) error {
	return c.Status(err.HTTPStatus()).JSON(APIResponse[any]{
		Success: false, RequestID: getRequestID(c), Error: err,
	})
}

// ErrorWithMessage returns an error with a message.
func ErrorWithMessage(c *fiber.Ctx, code exception.ErrorCode, message string, details map[string]interface{}) error {
	return Error(c, exception.New(code, message).WithDetails(details))
}

// Paginated returns a paginated response.
func Paginated[T any](c *fiber.Ctx, data []T, page, size int, total int64) error {
	totalPages := 0
	if size > 0 {
		totalPages = int((total + int64(size) - 1) / int64(size))
	}
	return OK(c, data, &ResponseMeta{
		Page: page, Size: size, Total: total, TotalPages: totalPages, HasMore: page < totalPages,
	})
}

func firstOrNil(meta []*ResponseMeta) *ResponseMeta {
	if len(meta) > 0 {
		return meta[0]
	}
	return nil
}