package main

import (
	"context"
	"os/exec"
	"testing"
	"time"
)

// uc7PeerHealthSwapExecCtx swaps the package-level execCommandContext var and
// restores it via t.Cleanup. NEVER combine with t.Parallel (process-global).
func uc7PeerHealthSwapExecCtx(t *testing.T, fn func(ctx context.Context, name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommandContext
	t.Cleanup(func() { execCommandContext = orig })
	execCommandContext = fn
}

// uc7PeerHealthPrintf returns a *exec.Cmd that emits the given text on stdout.
func uc7PeerHealthPrintf(text string) *exec.Cmd {
	return exec.Command("printf", "%s", text)
}

// uc7PeerHealthFail returns a *exec.Cmd that exits non-zero (empty output).
func uc7PeerHealthFail() *exec.Cmd {
	return exec.Command("false")
}

// TestUc7PeerHealthParsePingLatency exercises the pure latency parser across
// success, integer, fallback, malformed and multiline branches.
func TestUc7PeerHealthParsePingLatency(t *testing.T) {
	cases := []struct {
		name     string
		output   string
		fallback float64
		want     float64
	}{
		{"decimal", "64 bytes from 1.1.1.1: icmp_seq=1 time=12.3 ms", -1, 12.3},
		{"integer", "time=99 ms", -1, 99},
		{"no-time", "no rtt here", 7.5, 7.5},
		{"empty-num", "prefix time=abc ms", 3.0, 3.0},
		{"malformed-float", "time=1.5.6 ms", 4.0, 4.0},
		{"empty-input", "", 8.0, 8.0},
		{"first-line-wins", "time=5.0 ms\ntime=9.0 ms", -1, 5.0},
	}
	for _, tc := range cases {
		got := parsePingLatency(tc.output, tc.fallback)
		if got < tc.want-0.001 || got > tc.want+0.001 {
			t.Errorf("%s: parsePingLatency(%q, %v) = %v, want %v", tc.name, tc.output, tc.fallback, got, tc.want)
		}
	}
}

// TestUc7PeerHealthFormatNamespace exercises the pure formatter.
func TestUc7PeerHealthFormatNamespace(t *testing.T) {
	cases := map[string]string{
		"":             "ns-",
		"AT-VIE-MV-V1": "ns-AT-VIE-MV-V1",
		"x":            "ns-x",
	}
	for in, want := range cases {
		if got := formatNamespace(in); got != want {
			t.Errorf("formatNamespace(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestUc7PeerHealthNewReporter verifies constructor wiring.
func TestUc7PeerHealthNewReporter(t *testing.T) {
	agent := &WebSocketAgent{}
	r := NewPeerHealthReporter(agent, 90*time.Second)
	if r == nil {
		t.Fatal("NewPeerHealthReporter returned nil")
	}
	if r.agent != agent {
		t.Error("agent not stored")
	}
	if r.getInterval() != 90*time.Second {
		t.Errorf("getInterval = %v, want 90s", r.getInterval())
	}
	if r.stopCh == nil || r.restartCh == nil {
		t.Error("channels not initialized")
	}
	if r.running {
		t.Error("reporter should not be running before Start")
	}
}

// TestUc7PeerHealthUpdateInterval covers the no-op and change branches without
// starting the report loop.
func TestUc7PeerHealthUpdateInterval(t *testing.T) {
	r := NewPeerHealthReporter(&WebSocketAgent{}, 60*time.Second)

	// No change: same value must not enqueue a restart signal.
	r.UpdateInterval(60 * time.Second)
	if r.getInterval() != 60*time.Second {
		t.Fatalf("interval changed unexpectedly: %v", r.getInterval())
	}
	select {
	case <-r.restartCh:
		t.Fatal("restart signalled on unchanged interval")
	default:
	}

	// Change: new value stored and a restart signal enqueued (buffered chan).
	r.UpdateInterval(30 * time.Second)
	if r.getInterval() != 30*time.Second {
		t.Fatalf("interval not updated: %v", r.getInterval())
	}
	select {
	case <-r.restartCh:
		// expected
	default:
		t.Fatal("restart not signalled on changed interval")
	}
}

// TestUc7PeerHealthPingThroughEmpty covers the guard branch that never touches
// the real ns-checker subprocess.
func TestUc7PeerHealthPingThroughEmpty(t *testing.T) {
	ok, lat := pingThroughNamespace("")
	if ok || lat != 0 {
		t.Fatalf("pingThroughNamespace(\"\") = (%v, %v), want (false, 0)", ok, lat)
	}
}

// TestUc7PeerHealthCheckHandshakeEmpty covers the empty-namespace guard.
func TestUc7PeerHealthCheckHandshakeEmpty(t *testing.T) {
	if checkHandshakeInNamespace("") {
		t.Fatal("empty namespace should report no handshake")
	}
}

// TestUc7PeerHealthCheckHandshakeWG exercises checkHandshakeInNamespace via the
// swappable execCommandContext var (wg-show path).
func TestUc7PeerHealthCheckHandshakeWG(t *testing.T) {
	cases := []struct {
		name   string
		output string
		want   bool
	}{
		{"recent-seconds", "peer: abc\n  latest handshake: 45 seconds ago\n", true},
		{"recent-minute", "  latest handshake: 1 minute, 12 seconds ago\n", true},
		{"stale-hours", "  latest handshake: 3 hours, 4 minutes ago\n", false},
		{"stale-days", "  latest handshake: 2 days ago\n", false},
		{"no-handshake-line", "peer: abc\n  transfer: 0 B\n", false},
	}
	for _, tc := range cases {
		out := tc.output
		uc7PeerHealthSwapExecCtx(t, func(ctx context.Context, name string, args ...string) *exec.Cmd {
			return uc7PeerHealthPrintf(out)
		})
		if got := checkHandshakeInNamespace("ns-test"); got != tc.want {
			t.Errorf("%s: checkHandshakeInNamespace = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// TestUc7PeerHealthCheckHandshakeAwgFallback verifies the awg-show fallback path
// when wg-show fails.
func TestUc7PeerHealthCheckHandshakeAwgFallback(t *testing.T) {
	uc7PeerHealthSwapExecCtx(t, func(ctx context.Context, name string, args ...string) *exec.Cmd {
		for _, a := range args {
			if a == "awg" {
				return uc7PeerHealthPrintf("  latest handshake: 10 seconds ago\n")
			}
			if a == "wg" {
				return uc7PeerHealthFail()
			}
		}
		return uc7PeerHealthFail()
	})
	if !checkHandshakeInNamespace("ns-awg") {
		t.Fatal("expected handshake via awg fallback")
	}
}

// TestUc7PeerHealthCheckHandshakeBothFail verifies false when both wg and awg
// fail.
func TestUc7PeerHealthCheckHandshakeBothFail(t *testing.T) {
	uc7PeerHealthSwapExecCtx(t, func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return uc7PeerHealthFail()
	})
	if checkHandshakeInNamespace("ns-dead") {
		t.Fatal("expected no handshake when both commands fail")
	}
}

// TestUc7PeerHealthCollectNilStates verifies the nil-state early returns for the
// OpenVPN and IPSec collectors (no system access).
func TestUc7PeerHealthCollectNilStates(t *testing.T) {
	r := NewPeerHealthReporter(&WebSocketAgent{}, time.Minute)

	if got := r.collectOpenVPNOverlayHealth(); got != nil {
		t.Errorf("collectOpenVPNOverlayHealth nil-state = %v, want nil", got)
	}
	if got := r.collectIPSecOverlayHealth(); got != nil {
		t.Errorf("collectIPSecOverlayHealth nil-state = %v, want nil", got)
	}
}

// TestUc7PeerHealthCollectEmptyStates verifies the empty-exit-list early returns
// (state present, zero exits) without touching namespaces.
func TestUc7PeerHealthCollectEmptyStates(t *testing.T) {
	agent := &WebSocketAgent{
		ovpnOverlayState:  NewOvpnOverlayState("uc7-agent"),
		ipsecOverlayState: NewIPSecOverlayState("uc7-agent"),
	}
	r := NewPeerHealthReporter(agent, time.Minute)

	if got := r.collectOpenVPNOverlayHealth(); got != nil {
		t.Errorf("collectOpenVPNOverlayHealth empty = %v, want nil", got)
	}
	if got := r.collectIPSecOverlayHealth(); got != nil {
		t.Errorf("collectIPSecOverlayHealth empty = %v, want nil", got)
	}
}
