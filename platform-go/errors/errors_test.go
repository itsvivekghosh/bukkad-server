package errors

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAppError_Error(t *testing.T) {
	err := New(ErrCodeNotFound, "user not found")
	assert.Equal(t, "NOT_FOUND: user not found", err.Error())
}

func TestAppError_ErrorWithCause(t *testing.T) {
	err := New(ErrCodeInternal, "database error").WithCause(errors.New("connection refused"))
	assert.Contains(t, err.Error(), "INTERNAL_ERROR: database error")
	assert.Contains(t, err.Error(), "caused by")
}

func TestAppError_Unwrap(t *testing.T) {
	err := New(ErrCodeInternal, "wrapped error").WithCause(errors.New("original"))
	assert.Equal(t, errors.New("original"), err.Unwrap())
}

func TestAppError_HTTPStatus(t *testing.T) {
	tests := []struct {
		code       ErrorCode
		expected   int
	}{
		{ErrCodeNotFound, http.StatusNotFound},
		{ErrCodeValidationFailed, http.StatusBadRequest},
		{ErrCodeUnauthorized, http.StatusUnauthorized},
		{ErrCodeForbidden, http.StatusForbidden},
		{ErrCodeConflict, http.StatusConflict},
		{ErrCodeRateLimited, http.StatusTooManyRequests},
		{ErrCodeServiceUnavailable, http.StatusServiceUnavailable},
		{ErrCodeTimeout, http.StatusGatewayTimeout},
		{ErrCodeBadRequest, http.StatusBadRequest},
		{ErrCodeInvalidCredentials, http.StatusUnauthorized},
		{ErrCodeTokenExpired, http.StatusUnauthorized},
		{ErrCodeTokenInvalid, http.StatusUnauthorized},
		{ErrCodeTokenRevoked, http.StatusUnauthorized},
		{ErrCodeUserNotFound, http.StatusNotFound},
		{ErrCodeUserExists, http.StatusConflict},
		{ErrCodeEmailExists, http.StatusConflict},
		{ErrCodePhoneExists, http.StatusConflict},
		{ErrCodeRestaurantNotFound, http.StatusNotFound},
		{ErrCodeMenuNotFound, http.StatusNotFound},
		{ErrCodeOrderNotFound, http.StatusNotFound},
		{ErrCodeCouponNotFound, http.StatusNotFound},
		{ErrCodeCouponExpired, http.StatusBadRequest},
		{ErrCodeCouponLimitReached, http.StatusBadRequest},
		{ErrCodeInsufficientStock, http.StatusConflict},
		{ErrCodePaymentFailed, http.StatusPaymentRequired},
		{ErrCodePaymentDeclined, http.StatusPaymentRequired},
		{ErrCodeInsufficientFunds, http.StatusPaymentRequired},
		{ErrCodePaymentMethodInvalid, http.StatusBadRequest},
		{ErrCodeRefundFailed, http.StatusInternalServerError},
		{ErrCodeDeliveryNotAvailable, http.StatusServiceUnavailable},
		{ErrCodeDriverNotAvailable, http.StatusServiceUnavailable},
		{ErrCodeAddressOutOfRange, http.StatusBadRequest},
		{ErrCodeCouponInvalid, http.StatusBadRequest},
		{ErrCodeCouponAlreadyUsed, http.StatusConflict},
		{ErrCodeCouponMaxUsageReached, http.StatusBadRequest},
		{ErrCodeInternal, http.StatusInternalServerError},
		{ErrCodeValidationFailed, http.StatusBadRequest},
		{ErrCodeUnauthorized, http.StatusUnauthorized},
		{ErrCodeForbidden, http.StatusForbidden},
		{ErrCodeRateLimited, http.StatusTooManyRequests},
		{ErrCodeServiceUnavailable, http.StatusServiceUnavailable},
		{ErrCodeTimeout, http.StatusGatewayTimeout},
		{ErrCodeBadRequest, http.StatusBadRequest},
	}

	for _, tt := range tests {
		err := New(tt.code, "test")
		assert.Equal(t, tt.expected, err.HTTPStatus(), "code: %s", tt.code)
	}
}

func TestAppError_WithDetails(t *testing.T) {
	err := New(ErrCodeValidationFailed, "validation failed").
		WithDetails(map[string]interface{}{
			"field": "email",
			"issue": "invalid format",
		})

	assert.Equal(t, ErrCodeValidationFailed, err.Code)
	assert.Equal(t, "validation failed", err.Message)
	assert.Equal(t, "email", err.Details["field"])
	assert.Equal(t, "invalid format", err.Details["issue"])
}

func TestAppError_WithCause(t *testing.T) {
	err := New(ErrCodeInternal, "database error").WithCause(errors.New("connection timeout"))

	assert.Equal(t, ErrCodeInternal, err.Code)
	assert.Equal(t, "database error", err.Message)
	assert.Contains(t, err.Error(), "caused by")
	assert.Contains(t, err.Error(), "connection timeout")
}

func TestNewf(t *testing.T) {
	err := Newf(ErrCodeNotFound, "user %s not found", "user123")
	assert.Equal(t, ErrCodeNotFound, err.Code)
	assert.Equal(t, "user user123 not found", err.Message)
}

