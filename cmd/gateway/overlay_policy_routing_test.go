package main

// Coverage tests for overlay_policy_routing.go (Phase F-161).
//
// Covers the trivial pure-arithmetic getters:
//   GetPeerRoutingTable    -- baseTableID + peerID
//   GetPeerRoutingPriority -- basePriority + peerID
//
// These are load-bearing helpers: the per-peer routing table ID and
// the ip-rule priority are computed deterministically from the
// peerID. Any drift in the base offsets would cause routing rules
// to collide between peers or with system-reserved tables/priorities.

import (
	"database/sql"
	"testing"
)

// CONTRACT PIN: baseTableID is 100 (set in NewPolicyRoutingManager).
// peer 1 -> 101, peer 999 -> 1099. Tables 100-999 are the reserved
// range for overlay peers per the constructor comment; widening
// the range here without updating the comment would silently
// collide with system routes.
func TestGetPeerRoutingTable_DeterministicOffset(t *testing.T) {
	t.Parallel()
	m := NewPolicyRoutingManager(func() *sql.DB { return nil })
	cases := []struct {
		peerID int
		want   int
	}{
		{1, 101},
		{42, 142},
		{899, 999},
	}
	for _, c := range cases {
		got := m.GetPeerRoutingTable(c.peerID)
		if got != c.want {
			t.Errorf("peerID=%d: got %d want %d", c.peerID, got, c.want)
		}
	}
}

// CONTRACT PIN: basePriority is 1000. Rule priorities live in
// 1000-9999 per the constructor comment. Drift would silently
// re-order rule evaluation against the system tables.
func TestGetPeerRoutingPriority_DeterministicOffset(t *testing.T) {
	t.Parallel()
	m := NewPolicyRoutingManager(func() *sql.DB { return nil })
	cases := []struct {
		peerID int
		want   int
	}{
		{1, 1001},
		{42, 1042},
		{8999, 9999},
	}
	for _, c := range cases {
		got := m.GetPeerRoutingPriority(c.peerID)
		if got != c.want {
			t.Errorf("peerID=%d: got %d want %d", c.peerID, got, c.want)
		}
	}
}
