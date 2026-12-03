package pagination

import (
	"github.com/gofiber/fiber/v2"
)

// FilterRequest represents common filter parameters.
type FilterRequest struct {
	Search string `query:"search"`
	Status string `query:"status"`
	From   string `query:"from"` // Date from (RFC3339)
	To     string `query:"to"`   // Date to (RFC3339)
}

// ParseFilterRequest parses common filter parameters.
func ParseFilterRequest(c *fiber.Ctx) FilterRequest {
	return FilterRequest{
		Search: c.Query("search"),
		Status: c.Query("status"),
		From:   c.Query("from"),
		To:     c.Query("to"),
	}
}

// PaginationParams combines page, sort, and filter.
type PaginationParams struct {
	PageRequest
	Sort   []SortField
	Filter FilterRequest
}

// ParsePaginationParams parses all pagination parameters.
func ParsePaginationParams(c *fiber.Ctx, allowedSortFields []string) PaginationParams {
	return PaginationParams{
		PageRequest: ParsePageRequest(c),
		Sort:        ParseSort(c, allowedSortFields),
		Filter:      ParseFilterRequest(c),
	}
}