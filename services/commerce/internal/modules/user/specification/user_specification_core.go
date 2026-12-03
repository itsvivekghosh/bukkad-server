package specification

import (
	"gorm.io/gorm"
)

// UserSpecificationBuilder provides a fluent API for building user specifications.
type UserSpecificationBuilder struct {
	*BaseSpecification
}

// NewUserSpecification creates a new user specification builder.
func NewUserSpecification() *UserSpecificationBuilder {
	return &UserSpecificationBuilder{
		BaseSpecification: NewSpecification(),
	}
}

// Build returns the specification.
func (b *UserSpecificationBuilder) Build() Specification {
	return b.BaseSpecification
}

// Apply applies the specification to a GORM query.
func (b *UserSpecificationBuilder) Apply(query *gorm.DB) *gorm.DB {
	return b.BaseSpecification.Apply(query)
}