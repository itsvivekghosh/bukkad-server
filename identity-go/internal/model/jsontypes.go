package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
)

// JSONMap is a string-keyed JSON object that round-trips through
// PostgreSQL jsonb columns.
type JSONMap map[string]interface{}

// Value implements driver.Valuer so JSONMap can be written to jsonb columns.
func (m JSONMap) Value() (driver.Value, error) {
	if m == nil {
		return "{}", nil
	}
	b, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

// Scan implements sql.Scanner so JSONMap can be read from jsonb columns.
func (m *JSONMap) Scan(src interface{}) error {
	if src == nil {
		*m = JSONMap{}
		return nil
	}
	var raw []byte
	switch v := src.(type) {
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		return errors.New("unsupported type for JSONMap")
	}
	if len(raw) == 0 {
		*m = JSONMap{}
		return nil
	}
	return json.Unmarshal(raw, m)
}

// MarshalJSON returns the underlying map as JSON.
func (m JSONMap) MarshalJSON() ([]byte, error) {
	if m == nil {
		return []byte("{}"), nil
	}
	return json.Marshal(map[string]interface{}(m))
}

// JSONSlice is a JSON array that round-trips through PostgreSQL jsonb columns.
type JSONSlice []interface{}

// Value implements driver.Valuer.
func (s JSONSlice) Value() (driver.Value, error) {
	if s == nil {
		return "[]", nil
	}
	b, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

// Scan implements sql.Scanner.
func (s *JSONSlice) Scan(src interface{}) error {
	if src == nil {
		*s = JSONSlice{}
		return nil
	}
	var raw []byte
	switch v := src.(type) {
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		return errors.New("unsupported type for JSONSlice")
	}
	if len(raw) == 0 {
		*s = JSONSlice{}
		return nil
	}
	return json.Unmarshal(raw, s)
}

// MarshalJSON returns the underlying slice as JSON.
func (s JSONSlice) MarshalJSON() ([]byte, error) {
	if s == nil {
		return []byte("[]"), nil
	}
	return json.Marshal([]interface{}(s))
}

// StringSlice is a []string that round-trips through PostgreSQL text[] columns.
type StringSlice []string

// Value implements driver.Valuer for text[] columns.
func (s StringSlice) Value() (driver.Value, error) {
	if s == nil {
		return "{}", nil
	}
	b, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

// Scan implements sql.Scanner for text[] columns.
func (s *StringSlice) Scan(src interface{}) error {
	if src == nil {
		*s = StringSlice{}
		return nil
	}
	var raw []byte
	switch v := src.(type) {
	case []byte:
		raw = v
	case string:
		raw = []byte(v)
	default:
		return errors.New("unsupported type for StringSlice")
	}
	if len(raw) == 0 {
		*s = StringSlice{}
		return nil
	}
	// PostgreSQL text[] arrives as {a,b,c}; accept JSON as well.
	if raw[0] == '[' {
		var out []string
		if err := json.Unmarshal(raw, &out); err != nil {
			return err
		}
		*s = out
		return nil
	}
	return nil
}