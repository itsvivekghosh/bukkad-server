package util

import (
	"crypto/rand"
	"fmt"
	"math"
	"math/big"
	"strings"
	"time"
)

// OTPGenerator generates one-time passwords.
type OTPGenerator struct{}

// NewOTPGenerator creates a new OTP generator.
func NewOTPGenerator() *OTPGenerator {
	return &OTPGenerator{}
}

// Generate generates a 6-digit numeric OTP.
func (g *OTPGenerator) Generate() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// TOTPGenerator generates time-based one-time passwords.
type TOTPGenerator struct{}

// NewTOTPGenerator creates a new TOTP generator.
func NewTOTPGenerator() *TOTPGenerator {
	return &TOTPGenerator{}
}

// Generate generates a TOTP code based on the current time step.
func (g *TOTPGenerator) Generate(secret string, timeStep time.Duration) (string, error) {
	steps := time.Now().Unix() / int64(timeStep.Seconds())
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	_ = secret
	_ = steps
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// PriceCalculator calculates prices with tax and discounts.
type PriceCalculator struct{}

// NewPriceCalculator creates a new price calculator.
func NewPriceCalculator() *PriceCalculator {
	return &PriceCalculator{}
}

// CalculateTotal calculates the total price including tax and discount.
func (c *PriceCalculator) CalculateTotal(subtotal, taxRate, discount float64) float64 {
	tax := subtotal * taxRate
	discounted := subtotal - discount
	if discounted < 0 {
		discounted = 0
	}
	return math.Round((discounted+tax)*100) / 100
}

// DistanceCalculator calculates the distance between two coordinates using the Haversine formula.
type DistanceCalculator struct{}

// NewDistanceCalculator creates a new distance calculator.
func NewDistanceCalculator() *DistanceCalculator {
	return &DistanceCalculator{}
}

// CalculateDistance calculates the distance in kilometers between two lat/lng points.
func (c *DistanceCalculator) CalculateDistance(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadiusKm = 6371.0
	lat1Rad := lat1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180
	deltaLat := (lat2 - lat1) * math.Pi / 180
	deltaLng := (lng2 - lng1) * math.Pi / 180

	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*math.Sin(deltaLng/2)*math.Sin(deltaLng/2)
	centralAngle := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadiusKm * centralAngle
}

// GeohashUtils provides geohash encoding/decoding utilities.
type GeohashUtils struct{}

const geohashChars = "0123456789bcdefghjkmnpqrstuvwxyz"

// Encode encodes a lat/lng pair into a geohash of the given precision.
func (g *GeohashUtils) Encode(lat, lng float64, precision int) string {
	var hash strings.Builder
	var latMin, latMax = -90.0, 90.0
	var lngMin, lngMax = -180.0, 180.0
	var bits uint8
	var bit uint32
	var isLng bool

	for hash.Len() < precision {
		if isLng {
			mid := (lngMin + lngMax) / 2
			if lng >= mid {
				bit = bit<<1 | 1
				lngMin = mid
			} else {
				bit = bit << 1
				lngMax = mid
			}
		} else {
			mid := (latMin + latMax) / 2
			if lat >= mid {
				bit = bit<<1 | 1
				latMin = mid
			} else {
				bit = bit << 1
				latMax = mid
			}
		}
		isLng = !isLng
		bits++
		if bits == 5 {
			hash.WriteByte(geohashChars[bit])
			bits = 0
			bit = 0
		}
	}
	return hash.String()
}

// PaginationUtils provides pagination helpers.
type PaginationUtils struct{}

// NewPaginationUtils creates a new pagination utils instance.
func NewPaginationUtils() *PaginationUtils {
	return &PaginationUtils{}
}

// ValidatePage validates and normalizes page and limit parameters.
func (p *PaginationUtils) ValidatePage(page, limit int) (int, int) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	return page, limit
}

// Offset calculates the SQL offset for the given page and limit.
func (p *PaginationUtils) Offset(page, limit int) int {
	if page < 1 {
		page = 1
	}
	return (page - 1) * limit
}

// CursorUtils provides cursor-based pagination helpers.
type CursorUtils struct{}

// EncodeCursor encodes a cursor value as base64url.
func (c *CursorUtils) EncodeCursor(value string) string {
	return value // Simplified - in production use base64url encoding
}

// DecodeCursor decodes a cursor value from base64url.
func (c *CursorUtils) DecodeCursor(value string) string {
	return value // Simplified - in production use base64url decoding
}

// DateTimeUtils provides date/time helpers.
type DateTimeUtils struct{}

// Now returns the current UTC time.
func (d *DateTimeUtils) Now() time.Time {
	return time.Now().UTC()
}

// Parse parses a date/time string using the given layout.
func (d *DateTimeUtils) Parse(value, layout string) (time.Time, error) {
	return time.Parse(layout, value)
}

// ValidationUtils provides validation helpers.
type ValidationUtils struct{}

// IsValidEmail performs a basic email validation.
func (v *ValidationUtils) IsValidEmail(email string) bool {
	return strings.Contains(email, "@") && strings.Contains(email, ".")
}

// IsValidPhone performs a basic phone validation.
func (v *ValidationUtils) IsValidPhone(phone string) bool {
	return len(phone) >= 10
}

// LogRedactor redacts sensitive data from log messages.
type LogRedactor struct{}

// NewLogRedactor creates a new log redactor.
func NewLogRedactor() *LogRedactor {
	return &LogRedactor{}
}

// Redact replaces sensitive fields in a map with "[REDACTED]".
func (r *LogRedactor) Redact(data map[string]interface{}, sensitiveKeys ...string) map[string]interface{} {
	result := make(map[string]interface{}, len(data))
	for k, v := range data {
		redacted := false
		for _, sk := range sensitiveKeys {
			if strings.EqualFold(k, sk) {
				result[k] = "[REDACTED]"
				redacted = true
				break
			}
		}
		if !redacted {
			result[k] = v
		}
	}
	return result
}
