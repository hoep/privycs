package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestWireGuardSQL_InsertPeerReturningIDRow verifies the 18-param peer
// insert returns the generated id for caller scanning.
func TestWireGuardSQL_InsertPeerReturningIDRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	vals := make([]interface{}, 18)
	for i := range vals {
		vals[i] = i
	}
	mock.ExpectQuery(`INSERT INTO wireguard_peers`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(123))

	var id int
	if err := NewWireGuardSQL(db).InsertPeerReturningIDRow(context.Background(), vals...).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 123 {
		t.Errorf("got id %d, want 123", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_InsertPeerBypassNetworkBasic verifies the add-peer
// bypass insert uses the no-network_type / (peer_id, network) ON CONFLICT
// variant (distinct from InsertPeerBypassNetwork).
func TestWireGuardSQL_InsertPeerBypassNetworkBasic(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO peer_bypass_networks \(peer_id, network, enabled, priority\) VALUES \(\$1, \$2, true, 100\)\s+ON CONFLICT \(peer_id, network\) DO NOTHING`).
		WithArgs(7, "10.0.0.0/8").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewWireGuardSQL(db).InsertPeerBypassNetworkBasic(context.Background(), 7, "10.0.0.0/8"); err != nil {
		t.Fatalf("InsertPeerBypassNetworkBasic: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_InsertPeerBypassNetworkExcluded verifies the typed
// bypass insert used by the create-peer excluded-networks path binds
// network_type='excluded' and uses the (peer_id, network, network_type)
// ON CONFLICT target (distinct from the bypass-only Basic variant).
func TestWireGuardSQL_InsertPeerBypassNetworkExcluded(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO peer_bypass_networks \(peer_id, network, enabled, priority, network_type\)\s+VALUES \(\$1, \$2, true, 100, \$3\)\s+ON CONFLICT \(peer_id, network, network_type\) WHERE peer_id IS NOT NULL DO NOTHING`).
		WithArgs(7, "192.168.0.0/16", "excluded").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewWireGuardSQL(db).InsertPeerBypassNetwork(context.Background(), 7, "192.168.0.0/16", "excluded"); err != nil {
		t.Fatalf("InsertPeerBypassNetwork: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_InsertPeerRoutingRuleOnCreate verifies the create-peer
// routing-rule upsert binds the 5 values.
func TestWireGuardSQL_InsertPeerRoutingRuleOnCreate(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO peer_routing_rules`).
		WithArgs(3, 7, "round_robin", "eu", 60).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewWireGuardSQL(db).InsertPeerRoutingRuleOnCreate(context.Background(), 3, 7, "round_robin", "eu", 60); err != nil {
		t.Fatalf("InsertPeerRoutingRuleOnCreate: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWireGuardSQL_GetExistingTunnelIPRow verifies the VPN-provider tunnel
// IP fallback lookup.
func TestWireGuardSQL_GetExistingTunnelIPRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT wg_interface_ip FROM wireguard_peers WHERE interface_id = \$1`).
		WithArgs(11).
		WillReturnRows(sqlmock.NewRows([]string{"wg_interface_ip"}).AddRow("10.72.0.1/32"))

	var ip string
	if err := NewWireGuardSQL(db).GetExistingTunnelIPRow(context.Background(), 11).Scan(&ip); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if ip != "10.72.0.1/32" {
		t.Errorf("got %q, want 10.72.0.1/32", ip)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
