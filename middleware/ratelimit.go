package middleware

import (
	"net/http"
	"sync"
	"time"
)

type rateLimiter struct {
	mu       sync.Mutex
	attempts map[string][]time.Time
	maxTries int
	window   time.Duration
	blockDur time.Duration
	blocks   map[string]time.Time
}

var loginLimiter = &rateLimiter{
	attempts: make(map[string][]time.Time),
	maxTries: 5,
	window:   60 * time.Second,
	blockDur: 300 * time.Second,
	blocks:   make(map[string]time.Time),
}

func (rl *rateLimiter) allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()

	// Check if blocked
	if blockedUntil, ok := rl.blocks[ip]; ok {
		if now.Before(blockedUntil) {
			return false
		}
		delete(rl.blocks, ip)
		delete(rl.attempts, ip)
	}

	// Clean old attempts
	cutoff := now.Add(-rl.window)
	recent := []time.Time{}
	for _, t := range rl.attempts[ip] {
		if t.After(cutoff) {
			recent = append(recent, t)
		}
	}
	rl.attempts[ip] = recent

	if len(recent) >= rl.maxTries {
		rl.blocks[ip] = now.Add(rl.blockDur)
		return false
	}

	rl.attempts[ip] = append(rl.attempts[ip], now)
	return true
}

func RateLimitLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr
		if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
			ip = forwarded
		}
		if !loginLimiter.allow(ip) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte(`{"error":"too many login attempts, try again later"}`))
			return
		}
		next.ServeHTTP(w, r)
	})
}
