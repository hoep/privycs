package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestPortValidationSQL_CountWGPortConflictRow verifies the WireGuard
// conflict count binds (agent, port, excludeID).
func TestPortValidationSQL_CountWGPortConflictRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM wireguard_interfaces\s+WHERE agent_id = \$1 AND listen_port = \$2 AND id != \$3`).
		WithArgs("agent-1", 51820, 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	var n int
	if err := NewPortValidationSQL(db).CountWGPortConflictRow(context.Background(), "agent-1", 51820, 0).Scan(&n); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if n != 0 {
		t.Errorf("got %d, want 0", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPortValidationSQL_CountOpenVPNPortConflictRow verifies the OpenVPN
// variant checks both listen_port and management_port.
func TestPortValidationSQL_CountOpenVPNPortConflictRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`\(listen_port = \$2 OR management_port = \$2\)`).
		WithArgs("agent-1", 1194, 5).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))

	var n int
	if err := NewPortValidationSQL(db).CountOpenVPNPortConflictRow(context.Background(), "agent-1", 1194, 5).Scan(&n); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if n != 1 {
		t.Errorf("got %d, want 1", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPortValidationSQL_CountIPSecPortConflictRow verifies the IPSec conflict
// count.
func TestPortValidationSQL_CountIPSecPortConflictRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM ipsec_interfaces\s+WHERE agent_id = \$1 AND listen_port = \$2 AND id != \$3`).
		WithArgs("agent-1", 500, 0).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	var n int
	if err := NewPortValidationSQL(db).CountIPSecPortConflictRow(context.Background(), "agent-1", 500, 0).Scan(&n); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestPortValidationSQL_CountPublishedPortConflictRow verifies that the check of
// published services binds agent, protocol and port.
func TestPortValidationSQL_CountPublishedPortConflictRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectQuery("FROM agent_port_forwards").WithArgs("agent-1", "wireguard", 51820).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	var n int
	if err := NewPortValidationSQL(db).CountPublishedPortConflictRow(context.Background(), "agent-1", "wireguard", 51820).Scan(&n); err != nil || n != 1 {
		t.Fatalf("n = %d, err = %v", n, err)
	}
}
