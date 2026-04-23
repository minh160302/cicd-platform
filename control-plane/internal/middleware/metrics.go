package middleware

import (
	"cicd/control-plane/internal/metrics"
	"net/http"
	"strconv"
	"time"
)

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func isPathExcluded(path string) bool {
	return path == "/metrics" || path == "/health"
}

func MetricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(rw, r)

		duration := time.Since(start).Seconds()

		if isPathExcluded(r.URL.Path) {
			return
		} else {
			metrics.HttpRequests.WithLabelValues(r.Method, r.URL.Path, strconv.Itoa(rw.statusCode)).Inc()
			metrics.HttpDuration.WithLabelValues(r.Method, r.URL.Path).Observe(duration)
		}
	})
}
