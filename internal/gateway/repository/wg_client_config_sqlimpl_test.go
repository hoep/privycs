package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestWGClientConfigSQL_GetWGClientConfigDataRow verifies the config-gen
// projection binds the peer id.
func TestWGClientConfigSQL_GetWGClientConfigDataRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM wireguard_peers p\s+JOIN wireguard_interfaces i.*LEFT JOIN agent_configurations ac`).
		WithArgs("7").
		WillReturnRows(sqlmock.NewRows([]string{"id", "peer_name"}).AddRow(7, "alice"))

	rows := NewWGClientConfigSQL(db).GetWGClientConfigDataRow(context.Background(), "7")
	var id int
	var name string
	if err := rows.Scan(&id, &name); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if name != "alice" {
		t.Errorf("got %q", name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWGClientConfigSQL_ListPeerBypassNetworksRows verifies the bypass-network
// reader (priority order).
func TestWGClientConfigSQL_ListPeerBypassNetworksRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM peer_bypass_networks\s+WHERE peer_id = \$1 AND enabled = true\s+ORDER BY priority DESC`).
		WithArgs("7").
		WillReturnRows(sqlmock.NewRows([]string{"network"}).AddRow("10.0.0.0/24"))

	rows, err := NewWGClientConfigSQL(db).ListPeerBypassNetworksRows(context.Background(), "7")
	if err != nil {
		t.Fatalf("ListPeerBypassNetworksRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWGClientConfigSQL_ListPeerExcludedNetworksRows verifies the excluded-
// network reader filters on network_type.
func TestWGClientConfigSQL_ListPeerExcludedNetworksRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`WHERE peer_id = \$1 AND network_type = 'excluded' AND enabled = true`).
		WithArgs("7").
		WillReturnRows(sqlmock.NewRows([]string{"network"}).AddRow("192.168.1.0/24"))

	rows, err := NewWGClientConfigSQL(db).ListPeerExcludedNetworksRows(context.Background(), "7")
	if err != nil {
		t.Fatalf("ListPeerExcludedNetworksRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
