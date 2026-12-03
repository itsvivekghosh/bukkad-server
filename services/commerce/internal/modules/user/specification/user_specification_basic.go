package specification

// EmailEquals adds an email equality condition.
func (b *UserSpecificationBuilder) EmailEquals(email string) *UserSpecificationBuilder {
	if email != "" {
		b.whereClauses = append(b.whereClauses, "email = ?")
		b.args = append(b.args, email)
	}
	return b
}

// EmailLike adds an email LIKE condition (case-insensitive).
func (b *UserSpecificationBuilder) EmailLike(pattern string) *UserSpecificationBuilder {
	if pattern != "" {
		b.whereClauses = append(b.whereClauses, "email ILIKE ?")
		b.args = append(b.args, "%"+pattern+"%")
	}
	return b
}

// PhoneEquals adds a phone equality condition.
func (b *UserSpecificationBuilder) PhoneEquals(phone string) *UserSpecificationBuilder {
	if phone != "" {
		b.whereClauses = append(b.whereClauses, "phone = ?")
		b.args = append(b.args, phone)
	}
	return b
}

// FirstNameLike adds a first name LIKE condition.
func (b *UserSpecificationBuilder) FirstNameLike(pattern string) *UserSpecificationBuilder {
	if pattern != "" {
		b.whereClauses = append(b.whereClauses, "first_name ILIKE ?")
		b.args = append(b.args, "%"+pattern+"%")
	}
	return b
}

// LastNameLike adds a last name LIKE condition.
func (b *UserSpecificationBuilder) LastNameLike(pattern string) *UserSpecificationBuilder {
	if pattern != "" {
		b.whereClauses = append(b.whereClauses, "last_name ILIKE ?")
		b.args = append(b.args, "%"+pattern+"%")
	}
	return b
}

// FullNameLike adds a full name LIKE condition (concatenates first and last name).
func (b *UserSpecificationBuilder) FullNameLike(pattern string) *UserSpecificationBuilder {
	if pattern != "" {
		b.whereClauses = append(b.whereClauses, "(first_name || ' ' || last_name) ILIKE ?")
		b.args = append(b.args, "%"+pattern+"%")
	}
	return b
}

// IsActive adds an is_active condition.
func (b *UserSpecificationBuilder) IsActive(active bool) *UserSpecificationBuilder {
	b.whereClauses = append(b.whereClauses, "is_active = ?")
	b.args = append(b.args, active)
	return b
}

// IsVerified adds an is_verified condition.
func (b *UserSpecificationBuilder) IsVerified(verified bool) *UserSpecificationBuilder {
	b.whereClauses = append(b.whereClauses, "is_verified = ?")
	b.args = append(b.args, verified)
	return b
}