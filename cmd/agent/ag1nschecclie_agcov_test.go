package main

import (
	"testing"
	"time"
)

// Tests for cmd/agent/ns_checker_client.go
//
// The hermetic TestMain stub intercepts any execCommand invocation carrying
// "--ns-checker" and returns exec.Command("false"), which produces no stdout
// before exiting. That makes NSCheckerClient.start() fail its PING/PONG
// handshake deterministically on every host, so every test below exercises
// the "subprocess unavailable" fallback path without spawning a real
// persistent subprocess.

// ---------------------------------------------------------------------------
// restartLocked (PURE) - caller must hold c.mu per its contract.
// ---------------------------------------------------------------------------

func TestAG1NsChecClie_restartLocked_StartFailsHermetically(t *testing.T) {
	t.Parallel()
	c := &NSCheckerClient{}
	c.mu.Lock()
	err := c.restartLocked()
	c.mu.Unlock()

	if err == nil {
		t.Fatalf("expected restartLocked to fail (hermetic ns-checker stub always fails PING/PONG)")
	}
	if c.running {
		t.Fatalf("expected c.running to remain false after a failed restart")
	}
}

// ---------------------------------------------------------------------------
// Check (PURE) - an invalid namespace identifier makes fallbackExecCheck's
// validateShellIdentifier reject it immediately, so no real subprocess (ip
// netns exec / openssl / sudo) is ever invoked.
// ---------------------------------------------------------------------------

func TestAG1NsChecClie_Check_InvalidNamespaceFallsBackSafely(t *testing.T) {
	t.Parallel()
	c := &NSCheckerClient{}
	ok, latency := c.Check("bad namespace!", "1.1.1.1:443", 200*time.Millisecond)
	if ok {
		t.Fatalf("expected Check to fail for an invalid namespace identifier")
	}
	if latency != 0 {
		t.Fatalf("expected latency 0 on failure, got %v", latency)
	}
}

// ---------------------------------------------------------------------------
// BatchCheck (PURE) - empty namespace list returns nil before any
// subprocess or goroutine is spawned.
// ---------------------------------------------------------------------------

func TestAG1NsChecClie_BatchCheck_EmptyList(t *testing.T) {
	t.Parallel()
	c := &NSCheckerClient{}
	result := c.BatchCheck(nil, "1.1.1.1:443", time.Second)
	if result != nil {
		t.Fatalf("expected nil result for empty namespace list, got %v", result)
	}

	result2 := c.BatchCheck([]string{}, "1.1.1.1:443", time.Second)
	if result2 != nil {
		t.Fatalf("expected nil result for empty (non-nil) namespace slice, got %v", result2)
	}
}
