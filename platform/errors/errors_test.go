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