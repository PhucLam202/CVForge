package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/cps/cvforge/internal/response"
)

type rateLimitBucket struct {
	count       int
	windowStart time.Time
}

// RateLimiter is a small in-memory fixed-window limiter for sensitive endpoints
// such as login. For multi-instance deployments, replace this with Redis-backed
// storage while keeping the same middleware shape.
type RateLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	buckets map[string]rateLimitBucket
	now     func() time.Time
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		limit:   limit,
		window:  window,
		buckets: make(map[string]rateLimitBucket),
		now:     time.Now,
	}
}

func (l *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !l.allow(clientIP(r)) {
			response.Error(w, http.StatusTooManyRequests, response.CodeRateLimited, "Too many requests. Please try again later", nil)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (l *RateLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	bucket := l.buckets[key]
	if bucket.windowStart.IsZero() || now.Sub(bucket.windowStart) >= l.window {
		l.buckets[key] = rateLimitBucket{count: 1, windowStart: now}
		return true
	}
	if bucket.count >= l.limit {
		return false
	}
	bucket.count++
	l.buckets[key] = bucket
	return true
}
