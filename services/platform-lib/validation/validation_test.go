package validation

import (
	"testing"
)

func TestValidation_Required(t *testing.T) {
	v := NewValidator()
	v.Required("name", "")
	if !v.HasErrors() {
		t.Fatal("expected error for empty field")
	}
	if len(v.Errors()) != 1 {
		t.Fatalf("expected 1 error, got %d", len(v.Errors()))
	}
	if v.Errors()[0] != "name: is required" {
		t.Fatalf("expected 'name: is required', got %s", v.Errors()[0])
	}
}

func TestValidation_Required_NotEmpty(t *testing.T) {
	v := NewValidator()
	v.Required("name", "test")
	if v.HasErrors() {
		t.Fatal("expected no errors for non-empty field")
	}
	if len(v.Errors()) != 0 {
		t.Fatalf("expected 0 errors, got %d", len(v.Errors()))
	}
}

func TestValidation_MinLength(t *testing.T) {
	v := NewValidator()
	v.MinLength("password", "short", 8)
	if !v.HasErrors() {
		t.Fatal("expected error for short password")
	}
	if v.Errors()[0] != "password: must be at least 8 characters" {
		t.Fatalf("expected 'password: must be at least 8 characters', got %s", v.Errors()[0])
	}
}

func TestValidation_MaxLength(t *testing.T) {
	v := NewValidator()
	v.MaxLength("password", "thisisaverylongpassword", 8)
	if !v.HasErrors() {
		t.Fatal("expected error for long password")
	}
	if v.Errors()[0] != "password: must be at most 8 characters" {
		t.Fatalf("expected 'password: must be at most 8 characters', got %s", v.Errors()[0])
	}
}

func TestValidation_Email(t *testing.T) {
	v := NewValidator()
	v.Email("email", "not-an-email")
	if !v.HasErrors() {
		t.Fatal("expected error for invalid email")
	}
	if v.Errors()[0] != "email: must be a valid email address" {
		t.Fatalf("expected 'email: must be a valid email address', got %s", v.Errors()[0])
	}
}

func TestValidation_Email_Valid(t *testing.T) {
	v := NewValidator()
	v.Email("email", "test@example.com")
	if v.HasErrors() {
		t.Fatalf("expected no errors for valid email, got %s", v.Error())
	}
}

func TestValidation_Min(t *testing.T) {
	v := NewValidator()
	v.Min("age", 5.0, 18)
	if !v.HasErrors() {
		t.Fatal("expected error for value < min")
	}
	if v.Errors()[0] != "age: must be at least 18" {
		t.Fatalf("expected 'age: must be at least 18', got %s", v.Errors()[0])
	}
}

func TestValidation_Max(t *testing.T) {
	v := NewValidator()
	v.Max("age", 25.0, 18)
	if !v.HasErrors() {
		t.Fatal("expected error for value > max")
	}
	if v.Errors()[0] != "age: must be at most 18" {
		t.Fatalf("expected 'age: must be at most 18', got %s", v.Errors()[0])
	}
}

func TestValidation_OneOf(t *testing.T) {
	v := NewValidator()
	v.OneOf("role", "superuser", "admin", "user")
	if !v.HasErrors() {
		t.Fatal("expected error for invalid role")
	}
	if v.Errors()[0] != "role: must be one of [admin user]" {
		t.Fatalf("expected 'role: must be one of [admin user]', got %s", v.Errors()[0])
	}
}

func TestValidation_OneOf_Valid(t *testing.T) {
	v := NewValidator()
	v.OneOf("role", "admin", "admin", "user")
	if v.HasErrors() {
		t.Fatalf("expected no errors for valid role, got %s", v.Error())
	}
}

func TestValidation_Regex(t *testing.T) {
	v := NewValidator()
	v.Regex("code", "abc123", `^[a-z]+$`)
	if !v.HasErrors() {
		t.Fatal("expected error for non-alpha characters")
	}
	if v.Errors()[0] != "code: must match pattern ^[a-z]+$" {
		t.Fatalf("expected 'code: must match pattern ^[a-z]+$', got %s", v.Errors()[0])
	}
}

func TestValidation_Len(t *testing.T) {
	v := NewValidator()
	v.Len("code", "ab", 3)
	if !v.HasErrors() {
		t.Fatal("expected error for short code")
	}
	if v.Errors()[0] != "code: must be exactly 3 characters" {
		t.Fatalf("expected 'code: must be exactly 3 characters', got %s", v.Errors()[0])
	}
}

func TestValidation_IsASCII(t *testing.T) {
	v := NewValidator()
	v.IsASCII("name", "héllo")
	if !v.HasErrors() {
		t.Fatal("expected error for non-ASCII characters")
	}
	if v.Errors()[0] != "name: must contain only ASCII characters" {
		t.Fatalf("expected 'name: must contain only ASCII characters', got %s", v.Errors()[0])
	}
}

func TestValidation_NoHTML(t *testing.T) {
	v := NewValidator()
	v.NoHTML("comment", "<script>alert('xss')</script>")
	if !v.HasErrors() {
		t.Fatal("expected error for HTML content")
	}
	if v.Errors()[0] != "comment: must not contain HTML tags" {
		t.Fatalf("expected 'comment: must not contain HTML tags', got %s", v.Errors()[0])
	}
}

func TestValidation_UUID(t *testing.T) {
	v := NewValidator()
	v.UUID("id", "not-a-uuid")
	if !v.HasErrors() {
		t.Fatal("expected error for invalid UUID")
	}
	if v.Errors()[0] != "id: must be a valid UUID" {
		t.Fatalf("expected 'id: must be a valid UUID', got %s", v.Errors()[0])
	}
}

func TestValidation_UUID_Valid(t *testing.T) {
	v := NewValidator()
	v.UUID("id", "550e8400-e29b-41d4-a716-446655440000")
	if v.HasErrors() {
		t.Fatalf("expected no errors for valid UUID, got %s", v.Error())
	}
}
