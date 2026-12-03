package specification

import (
	"strings"

	"gorm.io/gorm"
)

// Specification defines a database query specification.
// This is similar to Spring Data JPA's Specification interface.
type Specification interface {
	// ToSQL returns the WHERE clause and arguments for the specification.
	ToSQL() (string, []interface{})
}

// BaseSpecification provides common functionality for specifications.
type BaseSpecification struct {
	whereClauses []string
	args         []interface{}
}

// And combines this specification with another using AND.
func (s *BaseSpecification) And(other Specification) Specification {
	if other == nil {
		return s
	}
	otherSQL, otherArgs := other.ToSQL()
	if otherSQL == "" {
		return s
	}
	s.whereClauses = append(s.whereClauses, "("+otherSQL+")")
	s.args = append(s.args, otherArgs...)
	return s
}

// Or combines this specification with another using OR.
func (s *BaseSpecification) Or(other Specification) Specification {
	if other == nil {
		return s
	}
	otherSQL, otherArgs := other.ToSQL()
	if otherSQL == "" {
		return s
	}
	// Wrap existing clauses in parentheses if there are multiple
	if len(s.whereClauses) > 0 {
		s.whereClauses = []string{"(" + strings.Join(s.whereClauses, " AND ") + ")"}
	}
	s.whereClauses = append(s.whereClauses, "("+otherSQL+")")
	s.args = append(s.args, otherArgs...)
	return s
}

// ToSQL returns the combined WHERE clause and arguments.
func (s *BaseSpecification) ToSQL() (string, []interface{}) {
	if len(s.whereClauses) == 0 {
		return "", nil
	}
	return strings.Join(s.whereClauses, " AND "), s.args
}

// Apply applies the specification to a GORM query.
func (s *BaseSpecification) Apply(query *gorm.DB) *gorm.DB {
	sql, args := s.ToSQL()
	if sql == "" {
		return query
	}
	return query.Where(sql, args...)
}

// NewSpecification creates a new base specification.
func NewSpecification() *BaseSpecification {
	return &BaseSpecification{
		whereClauses: make([]string, 0),
		args:         make([]interface{}, 0),
	}
}