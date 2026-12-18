package validation

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type bindingSample struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Slug     string `json:"slug" binding:"omitempty,slug"`
	Code     string `json:"code" binding:"omitempty,numeric,len=6"`
}

func TestValidateStruct(t *testing.T) {
	assert.NoError(t, ValidateStruct(&bindingSample{Email: "a@b.co", Password: "password123", Slug: "my-tenant", Code: "123456"}))
	assert.Error(t, ValidateStruct(&bindingSample{Email: "", Password: "password123"}))
	assert.Error(t, ValidateStruct(&bindingSample{Email: "bad", Password: "password123"}))
	assert.Error(t, ValidateStruct(&bindingSample{Email: "a@b.co", Password: "short"}))
	assert.Error(t, ValidateStruct(&bindingSample{Email: "a@b.co", Password: "password123", Slug: "Bad Slug!"}))
	assert.Error(t, ValidateStruct(&bindingSample{Email: "a@b.co", Password: "password123", Code: "12a456"}))
	assert.NoError(t, ValidateStruct(&bindingSample{Email: "a@b.co", Password: "password123"}))
}
