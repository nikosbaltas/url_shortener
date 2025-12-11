package main

import (
	"bufio"
	"flag"
	"fmt"
	"net/http"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

type Result struct {
	Duration time.Duration
	Error    bool
}

func main() {
	urlsFile := flag.String("urls", "short_codes.txt", "File containing short codes (one per line)")
	baseURL := flag.String("base", "http://localhost:8000", "Base URL of the API")
	concurrency := flag.Int("c", 100, "Number of concurrent workers")
	flag.Parse()

	// Read short codes from file
	codes, err := readLines(*urlsFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading URLs file: %v\n", err)
		os.Exit(1)
	}

	if len(codes) == 0 {
		fmt.Fprintln(os.Stderr, "No URLs found in file")
		os.Exit(1)
	}

	fmt.Println("========================================")
	fmt.Println("Cache Miss Benchmark")
	fmt.Println("========================================")
	fmt.Printf("URLs to test: %d\n", len(codes))
	fmt.Printf("Concurrency: %d\n", *concurrency)
	fmt.Printf("Base URL: %s\n", *baseURL)
	fmt.Println("========================================")
	fmt.Println()

	// Create HTTP client that doesn't follow redirects
	client := &http.Client{
		Timeout: 30 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	// Channel for work distribution
	codeChan := make(chan string, len(codes))
	for _, code := range codes {
		codeChan <- code
	}
	close(codeChan)

	// Results collection
	results := make([]Result, 0, len(codes))
	var resultsMu sync.Mutex
	var errorCount int64

	// Progress tracking
	var completed int64
	total := int64(len(codes))

	// Start time
	startTime := time.Now()

	// Progress reporter
	done := make(chan struct{})
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				c := atomic.LoadInt64(&completed)
				e := atomic.LoadInt64(&errorCount)
				elapsed := time.Since(startTime).Seconds()
				rps := float64(c) / elapsed
				fmt.Printf("\rProgress: %d/%d (%.1f%%) | RPS: %.0f | Errors: %d",
					c, total, float64(c)/float64(total)*100, rps, e)
			case <-done:
				return
			}
		}
	}()

	// Worker pool
	var wg sync.WaitGroup
	for i := 0; i < *concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for code := range codeChan {
				url := fmt.Sprintf("%s/%s", *baseURL, code)
				start := time.Now()
				resp, err := client.Get(url)
				duration := time.Since(start)

				result := Result{Duration: duration}
				if err != nil || (resp != nil && resp.StatusCode >= 400) {
					result.Error = true
					atomic.AddInt64(&errorCount, 1)
				}
				if resp != nil {
					resp.Body.Close()
				}

				resultsMu.Lock()
				results = append(results, result)
				resultsMu.Unlock()

				atomic.AddInt64(&completed, 1)
			}
		}()
	}

	wg.Wait()
	close(done)
	totalDuration := time.Since(startTime)

	// Clear progress line
	fmt.Printf("\r%80s\r", "")

	// Calculate statistics
	printResults(results, totalDuration, errorCount)
}

func readLines(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines, scanner.Err()
}

func printResults(results []Result, totalDuration time.Duration, errorCount int64) {
	if len(results) == 0 {
		fmt.Println("No results to report")
		return
	}

	// Extract durations for successful requests
	var durations []time.Duration
	for _, r := range results {
		if !r.Error {
			durations = append(durations, r.Duration)
		}
	}

	if len(durations) == 0 {
		fmt.Println("All requests failed!")
		return
	}

	// Sort for percentile calculations
	sort.Slice(durations, func(i, j int) bool {
		return durations[i] < durations[j]
	})

	// Calculate statistics
	total := len(results)
	successful := len(durations)
	rps := float64(total) / totalDuration.Seconds()

	p50 := percentile(durations, 50)
	p95 := percentile(durations, 95)
	p99 := percentile(durations, 99)

	// Calculate average
	var sum time.Duration
	for _, d := range durations {
		sum += d
	}
	avg := sum / time.Duration(len(durations))

	// Min and max
	min := durations[0]
	max := durations[len(durations)-1]

	fmt.Println("========================================")
	fmt.Println("Results")
	fmt.Println("========================================")
	fmt.Printf("Total requests:    %d\n", total)
	fmt.Printf("Successful:        %d\n", successful)
	fmt.Printf("Failed:            %d\n", errorCount)
	fmt.Printf("Total duration:    %v\n", totalDuration.Round(time.Millisecond))
	fmt.Println()
	fmt.Printf("Requests/sec:      %.2f\n", rps)
	fmt.Println()
	fmt.Println("Latency:")
	fmt.Printf("  Min:             %v\n", min.Round(time.Microsecond))
	fmt.Printf("  Avg:             %v\n", avg.Round(time.Microsecond))
	fmt.Printf("  Max:             %v\n", max.Round(time.Microsecond))
	fmt.Println()
	fmt.Println("Percentiles:")
	fmt.Printf("  p50:             %v\n", p50.Round(time.Microsecond))
	fmt.Printf("  p95:             %v\n", p95.Round(time.Microsecond))
	fmt.Printf("  p99:             %v\n", p99.Round(time.Microsecond))
	fmt.Println("========================================")
}

func percentile(sorted []time.Duration, p int) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	index := (p * len(sorted)) / 100
	if index >= len(sorted) {
		index = len(sorted) - 1
	}
	return sorted[index]
}
