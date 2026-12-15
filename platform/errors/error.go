package errors

import (
	"errors"
	"fmt"
)

type AppError struct {
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	Status    int               `json:"-"`
	Retryable bool              `json:"retryable"`
	Details   map[string]string `json:"details,omitempty"`
	Err       error             `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func New(code, message string) *AppError {
	return &AppError{Code: code, Message: message}
}

func Wrap(err error, code, message string) *AppError {
	return &AppError{Code: code, Message: message, Err: err}
}

// NewWithStatus creates an AppError with explicit HTTP status and retryability.
func NewWithStatus(code, message string, status int, retryable bool) *AppError {
	return &AppError{Code: code, Message: message, Status: status, Retryable: retryable}
}

// WrapWithStatus wraps err with explicit HTTP status and retryability.
func WrapWithStatus(err error, code, message string, status int, retryable bool) *AppError {
	return &AppError{Code: code, Message: message, Status: status, Retryable: retryable, Err: err}
}

// HTTPStatus maps an error to an HTTP status code. Explicit AppError.Status
// wins; otherwise the code determines the status (default 500).
func HTTPStatus(err error) int {
	var appErr *AppError
	if errors.As(err, &appErr) {
		if appErr.Status != 0 {
			return appErr.Status
		}
		switch appErr.Code {
		case CodeNotFound, CodeTenantNotFound, CodeUserNotFound, CodeOrderNotFound, CodeRestaurantNotFound:
			return 404
		case CodeInvalidArgument, CodeOutOfRange, CodeFailedPrecondition:
			return 400
		case CodeUnauthenticated, CodeTokenExpired, CodeTokenInvalid, CodeInvalidCredentials, CodeMFARequired, CodeInvalidMFACode:
			return 401
		case CodePermissionDenied:
			return 403
		case CodeAlreadyExists, CodeIdempotencyConflict:
			return 409
		case CodeUnavailable:
			return 503
		case CodeDeadlineExceeded:
			return 504
		case CodeQuotaExceeded:
			return 429
		case CodeUnimplemented:
			return 501
		}
	}
	return 500
}

// Retryable reports whether err is transient and safe for clients to retry.
func Retryable(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		if appErr.Retryable {
			return true
		}
		switch appErr.Code {
		case CodeUnavailable, CodeDeadlineExceeded, CodeAborted:
			return true
		}
	}
	return false
}

func (e *AppError) WithDetail(key, value string) *AppError {
	if e.Details == nil {
		e.Details = make(map[string]string)
	}
	e.Details[key] = value
	return e
}

func IsNotFound(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == "NOT_FOUND"
	}
	return false
}

func IsAlreadyExists(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == "ALREADY_EXISTS"
	}
	return false
}

func IsInvalidArgument(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == "INVALID_ARGUMENT"
	}
	return false
}

func IsUnauthenticated(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == "UNAUTHENTICATED"
	}
	return false
}

func IsPermissionDenied(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == "PERMISSION_DENIED"
	}
	return false
}

func IsInternal(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == "INTERNAL"
	}
	return false
}
