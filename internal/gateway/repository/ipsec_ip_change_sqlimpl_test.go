package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestIPSecIPChangeSQL_FindIPSecConnectionByRemoteIDRow verifies strategy 1
// binds (interface, agent, remote_id).
func TestIPSecIPChangeSQL_FindIPSecConnectionByRemoteIDRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`WHERE ii.interface_name = \$1 AND ii.agent_id = \$2\s+AND ic.remote_id = \$3`).
		WithArgs("ipsec0", "agent-1", "user@id").
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_id", "interface_role"}).
			AddRow(7, 3, "overlay_clients"))

	var connID, ifaceID int
	var role string
	err = NewIPSecIPChangeSQL(db).FindIPSecConnectionByRemoteIDRow(context.Background(), "ipsec0", "agent-1", "user@id").
		Scan(&connID, &ifaceID, &role)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if role != "overlay_clients" {
		t.Errorf("got %q", role)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecIPChangeSQL_FindIPSecConnectionByNameRow verifies strategy 2 uses
// case-insensitive connection_name.
func TestIPSecIPChangeSQL_FindIPSecConnectionByNameRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`LOWER\(ic.connection_name\) = LOWER\(\$3\)`).
		WithArgs("ipsec0", "agent-1", "user").
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_id", "interface_role"}).
			AddRow(7, 3, "overlay_clients"))

	var connID, ifaceID int
	var role string
	err = NewIPSecIPChangeSQL(db).FindIPSecConnectionByNameRow(context.Background(), "ipsec0", "agent-1", "user").
		Scan(&connID, &ifaceID, &role)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecIPChangeSQL_UpdateIPSecConnectionRemoteAddress verifies the
// remote_address write.
func TestIPSecIPChangeSQL_UpdateIPSecConnectionRemoteAddress(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE ipsec_connections SET remote_address = \$1, updated_at = NOW\(\) WHERE id = \$2`).
		WithArgs("203.0.113.9", 7).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewIPSecIPChangeSQL(db).UpdateIPSecConnectionRemoteAddress(context.Background(), "203.0.113.9", 7); err != nil {
		t.Fatalf("UpdateIPSecConnectionRemoteAddress: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
