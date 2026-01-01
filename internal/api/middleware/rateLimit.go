package middleware

import (
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// rateLimiter tracks requests per IP
type rateLimiter struct {
	visitors map[string]*visitor
	mu       sync.Mutex
	limit    int
	window   time.Duration
}

type visitor struct {
	lastSeen time.Time
	count    int
}

// newRateLimiter creates a new rate limiter
func newRateLimiter(requestsPerMinute int) *rateLimiter {
	rl := &rateLimiter{
		visitors: make(map[string]*visitor),
		limit:    requestsPerMinute,
		window:   time.Minute,
	}

	// Periodic cleanup
	go rl.cleanupVisitors()

	return rl
}

// cleanupVisitors removes expired visitors
func (rl *rateLimiter) cleanupVisitors() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		now := time.Now()

		rl.mu.Lock()
		for ip, v := range rl.visitors {
			if now.Sub(v.lastSeen) > rl.window {
				delete(rl.visitors, ip)
			}
		}
		rl.mu.Unlock()
	}
}

// allow determines if a request is allowed and returns rate info
func (rl *rateLimiter) allow(ip string) (allowed bool, remaining int, reset time.Time) {
	now := time.Now()

	rl.mu.Lock()
	defer rl.mu.Unlock()

	v, exists := rl.visitors[ip]

	// New visitor or window expired → reset
	if !exists || now.Sub(v.lastSeen) > rl.window {
		rl.visitors[ip] = &visitor{
			lastSeen: now,
			count:    1,
		}

		return true, rl.limit - 1, now.Add(rl.window)
	}

	if v.count >= rl.limit {
		return false, 0, v.lastSeen.Add(rl.window)
	}

	v.count++
	v.lastSeen = now

	return true, rl.limit - v.count, v.lastSeen.Add(rl.window)
}

var limiter *rateLimiter

// RateLimit limits requests per IP and adds standard headers
func RateLimit(next http.Handler, requestsPerMinute int) http.Handler {
	if limiter == nil {
		limiter = newRateLimiter(requestsPerMinute)
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := getClientIP(r)

		allowed, remaining, reset := limiter.allow(ip)

		w.Header().Set("X-RateLimit-Limit", strconv.Itoa(limiter.limit))
		w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
		w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(reset.Unix(), 10))

		if !allowed {
			http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// getClientIP extracts the real client IP safely
func getClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}

	return r.RemoteAddr
}
