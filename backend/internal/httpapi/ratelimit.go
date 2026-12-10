package httpapi

import (
	"math"
	"net/http"
	"sync"
	"time"
)

const (
	maxRateLimitBuckets = 4096
	bucketIdleTTL       = 10 * time.Minute
)

// RateLimiter is a per-client token bucket limiter protecting the API
// from abusive single-source traffic.
type RateLimiter struct {
	mu      sync.Mutex
	rps     float64
	burst   int
	now     func() time.Time
	buckets map[string]*tokenBucket
}

type tokenBucket struct {
	tokens   float64
	last     time.Time
	lastSeen time.Time
}

// NewRateLimiter creates a limiter allowing rps sustained and burst
// requests per second per client key.
func NewRateLimiter(rps float64, burst int) *RateLimiter {
	return NewRateLimiterWithClock(rps, burst, time.Now)
}

// NewRateLimiterWithClock allows injecting a clock for tests.
func NewRateLimiterWithClock(rps float64, burst int, now func() time.Time) *RateLimiter {
	return &RateLimiter{
		rps:     rps,
		burst:   burst,
		now:     now,
		buckets: make(map[string]*tokenBucket),
	}
}

// Allow consumes one token for key and reports whether the request
// should proceed.
func (l *RateLimiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	b, ok := l.buckets[key]
	if !ok {
		if len(l.buckets) >= maxRateLimitBuckets {
			l.sweepLocked(now)
		}
		b = &tokenBucket{tokens: float64(l.burst), last: now}
		l.buckets[key] = b
	}
	if elapsed := now.Sub(b.last).Seconds(); elapsed > 0 {
		b.tokens = math.Min(float64(l.burst), b.tokens+elapsed*l.rps)
		b.last = now
	}
	b.lastSeen = now

	if b.tokens >= 1 {
		b.tokens--
		return true
	}
	return false
}

// sweepLocked drops buckets idle for longer than bucketIdleTTL.
func (l *RateLimiter) sweepLocked(now time.Time) {
	for k, b := range l.buckets {
		if now.Sub(b.lastSeen) > bucketIdleTTL {
			delete(l.buckets, k)
		}
	}
}

// Middleware rejects over-limit requests with 429 and Retry-After.
func (l *RateLimiter) Middleware(trustProxy bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !l.Allow(ClientIP(r, trustProxy)) {
				w.Header().Set("Retry-After", "1")
				writeError(w, http.StatusTooManyRequests, "rate_limited",
					"слишком много запросов, повторите позже")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
