package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

type CheckResult struct {
	URL        string
	StatusCode int
	Duration   time.Duration
	Err        error
}

type Checker interface {
	Check(url string) CheckResult
}

type HTTPChecker struct {
	Client *http.Client
}

func NewHTTPChecker(timeout time.Duration) *HTTPChecker {
	return &HTTPChecker{
		Client: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *HTTPChecker) Check(url string) CheckResult {
	start := time.Now()
	resp, err := c.Client.Get(url)
	duration := time.Since(start)

	if err != nil {
		return CheckResult{
			URL:      url,
			Duration: duration,
			Err:      err,
		}
	}
	defer resp.Body.Close()

	return CheckResult{
		URL:        url,
		StatusCode: resp.StatusCode,
		Duration:   duration,
	}
}

type Stats struct {
	mu         sync.Mutex
	Total      int
	Success200 int
	Errors     int
}

func (s *Stats) Record(res CheckResult) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Total++
	if res.Err != nil {
		s.Errors++
		return
	}
	if res.StatusCode == http.StatusOK {
		s.Success200++
	}
}

func printResult(res CheckResult) {
	if res.Err != nil {
		fmt.Printf("-> %s: Помилка (%v) [час: %v]\n", res.URL, res.Err, res.Duration.Round(time.Millisecond))
		return
	}
	fmt.Printf("-> %s: Status %d %s (час: %v)\n", res.URL, res.StatusCode, http.StatusText(res.StatusCode), res.Duration.Round(time.Millisecond))
}

func runSequential(checker Checker, urls []string) time.Duration {
	fmt.Println("[Рівень 1: Послідовна перевірка адрес...]")
	start := time.Now()
	for _, u := range urls {
		res := checker.Check(u)
		printResult(res)
	}
	return time.Since(start)
}

func runConcurrent(checker Checker, urls []string) (*Stats, time.Duration) {
	fmt.Println("\n[Рівень 2: Конкурентна перевірка адрес...]")
	var wg sync.WaitGroup
	stats := &Stats{}

	start := time.Now()
	for _, u := range urls {
		wg.Add(1)
		go func(targetURL string) {
			defer wg.Done()
			res := checker.Check(targetURL)
			printResult(res)
			stats.Record(res)
		}(u)
	}
	wg.Wait()

	return stats, time.Since(start)
}

func main() {
	urls := []string{
		"https://go.dev",
		"https://github.com",
		"https://httpbin.org/status/404",
		"https://example.com",
		"https://invalid-fake-host-test.org",
	}

	checker := NewHTTPChecker(5 * time.Second)

	fmt.Println("=== HTTP URL Health Checker ===")

	seqDuration := runSequential(checker, urls)
	stats, concDuration := runConcurrent(checker, urls)

	fmt.Println("==========================================")
	fmt.Println("ПІДСУМКОВИЙ ЗВІТ МОНІТОРИНГУ:")
	fmt.Printf("- Усього перевірено адрес: %d\n", stats.Total)
	fmt.Printf("- Успішних відповідей (200 OK): %d\n", stats.Success200)
	fmt.Printf("- Мережевих помилок: %d\n", stats.Errors)
	fmt.Printf("- Час послідовного режиму: %v\n", seqDuration.Round(time.Millisecond))
	fmt.Printf("- Час конкурентного режиму: %v\n", concDuration.Round(time.Millisecond))
	fmt.Println("==========================================")
}
