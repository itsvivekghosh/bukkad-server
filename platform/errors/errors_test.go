package errors

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestError_New(t *testing.T) {
	err := New("ERR_TEST", "test error")
	assert.Error(t, err)
	assert.Equal(t, "ERR_TEST", err.Code)
	assert.Equal(t, "test error", err.Message)
}

func TestError_Wrap(t *testing.T) {
	orig := New("ERR_ORIG", "original error")
	wrapped := Wrap(orig, "ERR_WRAP", "wrapped message")
	assert.Error(t, wrapped)
	assert.Contains(t, wrapped.Error(), "wrapped message")
	assert.ErrorIs(t, wrapped, orig)
}

type customError struct {
	code    int
	message string
}

func (e customError) Error() string {
	return e.message
}

func TestError_CustomError(t *testing.T) {
	e := customError{code: 404, message: "not found"}
	assert.Equal(t, 404, e.code)
	assert.Equal(t, "not found", e.message)
	assert.Equal(t, "not found", e.Error())
}

func TestAppError_WithDetail(t *testing.T) {
	err := New("ERR_TEST", "test error")
	err.WithDetail("key", "value")
	assert.Equal(t, "value", err.Details["key"])
}

func TestIsNotFound(t *testing.T) {
	err := New("NOT_FOUND", "resource not found")
	assert.True(t, IsNotFound(err))

	err2 := New("ERR_TEST", "test error")
	assert.False(t, IsNotFound(err2))
}

func TestIsAlreadyExists(t *testing.T) {
	err := New("ALREADY_EXISTS", "resource already exists")
	assert.True(t, IsAlreadyExists(err))

	err2 := New("ERR_TEST", "test error")
	assert.False(t, IsAlreadyExists(err2))
}

func TestIsInvalidArgument(t *testing.T) {
	err := New("INVALID_ARGUMENT", "invalid argument")
	assert.True(t, IsInvalidArgument(err))

	err2 := New("ERR_TEST", "test error")
	assert.False(t, IsInvalidArgument(err2))
}

func TestIsUnauthenticated(t *testing.T) {
	err := New("UNAUTHENTICATED", "unauthenticated")
	assert.True(t, IsUnauthenticated(err))

	err2 := New("ERR_TEST", "test error")
	assert.False(t, IsUnauthenticated(err2))
}

func TestIsPermissionDenied(t *testing.T) {
	err := New("PERMISSION_DENIED", "permission denied")
	assert.True(t, IsPermissionDenied(err))

	err2 := New("ERR_TEST", "test error")
	assert.False(t, IsPermissionDenied(err2))
}

func TestIsInternal(t *testing.T) {
	err := New("INTERNAL", "internal error")
	assert.True(t, IsInternal(err))

	err2 := New("ERR_TEST", "test error")
	assert.False(t, IsInternal(err2))
}