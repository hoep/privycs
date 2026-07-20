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

func TestWGInterfaceType(t *testing.T) {
	if wgInterfaceType(true) != "amneziawg" {
		t.Errorf("AWG interface should report amneziawg")
	}
	if wgInterfaceType(false) != "wireguard" {
		t.Errorf("WG interface should report wireguard")
	}
}
