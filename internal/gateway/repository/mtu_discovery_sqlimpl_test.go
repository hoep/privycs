package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestMTUDiscoverySQL_ListWireGuardInterfacesWithPeersRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM wireguard_interfaces wi.+LEFT JOIN wireguard_peers wp.+WHERE wi.agent_id = \$1`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	rows, err := NewMTUDiscoverySQL(db).ListWireGuardInterfacesWithPeersRows(context.Background(), "agentA")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestMTUDiscoverySQL_ListOpenVPNInterfacesWithClientsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM openvpn_interfaces oi.+LEFT JOIN openvpn_clients oc.+WHERE oi.agent_id = \$1`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	rows, err := NewMTUDiscoverySQL(db).ListOpenVPNInterfacesWithClientsRows(context.Background(), "agentA")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestMTUDiscoverySQL_ListIPSecInterfacesWithConnectionsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM ipsec_interfaces ii.+LEFT JOIN ipsec_connections ic.+WHERE ii.agent_id = \$1`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	rows, err := NewMTUDiscoverySQL(db).ListIPSecInterfacesWithConnectionsRows(context.Background(), "agentA")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
