package errors_test

import (
	"testing"

	"github.com/bhukkad/platform/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewError(t *testing.T) {
	err := errors.New("NOT_FOUND", "resource not found")
	require.NotNil(t, err)
	
	assert.Equal(t, "NOT_FOUND", err.Code)
	assert.Equal(t, "resource not found", err.Message)
	assert.Equal(t, "NOT_FOUND: resource not found", err.Error())
}

func TestNewError_WithDetails(t *testing.T) {
	err := errors.New("NOT_FOUND", "resource not found").
		WithDetail("resource_id", "123").
		WithDetail("resource_type", "order")
	
	require.NotNil(t, err)
	assert.Equal(t, "123", err.Details["resource_id"])
	assert.Equal(t, "order", err.Details["resource_type"])
}

func TestNewError_WithCause(t *testing.T) {
	cause := errors.New("INTERNAL", "underlying error")
	err := errors.Wrap(cause, "WRAPPED", "wrapped error")
	
	require.NotNil(t, err)
	assert.Equal(t, cause, err.Err)
}

func TestError_Is(t *testing.T) {
	err1 := errors.New("NOT_FOUND", "not found")
	err2 := errors.New("NOT_FOUND", "also not found")
	err3 := errors.New("INTERNAL", "internal")
	
	// Same code should match via IsNotFound
	assert.True(t, errors.IsNotFound(err1))
	assert.True(t, errors.IsNotFound(err2))
	
	// Different code should not match
	assert.False(t, errors.IsNotFound(err3))
	
	// Standard error should not match
	assert.False(t, errors.IsNotFound(assert.AnError))
}

func TestError_Wrap(t *testing.T) {
	original := errors.New("ORIGINAL", "original error")
	wrapped := errors.Wrap(original, "WRAPPED", "wrapped")
	
	require.NotNil(t, wrapped)
	assert.Contains(t, wrapped.Error(), "original error")
	assert.Contains(t, wrapped.Error(), "wrapped")
}

func TestError_Wrapf(t *testing.T) {
	original := errors.New("ORIGINAL", "original error")
	wrapped := errors.Wrap(original, "WRAPPED", "wrapped with format")
	
	require.NotNil(t, wrapped)
	assert.Contains(t, wrapped.Error(), "original error")
	assert.Contains(t, wrapped.Error(), "wrapped with format")
}

func TestError_Codes(t *testing.T) {
	codes := []string{
		"OK",
		"INTERNAL",
		"NOT_FOUND",
		"INVALID_ARGUMENT",
		"UNAUTHENTICATED",
		"PERMISSION_DENIED",
		"ALREADY_EXISTS",
		"FAILED_PRECONDITION",
		"ABORTED",
		"OUT_OF_RANGE",
		"UNIMPLEMENTED",
		"UNAVAILABLE",
		"DATA_LOSS",
		"DEADLINE_EXCEEDED",
	}
	
	for _, code := range codes {
		err := errors.New(code, "test")
		assert.Equal(t, code, err.Code)
	}
}

func TestError_WithMetadata(t *testing.T) {
	err := errors.New("INTERNAL", "test").
		WithDetail("request_id", "req-123").
		WithDetail("trace_id", "trace-456")
	
	assert.Equal(t, "req-123", err.Details["request_id"])
	assert.Equal(t, "trace-456", err.Details["trace_id"])
	assert.Equal(t, "", err.Details["nonexistent"])
}

func TestIsNotFound(t *testing.T) {
	err := errors.New("NOT_FOUND", "not found")
	assert.True(t, errors.IsNotFound(err))
	assert.False(t, errors.IsNotFound(assert.AnError))
}

func TestIsAlreadyExists(t *testing.T) {
	err := errors.New("ALREADY_EXISTS", "already exists")
	assert.True(t, errors.IsAlreadyExists(err))
}

func TestIsInvalidArgument(t *testing.T) {
	err := errors.New("INVALID_ARGUMENT", "invalid")
	assert.True(t, errors.IsInvalidArgument(err))
}

func TestIsUnauthenticated(t *testing.T) {
	err := errors.New("UNAUTHENTICATED", "unauthenticated")
	assert.True(t, errors.IsUnauthenticated(err))
}

func TestIsPermissionDenied(t *testing.T) {
	err := errors.New("PERMISSION_DENIED", "denied")
	assert.True(t, errors.IsPermissionDenied(err))
}

func TestIsInternal(t *testing.T) {
	err := errors.New("INTERNAL", "internal")
	assert.True(t, errors.IsInternal(err))
}