package service

import (
	"time"

	"github.com/bhukkad/admin-go/internal/model"
)

// AggregateSystemHealth rolls a set of health samples into a summary. The
// overall status is the worst observed status across samples (down > degraded >
// healthy).
func AggregateSystemHealth(samples []*model.SystemHealth) *model.SystemHealthSummary {
	summary := &model.SystemHealthSummary{
		OverallStatus: "healthy",
		GeneratedAt:   time.Now().UTC(),
	}

	if len(samples) == 0 {
		return summary
	}

	var responseTimeTotal int
	var errorRateTotal float64
	for _, sample := range samples {
		if sample == nil {
			continue
		}
		summary.Total++
		responseTimeTotal += sample.ResponseTimeMs
		errorRateTotal += sample.ErrorRate

		switch sample.Status {
		case "down":
			summary.Down++
		case "degraded":
			summary.Degraded++
		default:
			summary.Healthy++
		}
	}

	if summary.Down > 0 {
		summary.OverallStatus = "down"
	} else if summary.Degraded > 0 {
		summary.OverallStatus = "degraded"
	}

	if summary.Total > 0 {
		summary.AvgResponseTimeMs = responseTimeTotal / summary.Total
		summary.AvgErrorRate = errorRateTotal / float64(summary.Total)
	}

	return summary
}
