package runtime

import (
	"log/slog"
	"runtime"
	"runtime/debug"
)

// InitGC tunes Go runtime garbage collector for low-latency, high-throughput workloads
func InitGC() {
	// Set GC percent - lower = more frequent GC, smaller heaps, better latency
	// Default is 100 (100% overhead). For 100K TPS, 50 is better balance.
	debug.SetGCPercent(50)

	// Set memory limit - soft limit to prevent OOM
	// 4GB is reasonable for most services at 100K TPS
	debug.SetMemoryLimit(4 << 30) // 4GB

	// Panic on fault (e.g., nil dereference) - during dev, disable in prod
	// debug.SetPanicOnFault(false) // Enable for debugging

	// Tune GOMAXPROCS to number of CPUs
	numCPU := runtime.NumCPU()
	runtime.GOMAXPROCS(numCPU)

	slog.Info("Go runtime tuned", "gc_percent", 50, "memory_limit_gb", 4, "cpus", numCPU)
}

// TuneForHighThroughput applies aggressive GC tuning for high TPS
func TuneForHighThroughput() {
	// Even more aggressive GC for maximum throughput
	debug.SetGCPercent(25)
	debug.SetMemoryLimit(8 << 30) // 8GB

	slog.Info("Go runtime tuned for high throughput", "gc_percent", 25, "memory_limit_gb", 8)
}

// TuneForLowLatency applies GC tuning for minimum latency
func TuneForLowLatency() {
	// Very aggressive GC for lowest possible latency
	debug.SetGCPercent(10)
	debug.SetMemoryLimit(2 << 30) // 2GB - smaller heaps, more frequent GC

	slog.Info("Go runtime tuned for low latency", "gc_percent", 10, "memory_limit_gb", 2)
}
