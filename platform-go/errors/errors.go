package errors

import (
	"errors"
	"fmt"
	"net/http"
)

// ErrorCode represents standardized error codes
type ErrorCode string

const (
	// General errors
	ErrCodeInternal          ErrorCode = "INTERNAL_ERROR"
	ErrCodeNotFound          ErrorCode = "NOT_FOUND"
	ErrCodeValidationFailed  ErrorCode = "VALIDATION_FAILED"
	ErrCodeUnauthorized      ErrorCode = "UNAUTHORIZED"
	ErrCodeForbidden         ErrorCode = "FORBIDDEN"
	ErrCodeConflict          ErrorCode = "CONFLICT"
	ErrCodeRateLimited       ErrorCode = "RATE_LIMITED"
	ErrCodeServiceUnavailable ErrorCode = "SERVICE_UNAVAILABLE"
	ErrCodeTimeout           ErrorCode = "TIMEOUT"
	ErrCodeBadRequest        ErrorCode = "BAD_REQUEST"

	// Auth errors
	ErrCodeInvalidCredentials ErrorCode = "INVALID_CREDENTIALS"
	ErrCodeTokenExpired       ErrorCode = "TOKEN_EXPIRED"
	ErrCodeTokenInvalid       ErrorCode = "TOKEN_INVALID"
	ErrCodeTokenRevoked       ErrorCode = "TOKEN_REVOKED"
	ErrCodeMFARequired        ErrorCode = "MFA_REQUIRED"
	ErrCodeMFAInvalid         ErrorCode = "MFA_INVALID"

	// Resource errors
	ErrCodeUserNotFound       ErrorCode = "USER_NOT_FOUND"
	ErrCodeUserExists         ErrorCode = "USER_EXISTS"
	ErrCodeEmailExists        ErrorCode = "EMAIL_EXISTS"
	ErrCodePhoneExists        ErrorCode = "PHONE_EXISTS"
	ErrCodeRestaurantNotFound ErrorCode = "RESTAURANT_NOT_FOUND"
	ErrCodeMenuNotFound       ErrorCode = "MENU_NOT_FOUND"
	ErrCodeOrderNotFound      ErrorCode = "ORDER_NOT_FOUND"
	ErrCodeCouponNotFound     ErrorCode = "COUPON_NOT_FOUND"
	ErrCodeCouponExpired      ErrorCode = "COUPON_EXPIRED"
	ErrCodeCouponLimitReached ErrorCode = "COUPON_LIMIT_REACHED"
	ErrCodeInsufficientStock  ErrorCode = "INSUFFICIENT_STOCK"

	// Payment errors
	ErrCodePaymentFailed      ErrorCode = "PAYMENT_FAILED"
	ErrCodePaymentDeclined    ErrorCode = "PAYMENT_DECLINED"
	ErrCodeInsufficientFunds  ErrorCode = "INSUFFICIENT_FUNDS"
	ErrCodePaymentMethodInvalid ErrorCode = "PAYMENT_METHOD_INVALID"
	ErrCodeRefundFailed       ErrorCode = "REFUND_FAILED"

	// Delivery errors
	ErrCodeDeliveryNotAvailable ErrorCode = "DELIVERY_NOT_AVAILABLE"
	ErrCodeDriverNotAvailable   ErrorCode = "DRIVER_NOT_AVAILABLE"
	ErrCodeAddressOutOfRange    ErrorCode = "ADDRESS_OUT_OF_RANGE"

	// Coupon errors
	ErrCodeCouponInvalid       ErrorCode = "COUPON_INVALID"
	ErrCodeCouponAlreadyUsed   ErrorCode = "COUPON_ALREADY_USED"
	ErrCodeCouponMaxUsageReached ErrorCode = "COUPON_MAX_USAGE_REACHED"
)

// AppError represents an application error with code and context
type AppError struct {
	Code       ErrorCode              `json:"code"`
	Message    string                 `json:"message"`
	Details    map[string]interface{} `json:"details,omitempty"`
	StatusCode int                    `json:"-"`
	Cause      error                  `json:"-"`
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %s (caused by: %v)", e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap returns the underlying cause
func (e *AppError) Unwrap() error {
	return e.Cause
}

// HTTPStatus returns the HTTP status code for this error
func (e *AppError) HTTPStatus() int {
	if e.StatusCode > 0 {
		return e.StatusCode
	}
	return e.Code.HTTPStatus()
}

// WithDetails adds details to the error
func (e *AppError) WithDetails(details map[string]interface{}) *AppError {
	e.Details = details
	return e
}

// WithCause adds a cause to the error
func (e *AppError) WithCause(cause error) *AppError {
	e.Cause = cause
	return e
}

// New creates a new AppError
func New(code ErrorCode, message string) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		StatusCode: code.HTTPStatus(),
	}
}

// Newf creates a new AppError with formatted message
func Newf(code ErrorCode, format string, args ...interface{}) *AppError {
	return &AppError{
		Code:       code,
		Message:    fmt.Sprintf(format, args...),
		StatusCode: code.HTTPStatus(),
	}
}

// Wrap wraps an existing error with an AppError
func Wrap(err error, code ErrorCode, message string) *AppError {
	if err == nil {
		return nil
	}
	return &AppError{
		Code:       code,
		Message:    message,
		StatusCode: code.HTTPStatus(),
		Cause:      err,
	}
}

