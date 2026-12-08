package validator

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type testStruct struct {
	Name  string `validate:"required"`
	Email string `validate:"required,email"`
	Age   int    `validate:"gte=0,lte=150"`
	Role  string `validate:"oneof=admin user moderator"`
}

func TestValidateStruct_Success(t *testing.T) {
	s := testStruct{Name: "John", Email: "john@example.com", Age: 30, Role: "admin"}
	assert.NoError(t, ValidateStruct(s))
}

func TestValidateStruct_Required(t *testing.T) {
	s := testStruct{Name: "", Email: "john@example.com", Age: 30, Role: "user"}
	err := ValidateStruct(s)
	assert.Error(t, err)
	verr, ok := err.(*ValidationError)
	assert.True(t, ok)
	assert.Contains(t, verr.Message, "validation failed")
	assert.Greater(t, len(verr.Details), 0)
}

func TestValidateStruct_Email(t *testing.T) {
	s := testStruct{Name: "John", Email: "not-an-email", Age: 30, Role: "user"}
	err := ValidateStruct(s)
	assert.Error(t, err)
	verr, ok := err.(*ValidationError)
	assert.True(t, ok)
	assert.Contains(t, verr.Message, "validation failed")
}

func TestValidateStruct_Range(t *testing.T) {
	s := testStruct{Name: "John", Email: "john@example.com", Age: 200, Role: "user"}
	err := ValidateStruct(s)
	assert.Error(t, err)
}

func TestValidateStruct_OneOf(t *testing.T) {
	s := testStruct{Name: "John", Email: "john@example.com", Age: 30, Role: "superuser"}
	err := ValidateStruct(s)
	assert.Error(t, err)
}

func TestValidationError_Error(t *testing.T) {
	verr := &ValidationError{Message: "test error"}
	assert.Equal(t, "test error", verr.Error())
}

func TestValidateStruct_AllValid(t *testing.T) {
	tests := []testStruct{
		{Name: "Alice", Email: "alice@test.com", Age: 25, Role: "user"},
		{Name: "Bob", Email: "bob@test.com", Age: 65, Role: "moderator"},
		{Name: "Carol", Email: "carol@test.com", Age: 100, Role: "admin"},
	}
	for _, s := range tests {
		assert.NoError(t, ValidateStruct(s))
	}
}
