package specification

import (
	"strings"
)

// CreatedAfter adds a created_at > condition.
func (b *UserSpecificationBuilder) CreatedAfter(timestamp interface{}) *UserSpecificationBuilder {
	if timestamp != nil {
		b.whereClauses = append(b.whereClauses, "created_at > ?")
		b.args = append(b.args, timestamp)
	}
	return b
}

// CreatedBefore adds a created_at < condition.
func (b *UserSpecificationBuilder) CreatedBefore(timestamp interface{}) *UserSpecificationBuilder {
	if timestamp != nil {
		b.whereClauses = append(b.whereClauses, "created_at < ?")
		b.args = append(b.args, timestamp)
	}
	return b
}

// CreatedBetween adds a created_at BETWEEN condition.
func (b *UserSpecificationBuilder) CreatedBetween(start, end interface{}) *UserSpecificationBuilder {
	if start != nil && end != nil {
		b.whereClauses = append(b.whereClauses, "created_at BETWEEN ? AND ?")
		b.args = append(b.args, start, end)
	}
	return b
}

// IDIn adds an ID IN condition.
func (b *UserSpecificationBuilder) IDIn(ids []uint64) *UserSpecificationBuilder {
	if len(ids) > 0 {
		placeholders := make([]string, len(ids))
		for i := range ids {
			placeholders[i] = "?"
		}
		b.whereClauses = append(b.whereClauses, "id IN ("+strings.Join(placeholders, ",")+")")
		for _, id := range ids {
			b.args = append(b.args, id)
		}
	}
	return b
}

// EmailIn adds an email IN condition.
func (b *UserSpecificationBuilder) EmailIn(emails []string) *UserSpecificationBuilder {
	if len(emails) > 0 {
		placeholders := make([]string, len(emails))
		for i := range emails {
			placeholders[i] = "?"
		}
		b.whereClauses = append(b.whereClauses, "email IN ("+strings.Join(placeholders, ",")+")")
		for _, email := range emails {
			b.args = append(b.args, email)
		}
	}
	return b
}

// Search adds a full-text search across multiple fields.
func (b *UserSpecificationBuilder) Search(query string) *UserSpecificationBuilder {
	if query != "" {
		searchPattern := "%" + query + "%"
		b.whereClauses = append(b.whereClauses,
			"(email ILIKE ? OR first_name ILIKE ? OR last_name ILIKE ? OR phone ILIKE ?)")
		b.args = append(b.args, searchPattern, searchPattern, searchPattern, searchPattern)
	}
	return b
}