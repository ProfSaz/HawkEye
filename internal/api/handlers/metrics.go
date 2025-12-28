package handlers

import (
	"fmt"
	"net/http"
	"runtime"
	"sync/atomic"
	"time"
)

var (
	requestsTotal   uint64
	requestsSuccess uint64
	requestsError   uint64
	startTime       = time.Now()
)

// IncrementRequests increments the total request counter
func IncrementRequests() {
	atomic.AddUint64(&requestsTotal, 1)
}

// IncrementSuccess increments the success counter
func IncrementSuccess() {
	atomic.AddUint64(&requestsSuccess, 1)
}

// IncrementError increments the error counter
func IncrementError() {
	atomic.AddUint64(&requestsError, 1)
}

// MetricsHandler handles Prometheus-style metrics
func MetricsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	uptime := time.Since(startTime).Seconds()

	// Write Prometheus-style metrics
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")

	fmt.Fprintf(w, "# HELP api_requests_total Total number of API requests\n")
	fmt.Fprintf(w, "# TYPE api_requests_total counter\n")
	fmt.Fprintf(w, "api_requests_total %d\n\n", atomic.LoadUint64(&requestsTotal))

	fmt.Fprintf(w, "# HELP api_requests_success Total number of successful API requests\n")
	fmt.Fprintf(w, "# TYPE api_requests_success counter\n")
	fmt.Fprintf(w, "api_requests_success %d\n\n", atomic.LoadUint64(&requestsSuccess))

	fmt.Fprintf(w, "# HELP api_requests_error Total number of failed API requests\n")
	fmt.Fprintf(w, "# TYPE api_requests_error counter\n")
	fmt.Fprintf(w, "api_requests_error %d\n\n", atomic.LoadUint64(&requestsError))

	fmt.Fprintf(w, "# HELP process_uptime_seconds Process uptime in seconds\n")
	fmt.Fprintf(w, "# TYPE process_uptime_seconds gauge\n")
	fmt.Fprintf(w, "process_uptime_seconds %.2f\n\n", uptime)

	fmt.Fprintf(w, "# HELP go_memstats_alloc_bytes Number of bytes allocated\n")
	fmt.Fprintf(w, "# TYPE go_memstats_alloc_bytes gauge\n")
	fmt.Fprintf(w, "go_memstats_alloc_bytes %d\n\n", m.Alloc)

	fmt.Fprintf(w, "# HELP go_goroutines Number of goroutines\n")
	fmt.Fprintf(w, "# TYPE go_goroutines gauge\n")
	fmt.Fprintf(w, "go_goroutines %d\n", runtime.NumGoroutine())
}
