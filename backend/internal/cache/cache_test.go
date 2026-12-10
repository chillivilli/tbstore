package cache

import (
	"sync"
	"testing"
	"time"
)

type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

func TestGetSetMiss(t *testing.T) {
	c := New(time.Minute, 10)
	if _, ok := c.Get("missing"); ok {
		t.Fatal("Get on empty cache should miss")
	}
	c.Set("k", "v")
	got, ok := c.Get("k")
	if !ok {
		t.Fatal("Get after Set should hit")
	}
	if got != "v" {
		t.Errorf("value = %v, want v", got)
	}
	if c.Len() != 1 {
		t.Errorf("Len = %d, want 1", c.Len())
	}
}

func TestExpiry(t *testing.T) {
	clock := newFakeClock()
	c := NewWithClock(10*time.Second, 10, clock.Now)
	c.Set("k", "v")

	clock.Advance(9 * time.Second)
	if _, ok := c.Get("k"); !ok {
		t.Fatal("value should still be alive before TTL")
	}

	clock.Advance(2 * time.Second) // total 11s > TTL
	if _, ok := c.Get("k"); ok {
		t.Fatal("value should be expired after TTL")
	}
	if c.Len() != 0 {
		t.Errorf("Len after expiry = %d, want 0", c.Len())
	}
}

func TestSetRefreshesTTLAndRecency(t *testing.T) {
	clock := newFakeClock()
	c := NewWithClock(10*time.Second, 10, clock.Now)
	c.Set("k", 1)

	clock.Advance(8 * time.Second)
	c.Set("k", 2) // refresh TTL from t=8s

	clock.Advance(8 * time.Second) // t=16s, original expiry was t=10s
	got, ok := c.Get("k")
	if !ok {
		t.Fatal("Set should refresh the TTL")
	}
	if got != 2 {
		t.Errorf("value = %v, want 2", got)
	}
}

func TestLRUEviction(t *testing.T) {
	c := New(time.Minute, 2)
	c.Set("a", 1)
	c.Set("b", 2)
	// order (MRU->LRU): b, a
	if _, ok := c.Get("a"); !ok {
		t.Fatal("a should be present")
	}
	// order now: a, b
	c.Set("c", 3) // evicts LRU = b

	if _, ok := c.Get("b"); ok {
		t.Error("b should have been evicted")
	}
	if _, ok := c.Get("a"); !ok {
		t.Error("a should still be present")
	}
	if _, ok := c.Get("c"); !ok {
		t.Error("c should be present")
	}
	if c.Len() != 2 {
		t.Errorf("Len = %d, want 2", c.Len())
	}
}

func TestGetRefreshesRecency(t *testing.T) {
	c := New(time.Minute, 2)
	c.Set("a", 1)
	c.Set("b", 2)
	if _, ok := c.Get("a"); !ok {
		t.Fatal("a missing")
	}
	c.Set("c", 3) // a was touched, so b (LRU) must go
	if _, ok := c.Get("b"); ok {
		t.Error("b should be evicted as least recently used")
	}
}

func TestSetOverwriteDoesNotGrow(t *testing.T) {
	c := New(time.Minute, 5)
	c.Set("k", 1)
	c.Set("k", 2)
	c.Set("k", 3)
	if c.Len() != 1 {
		t.Errorf("Len = %d, want 1", c.Len())
	}
	got, _ := c.Get("k")
	if got != 3 {
		t.Errorf("value = %v, want 3", got)
	}
}

func TestNewClampsInvalidParams(t *testing.T) {
	clock := newFakeClock()
	c := NewWithClock(0, 0, clock.Now) // ttl -> 30s default, max -> 1
	c.Set("a", 1)
	c.Set("b", 2)
	if c.Len() != 1 {
		t.Errorf("Len = %d, want 1 (maxEntries clamped to 1)", c.Len())
	}
	clock.Advance(29 * time.Second)
	if _, ok := c.Get("a"); ok {
		// a was evicted by b; b is the only entry
		t.Error("stale entry a should not exist")
	}
	if _, ok := c.Get("b"); !ok {
		t.Error("b should still be alive")
	}
}

func TestConcurrentAccess(t *testing.T) {
	c := New(time.Minute, 64)
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				key := string(rune('a' + j%10))
				c.Set(key, id)
				c.Get(key)
				c.Len()
			}
		}(i)
	}
	wg.Wait()
}
