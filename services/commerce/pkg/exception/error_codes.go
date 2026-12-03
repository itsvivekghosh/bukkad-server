package exception

import (
	"errors"
	"net/http"
)

// ErrorCode represents standardized application error codes.
type ErrorCode string

const (
	ErrCodeInternal         ErrorCode = "INTERNAL_ERROR"
	ErrCodeNotFound         ErrorCode = "NOT_FOUND"
	ErrCodeValidationFailed ErrorCode = "VALIDATION_FAILED"
	ErrCodeBadRequest       ErrorCode = "BAD_REQUEST"
	ErrCodeUnauthorized     ErrorCode = "UNAUTHORIZED"
	ErrCodeForbidden        ErrorCode = "FORBIDDEN"
	ErrCodeConflict         ErrorCode = "CONFLICT"
	ErrCodeRateLimited      ErrorCode = "RATE_LIMITED"
	ErrCodeTimeout          ErrorCode = "TIMEOUT"

	ErrCodeUserNotFound      ErrorCode = "USER_NOT_FOUND"
	ErrCodeUserExists        ErrorCode = "USER_EXISTS"
	ErrCodeEmailExists       ErrorCode = "EMAIL_EXISTS"
	ErrCodeOrderNotFound     ErrorCode = "ORDER_NOT_FOUND"
	ErrCodeRestaurantNotFound ErrorCode = "RESTAURANT_NOT_FOUND"
	ErrCodeMenuNotFound      ErrorCode = "MENU_NOT_FOUND"
	ErrCodeCouponNotFound    ErrorCode = "COUPON_NOT_FOUND"
	ErrCodeInsufficientStock ErrorCode = "INSUFFICIENT_STOCK"

	ErrCodePaymentFailed ErrorCode = "PAYMENT_FAILED"
	ErrCodeRefundFailed  ErrorCode = "REFUND_FAILED"

	ErrCodeDuplicateEntry ErrorCode = "DUPLICATE_ENTRY"
	ErrCodeValidation     ErrorCode = "VALIDATION_ERROR"
	ErrCodeDatabase       ErrorCode = "DATABASE_ERROR"
	ErrCodeExternal       ErrorCode = "EXTERNAL_SERVICE_ERROR"
	ErrCodeTokenInvalid   ErrorCode = "TOKEN_INVALID"
)
// HTTPStatus returns the HTTP status code for an error code.
func (c ErrorCode) HTTPStatus() int {
	switch c {
	case ErrCodeNotFound, ErrCodeUserNotFound, ErrCodeOrderNotFound,
		ErrCodeRestaurantNotFound, ErrCodeMenuNotFound, ErrCodeCouponNotFound:
		return http.StatusNotFound
	case ErrCodeValidationFailed, ErrCodeBadRequest, ErrCodeValidation:
		return http.StatusBadRequest
	case ErrCodeUnauthorized:
		return http.StatusUnauthorized
	case ErrCodeForbidden:
		return http.StatusForbidden
	case ErrCodeConflict, ErrCodeUserExists, ErrCodeEmailExists:
		return http.StatusConflict
	case ErrCodeRateLimited:
		return http.StatusTooManyRequests
	case ErrCodeTimeout:
		return http.StatusGatewayTimeout
	default:
		return http.StatusInternalServerError
	}
}

// NormalizeError converts any error to AppException.
func NormalizeError(err error) *AppException {
	if err == nil {
		return nil
	}
	var appErr *AppException
	if errors.As(err, &appErr) {
		return appErr
	}
	return New(ErrCodeInternal, "internal error").WithCause(err)
}

// Internal creates an internal error.
func Internal(msg string, cause error) *AppException {
	return New(ErrCodeInternal, msg).WithCause(cause)
}

// Wrap wraps an error with an AppException.
func Wrap(err error, code ErrorCode, msg string) *AppException {
	if err == nil {
		return nil
	}
	return New(code, msg).WithCause(err)
}

// Additional error codes.
const (
	ErrCodeInvalidCredentials ErrorCode = "INVALID_CREDENTIALS"
	ErrCodePhoneExists        ErrorCode = "PHONE_EXISTS"
	ErrCodeCouponAlreadyUsed  ErrorCode = "COUPON_ALREADY_USED"
)
