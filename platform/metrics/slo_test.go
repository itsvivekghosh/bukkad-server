package metrics

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSLOTrackerErrorBudget(t *testing.T) {
	tr := NewSLOTracker(SLOConfig{Service: "catalog", Endpoint: "/restaurants", Target: 0.99, Window: time.Hour})
	for i := 0; i < 100; i++ {
		tr.RecordRequest("catalog", "/restaurants", time.Millisecond, false)
	}
	if got := tr.ErrorBudgetRemaining("catalog", "/restaurants"); got != 1 {
		t.Fatalf("budget with no errors = %v, want 1", got)
	}
	// 1 error in 101 requests: allowed = 1% * 101 = 1.01, budget nearly spent.
	tr.RecordRequest("catalog", "/restaurants", time.Millisecond, true)
	if got := tr.ErrorBudgetRemaining("catalog", "/restaurants"); got >= 0.02 {
		t.Fatalf("budget after 1 error = %v, want < 0.02", got)
	}
	// 2nd error exceeds the budget.
	tr.RecordRequest("catalog", "/restaurants", time.Millisecond, true)
	if got := tr.ErrorBudgetRemaining("catalog", "/restaurants"); got != 0 {
		t.Fatalf("budget after 2 errors = %v, want 0", got)
	}
	if !tr.BudgetExhausted("catalog", "/restaurants") {
		t.Fatal("budget should be exhausted after 2 errors in 102 requests at 99% target")
	}
	if rate := tr.ErrorRate("catalog", "/restaurants"); rate <= 0 || rate > 0.02 {
		t.Fatalf("error rate = %v, want ~0.0099", rate)
	}
}

func TestSLOTrackerUnknownPairUnbounded(t *testing.T) {
	tr := NewSLOTracker()
	if got := tr.ErrorBudgetRemaining("nope", "/x"); got != 1 {
		t.Fatalf("unknown pair budget = %v, want 1", got)
	}
}

func TestSLOTracker_WildcardFallback(t *testing.T) {
	tr := NewSLOTracker(
		SLOConfig{Service: "catalog", Endpoint: "*", Target: 0.99, Window: time.Hour},
	)

	for i := 0; i < 100; i++ {
		tr.RecordRequest("catalog", "/restaurants", time.Millisecond, false)
	}
	// No errors recorded, budget should be 1.0
	budget := tr.ErrorBudgetRemaining("catalog", "/restaurants")
	assert.Equal(t, 1.0, budget, "wildcard fallback should work with no errors")
}

func TestSLOTracker_MultipleServices(t *testing.T) {
	tr := NewSLOTracker(
		SLOConfig{Service: "catalog", Endpoint: "/restaurants", Target: 0.99, Window: time.Hour},
		SLOConfig{Service: "auth", Endpoint: "/login", Target: 0.999, Window: time.Hour},
	)

	for i := 0; i < 100; i++ {
		tr.RecordRequest("catalog", "/restaurants", time.Millisecond, false)
	}

	tr.RecordRequest("auth", "/login", time.Millisecond, false)

	catalogBudget := tr.ErrorBudgetRemaining("catalog", "/restaurants")
	authRate := tr.ErrorRate("auth", "/login")

	assert.Equal(t, 1.0, catalogBudget, "catalog budget should be 100%")
	assert.Equal(t, float64(0), authRate, "auth error rate should be 0")
}

func TestSLOTracker_RecordRequest(t *testing.T) {
	tr := NewSLOTracker(SLOConfig{Service: "test", Endpoint: "/test", Target: 0.99, Window: time.Hour})

	tr.RecordRequest("test", "/test", time.Millisecond, false)
	tr.RecordRequest("test", "/test", time.Millisecond, false)
	tr.RecordRequest("test", "/test", time.Millisecond, true)

	assert.Equal(t, int64(3), tr.counters["test:/test"].total)
	assert.Equal(t, int64(1), tr.counters["test:/test"].errors)
}

func TestSLOTracker_ErrorRate(t *testing.T) {
	tr := NewSLOTracker(SLOConfig{Service: "test", Endpoint: "/test", Target: 0.99, Window: time.Hour})

	tr.RecordRequest("test", "/test", time.Millisecond, false)
	tr.RecordRequest("test", "/test", time.Millisecond, false)
	tr.RecordRequest("test", "/test", time.Millisecond, true)
	tr.RecordRequest("test", "/test", time.Millisecond, true)

	rate := tr.ErrorRate("test", "/test")
	assert.Equal(t, 0.5, rate)
}

func TestSLOTracker_ErrorRate_Zero(t *testing.T) {
	tr := NewSLOTracker()
	rate := tr.ErrorRate("unknown", "/unknown")
	assert.Equal(t, 0.0, rate)
}