// Wrapf wraps an existing error with a formatted message
func Wrapf(err error, code ErrorCode, format string, args ...interface{}) *AppError {
	if err == nil {
		return nil
	}
	return &AppError{
		Code:       code,
		Message:    fmt.Sprintf(format, args...),
		StatusCode: code.HTTPStatus(),
		Cause:      err,
	}
}

// Is checks if an error is of a specific code
func Is(err error, code ErrorCode) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == code
	}
	return false
}

// As attempts to convert an error to an AppError
func As(err error, target interface{}) bool {
	return errors.As(err, target)
}

// HTTPStatus returns the HTTP status code for an error code
func (c ErrorCode) HTTPStatus() int {
	switch c {
	case ErrCodeNotFound:
		return http.StatusNotFound
	case ErrCodeValidationFailed:
		return http.StatusBadRequest
	case ErrCodeUnauthorized:
		return http.StatusUnauthorized
	case ErrCodeForbidden:
		return http.StatusForbidden
	case ErrCodeConflict:
		return http.StatusConflict
	case ErrCodeRateLimited:
		return http.StatusTooManyRequests
	case ErrCodeServiceUnavailable:
		return http.StatusServiceUnavailable
	case ErrCodeTimeout:
		return http.StatusGatewayTimeout
	case ErrCodeBadRequest:
		return http.StatusBadRequest
	case ErrCodeInvalidCredentials:
		return http.StatusUnauthorized
	case ErrCodeTokenExpired:
		return http.StatusUnauthorized
	case ErrCodeTokenInvalid:
		return http.StatusUnauthorized
	case ErrCodeTokenRevoked:
		return http.StatusUnauthorized
	case ErrCodeMFARequired:
		return http.StatusUnauthorized
	case ErrCodeMFAInvalid:
		return http.StatusUnauthorized
	case ErrCodeUserNotFound:
		return http.StatusNotFound
	case ErrCodeUserExists:
		return http.StatusConflict
	case ErrCodeEmailExists:
		return http.StatusConflict
	case ErrCodePhoneExists:
		return http.StatusConflict
	case ErrCodeRestaurantNotFound:
		return http.StatusNotFound
	case ErrCodeMenuNotFound:
		return http.StatusNotFound
	case ErrCodeOrderNotFound:
		return http.StatusNotFound
	case ErrCodeCouponNotFound:
		return http.StatusNotFound
	case ErrCodeCouponExpired:
		return http.StatusBadRequest
	case ErrCodeCouponLimitReached:
		return http.StatusBadRequest
	case ErrCodeInsufficientStock:
		return http.StatusConflict
	case ErrCodePaymentFailed:
		return http.StatusPaymentRequired
	case ErrCodePaymentDeclined:
		return http.StatusPaymentRequired
	case ErrCodeInsufficientFunds:
		return http.StatusPaymentRequired
	case ErrCodePaymentMethodInvalid:
		return http.StatusBadRequest
	case ErrCodeRefundFailed:
		return http.StatusInternalServerError
	case ErrCodeDeliveryNotAvailable:
		return http.StatusServiceUnavailable
	case ErrCodeDriverNotAvailable:
		return http.StatusServiceUnavailable
	case ErrCodeAddressOutOfRange:
		return http.StatusBadRequest
	case ErrCodeCouponInvalid, ErrCodeCouponMaxUsageReached:
		return http.StatusBadRequest
	case ErrCodeCouponAlreadyUsed:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

// IsRetryable checks if an error is retryable
func IsRetryable(err error) bool {
	var appErr *AppError
	if As(err, &appErr) {
		switch appErr.Code {
		case ErrCodeServiceUnavailable, ErrCodeTimeout, ErrCodeRateLimited:
			return true
		}
		return false
	}
	// Network errors, timeouts, etc. are generally retryable
	return false
}

// ValidationError represents a validation error with field details
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Value   interface{} `json:"value,omitempty"`
}

// ValidationErrors represents multiple validation errors
type ValidationErrors []ValidationError

func (v ValidationErrors) Error() string {
	if len(v) == 0 {
		return "validation failed"
	}
	if len(v) == 1 {
		return v[0].Message
	}
	return "validation failed"
}

// Errors returns the list of validation errors
func (v ValidationErrors) Errors() []ValidationError {
	return v
}

// NewValidationError creates a new validation error
func NewValidationError(field, message string, value interface{}) *ValidationError {
	return &ValidationError{
		Field:   field,
		Message: message,
		Value:   value,
	}
}

// ValidationErrorsFromMap creates validation errors from a map
func ValidationErrorsFromMap(errors map[string]string) ValidationErrors {
	var errs ValidationErrors
	for field, msg := range errors {
		errs = append(errs, ValidationError{
			Field:   field,
			Message: msg,
		})
	}
	return errs
}

// MultiError aggregates multiple errors
type MultiError struct {
	errors []error
}

// NewMultiError creates a new MultiError
func NewMultiError() *MultiError {
	return &MultiError{
		errors: make([]error, 0),
	}
}

// Add adds an error to the MultiError
func (m *MultiError) Add(err error) {
	if err != nil {
		m.errors = append(m.errors, err)
	}
}

// ErrorOrNil returns the MultiError as an error if it has any errors, or nil otherwise
func (m *MultiError) ErrorOrNil() error {
	if len(m.errors) == 0 {
		return nil
	}
	return m
}

func (m *MultiError) Error() string {
	if len(m.errors) == 0 {
		return ""
	}
	if len(m.errors) == 1 {
		return m.errors[0].Error()
	}
	return fmt.Sprintf("multiple errors: %v", m.errors)
}