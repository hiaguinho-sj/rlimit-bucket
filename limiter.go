package main

import (
	"sort"
	"sync"
	"time"
)

// Bucket tracks the token balance for a single key. Callers must hold the
// limiter mutex before touching the fields.
type Bucket struct {
	tokens float64
	last   time.Time
}

// Limiter enforces one token bucket per key. It is safe for concurrent use.
type Limiter struct {
	mu       sync.Mutex
	rate     float64
	burst    float64
	now      func() time.Time
	buckets  map[string]*Bucket
	allowed  int
	rejected int
}

// NewLimiter returns a limiter that refills rate tokens per second and caps
// every bucket at burst tokens.
func NewLimiter(rate, burst float64) *Limiter {
	return &Limiter{
		rate:    rate,
		burst:   burst,
		now:     time.Now,
		buckets: make(map[string]*Bucket),
	}
}

// bucket returns the bucket for key, creating it full so a fresh key can
// spend its whole burst immediately.
func (l *Limiter) bucket(key string) *Bucket {
	b, ok := l.buckets[key]
	if !ok {
		b = &Bucket{tokens: l.burst, last: l.now()}
		l.buckets[key] = b
	}
	return b
}

// refill adds the tokens earned since the last touch and clamps at burst.
func (l *Limiter) refill(b *Bucket, now time.Time) {
	elapsed := now.Sub(b.last).Seconds()
	if elapsed > 0 {
		b.tokens += elapsed * l.rate
		if b.tokens > l.burst {
			b.tokens = l.burst
		}
	}
	b.last = now
}

// Allow spends one token for key and reports whether the call succeeded.
func (l *Limiter) Allow(key string) bool {
	return l.AllowN(key, 1)
}

// AllowN spends n tokens for key. A request larger than the burst can never
// succeed and is counted as rejected.
func (l *Limiter) AllowN(key string, n float64) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	b := l.bucket(key)
	l.refill(b, l.now())
	if n <= 0 {
		return true
	}
	if b.tokens >= n {
		b.tokens -= n
		l.allowed++
		return true
	}
	l.rejected++
	return false
}

// Stats returns the running allow and reject totals.
func (l *Limiter) Stats() (allowed, rejected int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.allowed, l.rejected
}

// Keys lists the tracked keys in sorted order.
func (l *Limiter) Keys() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	keys := make([]string, 0, len(l.buckets))
	for k := range l.buckets {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Reset drops the bucket for key, restoring its full burst.
func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.buckets, key)
}
