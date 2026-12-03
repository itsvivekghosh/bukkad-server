package pagination

// PageResponse represents a page-based pagination response.
type PageResponse struct {
	Page       int   `json:"page"`
	Size       int   `json:"size"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
	HasMore    bool  `json:"has_more"`
}

// NewPageResponse creates a new PageResponse.
func NewPageResponse(page, size int, total int64) PageResponse {
	totalPages := 0
	if size > 0 {
		totalPages = int((total + int64(size) - 1) / int64(size))
	}
	return PageResponse{
		Page:       page,
		Size:       size,
		Total:      total,
		TotalPages: totalPages,
		HasMore:    page < totalPages,
	}
}

// CursorResponse represents a cursor-based pagination response.
type CursorResponse struct {
	NextCursor string `json:"next_cursor,omitempty"`
	HasMore    bool   `json:"has_more"`
	Size       int    `json:"size"`
}

// NewCursorResponse creates a new CursorResponse.
func NewCursorResponse(nextCursor string, hasMore bool, size int) CursorResponse {
	return CursorResponse{
		NextCursor: nextCursor,
		HasMore:    hasMore,
		Size:       size,
	}
}