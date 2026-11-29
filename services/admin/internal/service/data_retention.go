package service

import "time"

// DataRetentionService computes retention eligibility.
type DataRetentionService struct{}

// NewDataRetentionService creates a retention service.
func NewDataRetentionService() *DataRetentionService { return &DataRetentionService{} }

// RetentionPolicy defines retention durations.
type RetentionPolicy struct {
	Entity     string
	MaxAgeDays int
}

// IsExpired reports whether a record created at createdAt is past retention.
func (s *DataRetentionService) IsExpired(createdAt time.Time, policy RetentionPolicy) bool {
	if policy.MaxAgeDays <= 0 {
		return false
	}
	return time.Since(createdAt) > time.Duration(policy.MaxAgeDays)*24*time.Hour
}

// EligibleForDeletion returns entities past their retention.
func (s *DataRetentionService) EligibleForDeletion(records map[string]time.Time, policies map[string]RetentionPolicy) []string {
	var out []string
	for entity, created := range records {
		if p, ok := policies[entity]; ok && s.IsExpired(created, p) {
			out = append(out, entity)
		}
	}
	return out
}