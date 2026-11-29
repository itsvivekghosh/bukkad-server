package pagination

import (
	"fmt"
)

// Paginator handles pagination logic.
type Paginator struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
	HasNext    bool  `json:"has_next"`
	HasPrev    bool  `json:"has_prev"`
}

// NewPaginator creates a new paginator.
func NewPaginator(page, pageSize int, total int64) *Paginator {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))

	return &Paginator{
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
		HasNext:    page < totalPages,
		HasPrev:    page > 1,
	}
}

// Offset returns the offset for database queries.
func (p *Paginator) Offset() int {
	return (p.Page - 1) * p.PageSize
}

// Limit returns the limit for database queries.
func (p *Paginator) Limit() int {
	return p.PageSize
}

// Validate validates pagination parameters.
func Validate(page, pageSize int) (int, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize, nil
}

// SortOrder represents a sort order.
type SortOrder string

const (
	SortAsc  SortOrder = "asc"
	SortDesc SortOrder = "desc"
)

// Sort represents a sort field.
type Sort struct {
	Field string      `json:"field"`
	Order SortOrder `json:"order"`
}

// NewSort creates a new Sort.
func NewSort(field string, order SortOrder) *Sort {
	return &Sort{Field: field, Order: order}
}

// String returns the sort string for SQL.
func (s *Sort) String() string {
	return fmt.Sprintf("%s %s", s.Field, s.Order)
}

// DefaultSort returns the default sort.
func DefaultSort() *Sort {
	return NewSort("created_at", SortDesc)
}