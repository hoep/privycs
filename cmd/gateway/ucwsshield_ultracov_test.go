package main

// Coverage tests for websocket_shield_handler.go.
//
// Targets the cleanly-testable, non-WebSocket surface:
//   - getStringField / getFloatField / getTimeField / nullIfZero pure helpers
//   - broadcastShieldUpdate (empty browser-client fan-out)
//   - getRoutingPolicyForPeer nil-DB guard
//   - upsertShieldConnection input-validation guards (nil DB, missing pubkey)
//
// The live agent-connection / GeoIP / DB-upsert paths are intentionally not
// exercised here.

import (
	"strings"
	"sync"
	"testing"
	"time"
)

func TestUcWsShieldGetStringField(t *testing.T) {
	t.Parallel()
	m := map[string]interface{}{
		"name":   "peerA",
		"number": 42,
		"empty":  "",
	}
	if got := getStringField(m, "name"); got != "peerA" {
		t.Errorf("present string: got %q, want %q", got, "peerA")
	}
	if got := getStringField(m, "empty"); got != "" {
		t.Errorf("empty string: got %q, want empty", got)
	}
	if got := getStringField(m, "missing"); got != "" {
		t.Errorf("missing key: got %q, want empty", got)
	}
	if got := getStringField(m, "number"); got != "" {
		t.Errorf("wrong type: got %q, want empty (non-string)", got)
	}
}

func TestUcWsShieldGetFloatField(t *testing.T) {
	t.Parallel()
	m := map[string]interface{}{
		"f":   12.5,
		"i":   7,
		"str": "not-a-number",
	}
	if got := getFloatField(m, "f"); got != 12.5 {
		t.Errorf("float64: got %v, want 12.5", got)
	}
	if got := getFloatField(m, "i"); got != 7.0 {
		t.Errorf("int coercion: got %v, want 7.0", got)
	}
	if got := getFloatField(m, "str"); got != 0.0 {
		t.Errorf("wrong type: got %v, want 0.0", got)
	}
	if got := getFloatField(m, "missing"); got != 0.0 {
		t.Errorf("missing key: got %v, want 0.0", got)
	}
}

func TestUcWsShieldGetTimeField(t *testing.T) {
	t.Parallel()

	// RFC3339 string parses to the exact instant.
	want := time.Date(2026, 7, 3, 10, 30, 0, 0, time.UTC)
	m := map[string]interface{}{
		"ts": want.Format(time.RFC3339),
	}
	if got := getTimeField(m, "ts"); !got.Equal(want) {
		t.Errorf("RFC3339 parse: got %v, want %v", got, want)
	}

	// Native time.Time value is returned as-is.
	tv := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	m2 := map[string]interface{}{"ts": tv}
	if got := getTimeField(m2, "ts"); !got.Equal(tv) {
		t.Errorf("time.Time passthrough: got %v, want %v", got, tv)
	}
}

func TestUcWsShieldGetTimeFieldDefaultsToNow(t *testing.T) {
	t.Parallel()
	before := time.Now()

	// Missing key -> now().
	if got := getTimeField(map[string]interface{}{}, "ts"); got.Before(before) {
		t.Errorf("missing key should default to ~now, got %v (before %v)", got, before)
	}

	// Unparseable string -> now() (not the zero time).
	m := map[string]interface{}{"ts": "definitely-not-a-timestamp"}
	got := getTimeField(m, "ts")
	if got.IsZero() {
		t.Error("invalid time string should default to now, got zero time")
	}
	if got.Before(before) {
		t.Errorf("invalid time string should default to ~now, got %v", got)
	}
}

func TestUcWsShieldNullIfZero(t *testing.T) {
	t.Parallel()
	if v := nullIfZero(0.0); v != nil {
		t.Errorf("zero should map to nil, got %v", v)
	}
	if v := nullIfZero(3.14); v != 3.14 {
		t.Errorf("non-zero should pass through, got %v", v)
	}
	if v := nullIfZero(-1.0); v != -1.0 {
		t.Errorf("negative non-zero should pass through, got %v", v)
	}
}

func TestUcWsShieldBroadcastShieldUpdateNoClients(t *testing.T) {
	t.Parallel()
	g := &Gateway{
		browserClients:      map[*BrowserClient]bool{},
		browserClientsMutex: sync.RWMutex{},
	}
	// With no registered browser clients this must be a no-op that does not panic.
	g.broadcastShieldUpdate("agent-123", []interface{}{
		map[string]interface{}{"peer_name": "a"},
		map[string]interface{}{"peer_name": "b"},
	})
}

func TestUcWsShieldGetRoutingPolicyForPeerNilDB(t *testing.T) {
	t.Parallel()
	g := &Gateway{} // dbManager is nil
	if got := g.getRoutingPolicyForPeer(5); got != "" {
		t.Errorf("nil dbManager should yield empty policy, got %q", got)
	}
}

func TestUcWsShieldUpsertShieldConnectionNilDB(t *testing.T) {
	t.Parallel()
	g := &Gateway{} // dbManager is nil
	err := g.upsertShieldConnection(map[string]interface{}{
		"peer_public_key": "abc",
	}, "agent-1")
	if err == nil {
		t.Fatal("expected error when database manager is nil")
	}
	if !strings.Contains(err.Error(), "database manager not available") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestUcWsShieldUpsertShieldConnectionMissingPubKey(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	err := g.upsertShieldConnection(map[string]interface{}{
		"peer_name": "peerA",
		// peer_public_key intentionally omitted
	}, "agent-1")
	if err == nil {
		t.Fatal("expected error when peer_public_key is missing")
	}
	if !strings.Contains(err.Error(), "peer_public_key is required") {
		t.Errorf("unexpected error: %v", err)
	}
}
