package service

import (
	"fmt"
	"time"
)

// ---- Scheduled Order Validator ----

type ScheduledOrderValidator struct {
	minimumLeadMinutes int
	maxDaysAhead       int
}

func NewScheduledOrderValidator(minimumLeadMinutes, maxDaysAhead int) *ScheduledOrderValidator {
	return &ScheduledOrderValidator{
		minimumLeadMinutes: minimumLeadMinutes,
		maxDaysAhead:       maxDaysAhead,
	}
}

func (v *ScheduledOrderValidator) ValidateScheduledAt(scheduledAt *time.Time) error {
	if scheduledAt == nil {
		return nil
	}
	now := time.Now()
	minTime := now.Add(time.Duration(v.minimumLeadMinutes) * time.Minute)
	maxTime := now.AddDate(0, 0, v.maxDaysAhead)
	if scheduledAt.Before(minTime) {
		return fmt.Errorf("scheduled time must be at least %d minutes from now", v.minimumLeadMinutes)
	}
	if scheduledAt.After(maxTime) {
		return fmt.Errorf("scheduled time cannot be more than %d days ahead", v.maxDaysAhead)
	}
	return nil
}

func (v *ScheduledOrderValidator) IsScheduledOrder(scheduledAt *time.Time) bool {
	return scheduledAt != nil && scheduledAt.After(time.Now())
}