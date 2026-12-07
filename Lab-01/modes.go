package main

import (
	"fmt"
	"strconv"
	"sync"
)

func itoa(n int) string { return strconv.Itoa(n) }

// Stats — спільна статистика; доступ захищено sync.Mutex (Рівень 2).
type Stats struct {
	mu      sync.Mutex
	Total   int
	Success int
	Errors  int
}

// Add потокобезпечно враховує один результат.
func (s *Stats) Add(r Result) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Total++
	if r.Err != nil {
		s.Errors++
	} else if r.Status == 200 {
		s.Success++
	}
}

// RunSequential — Рівень 1: послідовний цикл.
func RunSequential(c Checker, urls []string) []Result {
	results := make([]Result, 0, len(urls))
	for _, u := range urls {
		r := c.Check(u)
		fmt.Println(r)
		results = append(results, r)
	}
	return results
}

// RunWithMutex — Рівень 2: горутини + WaitGroup + Mutex.
func RunWithMutex(c Checker, urls []string) *Stats {
	var wg sync.WaitGroup
	stats := &Stats{}
	var printMu sync.Mutex // щоб рядки виводу не змішувалися

	for _, u := range urls {
		wg.Add(1)             // до запуску горутини
		go func(url string) { // url передається як аргумент
			defer wg.Done()
			r := c.Check(url)
			stats.Add(r)
			printMu.Lock()
			fmt.Println(r)
			printMu.Unlock()
		}(u)
	}
	wg.Wait()
	return stats
}

// RunWithChannel — Рівень 3: збір результатів через канал.
func RunWithChannel(c Checker, urls []string) []Result {
	var wg sync.WaitGroup
	resultsChan := make(chan Result, len(urls))

	for _, u := range urls {
		wg.Add(1)
		go func(url string) {
			defer wg.Done()
			resultsChan <- c.Check(url)
		}(u)
	}

	// Горутина-координатор: чекає всіх і закриває канал.
	go func() {
		wg.Wait()
		close(resultsChan)
	}()

	var all []Result
	for res := range resultsChan {
		fmt.Println(res)
		all = append(all, res)
	}
	return all
}
