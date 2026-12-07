package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestModes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/404" {
			w.WriteHeader(404)
			return
		}
		time.Sleep(100 * time.Millisecond)
	}))
	defer srv.Close()
	urls := []string{srv.URL + "/a", srv.URL + "/b", srv.URL + "/404", "http://127.0.0.1:1"}
	c := NewHTTPChecker(2 * time.Second)

	if s := RunWithMutex(c, urls); s.Total != 4 || s.Success != 2 || s.Errors != 1 {
		t.Fatalf("mutex stats: %+v", s)
	}
	if r := RunWithChannel(c, urls); len(r) != 4 {
		t.Fatalf("channel results: %d", len(r))
	}
	if r := RunSequential(c, urls); len(r) != 4 {
		t.Fatalf("sequential results: %d", len(r))
	}
}
