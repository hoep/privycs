package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestIPSecSQL_ListBypassNetworkEntriesRows verifies the full 7-column entry
// projection binds connection id + network_type.
func TestIPSecSQL_ListBypassNetworkEntriesRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT id, connection_id, network, COALESCE\(description, ''\), enabled, priority, created_at\s+FROM ipsec_bypass_networks\s+WHERE connection_id = \$1 AND COALESCE\(network_type, 'bypass'\) = \$2`).
		WithArgs(42, "bypass").
		WillReturnRows(sqlmock.NewRows([]string{"id", "connection_id", "network", "description", "enabled", "priority", "created_at"}).
			AddRow(1, 42, "10.0.0.0/8", "", true, 100, "2026-01-01"))

	rows, err := NewIPSecSQL(db).ListBypassNetworkEntriesRows(context.Background(), 42, "bypass")
	if err != nil {
		t.Fatalf("ListBypassNetworkEntriesRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
