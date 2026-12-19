package main

import (
	"testing"
	"time"
)

var testBase = time.Date(2024, 3, 1, 12, 0, 0, 0, time.UTC)

func newTestLimiter(rate, burst float64, clock *time.Time) *Limiter {
	l := NewLimiter(rate, burst)
	l.now = func() time.Time { return *clock }
	return l
}

type step struct {
	advance time.Duration
	n       float64
	want    bool
}

func TestAllowN(t *testing.T) {
	cases := []struct {
		name  string
		rate  float64
		burst float64
		steps []step
	}{
		{
			name:  "burst drains then denies",
			rate:  1,
			burst: 3,
			steps: []step{{0, 1, true}, {0, 1, true}, {0, 1, true}, {0, 1, false}},
		},
		{
			name:  "refill returns one token",
			rate:  1,
			burst: 2,
			steps: []step{{0, 2, true}, {0, 1, false}, {time.Second, 1, true}, {0, 1, false}},
		},
		{
			name:  "oversized request never fits",
			rate:  10,
			burst: 5,
			steps: []step{{0, 6, false}, {time.Hour, 6, false}, {0, 5, true}},
		},
		{
			name:  "zero cost is free",
			rate:  1,
			burst: 1,
			steps: []step{{0, 0, true}, {0, 1, true}, {0, 0, true}},
		},
		{
			name:  "partial refill stays fractional",
			rate:  2,
			burst: 1,
			steps: []step{{0, 1, true}, {250 * time.Millisecond, 1, false}, {250 * time.Millisecond, 1, true}},
		},
		{
			name:  "half burst after idle",
			rate:  4,
			burst: 8,
			steps: []step{{0, 8, true}, {0, 1, false}, {125 * time.Millisecond, 1, false}, {125 * time.Millisecond, 1, true}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clock := testBase
			l := newTestLimiter(tc.rate, tc.burst, &clock)
			for i, s := range tc.steps {
				clock = clock.Add(s.advance)
				if got := l.AllowN("client", s.n); got != s.want {
					t.Fatalf("step %d: AllowN(%v) = %v, want %v", i, s.n, got, s.want)
				}
			}
		})
	}
}

func TestStats(t *testing.T) {
	clock := testBase
	l := newTestLimiter(1, 2, &clock)
	l.Allow("a")
	l.Allow("a")
	l.Allow("a")
	allowed, rejected := l.Stats()
	if allowed != 2 || rejected != 1 {
		t.Fatalf("Stats() = %d, %d; want 2, 1", allowed, rejected)
	}
}

func TestKeysSortedAndReset(t *testing.T) {
	clock := testBase
	l := newTestLimiter(1, 1, &clock)
	for _, key := range []string{"c", "a", "b"} {
		l.Allow(key)
	}
	keys := l.Keys()
	want := []string{"a", "b", "c"}
	if len(keys) != len(want) {
		t.Fatalf("Keys() = %v, want %v", keys, want)
	}
	for i := range want {
		if keys[i] != want[i] {
			t.Fatalf("Keys() = %v, want %v", keys, want)
		}
	}
	l.Reset("a")
	if got := l.Keys(); len(got) != 2 {
		t.Fatalf("after Reset Keys() = %v", got)
	}
	if !l.Allow("a") {
		t.Fatal("reset key should start full again")
	}
}

func TestKeysIndependent(t *testing.T) {
	clock := testBase
	l := newTestLimiter(1, 1, &clock)
	if !l.Allow("a") {
		t.Fatal("first key should pass")
	}
	if !l.Allow("b") {
		t.Fatal("second key should pass")
	}
	if l.Allow("a") {
		t.Fatal("first key should be drained")
	}
}
