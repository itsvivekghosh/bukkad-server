package logger

import (
	"math/rand"
	"sync"
)

// AdaptiveSampler drops log records probabilistically to bound volume at
// high TPS. Errors are never sampled out. The effective rate adapts:
// sustained errors raise it toward 1.0, healthy traffic decays it toward
// the floor.
type AdaptiveSampler struct {
	mu     sync.Mutex
	rate   float64
	floor  float64
	errors uint64
	total  uint64
}

func NewAdaptiveSampler(initialRate float64) *AdaptiveSampler {
	if initialRate <= 0 || initialRate > 1 {
		initialRate = 0.1
	}
	return &AdaptiveSampler{rate: initialRate, floor: 0.01}
}

// ShouldSample reports whether a record at the given severity should be emitted.
func (s *AdaptiveSampler) ShouldSample(isError bool) bool {
	s.mu.Lock()
	s.total++
	if isError {
		s.errors++
		s.rate = minFloat(1.0, s.rate*1.5)
		s.mu.Unlock()
		return true
	}
	if s.total%1000 == 0 && s.errorRatioLocked() < 0.01 && s.rate > s.floor {
		s.rate = maxFloat(s.floor, s.rate*0.9)
	}
	rate := s.rate
	s.mu.Unlock()
	return rand.Float64() < rate
}

func (s *AdaptiveSampler) errorRatioLocked() float64 {
	if s.total == 0 {
		return 0
	}
	return float64(s.errors) / float64(s.total)
}

func (s *AdaptiveSampler) Rate() float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rate
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
