package exception

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAppException_Error(t *testing.T) {
	err := New(ErrCodeNotFound, "user not found")
	assert.Equal(t, "RESOURCE_NOT_FOUND: user not found", err.Error())
}

func TestAppException_WithCause(t *testing.T) {
	cause := errors.New("database connection failed")
	err := NewWithCause(ErrCodeDatabase, "db error", cause)
	assert.Equal(t, cause, err.Unwrap())
	assert.Contains(t, err.Error(), "db error")
	assert.Contains(t, err.Error(), "caused by")
}

func TestAppException_HTTPStatus(t *testing.T) {
	tests := []struct {
		code     ErrorCode
		expected int
	}{
		{ErrCodeBadRequest, 400},
		{ErrCodeValidation, 400},
		{ErrCodeNotFound, 404},
		{ErrCodeConflict, 409},
		{ErrCodeUnauthorized, 401},
		{ErrCodeForbidden, 403},
		{ErrCodeInternal, 500},
		{ErrCodeDatabase, 500},
		{ErrCodeExternal, 502},
	}
	for _, tt := range tests {
		err := New(tt.code, "test")
		assert.Equal(t, tt.expected, err.HTTPStatus())
	}
}

func TestBadRequest(t *testing.T) {
	err := BadRequest("invalid input", nil)
	assert.Equal(t, ErrCodeBadRequest, err.Code)
	assert.Equal(t, 400, err.HTTPStatus())
	assert.Equal(t, "invalid input", err.Message)
}

func TestValidation(t *testing.T) {
	details := map[string]interface{}{"field": "email", "message": "invalid format"}
	err := Validation("validation failed", details)
	assert.Equal(t, ErrCodeValidation, err.Code)
	assert.Equal(t, 400, err.HTTPStatus())
	assert.Equal(t, "validation failed", err.Message)
	assert.Equal(t, details, err.Details)
}

func TestNotFound(t *testing.T) {
	err := NotFound("user not found")
	assert.Equal(t, ErrCodeNotFound, err.Code)
	assert.Equal(t, 404, err.HTTPStatus())
	assert.Equal(t, "user not found", err.Message)
}

func TestConflict(t *testing.T) {
	err := Conflict("email already exists")
	assert.Equal(t, ErrCodeConflict, err.Code)
	assert.Equal(t, 409, err.HTTPStatus())
}

func TestUnauthorized(t *testing.T) {
	err := Unauthorized("invalid credentials")
	assert.Equal(t, ErrCodeUnauthorized, err.Code)
	assert.Equal(t, 401, err.HTTPStatus())
}

func TestForbidden(t *testing.T) {
	err := Forbidden("access denied")
	assert.Equal(t, ErrCodeForbidden, err.Code)
	assert.Equal(t, 403, err.HTTPStatus())
}

func TestInternal(t *testing.T) {
	cause := errors.New("something broke")
	err := Internal("internal failure", cause)
	assert.Equal(t, ErrCodeInternal, err.Code)
	assert.Equal(t, 500, err.HTTPStatus())
	assert.Equal(t, cause, err.Unwrap())
}

func TestDatabase(t *testing.T) {
	cause := errors.New("connection refused")
	err := Database("db error", cause)
	assert.Equal(t, ErrCodeDatabase, err.Code)
	assert.Equal(t, 500, err.HTTPStatus())
	assert.Equal(t, cause, err.Unwrap())
}

func TestNormalizeError(t *testing.T) {
	assert.Nil(t, NormalizeError(nil))

	appErr := NotFound("test")
	result := NormalizeError(appErr)
	assert.Equal(t, appErr, result)

	result = NormalizeError(ErrNoRows)
	assert.Equal(t, ErrCodeNotFound, result.Code)

	unknownErr := errors.New("unknown")
	result = NormalizeError(unknownErr)
	assert.Equal(t, ErrCodeInternal, result.Code)
	assert.Equal(t, unknownErr, result.Unwrap())
}

func TestErrorCode_HTTPStatus(t *testing.T) {
	assert.Equal(t, 400, ErrCodeBadRequest.HTTPStatus())
	assert.Equal(t, 404, ErrCodeNotFound.HTTPStatus())
	assert.Equal(t, 500, ErrCodeInternal.HTTPStatus())
	assert.Equal(t, 500, ErrorCode("UNKNOWN").HTTPStatus())
}

func TestWithContext(t *testing.T) {
	err := New(ErrCodeNotFound, "test").
		WithContext("trace-123", "req-456", "GetUserByID")
	assert.Equal(t, "trace-123", err.TraceID)
	assert.Equal(t, "req-456", err.RequestID)
	assert.Equal(t, "GetUserByID", err.Operation)
}

func TestErrorCode_AllCodes(t *testing.T) {
	codes := []ErrorCode{
		ErrCodeBadRequest, ErrCodeValidation, ErrCodeNotFound,
		ErrCodeConflict, ErrCodeUnauthorized, ErrCodeForbidden,
		ErrCodeInternal, ErrCodeDatabase, ErrCodeExternal,
	}
	for _, code := range codes {
		assert.GreaterOrEqual(t, code.HTTPStatus(), 100)
		assert.LessOrEqual(t, code.HTTPStatus(), 599)
	}
}
