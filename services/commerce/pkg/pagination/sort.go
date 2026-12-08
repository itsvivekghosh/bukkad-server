package pagination

import (
	"github.com/gofiber/fiber/v2"
)

// SortField represents a sort field with direction.
type SortField struct {
	Field     string
	Direction SortDirection
}

// SortDirection represents the sort direction.
type SortDirection string

const (
	SortAsc  SortDirection = "asc"
	SortDesc SortDirection = "desc"
)

// ParseSort parses sort parameter from query string.
// Format: field:direction (e.g., "created_at:desc,name:asc")
func ParseSort(c *fiber.Ctx, allowedFields []string) []SortField {
	sortParam := c.Query("sort")
	if sortParam == "" {
		return nil
	}

	allowed := make(map[string]bool)
	for _, f := range allowedFields {
		allowed[f] = true
	}

	var fields []SortField
	parts := splitAndTrim(sortParam, ",")
	for _, part := range parts {
		fieldParts := splitAndTrim(part, ":")
		if len(fieldParts) == 0 {
			continue
		}
		field := fieldParts[0]
		if !allowed[field] {
			continue
		}
		direction := SortAsc
		if len(fieldParts) > 1 && fieldParts[1] == "desc" {
			direction = SortDesc
		}
		fields = append(fields, SortField{Field: field, Direction: direction})
	}
	return fields
}

// SortClause generates SQL ORDER BY clause from sort fields.
func SortClause(fields []SortField) string {
	if len(fields) == 0 {
		return ""
	}
	clauses := make([]string, len(fields))
	for i, f := range fields {
		clauses[i] = f.Field + " " + string(f.Direction)
	}
	return "ORDER BY " + join(clauses, ", ")
}