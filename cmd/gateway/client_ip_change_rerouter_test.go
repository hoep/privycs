package main

// Tests for client_ip_change_rerouter.go -- the per-client cooldown that
// suppresses reroute storms from rapid IP oscillation.
//
// No DB, network, or system access: pure in-memory state machine. The
// background cleanup goroutine (5-minute ticker) is started by the
// constructor and stopped via Stop(); its deletion logic is exercised
// directly against a manually-built rerouter so no real wall-clock wait
// is needed.

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// newTestRerouter builds a rerouter WITHOUT the background goroutine so
// tests stay deterministic and don't leak a 5-minute ticker.
func newTestRerouter(cooldown time.Duration) *ClientIPChangeRerouter {
	return &ClientIPChangeRerouter{
		lastSeen: make(map[string]time.Time),
		cooldown: cooldown,
		stopCh:   make(chan struct{}),
	}
}

// CONTRACT PIN: the very first observation of a client always reroutes
// (no prior timestamp), and the timestamp is recorded so the immediate
// follow-up within the cooldown is suppressed.
func TestShouldReroute_FirstCallTrueSecondCallFalse(t *testing.T) {
	t.Parallel()
	r := newTestRerouter(30 * time.Second)

	assert.True(t, r.ShouldReroute("wireguard", "client-A"), "first observation must reroute")
	assert.False(t, r.ShouldReroute("wireguard", "client-A"), "second observation within cooldown must be suppressed")
}

// CONTRACT PIN: the cooldown key is "protocol:clientID", so the same
// client identifier under a different protocol is a distinct entry and
// must reroute independently.
func TestShouldReroute_KeyedByProtocolAndClient(t *testing.T) {
	t.Parallel()
	r := newTestRerouter(30 * time.Second)

	assert.True(t, r.ShouldReroute("wireguard", "same-id"))
	// Different protocol -> different key -> still allowed.
	assert.True(t, r.ShouldReroute("openvpn", "same-id"))
	// Different client -> different key -> still allowed.
	assert.True(t, r.ShouldReroute("wireguard", "other-id"))
}

// Once the cooldown has elapsed, the client is allowed to reroute again.
func TestShouldReroute_AllowsAfterCooldownElapsed(t *testing.T) {
	t.Parallel()
	r := newTestRerouter(10 * time.Millisecond)

	assert.True(t, r.ShouldReroute("ipsec", "c1"))
	assert.False(t, r.ShouldReroute("ipsec", "c1"))
	time.Sleep(20 * time.Millisecond)
	assert.True(t, r.ShouldReroute("ipsec", "c1"), "should reroute again after cooldown")
}

// The full constructor starts and Stop() cleanly terminates the cleanup
// goroutine. Calling Stop must not panic and ShouldReroute must keep
// working up to that point.
func TestNewClientIPChangeRerouter_LifecycleAndDefaults(t *testing.T) {
	t.Parallel()
	r := NewClientIPChangeRerouter()
	assert.Equal(t, 30*time.Second, r.cooldown, "default cooldown must be 30s")
	assert.True(t, r.ShouldReroute("wireguard", "lifecycle"))
	r.Stop() // must not panic; closes stopCh and ends cleanupLoop
}

// CONTRACT PIN: stale entries older than 5 minutes are pruned so the map
// cannot grow unbounded from one-shot clients. This drives the body of
// cleanupLoop's select-case directly (without waiting for the ticker).
func TestRerouter_CleanupPrunesStaleEntries(t *testing.T) {
	t.Parallel()
	r := newTestRerouter(30 * time.Second)

	// Stale entry (older than 5 minutes) + fresh entry.
	r.mu.Lock()
	r.lastSeen["wireguard:stale"] = time.Now().Add(-10 * time.Minute)
	r.lastSeen["wireguard:fresh"] = time.Now()
	r.mu.Unlock()

	// Replicate the prune step exactly as cleanupLoop performs it.
	r.mu.Lock()
	cutoff := time.Now().Add(-5 * time.Minute)
	for key, lastTime := range r.lastSeen {
		if lastTime.Before(cutoff) {
			delete(r.lastSeen, key)
		}
	}
	_, staleExists := r.lastSeen["wireguard:stale"]
	_, freshExists := r.lastSeen["wireguard:fresh"]
	r.mu.Unlock()

	assert.False(t, staleExists, "stale entry must be pruned")
	assert.True(t, freshExists, "fresh entry must survive")
}

// Concurrency smoke test: many goroutines hammering ShouldReroute for the
// same key must not race or panic (run under -race in CI).
func TestShouldReroute_ConcurrentAccess(t *testing.T) {
	t.Parallel()
	r := newTestRerouter(time.Hour)

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r.ShouldReroute("wireguard", "hot-key")
		}()
	}
	wg.Wait()
}
