package specification

import (
	"gorm.io/gorm"
)

// UserFilterToSpec converts a UserFilter to a Specification.
func UserFilterToSpec(filter interface {
	GetEmail() string
	GetPhone() string
	GetFirstName() string
	GetLastName() string
	GetIsActive() *bool
	GetIsVerified() *bool
	GetSearch() string
}) Specification {
	builder := NewUserSpecification()

	if email := filter.GetEmail(); email != "" {
		builder.EmailLike(email)
	}
	if phone := filter.GetPhone(); phone != "" {
		builder.PhoneEquals(phone)
	}
	if firstName := filter.GetFirstName(); firstName != "" {
		builder.FirstNameLike(firstName)
	}
	if lastName := filter.GetLastName(); lastName != "" {
		builder.LastNameLike(lastName)
	}
	if isActive := filter.GetIsActive(); isActive != nil {
		builder.IsActive(*isActive)
	}
	if isVerified := filter.GetIsVerified(); isVerified != nil {
		builder.IsVerified(*isVerified)
	}
	if search := filter.GetSearch(); search != "" {
		builder.Search(search)
	}

	return builder.Build()
}

// UserSpecApplier applies a specification to a GORM query.
func UserSpecApplier(query *gorm.DB, spec Specification) *gorm.DB {
	if spec == nil {
		return query
	}
	sql, args := spec.ToSQL()
	if sql == "" {
		return query
	}
	return query.Where(sql, args...)
}