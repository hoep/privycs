package main

import (
	"context"
	"testing"
)

// Tests for cmd/agent/posture_collector.go
//
// TriggerCollection is intentionally NOT exercised: it wraps collectAndSend
// in a bare `go` statement (fire-and-forget), which the harness rules
// explicitly exclude (functions that spawn an unjoined goroutine).
//
// probeSecurityUpdatesPending / probeRebootRequired dispatch on
// c.getDistroFamily(), which auto-detects from /etc/os-release via a
// sync.Once the first time it's called. To get a deterministic,
// host-independent branch (rather than whatever distro the CI/dev box
// happens to be), we pre-fire the sync.Once with a no-op and set
// distroFamily directly -- getDistroFamily() then returns our forced value
// on every subsequent call without ever touching /etc/os-release or exec.

// ag2PostCollWithForcedFamily returns a PostureCollector whose distro family
// is pinned to the given value, bypassing the real /etc/os-release detection.
func ag2PostCollWithForcedFamily(family string) *PostureCollector {
	c := &PostureCollector{}
	c.distroOnce.Do(func() {}) // marks the Once as fired without auto-detecting
	c.distroFamily = family
	return c
}

// ---------------------------------------------------------------------------
// probeSecurityUpdatesPending -- "other"/unrecognized family short-circuits
// to {Error: "not_supported"} before any exec call is made.
// ---------------------------------------------------------------------------

func TestAG2PostColl_ProbeSecurityUpdatesPending_UnsupportedFamily(t *testing.T) {
	t.Parallel()
	c := ag2PostCollWithForcedFamily("other")

	r := c.probeSecurityUpdatesPending(context.Background())
	if r.Error != "not_supported" {
		t.Errorf("expected Error=not_supported for unsupported distro family, got %+v", r)
	}
	if r.Value != "" {
		t.Errorf("expected empty Value alongside not_supported error, got %+v", r)
	}
}

// ---------------------------------------------------------------------------
// probeRebootRequired -- "alpine" family always reports Value="false" with
// no exec call (no first-class reboot-required indicator on Alpine).
// ---------------------------------------------------------------------------

func TestAG2PostColl_ProbeRebootRequired_Alpine(t *testing.T) {
	t.Parallel()
	c := ag2PostCollWithForcedFamily("alpine")

	r := c.probeRebootRequired(context.Background())
	if r.Value != "false" {
		t.Errorf("expected Value=false for alpine family, got %+v", r)
	}
	if r.Error != "" {
		t.Errorf("expected no error for alpine family, got %+v", r)
	}
}

// ---------------------------------------------------------------------------
// probeRebootRequired -- "other"/unrecognized family short-circuits to
// {Error: "not_supported"}.
// ---------------------------------------------------------------------------

func TestAG2PostColl_ProbeRebootRequired_UnsupportedFamily(t *testing.T) {
	t.Parallel()
	c := ag2PostCollWithForcedFamily("other")

	r := c.probeRebootRequired(context.Background())
	if r.Error != "not_supported" {
		t.Errorf("expected Error=not_supported for unsupported distro family, got %+v", r)
	}
}

// ---------------------------------------------------------------------------
// probeIPForwarding -- reads /proc/sys/net/ipv4/ip_forward directly (no
// exec required on any Linux host with procfs); always yields a
// well-formed true/false result with no error.
// ---------------------------------------------------------------------------

func TestAG2PostColl_ProbeIPForwarding(t *testing.T) {
	t.Parallel()
	c := NewPostureCollector("ag2-agent", nil)

	r := c.probeIPForwarding(context.Background())
	if r.Value != "true" && r.Value != "false" {
		t.Errorf("probeIPForwarding: got %+v, want Value true/false", r)
	}
	if r.Error != "" {
		t.Errorf("probeIPForwarding: unexpected error %+v", r)
	}
}
