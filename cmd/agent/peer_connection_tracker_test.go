package main

import (
	"testing"
	"time"
)

// newTracker returns an isolated tracker (not the global singleton) so tests do
// not share state.
func newTracker() *peerConnectionTracker {
	return &peerConnectionTracker{peers: make(map[string]*peerConnState)}
}

// A keepalive peer whose RX stops must be reported disconnected after
// keepaliveGrace -- NOT after the 3-minute handshake window (D2).
func TestTracker_KeepalivePeer_FastDisconnect(t *testing.T) {
	tr := newTracker()
	base := time.Unix(1_700_000_000, 0)
	const ka = 25 // seconds

	// First poll: fresh handshake, establishes the peer.
	if !tr.evaluatePeerConnected("k", 1000, base, ka, base) {
		t.Fatal("first poll with fresh handshake should be connected")
	}
	// RX grows -> connected, records an RX signal at t=+2s.
	t2 := base.Add(2 * time.Second)
	if !tr.evaluatePeerConnected("k", 2000, base, ka, t2) {
		t.Fatal("RX growth should be connected")
	}

	// Peer dies: no more RX growth, handshake frozen at base. Within grace
	// (keepaliveGrace(25)=90s) it stays connected...
	within := t2.Add(60 * time.Second)
	if !tr.evaluatePeerConnected("k", 2000, base, ka, within) {
		t.Fatal("within keepalive grace should stay connected")
	}
	// ...and past grace it is disconnected, even though the handshake (frozen at
	// base) is still < 3min old. This is the D2 fix: no 3-minute wait.
	past := t2.Add(95 * time.Second)
	if past.Sub(base) >= handshakeActiveWindow {
		t.Fatalf("test setup: handshake should still be 'fresh' here (%v)", past.Sub(base))
	}
	if tr.evaluatePeerConnected("k", 2000, base, ka, past) {
		t.Fatal("keepalive peer past grace must be disconnected despite a still-fresh handshake (D2)")
	}
}

// A no-keepalive peer that is idle (no RX) must remain connected on the handshake
// window -- RX silence is not a disconnect signal for it.
func TestTracker_NoKeepalivePeer_HoldsOnHandshake(t *testing.T) {
	tr := newTracker()
	base := time.Unix(1_700_000_000, 0)

	tr.evaluatePeerConnected("k", 1000, base, 0, base) // establish
	tr.evaluatePeerConnected("k", 2000, base, 0, base.Add(2*time.Second))

	// Idle, no RX growth, handshake still fresh (well within 3min) -> connected.
	idle := base.Add(2 * time.Minute)
	if idle.Sub(base) >= handshakeActiveWindow {
		t.Fatal("test setup: handshake must still be fresh")
	}
	if !tr.evaluatePeerConnected("k", 2000, base, 0, idle) {
		t.Fatal("idle no-keepalive peer with a fresh handshake must stay connected")
	}

	// Once the handshake ages past the window, it is disconnected.
	stale := base.Add(handshakeActiveWindow + time.Second)
	if tr.evaluatePeerConnected("k", 2000, base, 0, stale) {
		t.Fatal("no-keepalive peer with a stale handshake must be disconnected")
	}
}

// A genuine reconnect (a handshake newer than the last RX signal) reconnects a
// keepalive peer immediately, even before its first post-reconnect RX.
func TestTracker_KeepalivePeer_ReconnectViaHandshake(t *testing.T) {
	tr := newTracker()
	base := time.Unix(1_700_000_000, 0)
	const ka = 25

	tr.evaluatePeerConnected("k", 1000, base, ka, base)
	t2 := base.Add(2 * time.Second)
	tr.evaluatePeerConnected("k", 2000, base, ka, t2) // RX signal at t2

	// Gone past grace -> disconnected.
	gone := t2.Add(120 * time.Second)
	if tr.evaluatePeerConnected("k", 2000, base, ka, gone) {
		t.Fatal("should be disconnected before reconnect")
	}

	// Reconnect: a NEW handshake (after the last RX signal), no RX growth yet.
	newHS := gone.Add(1 * time.Second)
	if !tr.evaluatePeerConnected("k", 2000, newHS, ka, newHS.Add(time.Second)) {
		t.Fatal("a handshake newer than the last RX signal must reconnect immediately")
	}
}

// The tracker key must stay per-interface. The same public key legitimately
// appears on two interfaces of one agent in production; collapsing them into one
// slot would diff two unrelated cumulative RX counters against each other, making
// prevRx oscillate so the peer looks permanently connected. Both the cache manager
// and the shield collector therefore key on "<iface>|<pubkey>".
func TestTracker_SamePubkeyOnTwoInterfacesStaysSeparate(t *testing.T) {
	tr := newTracker()
	base := time.Unix(1_700_000_000, 0)
	const pub = "FOkC3pKYQLWZlkpO1N6gQsJ+QVM1CBmdZyI4093DpXE="
	const ka = 25

	a := "wgRouter1|" + pub
	b := "wgVPNProviders1|" + pub

	// Establish both, then let both record an RX signal at t+2s.
	tr.evaluatePeerConnected(a, 1000, base, ka, base)
	tr.evaluatePeerConnected(b, 500_000, base, ka, base)
	t2 := base.Add(2 * time.Second)
	tr.evaluatePeerConnected(a, 2000, base, ka, t2)
	tr.evaluatePeerConnected(b, 600_000, base, ka, t2)

	if len(tr.peers) != 2 {
		t.Fatalf("expected 2 independent tracker entries, got %d", len(tr.peers))
	}

	// Interface A goes quiet past its grace while B keeps growing. A must
	// disconnect; B's much larger counter must not rescue it.
	past := t2.Add(95 * time.Second)
	tr.evaluatePeerConnected(b, 700_000, base, ka, past) // B still active
	if tr.evaluatePeerConnected(a, 2000, base, ka, past) {
		t.Error("interface A past grace must be disconnected, not kept alive by interface B's counter")
	}
	if !tr.evaluatePeerConnected(b, 800_000, base, ka, past.Add(time.Second)) {
		t.Error("interface B with growing RX must stay connected")
	}
}

func TestKeepaliveGrace_FloorsAndScales(t *testing.T) {
	if g := keepaliveGrace(25); g != disconnectGrace { // 75s < 90s floor
		t.Errorf("keepaliveGrace(25) = %v, want floor %v", g, disconnectGrace)
	}
	if g := keepaliveGrace(60); g != 180*time.Second { // 60*3 = 180s
		t.Errorf("keepaliveGrace(60) = %v, want 180s", g)
	}
	if g := keepaliveGrace(0); g != disconnectGrace {
		t.Errorf("keepaliveGrace(0) = %v, want floor %v", g, disconnectGrace)
	}
}