func TestWrap(t *testing.T) {
	originalErr := errors.New("connection refused")
	wrapped := Wrap(originalErr, ErrCodeServiceUnavailable, "database unavailable")

	assert.Equal(t, ErrCodeServiceUnavailable, wrapped.Code)
	assert.Equal(t, "database unavailable", wrapped.Message)
	assert.Equal(t, originalErr, wrapped.Unwrap())
}

func TestWrapf(t *testing.T) {
	originalErr := errors.New("timeout")
	wrapped := Wrapf(originalErr, ErrCodeTimeout, "request to %s timed out", "service-a")

	assert.Equal(t, ErrCodeTimeout, wrapped.Code)
	assert.Contains(t, wrapped.Message, "service-a")
	assert.Contains(t, wrapped.Message, "timed out")
	assert.Equal(t, originalErr, wrapped.Unwrap())
}

func TestWrap_NilError(t *testing.T) {
	wrapped := Wrap(nil, ErrCodeInternal, "test")
	assert.Nil(t, wrapped)

	wrapped = Wrapf(nil, ErrCodeInternal, "test")
	assert.Nil(t, wrapped)
}

func TestIs(t *testing.T) {
	err := New(ErrCodeNotFound, "not found")
	assert.True(t, Is(err, ErrCodeNotFound))
	assert.False(t, Is(err, ErrCodeUnauthorized))

	// Test with wrapped error
	wrapped := Wrap(errors.New("original"), ErrCodeUnauthorized, "auth failed")
	assert.True(t, Is(wrapped, ErrCodeUnauthorized))
	assert.False(t, Is(wrapped, ErrCodeNotFound))
}

func TestHTTPStatus(t *testing.T) {
	tests := map[ErrorCode]int{
		ErrCodeNotFound:           http.StatusNotFound,
		ErrCodeValidationFailed:   http.StatusBadRequest,
ErrCodeUnauthorized:       http.StatusUnauthorized,
	ErrCodeForbidden:          http.StatusForbidden,
	ErrCodeConflict:           http.StatusConflict,
	ErrCodeRateLimited:        http.StatusTooManyRequests,
	ErrCodeServiceUnavailable: http.StatusServiceUnavailable,
	ErrCodeTimeout:            http.StatusGatewayTimeout,
	ErrCodeBadRequest:         http.StatusBadRequest,
	ErrCodeInternal:           http.StatusInternalServerError,
}

	for code, expected := range tests {
		assert.Equal(t, expected, code.HTTPStatus(), "code: %s", code)
	}
}

func TestIsRetryable(t *testing.T) {
	tests := []struct {
		code       ErrorCode
		retryable  bool
	}{
		{ErrCodeServiceUnavailable, true},
		{ErrCodeTimeout, true},
		{ErrCodeRateLimited, true},
		{ErrCodeNotFound, false},
		{ErrCodeUnauthorized, false},
		{ErrCodeValidationFailed, false},
		{ErrCodeInternal, false},
		{ErrCodeConflict, false},
		{ErrCodeBadRequest, false},
		{ErrCodeUnauthorized, false},
		{ErrCodeForbidden, false},
	}

	for _, tt := range tests {
		err := New(tt.code, "test")
		assert.Equal(t, tt.retryable, IsRetryable(err), "code: %s", tt.code)
	}

	// Test with wrapped error
	wrapped := Wrap(errors.New("timeout"), ErrCodeTimeout, "wrapped timeout")
	assert.True(t, IsRetryable(wrapped))

	// Test non-retryable wrapped
	wrapped2 := Wrap(errors.New("not found"), ErrCodeNotFound, "wrapped not found")
	assert.False(t, IsRetryable(wrapped2))

	// Test nil error
	assert.False(t, IsRetryable(nil))
}

func TestValidationError(t *testing.T) {
	ve := NewValidationError("email", "invalid email format", "invalid-email")
	assert.Equal(t, "email", ve.Field)
	assert.Equal(t, "invalid email format", ve.Message)
	assert.Equal(t, "invalid-email", ve.Value)
}

func TestValidationErrors(t *testing.T) {
	errs := ValidationErrors{
		{Field: "email", Message: "invalid format"},
		{Field: "password", Message: "too short"},
	}

	assert.Equal(t, 2, len(errs))
	assert.Equal(t, "validation failed", errs.Error())
	assert.Equal(t, 2, len(errs.Errors()))
}

func TestValidationErrorsFromMap(t *testing.T) {
	errMap := map[string]string{
		"email":    "invalid format",
		"password": "too short",
		"name":     "required",
	}

	errs := ValidationErrorsFromMap(errMap)
	require.Len(t, errs, 3)
	assert.Equal(t, "email", errs[0].Field)
	assert.Equal(t, "invalid format", errs[0].Message)
	assert.Equal(t, "password", errs[1].Field)
}

func TestValidationErrors_Error(t *testing.T) {
	errs := ValidationErrors{
		{Field: "email", Message: "invalid format"},
	}
	assert.Equal(t, "invalid format", errs.Error())

	// Empty errors
	empty := ValidationErrors{}
	assert.Equal(t, "validation failed", empty.Error())
}

func TestNewValidationError(t *testing.T) {
	ve := NewValidationError("email", "invalid format", "invalid-email")
	assert.Equal(t, "email", ve.Field)
	assert.Equal(t, "invalid format", ve.Message)
	assert.Equal(t, "invalid-email", ve.Value)
}