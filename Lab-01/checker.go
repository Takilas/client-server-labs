package main

import (
	"net/http"
	"time"
)

// Result — результат опитування однієї адреси.
type Result struct {
	URL      string
	Status   int
	Duration time.Duration
	Err      error
}

// Checker — контракт перевірки ресурсу (неявно реалізується будь-яким типом з методом Check).
type Checker interface {
	Check(url string) Result
}

// HTTPChecker — реалізація Checker поверх net/http з налаштованим таймаутом.
type HTTPChecker struct {
	client *http.Client
}

// NewHTTPChecker створює перевірку з таймаутом на один запит.
func NewHTTPChecker(timeout time.Duration) *HTTPChecker {
	return &HTTPChecker{client: &http.Client{Timeout: timeout}}
}

// Check виконує GET-запит і точно вимірює його тривалість.
func (c *HTTPChecker) Check(url string) Result {
	start := time.Now()
	resp, err := c.client.Get(url)
	elapsed := time.Since(start)
	if err != nil {
		return Result{URL: url, Duration: elapsed, Err: err}
	}
	defer resp.Body.Close()
	return Result{URL: url, Status: resp.StatusCode, Duration: elapsed}
}

// IsSuccess — вважаємо успішними відповіді зі статусом 2xx.
func (r Result) IsSuccess() bool {
	return r.Err == nil && r.Status >= 200 && r.Status < 300
}

// String — читабельне подання результату.
func (r Result) String() string {
	if r.Err != nil {
		return "-> " + r.URL + ": Помилка (" + r.Err.Error() + ")"
	}
	return "-> " + r.URL + ": Status " + itoa(r.Status) + " " + http.StatusText(r.Status) +
		" (час: " + r.Duration.Round(time.Millisecond).String() + ")"
}
