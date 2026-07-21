package main

import "testing"

// D6: a live keepalive peer rehandshakes ~every 2 min, so only handshakes up to
// ~3 min count as connected. Crucially wg prints COMPOUND units ("30 minutes,
// 12 seconds ago"), so the classifier must not be fooled by the seconds component
// of a stale line. This tests the real per-line classifier, not the helper in
// isolation (the isolation-only test gave false confidence in review).
func TestHandshakeLineFresh(t *testing.T) {
	cases := []struct {
		line string
		want bool
	}{
		{"  latest handshake: 45 seconds ago", true},
		{"  latest handshake: 1 minute, 30 seconds ago", true},
		{"  latest handshake: 3 minutes ago", true},
		{"  latest handshake: 4 minutes ago", false},
		{"  latest handshake: 59 minutes ago", false},             // the original D6 bug
		{"  latest handshake: 30 minutes, 12 seconds ago", false}, // compound: must NOT be fresh
		{"  latest handshake: 4 minutes, 1 second ago", false},    // compound in the 4-59 window
		{"  latest handshake: 1 hour, 2 minutes ago", false},
		{"  latest handshake: 2 days ago", false},
	}
	for _, c := range cases {
		if got := handshakeLineFresh(c.line); got != c.want {
			t.Errorf("handshakeLineFresh(%q) = %v, want %v", c.line, got, c.want)
		}
	}
}

func TestHandshakeMinutesAtMost(t *testing.T) {
	cases := []struct {
		line string
		max  int
		want bool
	}{
		{"3 minutes ago", 3, true},
		{"4 minutes ago", 3, false},
		{"59 minutes ago", 3, false},
		{"minutes ago", 3, false}, // no number -> stale
	}
	for _, c := range cases {
		if got := handshakeMinutesAtMost(c.line, c.max); got != c.want {
			t.Errorf("handshakeMinutesAtMost(%q,%d) = %v, want %v", c.line, c.max, got, c.want)
		}
	}
}

// The invariant that matters: healthy must imply connected. Selection queries AND
// the two columns, so "healthy but not connected" silently drops a working exit.
// Production showed 7 of 261 provider peers in exactly that state, each with a
// fresh ping latency recorded next to is_connected=false.
func TestClassifyNamespaceHealth_HealthyImpliesConnected(t *testing.T) {
	cases := []struct {
		pingOK, hasHandshake bool
		wantStatus           string
		wantConnected        bool
	}{
		// Ping works -> connected, whatever the handshake line says. This is the
		// pairing that used to break.
		{true, true, "healthy", true},
		{true, false, "healthy", true},
		// No usable path -> offline; the handshake still reports session presence.
		{false, true, "offline", true},
		{false, false, "offline", false},
	}
	for _, c := range cases {
		gotStatus, gotConnected := classifyNamespaceHealth(c.pingOK, c.hasHandshake)
		if gotStatus != c.wantStatus || gotConnected != c.wantConnected {
			t.Errorf("classifyNamespaceHealth(ping=%v, hs=%v) = (%q, %v), want (%q, %v)",
				c.pingOK, c.hasHandshake, gotStatus, gotConnected, c.wantStatus, c.wantConnected)
		}
		// The invariant itself, asserted independently of the table.
		if gotStatus == "healthy" && !gotConnected {
			t.Errorf("invariant violated: healthy but not connected (ping=%v, hs=%v)", c.pingOK, c.hasHandshake)
		}
	}
}

func TestWGInterfaceType(t *testing.T) {
	if wgInterfaceType(true) != "amneziawg" {
		t.Errorf("AWG interface should report amneziawg")
	}
	if wgInterfaceType(false) != "wireguard" {
		t.Errorf("WG interface should report wireguard")
	}
}
