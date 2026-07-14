package main

// Ordering/atomicity proofs for executePeerSync.
//
// The defect these lock down: the peer_routing_rules upsert used to run BEFORE
// the re-home conflict check and OUTSIDE the transaction. An ip_conflict then
// returned "nothing happened" on top of an already-rewritten routing rule — a
// partially applied sync the caller could not see.
//
// sqlmock's default matcher is ORDERED, so a statement the code issues at the
// wrong point has no expectation to match and fails the call. That is exactly
// what makes these tests discriminating: on the pre-fix ordering the first test
// returns status "error" (the unexpected peer_routing_rules query), not
// "ip_conflict".

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// TestPeerSyncIPConflictTouchesNothing: a colliding re-home must abort before
// ANY write — no wireguard_peers UPDATE, no peer_bypass_networks rewrite and,
// above all, no peer_routing_rules upsert.
func TestPeerSyncIPConflictTouchesNothing(t *testing.T) {
	db, mock, done := psyncCovDB(t)
	defer done()
	g := psyncCovGateway(db)

	// base 101 on interface 3 (10.1.1.5), target 202 on interface 11 (10.2.2.9).
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(101).
		WillReturnRows(psyncCovPeerRow(101, "base", "10.1.1.5/32", 3))
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(202).
		WillReturnRows(psyncCovPeerRow(202, "target", "10.2.2.9/32", 11))
	mock.ExpectQuery("FROM wireguard_interfaces").WithArgs(11).
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_name", "agent_id", "address", "interface_role"}).
			AddRow(11, "wg1", "agent-z", "10.2.2.1/24", "clients"))
	mock.ExpectQuery("FROM peer_bypass_networks").WithArgs(101).
		WillReturnRows(sqlmock.NewRows([]string{"network", "network_type"}))
	mock.ExpectQuery("FROM peer_bypass_networks").WithArgs(202).
		WillReturnRows(sqlmock.NewRows([]string{"network", "network_type"}))
	// collectUsedIPs: another peer already holds the re-homed VIP 10.2.2.5.
	mock.ExpectQuery("SELECT allowed_ips FROM wireguard_peers").WithArgs(11).
		WillReturnRows(sqlmock.NewRows([]string{"allowed_ips"}).
			AddRow("10.2.2.5/32").
			AddRow("10.2.2.9/32"))
	// Nothing else may be issued. No ExpectBegin, no peer_routing_rules query.

	resp := g.executePeerSync(context.Background(), PeerSyncRequest{BasePeerID: 101, TargetPeerID: 202})

	if resp.Status != "ip_conflict" {
		t.Fatalf("status = %q (err=%q), want ip_conflict — a write was issued before the conflict check",
			resp.Status, resp.Error)
	}
	if resp.Applied {
		t.Fatalf("Applied = true on ip_conflict: the sync must be all-or-nothing")
	}
	if !strings.Contains(resp.Error, "10.2.2.5") {
		t.Fatalf("Error = %q, want the colliding re-homed VIP named", resp.Error)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet/extra DB statements: %v", err)
	}
}

// TestPeerSyncRoutingRuleStillRunsWhenNoColumnDrift: the routing-rule upsert
// was MOVED, not dropped. With base and target already converged the plan is
// empty, no transaction is opened — and peer_routing_rules is still reconciled.
func TestPeerSyncRoutingRuleStillRunsWhenNoColumnDrift(t *testing.T) {
	db, mock, done := psyncCovDB(t)
	defer done()
	g := psyncCovGateway(db)

	mock.ExpectQuery("FROM wireguard_peers").WithArgs(101).
		WillReturnRows(psyncCovPeerRow(101, "twin", "10.2.2.9/32", 3))
	mock.ExpectQuery("FROM wireguard_peers").WithArgs(202).
		WillReturnRows(psyncCovPeerRow(202, "twin", "10.2.2.9/32", 11))
	mock.ExpectQuery("FROM wireguard_interfaces").WithArgs(11).
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_name", "agent_id", "address", "interface_role"}).
			AddRow(11, "wg1", "agent-z", "10.2.2.1/24", "clients"))
	mock.ExpectQuery("FROM peer_bypass_networks").WithArgs(101).
		WillReturnRows(sqlmock.NewRows([]string{"network", "network_type"}))
	mock.ExpectQuery("FROM peer_bypass_networks").WithArgs(202).
		WillReturnRows(sqlmock.NewRows([]string{"network", "network_type"}))
	// SyncPeerRoutingRuleToClone: exit-binding remap (source has no enabled rule)
	// followed by the upsert, which then matches nothing and changes no row.
	mock.ExpectQuery("clone_agent").WithArgs(101, 11).WillReturnError(sql.ErrNoRows)
	mock.ExpectExec("peer_routing_rules").WillReturnResult(sqlmock.NewResult(0, 0))

	resp := g.executePeerSync(context.Background(), PeerSyncRequest{BasePeerID: 101, TargetPeerID: 202})

	if resp.Status != "already_twin" {
		t.Fatalf("status = %q (err=%q, plan=%v), want already_twin", resp.Status, resp.Error, resp.Plan)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("the routing-rule reconcile did not run: %v", err)
	}
}
