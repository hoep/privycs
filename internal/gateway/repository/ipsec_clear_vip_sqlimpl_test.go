package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestIPSecSQL_ClearConnectionVirtualIPs verifies the post-disconnect VIP
// clear binds the connection id and guards on is_connected = false.
func TestIPSecSQL_ClearConnectionVirtualIPs(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE ipsec_connections\s+SET virtual_ip = NULL, virtual_ip_ipv6 = NULL, updated_at = NOW\(\)\s+WHERE id = \$1 AND is_connected = false`).
		WithArgs(77).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewIPSecSQL(db).ClearConnectionVirtualIPs(context.Background(), 77); err != nil {
		t.Fatalf("ClearConnectionVirtualIPs: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
