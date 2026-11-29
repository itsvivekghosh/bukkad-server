package service

import (
	"strings"
	"time"

	"github.com/bhukkad/admin-go/internal/model"
)

// slaDeadlines maps ticket priority to the time allowed before an SLA breach.
var slaDeadlines = map[string]time.Duration{
	model.TicketPriorityLow:    72 * time.Hour,
	model.TicketPriorityMedium: 24 * time.Hour,
	model.TicketPriorityHigh:   4 * time.Hour,
}

const defaultSLADuration = 24 * time.Hour

// SLADeadline returns the breach deadline for a ticket created at createdAt.
// Unknown or empty priorities fall back to the medium SLA.
func SLADeadline(createdAt time.Time, priority string) time.Time {
	d, ok := slaDeadlines[strings.ToUpper(strings.TrimSpace(priority))]
	if !ok {
		d = defaultSLADuration
	}
	return createdAt.Add(d)
}

// IsSLABreached reports whether a ticket created at createdAt has exceeded its
// SLA deadline as of now. A ticket exactly at the deadline is not yet breached.
func IsSLABreached(createdAt time.Time, priority string, now time.Time) bool {
	return now.After(SLADeadline(createdAt, priority))
}

// SLARemaining returns how long remains before the SLA is breached. It is
// negative once the SLA has been breached.
func SLARemaining(createdAt time.Time, priority string, now time.Time) time.Duration {
	return SLADeadline(createdAt, priority).Sub(now)
}
