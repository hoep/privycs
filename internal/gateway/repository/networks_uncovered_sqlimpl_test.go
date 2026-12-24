package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// TestNetworksSQL_FindIDByCIDR verifies the CIDR lookup binds the network and
// scans the id.
func TestNetworksSQL_FindIDByCIDR(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT id FROM networks WHERE network_cidr = \$1 LIMIT 1`).
		WithArgs("10.0.0.0/24").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("n1"))

	id, err := NewNetworksSQL(db).FindIDByCIDR(context.Background(), "10.0.0.0/24")
	if err != nil {
		t.Fatalf("FindIDByCIDR: %v", err)
	}
	if id != "n1" {
		t.Errorf("got %q, want n1", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestNetworksSQL_FindIDByCIDR_Error(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT id FROM networks WHERE network_cidr = \$1 LIMIT 1`).
		WithArgs("10.0.0.0/24").
		WillReturnError(errors.New("boom"))

	if _, err := NewNetworksSQL(db).FindIDByCIDR(context.Background(), "10.0.0.0/24"); err == nil {
		t.Fatal("expected error, got nil")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestNetworksSQL_VPNNetwork covers the catalog entry of a VPN interface.
func TestNetworksSQL_VPNNetwork(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := NewNetworksSQL(db)
	mock.ExpectQuery(`FROM networks WHERE network_cidr`).WithArgs("10.0.0.0/24", "wg0 VPN Net").
		WillReturnRows(sqlmock.NewRows([]string{"listed", "deleted"}).AddRow(false, true))
	if listed, deleted, err := repo.VPNNetworkState(context.Background(), "10.0.0.0/24", "wg0 VPN Net"); err != nil || listed || !deleted {
		t.Errorf("state: %v %v %v", listed, deleted, err)
	}
	mock.ExpectExec(`UPDATE networks SET network_cidr`).WithArgs("10.0.0.0/24", "wg0 VPN Net", "agent-1").WillReturnResult(sqlmock.NewResult(0, 1))
	if moved, err := repo.MoveVPNNetwork(context.Background(), "wg0 VPN Net", "agent-1", "10.0.0.0/24"); err != nil || !moved {
		t.Errorf("move: %v %v", moved, err)
	}
	mock.ExpectExec(`UPDATE networks SET network_cidr`).WillReturnError(sqlmock.ErrCancelled)
	if _, err := repo.MoveVPNNetwork(context.Background(), "wg0 VPN Net", "agent-1", "10.0.0.0/24"); err == nil {
		t.Error("move: error swallowed")
	}
}

// TestNetworksSQL_InsertVPNNetwork covers the insert branch.
func TestNetworksSQL_InsertVPNNetwork(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectExec(`(?s)INSERT INTO networks \(network_name, network_cidr, network_type, description, is_active, discovered_by_agent\)\s+VALUES \(\$1, \$2, 'vpn_subnet', \$3, true, \$4\)`).
		WithArgs("net", "10.0.0.0/24", "desc", "agentA").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewNetworksSQL(db).InsertVPNNetwork(context.Background(), "net", "10.0.0.0/24", "desc", "agentA"); err != nil {
		t.Fatalf("InsertVPNNetwork: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestNetworksSQL_ListCIDRsAndNamesRows verifies the unfiltered map read.
func TestNetworksSQL_ListCIDRsAndNamesRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT network_cidr, network_name FROM networks`).
		WillReturnRows(sqlmock.NewRows([]string{"network_cidr", "network_name"}).
			AddRow("10.0.0.0/24", "net"))

	rows, err := NewNetworksSQL(db).ListCIDRsAndNamesRows(context.Background())
	if err != nil {
		t.Fatalf("ListCIDRsAndNamesRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestMTUFixSQL_ListAgentOpenVPNInterfacesForMTURows verifies OpenVPN
// enumeration binds the agent id.
func TestMTUFixSQL_ListAgentOpenVPNInterfacesForMTURows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT interface_name, interface_role FROM openvpn_interfaces WHERE agent_id = \$1 ORDER BY interface_name`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"interface_name", "interface_role"}).AddRow("tun0", "server"))

	rows, err := NewMTUFixSQL(db).ListAgentOpenVPNInterfacesForMTURows(context.Background(), "agentA")
	if err != nil {
		t.Fatalf("ListAgentOpenVPNInterfacesForMTURows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestMTUFixSQL_ListAgentIPSecInterfacesForMTURows verifies IPSec enumeration
// binds the agent id.
func TestMTUFixSQL_ListAgentIPSecInterfacesForMTURows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT interface_name, interface_role FROM ipsec_interfaces WHERE agent_id = \$1 ORDER BY interface_name`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"interface_name", "interface_role"}).AddRow("con1", "responder"))

	rows, err := NewMTUFixSQL(db).ListAgentIPSecInterfacesForMTURows(context.Background(), "agentA")
	if err != nil {
		t.Fatalf("ListAgentIPSecInterfacesForMTURows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestNATTraversalSQL_GetTunnelAgentID verifies the tunnel->agent lookup binds
// the tunnel id.
func TestNATTraversalSQL_GetTunnelAgentID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT agent_id FROM tcp_tunnels WHERE id = \$1`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow("agentA"))

	id, err := NewNATTraversalSQL(db).GetTunnelAgentID(context.Background(), 7)
	if err != nil {
		t.Fatalf("GetTunnelAgentID: %v", err)
	}
	if id != "agentA" {
		t.Errorf("got %q, want agentA", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestNATTraversalSQL_GetTunnelAgentID_Error(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)

	mock.ExpectQuery(`SELECT agent_id FROM tcp_tunnels WHERE id = \$1`).
		WithArgs(7).
		WillReturnError(errors.New("boom"))

	if _, err := NewNATTraversalSQL(db).GetTunnelAgentID(context.Background(), 7); err == nil {
		t.Fatal("expected error, got nil")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
