package main

import (
	"fmt"
	"strings"
	"time"
)

func main() {
	urls := []string{
		"https://go.dev",
		"https://github.com",
		"https://httpbin.org/status/404",
		"https://invalid-fake-host-test.org",
	}
	checker := NewHTTPChecker(10 * time.Second)

	fmt.Println("=== HTTP URL Health Checker ===")

	// Рівень 1
	fmt.Println("\n[Рівень 1: послідовна перевірка адрес...]")
	start := time.Now()
	RunSequential(checker, urls)
	seqTime := time.Since(start)

	// Рівень 2
	fmt.Println("\n[Рівень 2: горутини + WaitGroup + Mutex...]")
	start = time.Now()
	stats := RunWithMutex(checker, urls)
	mutexTime := time.Since(start)
	fmt.Printf("Статистика (Mutex): усього=%d, успішних=%d, помилок=%d, час=%v\n",
		stats.Total, stats.Success, stats.Errors, mutexTime.Round(time.Millisecond))

	// Рівень 3
	fmt.Println("\n[Рівень 3: конкурентна перевірка через канал...]")
	start = time.Now()
	results := RunWithChannel(checker, urls)
	chanTime := time.Since(start)

	success, netErrors, other := 0, 0, 0
	for _, r := range results {
		switch {
		case r.Err != nil:
			netErrors++
		case r.Status == 200:
			success++
		default:
			other++
		}
	}

	line := strings.Repeat("=", 42)
	fmt.Println("\n" + line)
	fmt.Println("ПІДСУМКОВИЙ ЗВІТ МОНІТОРИНГУ:")
	fmt.Printf("- Усього перевірено адрес: %d\n", len(results))
	fmt.Printf("- Успішних з'єднань (200): %d\n", success)
	fmt.Printf("- Інших HTTP-статусів: %d\n", other)
	fmt.Printf("- Мережевих помилок: %d\n", netErrors)
	fmt.Printf("- Час (канали): %v (проти %v у послідовному режимі)\n",
		chanTime.Round(time.Millisecond), seqTime.Round(time.Millisecond))
	if chanTime > 0 {
		fmt.Printf("- Прискорення: ×%.2f\n", float64(seqTime)/float64(chanTime))
	}
	fmt.Println(line)
}
