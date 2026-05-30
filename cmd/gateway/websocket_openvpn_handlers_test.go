package main

// Coverage tests for pure helpers in websocket_openvpn_handlers.go
// (Phase F-208).
//
// Bundle:
//   boolPtr                         -- trivial value -> pointer
//   parseConnectedSince             -- multi-format timestamp parser
//   nilIfZeroFloat                  -- DB NULL-or-value helper
//   registerOpenVPNWebSocketHandlers -- empty stub (TODO)
//   broadcastOpenVPN* (6 funcs)     -- frontend broadcast wrappers

import (
	"sync"
	"testing"
	"time"
)

// ============================================================================
// boolPtr
// ============================================================================

func TestBoolPtr(t *testing.T) {
	t.Parallel()
	if p := boolPtr(true); p == nil || *p != true {
		t.Errorf("boolPtr(true) wrong")
	}
	if p := boolPtr(false); p == nil || *p != false {
		t.Errorf("boolPtr(false) wrong")
	}
}

// ============================================================================
// parseConnectedSince
// ============================================================================

func TestParseConnectedSince_EmptyReturnsNil(t *testing.T) {
	t.Parallel()
	if got := parseConnectedSince(""); got != nil {
		t.Errorf("empty must yield nil")
	}
}

// CONTRACT PIN: OpenVPN's default format "2006-01-02 15:04:05" is
// the primary path. Drift in the layout string would silently
// return nil for every real-world timestamp.
func TestParseConnectedSince_OpenVPNDefaultFormat(t *testing.T) {
	t.Parallel()
	got := parseConnectedSince("2025-12-28 17:05:30")
	if got == nil {
		t.Fatal("expected non-nil")
	}
	if got.Year() != 2025 || got.Month() != 12 || got.Day() != 28 {
		t.Errorf("date parsed wrong: %v", got)
	}
}

func TestParseConnectedSince_RFC3339(t *testing.T) {
	t.Parallel()
	got := parseConnectedSince("2025-12-28T17:05:30Z")
	if got == nil {
		t.Fatal("expected non-nil")
	}
}

func TestParseConnectedSince_UnknownFormatReturnsNil(t *testing.T) {
	t.Parallel()
	if got := parseConnectedSince("not-a-timestamp"); got != nil {
		t.Errorf("unknown format must yield nil, got %v", got)
	}
}

// ============================================================================
// nilIfZeroFloat
// ============================================================================

// CONTRACT PIN: 0.0 -> nil (so DB gets NULL). The caller is the
// metrics writer; zero latency/packet-loss is meaningful (no
// measurement) and would otherwise look like "0 ms" in dashboards.
func TestNilIfZeroFloat_ZeroYieldsNil(t *testing.T) {
	t.Parallel()
	if got := nilIfZeroFloat(0); got != nil {
		t.Errorf("got %v want nil", got)
	}
}

func TestNilIfZeroFloat_NonZeroPassesThrough(t *testing.T) {
	t.Parallel()
	if got := nilIfZeroFloat(42.5); got != 42.5 {
		t.Errorf("got %v want 42.5", got)
	}
}

// ============================================================================
// registerOpenVPNWebSocketHandlers (TODO stub)
// ============================================================================

func TestRegisterOpenVPNWebSocketHandlers_StubNoOp(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	g.registerOpenVPNWebSocketHandlers() // must not panic
}

// ============================================================================
// broadcastOpenVPN* -- frontend broadcasts (with empty browser map)
// ============================================================================

func newGwForBroadcast() *Gateway {
	return &Gateway{
		browserClients:      map[*BrowserClient]bool{},
		browserClientsMutex: sync.RWMutex{},
	}
}

func TestBroadcastOpenVPNInterfaceStatus_NoPanic(t *testing.T) {
	t.Parallel()
	g := newGwForBroadcast()
	pid := 1234
	g.broadcastOpenVPNInterfaceStatus(1, "ovpn0", "agent-1", "running", &pid, 5)
}

func TestBroadcastOpenVPNClientConnected_NoPanic(t *testing.T) {
	t.Parallel()
	g := newGwForBroadcast()
	g.broadcastOpenVPNClientConnected(1, "ovpn0", "alice", "alice@example.com",
		"1.2.3.4:51820", "10.0.0.42")
}

func TestBroadcastOpenVPNClientDisconnected_NoPanic(t *testing.T) {
	t.Parallel()
	g := newGwForBroadcast()
	g.broadcastOpenVPNClientDisconnected(1, "ovpn0", "alice", 1024, 2048)
}

func TestBroadcastOpenVPNClientStats_NoPanic(t *testing.T) {
	t.Parallel()
	g := newGwForBroadcast()
	g.broadcastOpenVPNClientStats(1, "ovpn0", []map[string]interface{}{
		{"name": "alice", "bytes": 100},
	})
}

func TestBroadcastOpenVPNStatusSync_NoPanic(t *testing.T) {
	t.Parallel()
	g := newGwForBroadcast()
	g.broadcastOpenVPNStatusSync("agent-1", []string{"alice", "bob"})
}

func TestBroadcastOpenVPNMetrics_NoPanic(t *testing.T) {
	t.Parallel()
	g := newGwForBroadcast()
	g.broadcastOpenVPNMetrics(1, "ovpn0", map[string]interface{}{
		"latency_ms":  42.0,
		"packet_loss": 0.5,
	})
}

// Sanity check that an iso8601 timestamp roundtrips equal nanoseconds.
func TestParseConnectedSince_TimezoneIsUTC(t *testing.T) {
	t.Parallel()
	in := "2025-12-28T17:05:30Z"
	got := parseConnectedSince(in)
	if got == nil {
		t.Fatal("nil")
	}
	if got.Location() != time.UTC {
		t.Errorf("location: got %v want UTC", got.Location())
	}
}
