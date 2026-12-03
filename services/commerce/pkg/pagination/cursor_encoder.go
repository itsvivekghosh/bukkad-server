package pagination

import (
	"strconv"
)

// CursorEncoder encodes/decodes cursor values.
type CursorEncoder struct{}

// Encode encodes a cursor value (e.g., timestamp or ID).
func (c *CursorEncoder) Encode(value interface{}) string {
	switch v := value.(type) {
	case string:
		return v
	case int64:
		return strconv.FormatInt(v, 10)
	case int:
		return strconv.Itoa(v)
	default:
		return ""
	}
}

// Decode decodes a cursor value to int64.
func (c *CursorEncoder) Decode(cursor string) (int64, error) {
	return strconv.ParseInt(cursor, 10, 64)
}