func TestSLOTracker_ErrorBudgetRemaining(t *testing.T) {
	tr := NewSLOTracker(SLOConfig{Service: "test", Endpoint: "/test", Target: 0.99, Window: time.Hour})

	tr.RecordRequest("test", "/test", time.Millisecond, false)
	tr.RecordRequest("test", "/test", time.Millisecond, false)
	tr.RecordRequest("test", "/test", time.Millisecond, false)

	budget := tr.ErrorBudgetRemaining("test", "/test")
	assert.Equal(t, 1.0, budget)
}

func TestSLOTracker_ErrorBudgetRemaining_Exhausted(t *testing.T) {
	tr := NewSLOTracker(SLOConfig{Service: "test", Endpoint: "/test", Target: 0.5, Window: time.Hour})

	tr.RecordRequest("test", "/test", time.Millisecond, false)
	tr.RecordRequest("test", "/test", time.Millisecond, true)

	budget := tr.ErrorBudgetRemaining("test", "/test")
	assert.Equal(t, 0.0, budget)
}

func TestSLOTracker_ErrorBudgetRemaining_Wildcard(t *testing.T) {
	tr := NewSLOTracker(
		SLOConfig{Service: "service", Endpoint: "*", Target: 0.99, Window: time.Hour},
	)

	tr.RecordRequest("service", "/endpoint", time.Millisecond, false)
	tr.RecordRequest("service", "/endpoint", time.Millisecond, false)

	budget := tr.ErrorBudgetRemaining("service", "/endpoint")
	assert.Equal(t, 1.0, budget)
}

func TestSLOTracker_Snapshot(t *testing.T) {
	tr := NewSLOTracker(SLOConfig{Service: "test", Endpoint: "/test", Target: 0.99, Window: time.Hour})

	tr.RecordRequest("test", "/test", time.Millisecond, false)
	tr.RecordRequest("test", "/test", time.Millisecond, true)

	snapshot := tr.Snapshot()
	require.Len(t, snapshot, 1)

	entry := snapshot["test:/test"]
	assert.Equal(t, int64(2), entry["total_requests"])
	assert.Equal(t, int64(1), entry["total_errors"])
	assert.Equal(t, 0.99, entry["target"])
}

func TestSLOTracker_Snapshot_Wildcard(t *testing.T) {
	tr := NewSLOTracker(SLOConfig{Service: "test", Endpoint: "*", Target: 0.99, Window: time.Hour})

	tr.RecordRequest("test", "/endpoint", time.Millisecond, false)

	snapshot := tr.Snapshot()
	require.Len(t, snapshot, 1)

	entry := snapshot["test:/endpoint"]
	assert.Equal(t, int64(1), entry["total_requests"])
	assert.Equal(t, int64(0), entry["total_errors"])
	assert.Equal(t, 0.99, entry["target"])
	assert.Equal(t, 1.0, entry["error_budget_remaining"])
}

func TestSLOTracker_Snapshot_MultipleServices(t *testing.T) {
	tr := NewSLOTracker(
		SLOConfig{Service: "service1", Endpoint: "/ep1", Target: 0.99, Window: time.Hour},
		SLOConfig{Service: "service2", Endpoint: "/ep2", Target: 0.999, Window: time.Hour},
	)

	tr.RecordRequest("service1", "/ep1", time.Millisecond, false)
	tr.RecordRequest("service2", "/ep2", time.Millisecond, true)

	snapshot := tr.Snapshot()
	require.Len(t, snapshot, 2)

	entry1 := snapshot["service1:/ep1"]
	assert.Equal(t, int64(1), entry1["total_requests"])

	entry2 := snapshot["service2:/ep2"]
	assert.Equal(t, int64(1), entry2["total_requests"])
}

func TestSLOTracker_BudgetExhausted(t *testing.T) {
	tr := NewSLOTracker(SLOConfig{Service: "test", Endpoint: "/test", Target: 0.5, Window: time.Hour})

	tr.RecordRequest("test", "/test", time.Millisecond, true)
	tr.RecordRequest("test", "/test", time.Millisecond, true)

	assert.True(t, tr.BudgetExhausted("test", "/test"))
}

func TestSLOTracker_BudgetExhausted_False(t *testing.T) {
	tr := NewSLOTracker(SLOConfig{Service: "test", Endpoint: "/test", Target: 0.99, Window: time.Hour})

	tr.RecordRequest("test", "/test", time.Millisecond, false)
	tr.RecordRequest("test", "/test", time.Millisecond, false)

	assert.False(t, tr.BudgetExhausted("test", "/test"))
}

func TestSLOTracker_BudgetExhausted_Unknown(t *testing.T) {
	tr := NewSLOTracker()
	assert.False(t, tr.BudgetExhausted("unknown", "/unknown"))
}

func TestSLOTracker_ConcurrentAccess(t *testing.T) {
	tr := NewSLOTracker(SLOConfig{Service: "test", Endpoint: "/test", Target: 0.99, Window: time.Hour})

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				tr.RecordRequest("test", "/test", time.Millisecond, j%5 == 0)
			}
		}()
	}

	wg.Wait()

	total := tr.counters["test:/test"].total
	assert.Equal(t, int64(1000), total)
}