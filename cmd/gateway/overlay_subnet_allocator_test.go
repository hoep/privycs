package main

// Coverage tests for overlay_subnet_allocator.go (Phase F-160).
//
// Covers the pure helpers:
//   NewOverlaySubnetAllocator -- constructor
//   calculateHashIndex        -- Knuth's multiplicative hash, mod 9984
//   parseSubnetToIndex        -- inverse of subnet -> thirdOctet*256+fourthOctet
//
// findFreeSubnetWithConfig and the AllocateSubnetForAgent / Release /
// GetAllocated methods all touch the DB and are exercised via
// integration tests.

import (
	"database/sql"
	"testing"
)

// ============================================================================
// NewOverlaySubnetAllocator
// ============================================================================

func TestNewOverlaySubnetAllocator_StoresGetDBCallback(t *testing.T) {
	t.Parallel()
	called := false
	getDB := func() *sql.DB {
		called = true
		return nil
	}
	a := NewOverlaySubnetAllocator(getDB)
	if a == nil {
		t.Fatal("allocator must not be nil")
	}
	if a.getDB == nil {
		t.Error("getDB callback was not stored")
	}
	// CONTRACT PIN: getDB must NOT be invoked at construction.
	if called {
		t.Error("getDB was invoked at construction time")
	}
}

// ============================================================================
// calculateHashIndex -- pure Knuth multiplicative hash, mod 9984
// ============================================================================

// CONTRACT PIN: the result is ALWAYS in [0, 9983]. A regression
// returning a negative or out-of-range index would underflow the
// fourth-octet arithmetic downstream and produce invalid CIDRs
// like "10.x.-1.0/30".
func TestCalculateHashIndex_AlwaysInRange(t *testing.T) {
	t.Parallel()
	// Sample a broad spread of peer IDs.
	for _, peerID := range []int{0, 1, 42, 1000, 1_000_000, 1 << 30} {
		got := calculateHashIndex(peerID)
		if got < 0 || got >= 9984 {
			t.Errorf("peerID=%d: got %d, out of [0, 9983]", peerID, got)
		}
	}
}

// CONTRACT PIN: the hash is deterministic. Same peerID -> same
// initial subnet on every gateway restart. Without this, a peer
// would migrate to a different subnet across restarts, breaking
// pinned client routing tables.
func TestCalculateHashIndex_Deterministic(t *testing.T) {
	t.Parallel()
	a := calculateHashIndex(424242)
	b := calculateHashIndex(424242)
	if a != b {
		t.Errorf("not deterministic: %d vs %d", a, b)
	}
}

// CONTRACT PIN: distinct peer IDs produce distinct hashes within
// the 9984-slot space (probabilistically -- we don't pin EVERY
// pair, just confirm the function isn't trivially constant).
func TestCalculateHashIndex_DistinctInputsDifferentOutputs(t *testing.T) {
	t.Parallel()
	seen := make(map[int]bool)
	for i := 1; i <= 100; i++ {
		seen[calculateHashIndex(i)] = true
	}
	// 100 inputs should yield far more than 5 distinct outputs
	// in a 9984-slot space.
	if len(seen) < 50 {
		t.Errorf("collisions far too high: only %d distinct hashes from 100 inputs", len(seen))
	}
}

// ============================================================================
// parseSubnetToIndex
// ============================================================================

// CONTRACT PIN: a well-formed 10.X.Y.0/N subnet decodes to
// X*256+Y. The function uses the format string `10.%d.%d.0/%d` so
// the third positional .0 is a LITERAL -- only the second + third
// octets are captured, and the result is secondOctet*256 +
// thirdOctet. Loss of this exact symmetry would shuffle peer-
// subnet allocations across restarts.
func TestParseSubnetToIndex_HappyDecodes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		subnet string
		want   int
	}{
		{"10.200.0.0/30", 200 * 256},
		{"10.200.1.0/30", 200*256 + 1},
		{"10.0.0.0/30", 0},
		{"10.255.255.0/30", 255*256 + 255},
	}
	for _, c := range cases {
		got := parseSubnetToIndex(c.subnet)
		if got != c.want {
			t.Errorf("%s: got %d want %d", c.subnet, got, c.want)
		}
	}
}

// CONTRACT PIN: malformed input returns 0 (not -1, not panic).
// The caller treats 0 as "unparseable" and falls back to a fresh
// allocation.
func TestParseSubnetToIndex_MalformedReturnsZero(t *testing.T) {
	t.Parallel()
	for _, s := range []string{"", "not-a-cidr", "192.168.1.0/24", "10/30"} {
		got := parseSubnetToIndex(s)
		if got != 0 {
			t.Errorf("%q should yield 0, got %d", s, got)
		}
	}
}
