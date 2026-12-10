package httpapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

type rlClock struct {
	mu sync.Mutex
	t  time.Time
}

func newRLClock() *rlClock {
	return &rlClock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
}

func (c *rlClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *rlClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

func TestTokenBucketBurstAndRefill(t *testing.T) {
	clock := newRLClock()
	l := NewRateLimiterWithClock(1, 3, clock.Now) // 1 rps, burst 3

	for i := 0; i < 3; i++ {
		if !l.Allow("k") {
			t.Fatalf("request %d within burst should be allowed", i)
		}
	}
	if l.Allow("k") {
		t.Fatal("4th request should be denied (burst exhausted)")
	}

	clock.Advance(time.Second) // +1 token at 1 rps
	if !l.Allow("k") {
		t.Fatal("request after 1s refill should be allowed")
	}
	if l.Allow("k") {
		t.Fatal("bucket should be drained again")
	}

	clock.Advance(100 * time.Second) // refill is capped at burst
	allowed := 0
	for i := 0; i < 5; i++ {
		if l.Allow("k") {
			allowed++
		}
	}
	if allowed != 3 {
		t.Errorf("allowed after long idle = %d, want 3 (burst cap)", allowed)
	}
}

func TestTokenBucketPerKey(t *testing.T) {
	clock := newRLClock()
	l := NewRateLimiterWithClock(1, 1, clock.Now)

	if !l.Allow("a") {
		t.Fatal("a should be allowed")
	}
	if !l.Allow("b") {
		t.Fatal("b should be allowed independently")
	}
	if l.Allow("a") {
		t.Fatal("a should be drained")
	}
	if l.Allow("b") {
		t.Fatal("b should be drained too (burst 1, clock frozen)")
	}
}

func TestTokenBucketConcurrent(t *testing.T) {
	l := NewRateLimiter(100000, 100000) // generous: all should pass
	var wg sync.WaitGroup
	allowed := make([]int32, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			for j := 0; j < 500; j++ {
				if l.Allow(fmt.Sprintf("key-%d", idx)) {
					allowed[idx]++
				}
			}
		}(i)
	}
	wg.Wait()
	for i, n := range allowed {
		if n != 500 {
			t.Errorf("key-%d allowed %d, want 500", i, n)
		}
	}
}

func TestSweepIdleBuckets(t *testing.T) {
	clock := newRLClock()
	l := NewRateLimiterWithClock(10, 10, clock.Now)

	for i := 0; i < maxRateLimitBuckets; i++ {
		if !l.Allow(fmt.Sprintf("k%d", i)) {
			t.Fatalf("key %d should be allowed on first use", i)
		}
	}

	clock.Advance(bucketIdleTTL + time.Minute) // all buckets idle
	l.Allow("fresh")

	l.mu.Lock()
	n := len(l.buckets)
	l.mu.Unlock()
	if n != 1 {
		t.Errorf("buckets after sweep = %d, want 1", n)
	}
}

func TestRateLimitMiddleware(t *testing.T) {
	clock := newRLClock()
	l := NewRateLimiterWithClock(1, 1, clock.Now)
	h := l.Middleware(false)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	newReq := func() *http.Request {
		r := httptest.NewRequest(http.MethodGet, "/api/v1/products", nil)
		r.RemoteAddr = "198.51.100.9:4321"
		return r
	}

	w1 := httptest.NewRecorder()
	h.ServeHTTP(w1, newReq())
	if w1.Code != http.StatusOK {
		t.Fatalf("first request status = %d, want 200", w1.Code)
	}

	w2 := httptest.NewRecorder()
	h.ServeHTTP(w2, newReq())
	if w2.Code != http.StatusTooManyRequests {
		t.Fatalf("second request status = %d, want 429", w2.Code)
	}
	if w2.Header().Get("Retry-After") != "1" {
		t.Errorf("Retry-After = %q, want 1", w2.Header().Get("Retry-After"))
	}
	resp := decodeError(t, w2)
	if resp.Error.Code != "rate_limited" {
		t.Errorf("error code = %q, want rate_limited", resp.Error.Code)
	}
}

func TestRateLimitMiddlewareTrustProxy(t *testing.T) {
	clock := newRLClock()
	l := NewRateLimiterWithClock(1, 1, clock.Now)
	h := l.Middleware(true)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	newReq := func(ip string) *http.Request {
		r := httptest.NewRequest(http.MethodGet, "/x", nil)
		r.RemoteAddr = "203.0.113.1:1111" // same gateway for all clients
		r.Header.Set("X-Forwarded-For", ip)
		return r
	}

	// Two distinct client IPs behind the same proxy get independent buckets.
	w1 := httptest.NewRecorder()
	h.ServeHTTP(w1, newReq("198.51.100.1"))
	w2 := httptest.NewRecorder()
	h.ServeHTTP(w2, newReq("198.51.100.2"))
	if w1.Code != http.StatusOK || w2.Code != http.StatusOK {
		t.Fatalf("distinct clients: %d/%d, want 200/200", w1.Code, w2.Code)
	}

	// Repeating the first client hits its exhausted bucket.
	w3 := httptest.NewRecorder()
	h.ServeHTTP(w3, newReq("198.51.100.1"))
	if w3.Code != http.StatusTooManyRequests {
		t.Fatalf("repeated client status = %d, want 429", w3.Code)
	}
}
