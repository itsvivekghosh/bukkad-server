package validator

import (
	"reflect"
	"testing"

	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"
)

// testFieldError implements validator.FieldError for testing
type testFieldError struct {
	tag   string
	param string
}

func (e *testFieldError) StructField() string      { return "" }
func (e *testFieldError) Struct(struct{}) bool      { return false }
func (e *testFieldError) Tag() string               { return e.tag }
func (e *testFieldError) ActualTag() string         { return e.tag }
func (e *testFieldError) Param() string             { return e.param }
func (e *testFieldError) Kind() reflect.Kind        { return reflect.String }
func (e *testFieldError) Value() interface{}        { return "x" }
func (e *testFieldError) Type() reflect.Type        { return reflect.TypeOf("") }
func (e *testFieldError) Field() string             { return "field" }
func (e *testFieldError) Namespace() string         { return "test.field" }
func (e *testFieldError) StructNamespace() string   { return "test" }
func (e *testFieldError) FieldName() string         { return "field" }
func (e *testFieldError) AltName() string           { return "" }
func (e *testFieldError) Translate(ut ut.Translator) string { return "" }
func (e *testFieldError) Error() string             { return "field failed validation: " + e.tag }

func fieldErrorFor(tag, param string) validator.FieldError {
	return &testFieldError{tag: tag, param: param}
}

type sample struct {
	Name     string `validate:"required"`
	Email    string `validate:"required,email"`
	Pass     string `validate:"min=3,max=10"`
	Age      int    `validate:"gte=18,lte=120"`
	Code     string `validate:"len=4"`
	Rank     int    `validate:"gte=1"`
	Opt      string `validate:"omitempty,min=2"`
	Anything string `validate:"omitempty,alpha"`
}

func TestValidateStructValid(t *testing.T) {
	err := ValidateStruct(sample{
		Name: "bob", Email: "bob@example.com", Pass: "secret", Age: 30, Code: "abcd", Rank: 2,
	})
	require.NoError(t, err)
}

func TestValidateStructErrors(t *testing.T) {
	err := ValidateStruct(sample{})
	require.Error(t, err)
	ve, ok := err.(*ValidationError)
	require.True(t, ok)
	require.Equal(t, "validation failed", ve.Message)
	require.NotEmpty(t, ve.Details)

	fields := map[string]string{}
	for _, d := range ve.Details {
		fields[d.Field] = d.Message
	}
	require.Contains(t, fields["Name"], "is required")
	require.Contains(t, fields["Email"], "is required")
	require.Contains(t, fields["Pass"], "must be at least 3 characters")
	require.Contains(t, fields["Age"], "must be >= 18")
	require.Contains(t, fields["Code"], "must be exactly 4 characters")
	require.Contains(t, fields["Rank"], "must be >= 1")
}

func TestValidationErrorTags(t *testing.T) {
	tests := []struct {
		name string
		tag  string
		param string
		want string
	}{
		{"required", "required", "", "field is required"},
		{"email", "email", "", "field must be a valid email"},
		{"min", "min", "5", "field must be at least 5 characters"},
		{"max", "max", "5", "field must be at most 5 characters"},
		{"len", "len", "3", "field must be exactly 3 characters"},
		{"gte", "gte", "2", "field must be >= 2"},
		{"lte", "lte", "9", "field must be <= 9"},
		{"other", "alpha", "", "field failed validation: alpha"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := validationMessage(fieldErrorFor(tc.tag, tc.param))
			require.Equal(t, tc.want, got)
		})
	}
}

type tagged struct {
	F string `validate:"eq=5"`
}

func TestValidationMessageUnknownTag(t *testing.T) {
	err := ValidateStruct(tagged{F: "x"})
	require.Error(t, err)
	ve := err.(*ValidationError)
	require.Equal(t, "F failed validation: eq", ve.Details[0].Message)
}

// func TestLoggerHelpers(t *testing.T) {
// 	l := newTestLogger(t)
// 	require.NotNil(t, l)
// }