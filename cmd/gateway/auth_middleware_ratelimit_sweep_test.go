package main

import (
	"testing"
	"time"
)

// The per-IP rate-limit map is keyed by client address and gains an entry for
// every address ever seen. Without a sweep it grows for the process lifetime,
// so a scan or a botnet turns it into unbounded memory. These tests pin that
// stale entries are reclaimed and live ones are not.

func TestSweepRateLimitBuckets_DropsStaleKeepsFresh(t *testing.T) {
	rateLimitBuckets.Range(func(k, _ any) bool { rateLimitBuckets.Delete(k); return true })

	now := time.Now()
	// Window ended two hours ago -- a returning client would start a fresh
	// window anyway, so the entry carries no state worth keeping.
	rateLimitBuckets.Store("10.0.0.1", &rateBucket{count: 7, resetAt: now.Add(-2 * time.Hour)})
	// Window still open.
	rateLimitBuckets.Store("10.0.0.2", &rateBucket{count: 3, resetAt: now.Add(30 * time.Second)})
	// Window just closed but inside the grace period: a client mid-burst must
	// not have its counter reset by the sweeper.
	rateLimitBuckets.Store("10.0.0.3", &rateBucket{count: 99, resetAt: now.Add(-1 * time.Minute)})

	removed := sweepRateLimitBuckets(now, 10*time.Minute)
	if removed != 1 {
		t.Errorf("removed = %d, want 1 (only the two-hour-old bucket)", removed)
	}
	if _, ok := rateLimitBuckets.Load("10.0.0.1"); ok {
		t.Error("stale bucket survived the sweep")
	}
	if _, ok := rateLimitBuckets.Load("10.0.0.2"); !ok {
		t.Error("bucket with an open window was dropped")
	}
	if _, ok := rateLimitBuckets.Load("10.0.0.3"); !ok {
		t.Error("bucket inside the grace period was dropped -- a mid-burst client would get a free reset")
	}
}

func TestMaybeSweepRateLimitBuckets_RunsOnlyEveryNthCall(t *testing.T) {
	rateLimitBuckets.Range(func(k, _ any) bool { rateLimitBuckets.Delete(k); return true })
	rateLimitSweepCounter.Store(0)

	now := time.Now()
	rateLimitBuckets.Store("192.0.2.1", &rateBucket{count: 1, resetAt: now.Add(-2 * time.Hour)})

	// One short of the interval: nothing may be reclaimed yet, otherwise the
	// sweep would run a full Range on every single request.
	for i := 0; i < rateLimitSweepEvery-1; i++ {
		maybeSweepRateLimitBuckets(now)
	}
	if _, ok := rateLimitBuckets.Load("192.0.2.1"); !ok {
		t.Fatal("sweep ran before the interval elapsed")
	}

	maybeSweepRateLimitBuckets(now)
	if _, ok := rateLimitBuckets.Load("192.0.2.1"); ok {
		t.Error("sweep did not run on the interval boundary -- the map would grow without bound")
	}
}

func TestSweepRateLimitBuckets_EmptyMapIsSafe(t *testing.T) {
	rateLimitBuckets.Range(func(k, _ any) bool { rateLimitBuckets.Delete(k); return true })
	if n := sweepRateLimitBuckets(time.Now(), time.Minute); n != 0 {
		t.Errorf("sweeping an empty map removed %d entries", n)
	}
}
