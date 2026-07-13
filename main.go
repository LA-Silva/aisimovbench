package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

type BenchmarkResult struct {
	Timestamp          string  `json:"timestamp"`
	DurationSeconds    float64 `json:"duration_seconds"`
	TotalOperations    uint64  `json:"total_operations"`
	OperationsPerSecond float64 `json:"ops_per_second"`
	OperationsPerCore  float64 `json:"ops_per_core"`
	CoresUsed          int     `json:"cores_used"`
}

func main() {
	// Command line flags
	format := flag.String("format", "text", "Output format: text or json")
	flag.Parse()

	numCPU := runtime.NumCPU()
	fmt.Printf("Detected %d CPU cores. Starting integer benchmark for 10 seconds...\n", numCPU)

	runtime.GOMAXPROCS(numCPU)

	const targetDuration = 10 * time.Second
	var totalOps uint64
	var wg sync.WaitGroup
	done := make(chan struct{})

	start := time.Now()

	// Launch one goroutine per core
	for i := 0; i < numCPU; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			localOps := uint64(0)

			// Integer variables for heavy calculations
			a, b, c := uint64(123456789012345), uint64(987654321098765), uint64(1)

			for {
				// Non-blocking check for shutdown
				select {
				case <-done:
					atomic.AddUint64(&totalOps, localOps)
					return
				default:
				}

				// Perform batch of integer operations
				for j := 0; j < 10000; j++ {
					a = a * b % 0xFFFFFFFF
					b = b + a
					c = (c ^ a) - b
					a = a >> 2 << 3
					b = b / 13 * 17
					c = c * c % 9999991
					localOps += 25 // approximate operations per inner iteration
				}
			}
		}()
	}

	// Run for exactly 10 seconds
	time.Sleep(targetDuration)
	close(done)

	wg.Wait()

	elapsed := time.Since(start).Seconds()
	opsPerSec := float64(totalOps) / elapsed
	opsPerCore := opsPerSec / float64(numCPU)

	result := BenchmarkResult{
		Timestamp:          time.Now().UTC().Format(time.RFC3339),
		DurationSeconds:    elapsed,
		TotalOperations:    totalOps,
		OperationsPerSecond: opsPerSec,
		OperationsPerCore:  opsPerCore,
		CoresUsed:          numCPU,
	}

	// Output based on requested format
	switch *format {
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(result); err != nil {
			fmt.Fprintf(os.Stderr, "Error encoding JSON: %v\n", err)
			os.Exit(1)
		}
	default: // text
		fmt.Printf("\n=== CPU Integer Benchmark Results ===\n")
		fmt.Printf("Timestamp:          %s\n", result.Timestamp)
		fmt.Printf("Duration:           %.3f seconds\n", result.DurationSeconds)
		fmt.Printf("Cores used:         %d\n", result.CoresUsed)
		fmt.Printf("Total operations:   %d\n", result.TotalOperations)
		fmt.Printf("Ops/second:         %.2f\n", result.OperationsPerSecond)
		fmt.Printf("Ops/core/second:    %.2f\n", result.OperationsPerCore)
		fmt.Println("=====================================")
	}
}
