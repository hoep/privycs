package repository

// Regression tests for UpsertPeerCrossProtocolRoutingRule (wireguard_sqlimpl.go).
//
// The previous revision of this statement INSERTed into peer_routing_rules but
// omitted server_interface_id -- NOT NULL with no default -- so every
// cross-protocol exit assignment for a WireGuard peer (putting a WG client onto
// an OpenVPN/IPSec exit) died at runtime on the not-null constraint. It
// compiled, and it tested green, because Go does not typecheck SQL and sqlmock
// matches the statement TEXT rather than the schema. Nothing here can catch that
// class of bug by itself, so these tests PIN THE TEXT of the corrected
// statement: the column, the value it is resolved from, and the ON CONFLICT
// arbiter that depends on it.
//
// Verified against the live schema (proof executed inside BEGIN ... ROLLBACK):
//   - peer_routing_rules.server_interface_id is NOT NULL, no default, FK ->
//     wireguard_interfaces(id);
//   - the arbiter (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND
//     enabled = TRUE is the real partial unique index
//     idx_peer_routing_rules_unique_peer;
//   - for a WireGuard peer the correct value is the peer's OWN parent interface
//     (wireguard_peers.interface_id), not the agent's provider interface: 114 of
//     the 120 live peer rules point at the peer's own overlay_clients interface
//     and all 114 equal p.interface_id, while the 6 pointing at an
//     overlay_providers interface are the known anomaly. Using the provider
//     interface would also miss the arbiter and INSERT a SECOND enabled rule for
//     the same peer.

import (
	"context"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

// The statement must name server_interface_id and resolve it from the peer's own
// interface_id via INSERT ... SELECT, and it must arbitrate on
// (server_interface_id, peer_id). Drop any of those and this stops matching.
func TestWireGuardSQL_UpsertPeerCrossProtocolRoutingRule_BindsServerInterfaceID(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	ovpnExit := 42

	mock.ExpectExec(`INSERT INTO peer_routing_rules[\s\S]*server_interface_id[\s\S]*`+
		`SELECT p\.interface_id, p\.id[\s\S]*FROM wireguard_peers p[\s\S]*`+
		`ON CONFLICT \(server_interface_id, peer_id\)`).
		WithArgs(7, nil, ovpnExit, "failover", "openvpn").
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = NewWireGuardSQL(db).UpsertPeerCrossProtocolRoutingRule(
		context.Background(), 7, nil, &ovpnExit, "failover", "openvpn")
	if err != nil {
		t.Fatalf("upsert should succeed: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// The INSERT ... SELECT writes nothing when the peer does not exist. A bare Exec
// would swallow that as success and the caller would believe the exit was
// assigned, so zero affected rows must be an explicit error.
func TestWireGuardSQL_UpsertPeerCrossProtocolRoutingRule_MissingPeer_IsAnError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO peer_routing_rules`).
		WillReturnResult(sqlmock.NewResult(0, 0))

	err = NewWireGuardSQL(db).UpsertPeerCrossProtocolRoutingRule(
		context.Background(), 999999, nil, nil, "round_robin", "any")
	if err == nil {
		t.Fatal("a peer that does not exist must be reported, not silently treated as assigned")
	}
	if !strings.Contains(err.Error(), "does not exist") {
		t.Errorf("unexpected error: %v", err)
	}
}
