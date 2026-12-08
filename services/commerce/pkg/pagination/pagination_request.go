package pagination

import (
	"github.com/gofiber/fiber/v2"
)

// PageRequest represents a page-based pagination request.
type PageRequest struct {
	Page int `query:"page" validate:"omitempty,min=1"`
	Size int `query:"size" validate:"omitempty,min=1,max=100"`
}

// CursorRequest represents a cursor-based pagination request.
type CursorRequest struct {
	Cursor string `query:"cursor"`
	Limit  int    `query:"limit" validate:"omitempty,min=1,max=100"`
}

// DefaultPageRequest returns a PageRequest with default values.
func DefaultPageRequest() PageRequest {
	return PageRequest{
		Page: 1,
		Size: 20,
	}
}

// DefaultCursorRequest returns a CursorRequest with default values.
func DefaultCursorRequest() CursorRequest {
	return CursorRequest{
		Limit: 20,
	}
}

// ParsePageRequest parses page-based pagination from query parameters.
func ParsePageRequest(c *fiber.Ctx) PageRequest {
	req := DefaultPageRequest()
	if page := c.QueryInt("page"); page > 0 {
		req.Page = page
	}
	if size := c.QueryInt("size"); size > 0 {
		if size > 100 {
			size = 100
		}
		req.Size = size
	}
	return req
}

// ParseCursorRequest parses cursor-based pagination from query parameters.
func ParseCursorRequest(c *fiber.Ctx) CursorRequest {
	req := DefaultCursorRequest()
	if cursor := c.Query("cursor"); cursor != "" {
		req.Cursor = cursor
	}
	if limit := c.QueryInt("limit"); limit > 0 {
		if limit > 100 {
			limit = 100
		}
		req.Limit = limit
	}
	return req
}

// Offset calculates the database offset for page-based pagination.
func (p PageRequest) Offset() int {
	return (p.Page - 1) * p.Size
}

// Limit returns the page size.
func (p PageRequest) Limit() int {
	return p.Size
}