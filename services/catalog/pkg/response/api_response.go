package response

type APIResponse[T any] struct {
	Success   bool   `json:"success"`
	RequestID string `json:"request_id,omitempty"`
	Data      T      `json:"data"`
}

type ErrorResponse struct {
	Success   bool   `json:"success"`
	RequestID string `json:"request_id,omitempty"`
	ErrorCode string `json:"error_code"`
	Message   string `json:"message"`
}

func OK[T any](requestID string, data T) APIResponse[T] { return APIResponse[T]{Success: true, RequestID: requestID, Data: data} }
func Created[T any](requestID string, data T) APIResponse[T] { return APIResponse[T]{Success: true, RequestID: requestID, Data: data} }
func NoContent(requestID string) APIResponse[any] { return APIResponse[any]{Success: true, RequestID: requestID, Data: nil} }
func Error(requestID, errorCode, message string) ErrorResponse { return ErrorResponse{Success: false, RequestID: requestID, ErrorCode: errorCode, Message: message} }

type PaginationMeta struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	TotalItems int64 `json:"total_items"`
	TotalPages int   `json:"total_pages"`
}

type ListResponse[T any] struct {
	Success   bool          `json:"success"`
	RequestID string        `json:"request_id,omitempty"`
	Data      []T           `json:"data"`
	Meta      PaginationMeta `json:"meta"`
}

func NewListResponse[T any](requestID string, items []T, total int64, page, pageSize int) ListResponse[T] {
	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))
	return ListResponse[T]{Success: true, RequestID: requestID, Data: items, Meta: PaginationMeta{Page: page, PageSize: pageSize, TotalItems: total, TotalPages: totalPages}}
}
