package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestOpenVPNSQL_CountActiveClientsByInterface verifies the non-revoked client
// count binds the interface id and filters on certificate_revoked.
func TestOpenVPNSQL_CountActiveClientsByInterface(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_clients WHERE interface_id = \$1 AND certificate_revoked = false`).
		WithArgs(9).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(12))

	got, err := NewOpenVPNSQL(db).CountActiveClientsByInterface(context.Background(), 9)
	if err != nil {
		t.Fatalf("CountActiveClientsByInterface: %v", err)
	}
	if got != 12 {
		t.Errorf("got %d, want 12", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
