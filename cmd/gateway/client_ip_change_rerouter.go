package main

import (
	"sync"
	"time"
)

// ClientIPChangeRerouter prevents reroute storms from rapid IP changes
// (e.g., WiFi/cellular oscillation on mobile clients). Uses a per-client
// cooldown to ensure at most one reroute evaluation per cooldown period.
type ClientIPChangeRerouter struct {
	mu       sync.Mutex
	lastSeen map[string]time.Time // key: "protocol:clientIdentifier"
	cooldown time.Duration
	stopCh   chan struct{}
}

// NewClientIPChangeRerouter creates a new rerouter with 30-second cooldown
// and starts a background goroutine to clean up stale entries.
func NewClientIPChangeRerouter() *ClientIPChangeRerouter {
	r := &ClientIPChangeRerouter{
		lastSeen: make(map[string]time.Time),
		cooldown: 30 * time.Second,
		stopCh:   make(chan struct{}),
	}
	go r.cleanupLoop()
	return r
}

// ShouldReroute returns true if enough time has passed since the last reroute
// for this client. Also records the current time so the next call within the
// cooldown window returns false.
func (r *ClientIPChangeRerouter) ShouldReroute(protocol, clientID string) bool {
	key := protocol + ":" + clientID
	r.mu.Lock()
	defer r.mu.Unlock()
	if last, ok := r.lastSeen[key]; ok && time.Since(last) < r.cooldown {
		return false
	}
	r.lastSeen[key] = time.Now()
	return true
}

// Stop terminates the background cleanup goroutine.
func (r *ClientIPChangeRerouter) Stop() {
	close(r.stopCh)
}

// cleanupLoop periodically removes entries older than 5 minutes to prevent
// unbounded memory growth from clients that connected once and never return.
func (r *ClientIPChangeRerouter) cleanupLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			r.mu.Lock()
			cutoff := time.Now().Add(-5 * time.Minute)
			for key, lastTime := range r.lastSeen {
				if lastTime.Before(cutoff) {
					delete(r.lastSeen, key)
				}
			}
			r.mu.Unlock()
		case <-r.stopCh:
			return
		}
	}
}
