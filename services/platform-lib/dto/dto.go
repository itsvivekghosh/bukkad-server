package dto

import (
	"time"
)

// BaseResponse is a base API response structure.
type BaseResponse struct {
	Success   bool        `json:"success"`
	Message   string    `json:"message,omitempty"`
	Timestamp time.Time `json:"timestamp"`
	TraceID   string    `json:"trace_id,omitempty"`
}

// NewBaseResponse creates a new BaseResponse.
func NewBaseResponse(success bool, message, traceID string) *BaseResponse {
	return &BaseResponse{
		Success:   success,
		Message:   message,
		Timestamp: time.Now(),
		TraceID:   traceID,
	}
}

// PaginatedResponse wraps a paginated list response.
type PaginatedResponse struct {
	Items      interface{} `json:"items"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	TotalPages int         `json:"total_pages"`
	HasNext    bool        `json:"has_next"`
	HasPrev    bool        `json:"has_prev"`
}

// NewPaginatedResponse creates a new PaginatedResponse.
func NewPaginatedResponse(items interface{}, total int64, page, pageSize int) *PaginatedResponse {
	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))
	return &PaginatedResponse{
		Items:      items,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
		HasNext:    page < totalPages,
		HasPrev:    page > 1,
	}
}

// ErrorResponse is a standardized error response.
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    string `json:"code"`
	TraceID string `json:"trace_id,omitempty"`
}

// NewErrorResponse creates a new ErrorResponse.
func NewErrorResponse(error, code, traceID string) *ErrorResponse {
	return &ErrorResponse{
		Error:   error,
		Code:    code,
		TraceID: traceID,
	}
}

// IDResponse is a response containing an ID.
type IDResponse struct {
	ID string `json:"id"`
}

// NewIDResponse creates a new IDResponse.
func NewIDResponse(id string) *IDResponse {
	return &IDResponse{ID: id}
}

// BoolResponse is a response containing a boolean value.
type BoolResponse struct {
	Value bool `json:"value"`
}

// NewBoolResponse creates a new BoolResponse.
func NewBoolResponse(value bool) *BoolResponse {
	return &BoolResponse{Value: value}
}

// StringResponse is a response containing a string value.
type StringResponse struct {
	Value string `json:"value"`
}

// NewStringResponse creates a new StringResponse.
func NewStringResponse(value string) *StringResponse {
	return &StringResponse{Value: value}
}

// HealthResponse is a health check response.
type HealthResponse struct {
	Status    string            `json:"status"`
	Service   string            `json:"service"`
	Version   string            `json:"version,omitempty"`
	Timestamp time.Time         `json:"timestamp"`
	Details   map[string]string `json:"details,omitempty"`
}

// NewHealthResponse creates a new HealthResponse.
func NewHealthResponse(service, version string, details map[string]string) *HealthResponse {
	return &HealthResponse{
		Status:    "UP",
		Service:   service,
		Version:   version,
		Timestamp: time.Now(),
		Details:   details,
	}
}