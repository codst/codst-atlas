package server

import (
	"log"
	"net/http"
	"time"
)

// statusWriter wraps http.ResponseWriter to capture the HTTP status code.
type statusWriter struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader records the status code before forwarding it.
func (w *statusWriter) WriteHeader(code int) {
	w.statusCode = code
	w.ResponseWriter.WriteHeader(code)
}

// loggingMiddleware logs HTTP method, requested URL, response status code, and elapsed duration.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Default status to 200 OK since net/http doesn't call WriteHeader if 200 is assumed.
		writer := &statusWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		next.ServeHTTP(writer, r)

		duration := time.Since(start)
		log.Printf("[HTTP] %-6s %-30s status=%d duration=%s", r.Method, r.URL.Path, writer.statusCode, duration)
	})
}

// Start serves static files from publicDir on the specified network address (e.g. ":8080").
func Start(addr, publicDir string) error {
	fileServer := http.FileServer(http.Dir(publicDir))
	loggedHandler := loggingMiddleware(fileServer)

	log.Printf("CODST ATLAS local server listening on http://localhost%s", addr)
	log.Printf("Serving static archive files from ./%s", publicDir)

	return http.ListenAndServe(addr, loggedHandler)
}
