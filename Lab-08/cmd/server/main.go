package main

import (
	"log"
	"net/http"
	"path/filepath"
	"strings"
)

const addr = ":8080"

// statusRecorder запам'ятовує код відповіді та кількість байтів для логування.
type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	n, err := r.ResponseWriter.Write(b)
	r.bytes += n
	return n, err
}

// logging — middleware журналювання запитів.
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		rec := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(rec, req)
		log.Printf("[HTTP] %s %s %d %s Content-Type: %s [Bytes: %d]",
			req.Method, req.URL.Path, rec.status, http.StatusText(rec.status),
			rec.Header().Get("Content-Type"), rec.bytes)
	})
}

// hlsHeaders — middleware, що виставляє MIME-типи, кешування та CORS.
func hlsHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Access-Control-Allow-Origin", "*")
		switch strings.ToLower(filepath.Ext(r.URL.Path)) {
		case ".m3u8":
			h.Set("Content-Type", "application/vnd.apple.mpegurl")
			h.Set("Cache-Control", "no-cache")
		case ".ts":
			h.Set("Content-Type", "video/MP2T")
			h.Set("Cache-Control", "max-age=3600")
		}
		next.ServeHTTP(w, r)
	})
}

func main() {
	mux := http.NewServeMux()
	mux.Handle("/hls/", hlsHeaders(http.StripPrefix("/hls/", http.FileServer(http.Dir("hls")))))
	mux.Handle("/", http.FileServer(http.Dir("static")))

	log.Printf("[SERVER] Media streaming server started on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, logging(mux)))
}
