package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestOpenVPNSQL_InsertClonedOpenVPNClientRow verifies the 12-param clone
// insert returns the new id (encrypted key blob opaque).
func TestOpenVPNSQL_InsertClonedOpenVPNClientRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`INSERT INTO openvpn_clients`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(88))

	args := make([]interface{}, 12)
	for i := range args {
		args[i] = i
	}
	var id int
	if err := NewOpenVPNSQL(db).InsertClonedOpenVPNClientRow(context.Background(), args...).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 88 {
		t.Errorf("got %d, want 88", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_LoadOpenVPNClientForCloneRow verifies the source-client load.
func TestOpenVPNSQL_LoadOpenVPNClientForCloneRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM openvpn_clients c\s+JOIN openvpn_interfaces i`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"id", "client_name"}).AddRow(7, "alice"))

	rows := NewOpenVPNSQL(db).LoadOpenVPNClientForCloneRow(context.Background(), 7)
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

// TestOpenVPNSQL_InsertOpenVPNClientRoutingRule verifies the 8-param routing
// rule copy.
func TestOpenVPNSQL_InsertOpenVPNClientRoutingRule(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO peer_routing_rules.*ON CONFLICT DO NOTHING`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	args := []interface{}{3, 88, "geo_nearest", "", 300, "openvpn", "wireguard", "any"}
	if err := NewOpenVPNSQL(db).InsertOpenVPNClientRoutingRule(context.Background(), args...); err != nil {
		t.Fatalf("InsertOpenVPNClientRoutingRule: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
