package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestOpenVPNSQL_UpsertInterfaceFromSync verifies the 24-value config-sync
// upsert reaches the openvpn_interfaces table.
func TestOpenVPNSQL_UpsertInterfaceFromSync(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO openvpn_interfaces`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	vals := make([]interface{}, 24)
	for i := range vals {
		vals[i] = i
	}
	if err := NewOpenVPNSQL(db).UpsertInterfaceFromSync(context.Background(), vals...); err != nil {
		t.Fatalf("UpsertInterfaceFromSync: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
