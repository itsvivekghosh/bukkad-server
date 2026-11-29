package service

import (
	"errors"
)

// ConsentService manages user consent records.
type ConsentService struct{}

// NewConsentService creates a consent service.
func NewConsentService() *ConsentService { return &ConsentService{} }

// ConsentRecord is a consent entry.
type ConsentRecord struct {
	UserID      int64
	ConsentType string
	Granted     bool
}

// Validate checks that all required consent types are granted.
func (s *ConsentService) Validate(records []ConsentRecord, required []string) error {
	granted := make(map[string]bool)
	for _, r := range records {
		if r.Granted {
			granted[r.ConsentType] = true
		}
	}
	for _, req := range required {
		if !granted[req] {
			return errors.New("missing consent: " + req)
		}
	}
	return nil
}

// TenantMeteringService meters usage per tenant.
type TenantMeteringService struct{}

// NewTenantMeteringService creates a metering service.
func NewTenantMeteringService() *TenantMeteringService { return &TenantMeteringService{} }

// UsageRecord is a metered usage record.
type UsageRecord struct {
	TenantID int64
	Metric   string
	Value    float64
}

// Aggregate sums usage by metric for a tenant.
func (s *TenantMeteringService) Aggregate(records []UsageRecord, tenantID int64) map[string]float64 {
	out := make(map[string]float64)
	for _, r := range records {
		if r.TenantID == tenantID {
			out[r.Metric] += r.Value
		}
	}
	return out
}

// FraudAnalyticsService computes fraud statistics.
type FraudAnalyticsService struct{}

// NewFraudAnalyticsService creates a fraud analytics service.
func NewFraudAnalyticsService() *FraudAnalyticsService { return &FraudAnalyticsService{} }

// Stats holds fraud statistics.
type Stats struct {
	Total    int
	Blocked  int
	Reviewed int
}

// Compute builds stats from event statuses.
func (s *FraudAnalyticsService) Compute(statuses []string) Stats {
	var st Stats
	for _, status := range statuses {
		st.Total++
		switch status {
		case "BLOCKED":
			st.Blocked++
		case "REVIEWED":
			st.Reviewed++
		}
	}
	return st
}
