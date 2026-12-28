package middleware

import (
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/ProfSaz/HawkEye/internal/api/handlers"
)

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
	written    int64
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	n, err := rw.ResponseWriter.Write(b)
	rw.written += int64(n)
	return n, err
}

// Logging middleware logs HTTP requests
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Wrap the response writer
		wrapped := &responseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		// Call the next handler
		next.ServeHTTP(wrapped, r)

		if strings.HasPrefix(r.URL.Path, "/api/") {
			handlers.IncrementRequests()
			if wrapped.statusCode < http.StatusBadRequest {
				handlers.IncrementSuccess()
			} else {
				handlers.IncrementError()
			}
		}

		// Log the request
		duration := time.Since(start)
		log.Printf(
			"%s %s %d %s %dms",
			r.Method,
			r.URL.Path,
			wrapped.statusCode,
			r.RemoteAddr,
			duration.Milliseconds(),
		)
	})
}
