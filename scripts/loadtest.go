package main

import (
	"flag"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/valyala/fasthttp"
)

type Result struct {
	Latency time.Duration
	Status  int
	Error   error
}

func main() {
	url := flag.String("url", "http://localhost:8080/api/v1/restaurants", "Target URL")
	concurrency := flag.Int("c", 200, "Concurrency")
	requests := flag.Int("n", 100000, "Total requests")
	duration := flag.Duration("d", 0, "Duration (0 = infinite)")
	token := flag.String("token", "", "Auth token")

	flag.Parse()

	client := &fasthttp.Client{
		MaxConnsPerHost:     *concurrency * 2,
		MaxIdleConnDuration: 90 * time.Second,
		ReadTimeout:         30 * time.Second,
		WriteTimeout:        30 * time.Second,
	}

	results := make(chan Result, *requests)
	var wg sync.WaitGroup

	startTime := time.Now()
	deadline := time.Time{}
	if *duration > 0 {
		deadline = startTime.Add(*duration)
	}

	// Workers
	for i := 0; i < *concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := fasthttp.AcquireRequest()
			resp := fasthttp.AcquireResponse()
			defer fasthttp.ReleaseRequest(req)
			defer fasthttp.ReleaseResponse(resp)

			req.SetRequestURI(*url)
			req.Header.SetMethod("GET")
			if *token != "" {
				req.Header.Set("Authorization", "Bearer "+*token)
			}

			count := 0
			for {
				if *duration > 0 && time.Now().After(deadline) {
					break
				}
				if *requests > 0 && count >= *requests/ *concurrency {
					break
				}

				start := time.Now()
				err := client.Do(req, resp)
				latency := time.Since(start)

				results <- Result{
					Latency: latency,
					Status:  resp.StatusCode(),
					Error:   err,
				}
				count++
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	var latencies []time.Duration
	var success, errors int64

	for r := range results {
		latencies = append(latencies, r.Latency)
		if r.Error == nil && r.Status >= 200 && r.Status < 300 {
			success++
		} else {
			errors++
		}
	}

	elapsed := time.Since(startTime)
	total := int64(len(latencies))
	rps := float64(total) / elapsed.Seconds()

	// Sort for percentiles
	sort.Slice(latencies, func(i, j int) bool {
		return latencies[i] < latencies[j]
	})

	p50 := percentile(latencies, 0.50)
	p95 := percentile(latencies, 0.95)
	p99 := percentile(latencies, 0.99)
	max := latencies[len(latencies)-1]

	fmt.Println("========================================")
	fmt.Println("Load Test Results")
	fmt.Println("========================================")
	fmt.Printf("Target: %s\n", *url)
	fmt.Printf("Concurrency: %d\n", *concurrency)
	fmt.Printf("Total Requests: %d\n", total)
	fmt.Printf("Duration: %.2fs\n", elapsed.Seconds())
	fmt.Printf("Requests/sec: %.2f\n", rps)
	fmt.Println()
	fmt.Printf("Success: %d (%.2f%%)\n", success, float64(success)/float64(total)*100)
	fmt.Printf("Errors: %d (%.2f%%)\n", errors, float64(errors)/float64(total)*100)
	fmt.Println()
	fmt.Printf("Latency p50: %v\n", p50)
	fmt.Printf("Latency p95: %v\n", p95)
	fmt.Printf("Latency p99: %v\n", p99)
	fmt.Printf("Latency max: %v\n", max)
	fmt.Println("========================================")

	// Validation
	fmt.Println()
	fmt.Println("Validation:")
	if rps >= 100000 {
		fmt.Printf("✓ RPS achieved: %.0f >= 100,000\n", rps)
	} else {
		fmt.Printf("✗ RPS not achieved: %.0f < 100,000\n", rps)
	}

	if p99 < 50*time.Millisecond {
		fmt.Printf("✓ p99 latency: %v < 50ms\n", p99)
	} else {
		fmt.Printf("✗ p99 latency: %v >= 50ms\n", p99)
	}

	errorRate := float64(errors) / float64(total)
	if errorRate < 0.001 {
		fmt.Printf("✓ Error rate: %.3f%% < 0.1%%\n", errorRate*100)
	} else {
		fmt.Printf("✗ Error rate: %.3f%% >= 0.1%%\n", errorRate*100)
	}
}

func percentile(sorted []time.Duration, p float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	idx := int(float64(len(sorted)-1) * p)
	return sorted[idx]
}
