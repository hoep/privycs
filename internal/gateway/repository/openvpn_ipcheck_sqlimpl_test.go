package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestOpenVPNSQL_FindOpenVPNClientByIPRow verifies the create-time IPv4
// conflict check (no id guard).
func TestOpenVPNSQL_FindOpenVPNClientByIPRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`WHERE interface_id = \$1 AND assigned_ip = \$2`).
		WithArgs(3, "10.8.0.5").
		WillReturnRows(sqlmock.NewRows([]string{"id", "client_name"}).AddRow(7, "alice"))

	var id int
	var name string
	if err := NewOpenVPNSQL(db).FindOpenVPNClientByIPRow(context.Background(), 3, "10.8.0.5").Scan(&id, &name); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if name != "alice" {
		t.Errorf("got %q", name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_FindOpenVPNClientByIPExcludingRow verifies the update-time
// IPv4 check binds the exclude id.
func TestOpenVPNSQL_FindOpenVPNClientByIPExcludingRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`WHERE interface_id = \$1 AND assigned_ip = \$2 AND id != \$3`).
		WithArgs(3, "10.8.0.5", 7).
		WillReturnRows(sqlmock.NewRows([]string{"id", "client_name"}).AddRow(9, "bob"))

	var id int
	var name string
	err = NewOpenVPNSQL(db).FindOpenVPNClientByIPExcludingRow(context.Background(), 3, "10.8.0.5", 7).Scan(&id, &name)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 9 {
		t.Errorf("got %d, want 9", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_FindOpenVPNClientByIPv6ExcludingRow verifies the update-time
// IPv6 variant.
func TestOpenVPNSQL_FindOpenVPNClientByIPv6ExcludingRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`WHERE interface_id = \$1 AND assigned_ip_ipv6 = \$2 AND id != \$3`).
		WithArgs(3, "fd00::5", 7).
		WillReturnRows(sqlmock.NewRows([]string{"id", "client_name"}).AddRow(9, "bob"))

	var id int
	var name string
	err = NewOpenVPNSQL(db).FindOpenVPNClientByIPv6ExcludingRow(context.Background(), 3, "fd00::5", 7).Scan(&id, &name)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
