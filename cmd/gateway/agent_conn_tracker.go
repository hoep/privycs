package main

import (
	"sync"
	"time"
)

// agentConnTracker counts running agent connection handlers so that shutdown
// can wait for their teardown. A handler records the disconnect in the
// database after its connection closed; without the wait the gateway closed
// the database first and those writes failed. The zero value is ready to use.
type agentConnTracker struct {
	mu       sync.Mutex
	active   int
	draining bool
	idle     chan struct{}
}

// enter registers a handler. It returns false once the gateway is shutting
// down; the caller must then drop the connection and not call leave.
func (t *agentConnTracker) enter() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.draining {
		return false
	}
	t.active++
	return true
}

// leave ends a handler registered with enter.
func (t *agentConnTracker) leave() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.active--
	if t.active == 0 && t.idle != nil {
		close(t.idle)
		t.idle = nil
	}
}

// stopAccepting makes every later enter return false.
func (t *agentConnTracker) stopAccepting() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.draining = true
}

// wait blocks until no handler is running or the timeout passes, and reports
// how many are still running.
func (t *agentConnTracker) wait(timeout time.Duration) int {
	t.mu.Lock()
	if t.active == 0 {
		t.mu.Unlock()
		return 0
	}
	if t.idle == nil {
		t.idle = make(chan struct{})
	}
	idle := t.idle
	t.mu.Unlock()

	select {
	case <-idle:
		return 0
	case <-time.After(timeout):
		t.mu.Lock()
		defer t.mu.Unlock()
		return t.active
	}
}
