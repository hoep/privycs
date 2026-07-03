package main

import (
	"context"
	"os/exec"
	"testing"
	"time"
)

// ---------------------------------------------------------------------------
// Pure functions
// ---------------------------------------------------------------------------

func TestUc9PeerHealthParsePingLatency(t *testing.T) {
	cases := []struct {
		name     string
		output   string
		fallback float64
		want     float64
	}{
		{"basic", "64 bytes from 1.1.1.1: icmp_seq=1 ttl=57 time=12.3 ms", 99, 12.3},
		{"integer", "reply time=5 ms", 99, 5},
		{"no_time_uses_fallback", "no rtt info here", 42.5, 42.5},
		{"empty_uses_fallback", "", 7, 7},
		{"first_match_wins", "time=1.0 ms\ntime=2.0 ms", 0, 1.0},
		{"trailing_garbage", "x time=3.14xyz ms", 0, 3.14},
		{"trailing_dot_invalid", "time=. ms", 88, 88},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := parsePingLatency(c.output, c.fallback)
			if got != c.want {
				t.Fatalf("parsePingLatency(%q,%v)=%v want %v", c.output, c.fallback, got, c.want)
			}
		})
	}
}

func TestUc9PeerHealthFormatNamespace(t *testing.T) {
	cases := map[string]string{
		"":               "ns-",
		"AT-VIE-MV-V001": "ns-AT-VIE-MV-V001",
		"peer_1":         "ns-peer_1",
		"a b":            "ns-a b",
	}
	for in, want := range cases {
		if got := formatNamespace(in); got != want {
			t.Fatalf("formatNamespace(%q)=%q want %q", in, got, want)
		}
	}
}

// ---------------------------------------------------------------------------
// Reporter constructor / interval logic (NO Start(), no goroutine spawned)
// ---------------------------------------------------------------------------

func TestUc9PeerHealthNewReporterAndInterval(t *testing.T) {
	r := NewPeerHealthReporter(nil, 90*time.Second)
	if r == nil {
		t.Fatal("NewPeerHealthReporter returned nil")
	}
	if r.getInterval() != 90*time.Second {
		t.Fatalf("getInterval=%v want 90s", r.getInterval())
	}
	if r.stopCh == nil || r.restartCh == nil {
		t.Fatal("channels not initialized")
	}
	if cap(r.restartCh) != 1 {
		t.Fatalf("restartCh cap=%d want 1", cap(r.restartCh))
	}
	if r.running {
		t.Fatal("reporter should not be running before Start()")
	}
}

func TestUc9PeerHealthUpdateInterval(t *testing.T) {
	r := NewPeerHealthReporter(nil, 60*time.Second)

	// Changing the interval updates state and signals restartCh (buffered, cap 1).
	r.UpdateInterval(120 * time.Second)
	if r.getInterval() != 120*time.Second {
		t.Fatalf("after update getInterval=%v want 120s", r.getInterval())
	}
	select {
	case <-r.restartCh:
		// expected: a restart signal was queued
	default:
		t.Fatal("expected restart signal after interval change")
	}

	// Same-value update must NOT signal restartCh.
	r.UpdateInterval(120 * time.Second)
	select {
	case <-r.restartCh:
		t.Fatal("unexpected restart signal for unchanged interval")
	default:
	}

	// A second change while the buffer already holds a signal must not block
	// (non-blocking send in UpdateInterval).
	r.UpdateInterval(5 * time.Second)  // fills buffer
	r.UpdateInterval(10 * time.Second) // buffer full -> default branch, no block
	if r.getInterval() != 10*time.Second {
		t.Fatalf("getInterval=%v want 10s", r.getInterval())
	}
}

// ---------------------------------------------------------------------------
// pingThroughNamespace: empty namespace short-circuit (no NSChecker call)
// ---------------------------------------------------------------------------

