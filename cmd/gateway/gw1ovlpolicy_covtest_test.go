package main

import (
	"context"
	"database/sql"
	"regexp"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// Gw1OvlPolicyNewGetDB returns a getDB closure backed by a fresh sqlmock DB plus
// the mock so individual tests can register (or omit) expectations. With no
// expectations registered any query errors and the code under test takes its
// documented error path.
func Gw1OvlPolicyNewGetDB(t *testing.T) (func() *sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return func() *sql.DB { return db }, mock
}

// Gw1OvlPolicyTestConstructorDefaults verifies NewPolicyRoutingManager wires the
// documented base table/priority offsets (pure, no DB, no exec).
func Gw1OvlPolicyTestConstructorDefaults(t *testing.T) {
	getDB, _ := Gw1OvlPolicyNewGetDB(t)
	m := NewPolicyRoutingManager(getDB)
	if m == nil {
		t.Fatal("expected non-nil PolicyRoutingManager")
	}
	if m.baseTableID != 100 {
		t.Errorf("baseTableID = %d, want 100", m.baseTableID)
	}
	if m.basePriority != 1000 {
		t.Errorf("basePriority = %d, want 1000", m.basePriority)
	}
	if m.getDB == nil {
		t.Error("expected getDB to be wired")
	}
}

// Gw1OvlPolicyTestGetPeerRoutingTable exercises the pure table-ID formula.
func Gw1OvlPolicyTestGetPeerRoutingTable(t *testing.T) {
	m := NewPolicyRoutingManager(func() *sql.DB { return nil })
	cases := []struct {
		peerID int
		want   int
	}{
		{0, 100},
		{1, 101},
		{5, 105},
		{899, 999},
	}
	for _, c := range cases {
		if got := m.GetPeerRoutingTable(c.peerID); got != c.want {
			t.Errorf("GetPeerRoutingTable(%d) = %d, want %d", c.peerID, got, c.want)
		}
	}
}

// Gw1OvlPolicyTestGetPeerRoutingPriority exercises the pure priority formula.
func Gw1OvlPolicyTestGetPeerRoutingPriority(t *testing.T) {
	m := NewPolicyRoutingManager(func() *sql.DB { return nil })
	cases := []struct {
		peerID int
		want   int
	}{
		{0, 1000},
		{1, 1001},
		{5, 1005},
		{8999, 9999},
	}
	for _, c := range cases {
		if got := m.GetPeerRoutingPriority(c.peerID); got != c.want {
			t.Errorf("GetPeerRoutingPriority(%d) = %d, want %d", c.peerID, got, c.want)
		}
	}
}

// Gw1OvlPolicyTestTableAndPriorityConsistency verifies the two getters agree
// with each other across the offset delta (priority == table + 900).
func Gw1OvlPolicyTestTableAndPriorityConsistency(t *testing.T) {
	m := NewPolicyRoutingManager(func() *sql.DB { return nil })
	for _, peerID := range []int{0, 1, 42, 500} {
		table := m.GetPeerRoutingTable(peerID)
		prio := m.GetPeerRoutingPriority(peerID)
		if prio-table != m.basePriority-m.baseTableID {
			t.Errorf("peer %d: priority(%d)-table(%d) delta mismatch", peerID, prio, table)
		}
	}
}

// Gw1OvlPolicyTestUpdateRoutingPolicyInterfaceLookupError drives
// UpdateRoutingPolicyForInterface down its first error branch: the interface
// name lookup fails (no sqlmock expectation registered) and the method returns
// the wrapped error BEFORE reaching any privileged ip/exec commands.
func Gw1OvlPolicyTestUpdateRoutingPolicyInterfaceLookupError(t *testing.T) {
	getDB, _ := Gw1OvlPolicyNewGetDB(t)
	m := NewPolicyRoutingManager(getDB)

	err := m.UpdateRoutingPolicyForInterface(context.Background(), 7, 3)
	if err == nil {
		t.Fatal("expected error when interface name lookup fails, got nil")
	}
	if !strings.Contains(err.Error(), "failed to get interface") {
		t.Errorf("error = %q, want it to wrap %q", err.Error(), "failed to get interface")
	}
}

// Gw1OvlPolicyTestUpdateRoutingPolicyExplicitQueryError registers an explicit
// query error to confirm the same wrapped error path deterministically, without
// relying on sqlmock's default "unexpected query" behaviour.
func Gw1OvlPolicyTestUpdateRoutingPolicyExplicitQueryError(t *testing.T) {
	getDB, mock := Gw1OvlPolicyNewGetDB(t)
	mock.ExpectQuery(regexp.QuoteMeta(
		"SELECT interface_name FROM wireguard_interfaces WHERE id = $1")).
		WithArgs(11).
		WillReturnError(sql.ErrConnDone)

	m := NewPolicyRoutingManager(getDB)
	err := m.UpdateRoutingPolicyForInterface(context.Background(), 11, 2)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "failed to get interface") {
		t.Errorf("error = %q, want wrapped %q", err.Error(), "failed to get interface")
	}
}

// TestGw1OvlPolicy is the umbrella entrypoint matched by `-run Gw1OvlPolicy`; it
// runs every subtest so the whole file executes under a single filter. Go only
// discovers functions whose name begins with `Test`, so the umbrella carries the
// `Gw1OvlPolicy` uniqueness marker as a suffix while its subtest helpers keep the
// prefix form.
func TestGw1OvlPolicy(t *testing.T) {
	t.Run("ConstructorDefaults", Gw1OvlPolicyTestConstructorDefaults)
	t.Run("GetPeerRoutingTable", Gw1OvlPolicyTestGetPeerRoutingTable)
	t.Run("GetPeerRoutingPriority", Gw1OvlPolicyTestGetPeerRoutingPriority)
	t.Run("TableAndPriorityConsistency", Gw1OvlPolicyTestTableAndPriorityConsistency)
	t.Run("UpdateRoutingPolicyInterfaceLookupError", Gw1OvlPolicyTestUpdateRoutingPolicyInterfaceLookupError)
	t.Run("UpdateRoutingPolicyExplicitQueryError", Gw1OvlPolicyTestUpdateRoutingPolicyExplicitQueryError)
}
