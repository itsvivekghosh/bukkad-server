package util

import (
	"math"
	"testing"
	"time"
)

func TestOTPGenerator_Generate(t *testing.T) {
	gen := NewOTPGenerator()
	otp, err := gen.Generate()
	if err != nil {
		t.Fatalf("failed to generate OTP: %v", err)
	}
	if len(otp) != 6 {
		t.Fatalf("expected 6-digit OTP, got %s", otp)
	}
}

func TestPriceCalculator_CalculateTotal(t *testing.T) {
	calc := NewPriceCalculator()

	total := calc.CalculateTotal(100.0, 0.18, 10.0)
	expected := math.Round((100.0-10.0+100.0*0.18)*100) / 100
	if total != expected {
		t.Fatalf("expected %.2f, got %.2f", expected, total)
	}

	// Negative discount should floor at 0
	total = calc.CalculateTotal(10.0, 0.0, 50.0)
	if total != 0 {
		t.Fatalf("expected 0 for negative discounted subtotal, got %.2f", total)
	}
}

func TestDistanceCalculator_CalculateDistance(t *testing.T) {
	calc := NewDistanceCalculator()

	// Same point should be 0
	dist := calc.CalculateDistance(12.9716, 77.5946, 12.9716, 77.5946)
	if dist > 0.001 {
		t.Fatalf("expected ~0 for same point, got %.4f km", dist)
	}

	// Different points should be positive
	dist = calc.CalculateDistance(12.9716, 77.5946, 19.0760, 72.8777)
	if dist <= 0 {
		t.Fatal("expected positive distance for different points")
	}
}

func TestGeohashUtils_Encode(t *testing.T) {
	geo := &GeohashUtils{}
	hash := geo.Encode(12.9716, 77.5946, 5)
	if len(hash) != 5 {
		t.Fatalf("expected 5-character geohash, got %s", hash)
	}
}

func TestPaginationUtils_ValidatePage(t *testing.T) {
	util := &PaginationUtils{}

	page, limit := util.ValidatePage(0, 0)
	if page != 1 || limit != 20 {
		t.Fatalf("expected page=1, limit=20, got page=%d, limit=%d", page, limit)
	}

	page, limit = util.ValidatePage(5, 200)
	if page != 5 || limit != 100 {
		t.Fatalf("expected page=5, limit=100, got page=%d, limit=%d", page, limit)
	}

	page, limit = util.ValidatePage(1, 10)
	if page != 1 || limit != 10 {
		t.Fatalf("expected page=1, limit=10, got page=%d, limit=%d", page, limit)
	}
}

func TestPaginationUtils_Offset(t *testing.T) {
	util := &PaginationUtils{}
	if util.Offset(1, 20) != 0 {
		t.Fatal("expected offset 0 for page 1")
	}
	if util.Offset(2, 20) != 20 {
		t.Fatal("expected offset 20 for page 2")
	}
	if util.Offset(3, 10) != 20 {
		t.Fatal("expected offset 20 for page 3 with limit 10")
	}
}

func TestValidationUtils(t *testing.T) {
	v := &ValidationUtils{}
	if !v.IsValidEmail("test@example.com") {
		t.Fatal("expected test@example.com to be valid")
	}
	if v.IsValidEmail("invalid") {
		t.Fatal("expected invalid to be invalid email")
	}
	if !v.IsValidPhone("9876543210") {
		t.Fatal("expected valid phone")
	}
	if v.IsValidPhone("123") {
		t.Fatal("expected short phone to be invalid")
	}
}

func TestLogRedactor(t *testing.T) {
	r := &LogRedactor{}
	data := map[string]interface{}{
		"username": "john",
		"password": "secret123",
		"email":    "john@example.com",
	}
	redacted := r.Redact(data, "password")
	if redacted["password"] != "[REDACTED]" {
		t.Fatal("expected password to be redacted")
	}
	if redacted["username"] != "john" {
		t.Fatal("expected username to remain")
	}
	if redacted["email"] != "john@example.com" {
		t.Fatal("expected email to remain")
	}
}

func TestDateTimeUtils(t *testing.T) {
	dt := &DateTimeUtils{}
	now := dt.Now()
	if now.After(time.Now().Add(1*time.Second)) {
		t.Fatal("expected current time")
	}

	t1, err := dt.Parse("2026-01-15", "2006-01-02")
	if err != nil {
		t.Fatalf("failed to parse date: %v", err)
	}
	if t1.Year() != 2026 || t1.Month() != 1 || t1.Day() != 15 {
		t.Fatal("expected 2026-01-15")
	}
}

func TestCursorUtils(t *testing.T) {
	c := &CursorUtils{}
	encoded := c.EncodeCursor("abc123")
	if encoded != "abc123" {
		t.Fatalf("expected abc123, got %s", encoded)
	}
	decoded := c.DecodeCursor("abc123")
	if decoded != "abc123" {
		t.Fatalf("expected abc123, got %s", decoded)
	}
}