func TestUc9PeerHealthPingThroughNamespaceEmpty(t *testing.T) {
	ok, lat := pingThroughNamespace("")
	if ok || lat != 0 {
		t.Fatalf("pingThroughNamespace(\"\")=(%v,%v) want (false,0)", ok, lat)
	}
}

// ---------------------------------------------------------------------------
// checkHandshakeInNamespace: exercised via execCommandContext var-swap.
// Process-global var swap => never t.Parallel; always restore via Cleanup.
// ---------------------------------------------------------------------------

func TestUc9PeerHealthCheckHandshakeEmpty(t *testing.T) {
	if checkHandshakeInNamespace("") {
		t.Fatal("empty namespace must return false")
	}
}

func Uc9PeerHealthSwapExecCtx(t *testing.T, fn func(ctx context.Context, name string, args ...string) *exec.Cmd) {
	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = fn
}

func TestUc9PeerHealthCheckHandshakeRecent(t *testing.T) {
	Uc9PeerHealthSwapExecCtx(t, func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "peer: X\n  latest handshake: 42 seconds ago\n")
	})
	if !checkHandshakeInNamespace("ns-test") {
		t.Fatal("recent (seconds) handshake should be reported true")
	}
}

func TestUc9PeerHealthCheckHandshakeMinutes(t *testing.T) {
	Uc9PeerHealthSwapExecCtx(t, func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "latest handshake: 2 minutes ago")
	})
	if !checkHandshakeInNamespace("ns-test") {
		t.Fatal("recent (minutes) handshake should be reported true")
	}
}

func TestUc9PeerHealthCheckHandshakeStale(t *testing.T) {
	// Line mentions "minute" AND "hour" -> inner guard returns false (stale).
	Uc9PeerHealthSwapExecCtx(t, func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "latest handshake: 1 minute, 3 hours ago")
	})
	if checkHandshakeInNamespace("ns-test") {
		t.Fatal("stale (contains hour) handshake should be reported false")
	}
}

func TestUc9PeerHealthCheckHandshakeNoHandshakeLine(t *testing.T) {
	Uc9PeerHealthSwapExecCtx(t, func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.Command("printf", "%s", "peer: ABC\n  transfer: 0 B received\n")
	})
	if checkHandshakeInNamespace("ns-test") {
		t.Fatal("output without handshake line should be false")
	}
}

func TestUc9PeerHealthCheckHandshakeAwgFallback(t *testing.T) {
	// wg fails; awg succeeds with a recent handshake -> fallback branch => true.
	Uc9PeerHealthSwapExecCtx(t, func(ctx context.Context, name string, args ...string) *exec.Cmd {
		for _, a := range args {
			if a == "awg" {
				return exec.Command("printf", "%s", "latest handshake: 10 seconds ago")
			}
		}
		return exec.Command("false") // wg path fails
	})
	if !checkHandshakeInNamespace("ns-test") {
		t.Fatal("awg fallback with recent handshake should be true")
	}
}

func TestUc9PeerHealthCheckHandshakeBothFail(t *testing.T) {
	Uc9PeerHealthSwapExecCtx(t, func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.Command("false")
	})
	if checkHandshakeInNamespace("ns-test") {
		t.Fatal("both wg and awg failing should return false")
	}
}

// ---------------------------------------------------------------------------
// Namespace existence probes. These use a real (non-swappable) exec of
// `ip netns list`; assert internal consistency rather than a hardcoded result.
// No goroutine spawned; race-clean.
// ---------------------------------------------------------------------------

func TestUc9PeerHealthNamespaceRunningConsistency(t *testing.T) {
	const bogus = "uc9-peerhealth-nonexistent-xyz"
	ov := isOvpnNamespaceRunning(bogus)
	ip := isIPSecNamespaceRunning(bogus)
	if ov != ip {
		t.Fatalf("isIPSecNamespaceRunning delegates to isOvpnNamespaceRunning: got %v vs %v", ip, ov)
	}
	// A clearly non-existent namespace must not be reported as running.
	if ov {
		t.Fatalf("bogus namespace %q reported running", bogus)
	}
}
