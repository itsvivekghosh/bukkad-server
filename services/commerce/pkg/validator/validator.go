package validator

import (
	"sync"
	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate
var once sync.Once

func getValidator() *validator.Validate { once.Do(func() { validate = validator.New() }); return validate }

type FieldError struct { Field string `json:"field"`; Message string `json:"message"` }
type ValidationError struct { Message string `json:"message"`; Details []FieldError `json:"details"` }
func (v *ValidationError) Error() string { return v.Message }

func ValidateStruct(s any) error {
	v := getValidator()
	if err := v.Struct(s); err != nil {
		fieldErrors := make([]FieldError, 0)
		for _, err := range err.(validator.ValidationErrors) {
			fieldErrors = append(fieldErrors, FieldError{Field: err.Field(), Message: validationMessage(err)})
		}
		return &ValidationError{Message: "validation failed", Details: fieldErrors}
	}
	return nil
}

func validationMessage(err validator.FieldError) string {
	switch err.Tag() {
	case "required": return err.Field() + " is required"
	case "email": return err.Field() + " must be a valid email"
	case "min": return err.Field() + " must be at least " + err.Param() + " characters"
	case "max": return err.Field() + " must be at most " + err.Param() + " characters"
	case "len": return err.Field() + " must be exactly " + err.Param() + " characters"
	case "gte": return err.Field() + " must be >= " + err.Param()
	case "lte": return err.Field() + " must be <= " + err.Param()
	default: return err.Field() + " failed validation: " + err.Tag()
	}
}
